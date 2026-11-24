package builder

import (
	"sort"
	"strings"
	"time"
)

func init() {
	registerStep(phaseValidate, 46, "check publish pace", checkPublishPace)
}

// rulePublishPace: a Publication Day holds more non-draft Pieces than its
// cap: more than maxPublishedPerDay Explainers and Briefs together
// (ADR-0010), or more than maxBulletinsPerDay Bulletins (ADR-0015). The two
// buckets are counted apart, so a Bulletin never fills an Explainer's
// slot. Google's scaled-content policy applies from the first page, so the
// site grows at a steady pace, never in bursts. An error in production, a
// warning in preview (a Preview may show a whole backlog of drafts).
const rulePublishPace = "publish-pace"

// maxPublishedPerDay is the daily Publish cap, Explainers and Briefs
// together. internal/release.MaxPerDay mirrors it; change both together.
const maxPublishedPerDay = 2

// maxBulletinsPerDay is the daily cap on Bulletins, on top of the two
// (ADR-0015). internal/release.MaxBulletinsPerDay mirrors it.
const maxBulletinsPerDay = 1

// paceStart is the first publication day the cap applies to: the 32
// Explainers published on 28 and 29 October 2026, before ADR-0010, stay.
var paceStart = time.Date(2026, 10, 30, 0, 0, 0, 0, time.UTC)

// paceBucket is one daily cap: which Pieces it counts and how many a
// Publication Day may hold.
type paceBucket struct {
	noun string // plural, as the message names the Pieces
	cap  int
	adr  string
	days map[time.Time][]string
}

// add counts a non-draft Piece against its Publication Day, the calendar
// day of published in its own offset.
func (b *paceBucket) add(draft bool, published time.Time, file string) {
	if draft || published.IsZero() {
		return
	}
	if day := calendarDayUTC(published); !day.Before(paceStart) {
		b.days[day] = append(b.days[day], file)
	}
}

// checkPublishPace counts non-draft Pieces per `published` day, in
// published's own offset, in two buckets, and reports each day over a cap
// with its files.
func checkPublishPace(s *site) error {
	report := s.fail
	if s.cfg.Mode == Preview {
		report = s.warn
	}
	pieces := &paceBucket{noun: "Explainers and Briefs", cap: maxPublishedPerDay, adr: "ADR-0010", days: map[time.Time][]string{}}
	bulletins := &paceBucket{noun: "Bulletins", cap: maxBulletinsPerDay, adr: "ADR-0015", days: map[time.Time][]string{}}
	for _, e := range s.explainers {
		pieces.add(e.Draft, e.Published, e.File)
	}
	for _, b := range s.briefs {
		pieces.add(b.Draft, b.Published, b.File)
	}
	for _, b := range s.bulletins {
		bulletins.add(b.Draft, b.Published, b.File)
	}
	for _, bucket := range []*paceBucket{pieces, bulletins} {
		days := make([]time.Time, 0, len(bucket.days))
		for d := range bucket.days {
			days = append(days, d)
		}
		sort.Slice(days, func(i, j int) bool { return days[i].Before(days[j]) })
		for _, d := range days {
			files := bucket.days[d]
			if len(files) <= bucket.cap {
				continue
			}
			sort.Strings(files)
			report("", rulePublishPace, "%d %s are published on %s, over the cap of %d a day (%s): keep draft: true on all but %d and give the rest later published days: %s",
				len(files), bucket.noun, d.Format(time.DateOnly), bucket.cap, bucket.adr, bucket.cap, strings.Join(files, ", "))
		}
	}
	return nil
}

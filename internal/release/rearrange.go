package release

import (
	"fmt"
	"time"

	"hastcode.com/site/internal/content"
)

// Rearrange plans where a release of every draft moves the drafts their
// own Publication Day has no slot for (ADR-0023), so that NewPlanAfterMoves
// can release them. Oldest first (by published, then path):
//
//   - an Explainer goes to the open day nearest today, searching back day
//     by day to content.CapStart;
//   - a Bulletin goes to the open Bulletin day nearest today inside its
//     Lead's window: on or after lead_published and at most
//     content.MaxLeadAge after it, so the build's bulletin-lead-age rule
//     still holds.
//
// A moved draft keeps its clock time and offset and never lands after now.
// A day is open while its live Pieces, the drafts that fit it and the moves
// already planned stay under its cap. A draft with no open day waits, and
// the release holds it. No Bulletin moves while bulletinsSwitch is off, and
// an expired one never does: NewPlan refuses it. Today is now's calendar
// day in now's own location (cmd/release passes the India clock). It reads
// and never writes.
func Rearrange(contentDir string, now time.Time, bulletinsSwitch Bulletins) (*Placement, error) {
	pieces, err := load(contentDir)
	if err != nil {
		return nil, err
	}
	var candidates []Piece
	for _, p := range pieces {
		if p.Draft && (p.Kind != Bulletin || bulletinsSwitch == BulletinsOn) {
			candidates = append(candidates, p)
		}
	}
	fits, held := fit(pieces, candidates)
	taken := map[bucket]map[string]int{}
	take := func(p Piece, day string) {
		if b, capped := p.releaseCap(); capped {
			if taken[b] == nil {
				taken[b] = map[string]int{}
			}
			taken[b][day]++
		}
	}
	for _, p := range pieces {
		if !p.Draft {
			take(p, p.Day())
		}
	}
	for _, p := range fits {
		take(p, p.Day())
	}
	byPublished(held)
	pl := &Placement{contentDir: contentDir}
	for _, p := range held {
		to := ""
		if p.Kind != Bulletin || len(expired([]Piece{p}, now)) == 0 {
			to = openDay(p, taken, now)
		}
		if to == "" {
			pl.Waiting = append(pl.Waiting, p)
			continue
		}
		take(p, to)
		pl.Moves = append(pl.Moves, Move{Piece: p, To: to})
	}
	return pl, nil
}

// openDay is the day nearest now's own that can take p, a held draft,
// back to content.CapStart, or "" when none can.
func openDay(p Piece, taken map[bucket]map[string]int, now time.Time) string {
	b, _ := p.releaseCap()
	y, m, d := now.Date()
	for day := time.Date(y, m, d, 0, 0, 0, 0, time.UTC); !day.Before(content.CapStart); day = day.AddDate(0, 0, -1) {
		key := day.Format(time.DateOnly)
		if key == p.Day() || taken[b][key] >= b.cap {
			continue
		}
		at, err := onDay(p.Published, key)
		if err != nil || at.After(now) || !inLeadWindow(p, at) {
			continue
		}
		return key
	}
	return ""
}

// inLeadWindow reports whether a Bulletin published at would sit inside
// its Lead's window (ADR-0015); any other Piece has none.
func inLeadWindow(p Piece, at time.Time) bool {
	if p.Kind != Bulletin {
		return true
	}
	return !at.Before(p.LeadPublished) && !at.After(p.LeadPublished.Add(content.MaxLeadAge))
}

// onDay is t moved to day (YYYY-MM-DD), keeping its clock time and
// location, as redate writes it.
func onDay(t time.Time, day string) (time.Time, error) {
	d, err := time.Parse(time.DateOnly, day)
	if err != nil {
		return time.Time{}, fmt.Errorf("%q is not a day (YYYY-MM-DD)", day)
	}
	return time.Date(d.Year(), d.Month(), d.Day(), t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), t.Location()), nil
}

// loadAfterMoves is load with each Move's draft re-dated to its day, in
// memory only.
func loadAfterMoves(contentDir string, moves []Move) ([]Piece, error) {
	pieces, err := load(contentDir)
	if err != nil {
		return nil, err
	}
	return afterMoves(pieces, moves)
}

// afterMoves is pieces with each Move's draft re-dated to its day, in
// memory only.
func afterMoves(pieces []Piece, moves []Move) ([]Piece, error) {
	to := map[string]string{}
	for _, m := range moves {
		to[m.Path] = m.To
	}
	for i, p := range pieces {
		day, ok := to[p.Path]
		if !ok {
			continue
		}
		at, err := onDay(p.Published, day)
		if err != nil {
			return nil, fmt.Errorf("move %s: %w", p.Path, err)
		}
		pieces[i].Published = at
	}
	return pieces, nil
}

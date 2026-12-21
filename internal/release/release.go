// Package release is the Author's release step and the Gap Day arithmetic
// behind it (ADR-0012, ADR-0015, ADR-0016, ADR-0023): which Publication
// Days since the cap started are short of two Explainers and Briefs,
// re-dating a draft Explainer to such a day, today's slots and Bulletin
// allowance for make daily, and releasing drafts against both daily caps
// (two Explainers; one Bulletin; Briefs are not capped) while keeping the
// Publication Day each one carries. A release of every draft first moves
// each draft its day cannot take to an open day (Rearrange), then takes
// what fits and holds the rest; make daily moves a held Explainer to an
// open day with the same selection. It edits
// frontmatter lines in place and knows nothing about site.yaml or
// rendering: cmd/release reads the Bulletins switch and passes it in as a
// Bulletins value. The builder's gates remain the final check.
package release

import (
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"hastcode.com/site/internal/content"
)

// Kind is which kind of Piece a content file holds, by its folder.
type Kind string

const (
	Explainer Kind = "Explainer" // explainers/<vertical>/: carries kind and reviewed
	Brief     Kind = "Brief"     // briefs/
	Bulletin  Kind = "Bulletin"  // bulletins/ (ADR-0015)
)

// kindOf is the kind of the Piece at rel, a content-relative,
// slash-separated path.
func kindOf(rel string) Kind {
	switch {
	case strings.HasPrefix(rel, "explainers/"):
		return Explainer
	case strings.HasPrefix(rel, "bulletins/"):
		return Bulletin
	}
	return Brief
}

// Piece is one content file's release-relevant frontmatter.
type Piece struct {
	Path      string // relative to the content directory, slash-separated
	Kind      Kind
	Title     string
	Published time.Time
	// LeadPublished is a Bulletin's lead_published, its Lead's date; zero
	// when absent or not RFC 3339 (NewPlan then refuses the Bulletin).
	LeadPublished time.Time
	Draft         bool
}

// Day is the Piece's Publication Day: the calendar day of published in its
// own offset, as YYYY-MM-DD.
func (p Piece) Day() string { return p.Published.Format(time.DateOnly) }

// A bucket is one daily cap and the kinds of Piece it counts.
type bucket struct {
	noun string // the Pieces it counts, plural
	cap  int
	adr  string
}

var (
	// explainersAndBriefs is make daily's drafting cap: its split still
	// gives a Brief one of the two slots (ADR-0016).
	explainersAndBriefs = bucket{"Explainers and Briefs", content.MaxExplainersAndBriefsPerDay, "ADR-0010"}
	explainers          = bucket{"Explainers", content.MaxExplainersAndBriefsPerDay, "ADR-0010, ADR-0023"}
	bulletins           = bucket{"Bulletins", content.MaxBulletinsPerDay, "ADR-0015"}
)

// releaseCap is the daily cap a release counts the Piece against, and
// false for a Brief: Briefs left the cap (ADR-0023).
func (p Piece) releaseCap() (bucket, bool) {
	switch p.Kind {
	case Bulletin:
		return bulletins, true
	case Explainer:
		return explainers, true
	}
	return bucket{}, false
}

// bucket is the daily cap the Piece counts against.
func (p Piece) bucket() bucket {
	if p.Kind == Bulletin {
		return bulletins
	}
	return explainersAndBriefs
}

// Gap is a Gap Day: a Publication Day short of the cap, and by how much.
type Gap struct {
	Day   string
	Slots int
}

// GapDays lists the Gap Days inside the look-back: the lookBack days before
// now's own calendar day (never today, never before content.CapStart), oldest
// first, each with the Explainers and Briefs, live or draft, that already
// carry it counted against the cap (a Bulletin fills no Explainer slot,
// ADR-0015, so it is not counted). now's day is read in now's own location;
// cmd/release passes the India clock (content.India), the one make lead
// stamps a skeleton with. An empty list means nothing to fill.
func GapDays(contentDir string, now time.Time, lookBack int) ([]Gap, error) {
	pieces, err := load(contentDir)
	if err != nil {
		return nil, err
	}
	count := map[string]int{}
	for _, p := range pieces {
		if p.bucket() == explainersAndBriefs {
			count[p.Day()]++
		}
	}
	var gaps []Gap
	for _, key := range lookBackDays(now, lookBack) {
		if slots := content.MaxExplainersAndBriefsPerDay - count[key]; slots > 0 {
			gaps = append(gaps, Gap{Day: key, Slots: slots})
		}
	}
	return gaps, nil
}

// BulletinAllowance is how many Bulletins make daily may draft today
// (spec "Daily allowance"): 0 while bulletinsSwitch is off, else
// content.MaxBulletinsPerDay less the Bulletins, live or drafted, that
// already carry today, never below 0. When it is 0, reason says why, in
// words make daily prints; otherwise reason is "". Today is now's calendar
// day in now's own location (cmd/release passes the India clock). A
// Bulletin is never drafted for a Gap Day, so only today counts. It reads
// and never writes.
func BulletinAllowance(contentDir string, now time.Time, bulletinsSwitch Bulletins) (n int, reason string, err error) {
	if bulletinsSwitch == BulletinsOff {
		return 0, "bulletins_enabled is false in site.yaml", nil
	}
	pieces, err := load(contentDir)
	if err != nil {
		return 0, "", err
	}
	today := now.Format(time.DateOnly)
	allowance := content.MaxBulletinsPerDay
	for _, p := range pieces {
		if p.Kind == Bulletin && p.Day() == today {
			allowance--
		}
	}
	if allowance <= 0 {
		return 0, today + " already has one, live or drafted", nil
	}
	return allowance, "", nil
}

// Redate moves a draft's Publication Day to day (YYYY-MM-DD), keeping the
// clock time and offset of its published (and, on an Explainer, reviewed).
// It refuses a Brief or a Bulletin: they expire, so neither is ever
// backfilled (ADR-0012, ADR-0015).
func Redate(contentDir, file, day string) error {
	if _, err := time.Parse(time.DateOnly, day); err != nil {
		return fmt.Errorf("%q is not a day (YYYY-MM-DD)", day)
	}
	rel, err := contentRelative(contentDir, file)
	if err != nil {
		return err
	}
	switch kindOf(rel) {
	case Bulletin:
		return fmt.Errorf("%s: a Bulletin is never re-dated to a Gap Day: it expires, like a Brief (ADR-0012, ADR-0015)", rel)
	case Brief:
		return fmt.Errorf("%s: only an Explainer may be re-dated to a Gap Day, never a Brief (ADR-0012)", rel)
	}
	return redate(filepath.Join(contentDir, filepath.FromSlash(rel)), day)
}

// redate rewrites the day of path's published (and reviewed, when there is
// one), keeping clock time and offset. It checks nothing: Redate guards
// make daily's use, and Rearrange keeps a Bulletin inside its Lead's
// window.
func redate(path, day string) error {
	return editFrontmatter(path, func(lines []string) []string {
		for i, l := range lines {
			if key, value := keyValue(l); (key == "published" || key == "reviewed") && len(value) > len(day) {
				lines[i] = key + ": " + fmt.Sprintf("%q", day+value[len(day):])
			}
		}
		return lines
	})
}

// load reads every Explainer, Brief and Bulletin under contentDir
// (explainers/*/*.md, briefs/*.md and bulletins/*.md), sorted by path.
func load(contentDir string) ([]Piece, error) {
	var paths []string
	for _, pattern := range []string{"explainers/*/*.md", "briefs/*.md", "bulletins/*.md"} {
		m, err := filepath.Glob(filepath.Join(contentDir, filepath.FromSlash(pattern)))
		if err != nil {
			return nil, err
		}
		paths = append(paths, m...)
	}
	sort.Strings(paths)
	var pieces []Piece
	for _, p := range paths {
		rel, err := filepath.Rel(contentDir, p)
		if err != nil {
			return nil, err
		}
		piece, err := read(p, filepath.ToSlash(rel))
		if err != nil {
			return nil, err
		}
		pieces = append(pieces, piece)
	}
	return pieces, nil
}

var keyLine = regexp.MustCompile(`^([a-z_]+):\s*(.*?)\s*$`)

// keyValue is a frontmatter line's top-level key and unquoted value, or
// "" for a line that is not one (a comment, a list item).
func keyValue(line string) (key, value string) {
	m := keyLine.FindStringSubmatch(line)
	if m == nil {
		return "", ""
	}
	return m[1], strings.Trim(m[2], `"`)
}

// frontLines splits a file into its frontmatter lines and the body after
// the closing marker.
func frontLines(data []byte) (lines []string, body []byte, err error) {
	front, body, err := content.SplitFrontmatter(data)
	if err != nil {
		return nil, nil, err
	}
	return strings.Split(strings.TrimSuffix(string(front), "\n"), "\n"), body, nil
}

// editFrontmatter rewrites path's frontmatter lines through edit, keeping
// the body byte for byte.
func editFrontmatter(path string, edit func([]string) []string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	lines, body, err := frontLines(data)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	out := "---\n" + strings.Join(edit(lines), "\n") + "\n---\n" + string(body)
	return os.WriteFile(path, []byte(out), 0o644)
}

func read(path, rel string) (Piece, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Piece{}, err
	}
	lines, _, err := frontLines(data)
	if err != nil {
		return Piece{}, fmt.Errorf("%s: %w", rel, err)
	}
	values := map[string]string{}
	for _, l := range lines {
		if key, value := keyValue(l); key != "" {
			values[key] = value
		}
	}
	published, err := time.Parse(time.RFC3339, values["published"])
	if err != nil {
		return Piece{}, fmt.Errorf("%s: published %q is not RFC 3339 with timezone", rel, values["published"])
	}
	lead, _ := time.Parse(time.RFC3339, values["lead_published"])
	return Piece{
		Path:          rel,
		Kind:          kindOf(rel),
		Title:         values["title"],
		Published:     published,
		LeadPublished: lead,
		Draft:         values["draft"] == "true",
	}, nil
}

// A Plan is a release the Author asked for, checked against the caps and
// not yet applied.
type Plan struct {
	contentDir string
	now        time.Time
	// Releases are the drafts to release, by path.
	Releases []Piece
	// Held are the Bulletin drafts a release of every draft leaves as
	// drafts because bulletins_enabled is off (ADR-0015), by path.
	Held []Piece
	// OverCap are the drafts a release of every draft leaves as drafts
	// because their Publication Day has no slot left for them (ADR-0016),
	// by path. Hold says what the Author can do with each.
	OverCap []Piece
	// Reviewer is who verified the Releases (ChooseReviewer); nil writes
	// no reviewer line, as before the Reviewer record (ADR-0021).
	Reviewer *Reviewer
}

// Verified is the verified day a released Piece gets: the plan's clock in
// the Piece's own offset, the rule the build's verified gate reads it by.
func (p *Plan) Verified(piece Piece) string {
	return p.now.In(piece.Published.Location()).Format(time.DateOnly)
}

// Bulletins is site.yaml's bulletins_enabled switch (ADR-0015). cmd/release
// reads it through the builder's own loader, so the release and the build
// read the same switch, and passes it in.
type Bulletins bool

const (
	BulletinsOff Bulletins = false
	BulletinsOn  Bulletins = true
)

// NewPlan plans a release of the drafts named by files (paths relative to
// the content directory, the repo root or absolute; every one must be a
// draft), or of every draft when files is empty. While bulletinsSwitch is
// off it releases no Bulletin: a release of every draft holds them back
// (Plan.Held) and releases the rest, and a Bulletin named in files is
// refused. A release of every draft takes, per Publication Day, what fits
// its caps (ADR-0016, ADR-0023) and leaves the rest as drafts
// (Plan.OverCap); it fails when nothing fits. It refuses, naming the
// files, a Bulletin that has expired: its Lead's date (lead_published) is
// more than content.MaxLeadAge before now, the release clock, or missing
// (ADR-0015). With files named, it refuses, naming the files, when a
// Publication Day since content.CapStart would hold more Explainers and
// Briefs, or more Bulletins, live plus released, than its cap (content's
// MaxExplainersAndBriefsPerDay and MaxBulletinsPerDay): files are the
// Author's explicit request, so nothing is held. Briefs count toward no
// cap (ADR-0023).
func NewPlan(contentDir string, files []string, now time.Time, bulletinsSwitch Bulletins) (*Plan, error) {
	return NewPlanAfterMoves(contentDir, files, now, bulletinsSwitch, nil)
}

// NewPlanAfterMoves is NewPlan as if moves (from Rearrange) were already
// applied, so a dry run shows the release the moves make room for
// without writing them.
func NewPlanAfterMoves(contentDir string, files []string, now time.Time, bulletinsSwitch Bulletins, moves []Move) (*Plan, error) {
	pieces, err := loadAfterMoves(contentDir, moves)
	if err != nil {
		return nil, err
	}
	var releases, held, capHeld []Piece
	if len(files) == 0 {
		var candidates []Piece
		for _, p := range pieces {
			switch {
			case !p.Draft:
			case p.Kind == Bulletin && bulletinsSwitch == BulletinsOff:
				held = append(held, p)
			default:
				candidates = append(candidates, p)
			}
		}
		if gone := expired(candidates, now); len(gone) > 0 {
			return nil, errors.New(strings.Join(gone, "; "))
		}
		releases, capHeld = fit(pieces, candidates)
		if len(releases) == 0 && len(capHeld) > 0 {
			var why []string
			for _, p := range capHeld {
				why = append(why, Hold(p))
			}
			return nil, fmt.Errorf("nothing to release: every draft is on a Publication Day with no slot left. %s", strings.Join(why, "; "))
		}
	} else if releases, err = named(contentDir, files, pieces, bulletinsSwitch); err != nil {
		return nil, err
	}
	if len(releases) == 0 {
		if len(held) > 0 {
			return nil, fmt.Errorf("no drafts to release: the only drafts are Bulletins, and %s: %s", switchedOff, Paths(held))
		}
		return nil, errors.New("no drafts to release")
	}
	if gone := expired(releases, now); len(gone) > 0 {
		return nil, errors.New(strings.Join(gone, "; "))
	}
	if over := overCap(pieces, releases); len(over) > 0 {
		return nil, fmt.Errorf("over a daily cap: %s. Release fewer with FILES=, or delete a stale draft", strings.Join(over, "; "))
	}
	return &Plan{contentDir: contentDir, now: now, Releases: releases, Held: held, OverCap: capHeld}, nil
}

// named is the drafts files names, each checked to be a draft the
// release may take.
func named(contentDir string, files []string, pieces []Piece, bulletinsSwitch Bulletins) ([]Piece, error) {
	byPath := map[string]Piece{}
	for _, p := range pieces {
		byPath[p.Path] = p
	}
	var releases []Piece
	for _, f := range files {
		rel, err := contentRelative(contentDir, f)
		if err != nil {
			return nil, err
		}
		p, ok := byPath[rel]
		switch {
		case !ok:
			return nil, fmt.Errorf("%s: not an Explainer, Brief or Bulletin under %s", f, contentDir)
		case !p.Draft:
			return nil, fmt.Errorf("%s: not a draft (no draft: true), nothing to release", p.Path)
		case p.Kind == Bulletin && bulletinsSwitch == BulletinsOff:
			return nil, fmt.Errorf("%s: %s. Leave it out of FILES=", p.Path, switchedOff)
		}
		releases = append(releases, p)
	}
	return releases, nil
}

// split is a Publication Day's open slots under the cap of two Explainers
// and Briefs (ADR-0010) and how they divide (ADR-0016): one slot is a
// Brief's and one an Explainer's (content.MaxExplainersAndBriefsPerDay
// split in half, the odd one to Explainers), less the Briefs and
// Explainers already counted on the day. open is the slots left in all:
// a slot one kind cannot fill goes to the other.
func split(briefsThere, explainersThere int) (open, briefs, explainers int) {
	limit := content.MaxExplainersAndBriefsPerDay
	open = max(0, limit-briefsThere-explainersThere)
	briefs = min(open, max(0, limit/2-briefsThere))
	explainers = min(open, max(0, limit-limit/2-explainersThere))
	return open, briefs, explainers
}

// fit divides candidates (drafts) into those a release can take and
// those it must hold, per cap and Publication Day, after counting the live
// Pieces in pieces: each day takes the earliest published (then by path)
// up to its cap less its live Pieces. A Brief always fits (ADR-0023).
// Days before content.CapStart hold nothing. Both lists are sorted by
// path.
func fit(pieces, candidates []Piece) (fits, held []Piece) {
	type key struct {
		b   bucket
		day string
	}
	live := map[key]int{}
	for _, p := range pieces {
		if b, capped := p.releaseCap(); capped && !p.Draft {
			live[key{b, p.Day()}]++
		}
	}
	drafts := map[key][]Piece{}
	var keys []key
	for _, p := range candidates {
		b, capped := p.releaseCap()
		if !capped {
			fits = append(fits, p)
			continue
		}
		k := key{b, p.Day()}
		if drafts[k] == nil {
			keys = append(keys, k)
		}
		drafts[k] = append(drafts[k], p)
	}
	for _, k := range keys {
		list := drafts[k]
		byPublished(list)
		n := len(list)
		if !dayBefore(k.day, content.CapStart) {
			n = min(n, max(0, k.b.cap-live[k]))
		}
		fits = append(fits, list[:n]...)
		held = append(held, list[n:]...)
	}
	byPath := func(list []Piece) {
		sort.Slice(list, func(i, j int) bool { return list[i].Path < list[j].Path })
	}
	byPath(fits)
	byPath(held)
	return fits, held
}

// byPublished sorts list oldest first: by published, then by path.
func byPublished(list []Piece) {
	sort.Slice(list, func(i, j int) bool {
		if !list[i].Published.Equal(list[j].Published) {
			return list[i].Published.Before(list[j].Published)
		}
		return list[i].Path < list[j].Path
	})
}

// Hold says why a release of every draft left p, a draft, as a draft for
// its day's cap (Plan.OverCap), and what the Author can do. Rearrange
// found no open day for it (an Explainer searches back to
// content.CapStart, a Bulletin only inside its Lead's window), so it is
// deleted or released in place of another with FILES=. A Brief is never
// held.
func Hold(p Piece) string {
	b, _ := p.releaseCap()
	s := fmt.Sprintf("%s is held: %s has no slot left for it under the cap of %d a day for %s (%s, ADR-0016)", p.Path, p.Day(), b.cap, b.noun, b.adr)
	where := "no day back to " + content.CapStart.Format(time.DateOnly) + " has one either"
	if p.Kind == Bulletin {
		where = fmt.Sprintf("no day inside its Lead's %d hours has one either", int(content.MaxLeadAge.Hours()))
	}
	return s + ", and " + where + ": delete it (git rm) or release it in place of another with FILES="
}

// expired names each Bulletin in releases that may no longer be released
// (ADR-0015): its Lead's date is more than content.MaxLeadAge before now,
// whatever its published says, or it has no lead_published to count from.
// A Bulletin is never re-dated, so the only way on is to delete it.
func expired(releases []Piece, now time.Time) []string {
	limit := int(content.MaxLeadAge.Hours())
	var gone []string
	for _, p := range releases {
		if p.Kind != Bulletin {
			continue
		}
		if p.LeadPublished.IsZero() {
			gone = append(gone, fmt.Sprintf("%s has no lead_published (the Lead's date, RFC 3339 with an offset), so its %d hours cannot be counted: add it from the Lead", p.Path, limit))
			continue
		}
		if age := now.Sub(p.LeadPublished); age > content.MaxLeadAge {
			hours := strconv.FormatFloat(math.Ceil(age.Hours()*10)/10, 'f', -1, 64)
			gone = append(gone, fmt.Sprintf("%s has expired: its Lead is dated %s (lead_published), %s hours before this release at %s, and a Bulletin is released at most %d hours after its Lead, or not at all (ADR-0015). Delete the draft (git rm) and release the rest",
				p.Path, p.LeadPublished.Format(time.RFC3339), hours, now.In(content.India).Format("2006-01-02 15:04 MST"), limit))
		}
	}
	return gone
}

// switchedOff says why no Bulletin is released.
const switchedOff = "bulletins_enabled is false in site.yaml, so every Bulletin stays a draft until the Author turns Bulletins on (ADR-0015)"

// Paths joins the Pieces' paths with commas, as a message names them
// (Plan.Held, say).
func Paths(pieces []Piece) string {
	var s []string
	for _, p := range pieces {
		s = append(s, p.Path)
	}
	return strings.Join(s, ", ")
}

// overCap names each Publication Day since content.CapStart that releases would
// take over a cap, per bucket, with the files releasing and already live,
// sorted by day.
func overCap(pieces, releases []Piece) []string {
	type key struct {
		b   bucket
		day string
	}
	live, releasing := map[key][]string{}, map[key][]string{}
	for _, p := range pieces {
		if b, capped := p.releaseCap(); capped && !p.Draft {
			k := key{b, p.Day()}
			live[k] = append(live[k], p.Path)
		}
	}
	for _, p := range releases {
		if b, capped := p.releaseCap(); capped {
			k := key{b, p.Day()}
			releasing[k] = append(releasing[k], p.Path)
		}
	}
	var over []string
	for k, files := range releasing {
		n := len(live[k]) + len(files)
		if n <= k.b.cap || dayBefore(k.day, content.CapStart) {
			continue
		}
		s := fmt.Sprintf("%s would hold %d %s, over the cap of %d a day (%s): releasing %s", k.day, n, k.b.noun, k.b.cap, k.b.adr, strings.Join(files, ", "))
		if len(live[k]) > 0 {
			s += ", live " + strings.Join(live[k], ", ")
		}
		over = append(over, s)
	}
	sort.Strings(over)
	return over
}

func dayBefore(day string, t time.Time) bool {
	d, err := time.Parse(time.DateOnly, day)
	return err == nil && d.Before(t)
}

// contentRelative turns a file argument into a path relative to contentDir.
func contentRelative(contentDir, f string) (string, error) {
	if filepath.IsAbs(f) {
		abs, err := filepath.Abs(contentDir)
		if err != nil {
			return "", err
		}
		rel, err := filepath.Rel(abs, f)
		if err != nil {
			return "", err
		}
		return filepath.ToSlash(rel), nil
	}
	f = filepath.ToSlash(filepath.Clean(f))
	prefix := filepath.ToSlash(filepath.Clean(contentDir)) + "/"
	return strings.TrimPrefix(f, prefix), nil
}

// Apply releases every Piece in the plan: removes draft: true, sets
// verified to Verified (one line, right after published, replacing any
// earlier value) followed by the plan's Reviewer, if any, as reviewer
// (replacing any earlier one), sets reviewed to now on an Explainer, and
// keeps every other line, published included, exactly as written.
func (p *Plan) Apply() error {
	for _, piece := range p.Releases {
		verified := "verified: " + p.Verified(piece)
		if p.Reviewer != nil {
			verified += "\nreviewer: " + p.Reviewer.ID
		}
		reviewed := "reviewed: " + fmt.Sprintf("%q", p.now.In(piece.Published.Location()).Format(time.RFC3339))
		err := editFrontmatter(filepath.Join(p.contentDir, filepath.FromSlash(piece.Path)), func(in []string) []string {
			var out []string
			hadReviewed := false
			for _, l := range in {
				key, _ := keyValue(l)
				switch key {
				case "draft", "verified", "reviewer":
					continue // dropped; verified and reviewer are re-added after published
				case "reviewed":
					if piece.Kind == Explainer {
						out = append(out, reviewed)
						hadReviewed = true
						continue
					}
				}
				out = append(out, l)
				if key == "published" {
					out = append(out, verified)
				}
			}
			if piece.Kind == Explainer && !hadReviewed {
				out = append(out, reviewed)
			}
			return out
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// A Move re-dates one held draft (an Explainer; from Rearrange, also a
// Bulletin) to an open Publication Day, To (YYYY-MM-DD).
type Move struct {
	Piece
	To string
}

// A Placement is a plan for the held drafts, not yet applied: make
// daily's (NewPlacement, ADR-0016) or a release's (Rearrange, ADR-0023).
type Placement struct {
	contentDir string
	// Moves are the stranded Explainers that found an open day, oldest
	// first.
	Moves []Move
	// Waiting are the stranded Explainers that found none, oldest first:
	// they stay where they are and a later run tries again.
	Waiting []Piece
}

// NewPlacement plans where make daily moves the stranded Explainer
// drafts (ADR-0016). A draft Explainer is stranded when a release of
// every draft would hold it for its day's cap (the selection NewPlan
// makes). Oldest first (by published, then path), each goes to the
// first Gap Day inside the look-back (the lookBack days before now's own
// day, oldest first, as GapDays), else to today when today's Explainer
// share under the split has room (today's Brief slot stays free), else
// it waits. Today is now's calendar day in now's own location
// (cmd/release passes the India clock). It reads and never writes.
func NewPlacement(contentDir string, now time.Time, lookBack int) (*Placement, error) {
	pieces, err := load(contentDir)
	if err != nil {
		return nil, err
	}
	// A release of every draft: Explainers are held as NewPlan holds them.
	var all []Piece
	for _, p := range pieces {
		if p.Draft {
			all = append(all, p)
		}
	}
	_, capHeld := fit(pieces, all)
	var held []Piece
	for _, p := range capHeld {
		if p.Kind == Explainer {
			held = append(held, p)
		}
	}
	byPublished(held)

	// Every Explainer and Brief, live or draft, counted per day and kind.
	count := map[string]map[Kind]int{}
	add := func(day string, k Kind, n int) {
		if count[day] == nil {
			count[day] = map[Kind]int{}
		}
		count[day][k] += n
	}
	for _, p := range pieces {
		if p.bucket() == explainersAndBriefs {
			add(p.Day(), p.Kind, 1)
		}
	}
	today := now.Format(time.DateOnly)
	targets := append(lookBackDays(now, lookBack), today)
	open := func(day string) bool {
		c := count[day]
		if day == today {
			_, _, explainers := split(c[Brief], c[Explainer])
			return explainers > 0
		}
		o, _, _ := split(c[Brief], c[Explainer])
		return o > 0
	}
	pl := &Placement{contentDir: contentDir}
	for _, p := range held {
		to := ""
		for _, day := range targets {
			if day != p.Day() && open(day) {
				to = day
				break
			}
		}
		if to == "" {
			pl.Waiting = append(pl.Waiting, p)
			continue
		}
		add(p.Day(), Explainer, -1)
		add(to, Explainer, 1)
		pl.Moves = append(pl.Moves, Move{Piece: p, To: to})
	}
	return pl, nil
}

// Apply re-dates each Move's draft to its day, keeping clock time and
// offset.
func (pl *Placement) Apply() error {
	for _, m := range pl.Moves {
		if err := redate(filepath.Join(pl.contentDir, filepath.FromSlash(m.Path)), m.To); err != nil {
			return err
		}
	}
	return nil
}

// lookBackDays are the lookBack days before now's own calendar day,
// oldest first, none before content.CapStart, as YYYY-MM-DD.
func lookBackDays(now time.Time, lookBack int) []string {
	y, m, d := now.Date()
	today := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	var days []string
	for i := lookBack; i >= 1; i-- {
		day := today.AddDate(0, 0, -i)
		if !day.Before(content.CapStart) {
			days = append(days, day.Format(time.DateOnly))
		}
	}
	return days
}

// TodaySlots are today's Explainer-and-Brief slots for make daily
// (ADR-0016): Open is how many are left in all; Briefs and Explainers are
// how many of them are still that kind's own under the split. A slot
// one kind cannot fill goes to the other: make daily may give all Open
// slots to one kind when it has no pick of the other.
type TodaySlots struct {
	Day                      string // YYYY-MM-DD
	Open, Briefs, Explainers int
}

// Today is today's slots: the cap (content.MaxExplainersAndBriefsPerDay)
// less every Explainer and Brief, live or draft, already dated today, by
// the split. Today is now's calendar day in now's own location
// (cmd/release passes the India clock). It reads and never writes.
func Today(contentDir string, now time.Time) (TodaySlots, error) {
	pieces, err := load(contentDir)
	if err != nil {
		return TodaySlots{}, err
	}
	day := now.Format(time.DateOnly)
	there := map[Kind]int{}
	for _, p := range pieces {
		if p.bucket() == explainersAndBriefs && p.Day() == day {
			there[p.Kind]++
		}
	}
	open, briefs, explainers := split(there[Brief], there[Explainer])
	return TodaySlots{Day: day, Open: open, Briefs: briefs, Explainers: explainers}, nil
}

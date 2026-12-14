package intake

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"hastcode.com/site/internal/content"
)

// DefaultTemplates is the directory holding the per-kind templates
// (<kind>-template.md) when Intake.Templates is empty: docs/editorial, from
// the repo root where make runs.
const DefaultTemplates = "docs/editorial"

// BriefMaxAge is how old a Lead may be, by its date (published, else first
// seen) against the pick clock, and still be picked as a Brief: 3 days
// (docs/editorial/brief-writing-guide.md, "A fresh Lead"), content.MaxLeadAge.
const BriefMaxAge = content.MaxLeadAge

// BulletinMaxAge is how old a Lead may be, by its publication date against
// the pick clock, and still be picked as a Bulletin: 3 days, the window
// between the document and the Bulletin's `published` (ADR-0015,
// docs/editorial/bulletin-writing-guide.md, "A fresh Lead"),
// content.MaxLeadAge, the age the build and make release check again.
const BulletinMaxAge = content.MaxLeadAge

// PickOptions override what a pick copies from the Lead's Source.
type PickOptions struct {
	// Kind replaces the Lead's suggested kind when set (one of Kinds).
	Kind string
	// Vertical replaces the Lead's Vertical when set (a site.yaml slug).
	// An Explainer only: a Brief or a Bulletin has no Vertical.
	Vertical string
	// Explainers are the slugs of the existing Explainers a Brief links
	// (its `explainers`), at least one; required for a Brief, refused for
	// any other kind (a Bulletin's link is optional, added by hand).
	Explainers []string
	// Beat replaces the Lead's beat (its Source's) when set (one of
	// Beats). A Bulletin only; required when the Source names no beat.
	Beat string
	// Slug replaces the slug made from the title when set: the
	// skeleton's file name, so it must be a slug (isSlug).
	Slug string
}

// Pick turns the open Lead id into a draft skeleton under ContentDir and
// marks it Picked; it returns the skeleton's path. `make lead ID=…` runs
// it; PickLink writes the same skeleton from a link outside the queue.
//
// The skeleton is the kind's template (Templates/<kind>-template.md) with
// the Lead filled in and nothing written for the Author: the title from
// the Lead (its slug, the file name, too, unless opts.Slug), the kind, the
// Vertical, the area's House Byline in `author` (Bylines; a Bulletin's is
// its beat's, and on a beat mapped to none it has no author line), a
// provisional `published` (and, for an
// Explainer, `reviewed`) at the pick time in India time (content.India,
// +05:30, so a pick just after midnight in India carries the India day),
// the Lead's link in Sources (a
// Brief: `source_url`, and its `explainers` linked in "Why it matters";
// a Bulletin: `source_url`, its beat as the first tag and the Lead's date
// in `lead_published`, with no Vertical),
// and every other line the template's, its TODO(author) hints included,
// so the build refuses to publish it until the Author has replaced them.
// It is `draft: true` and never sets `verified` or `hero`.
//
// It refuses a Lead that is not open (so a Lead becomes at most one
// Piece), an unknown kind, Vertical or beat, an area site.yaml gives no
// byline, a slug that a Piece already uses, a Brief from a Lead older
// than BriefMaxAge, a Brief without Explainers or naming one the content
// tree lacks, and a Bulletin from an undated Lead, from one older than
// BulletinMaxAge, or with no beat.
// Nothing is written when it refuses.
func (in *Intake) Pick(ctx context.Context, id string, opts PickOptions) (string, error) {
	id = strings.ToLower(strings.TrimSpace(id))
	if err := in.checkStateDir(); err != nil {
		return "", err
	}
	if in.ContentDir == "" {
		return "", errors.New("intake: no content directory to write the skeleton under")
	}
	st, err := loadState(in.StateDir)
	if err != nil {
		return "", err
	}
	lead, ok := st.Leads[id]
	if !ok || lead.Decision == TooOld || lead.Decision == Undated {
		return "", fmt.Errorf("intake: no Lead %q in %s (IDs are in the queue, %s)", id, in.StateDir, QueueFile)
	}
	if lead.Decision != Open {
		return "", fmt.Errorf("intake: Lead %s (%q) is already %s; only an open Lead can be picked", id, lead.Title, lead.Decision)
	}
	return in.writeSkeleton(st, lead, opts, in.pickTime())
}

// pickTime is the pick clock in India time (content.India), to the second.
func (in *Intake) pickTime() time.Time {
	return in.now().In(content.India).Truncate(time.Second)
}

// writeSkeleton plans lead's pick, writes its skeleton and records lead as
// Picked in st: the one skeleton writer, for a queued Lead (Pick) and for
// a link outside the queue (PickLink). Nothing is written when it refuses.
func (in *Intake) writeSkeleton(st *state, lead Lead, opts PickOptions, now time.Time) (string, error) {
	p, err := in.planPick(lead, opts, now)
	if err != nil {
		return "", err
	}
	if p.byline, err = in.byline(p); err != nil {
		return "", err
	}
	tmpl, err := os.ReadFile(filepath.Join(in.templates(), p.kind+"-template.md"))
	if err != nil {
		return "", fmt.Errorf("intake: reading the %s template: %w", p.kind, err)
	}
	data, err := p.skeleton(string(tmpl))
	if err != nil {
		return "", fmt.Errorf("intake: %s template: %w", p.kind, err)
	}
	file := filepath.Join(in.ContentDir, filepath.FromSlash(p.path))
	if err := writeNewFile(file, data); err != nil {
		return "", err
	}
	lead.Decision = Picked
	st.Leads[lead.ID] = lead
	if err := st.save(in.StateDir); err != nil {
		os.Remove(file) // the Lead stays unpicked, so leave no skeleton
		return "", err
	}
	in.logf("picked %s: %s → %s (%s; replace every TODO(author), keep draft: true)", lead.ID, lead.Title, file, p.kind)
	return file, nil
}

// pick is what a pick writes: the Lead, its kind, Vertical, slug, the
// Explainers a Brief links, a Bulletin's beat and the pick time.
type pick struct {
	lead       Lead
	kind       string
	vertical   string // empty for a Brief or a Bulletin
	beat       string // a Bulletin's only
	slug       string
	path       string // content-relative, slash-separated
	explainers []string
	byline     string // the area's House Byline; empty for a Bulletin on an unmapped beat
	now        time.Time
}

// byline is the House Byline p's skeleton is credited to (site.yaml
// bylines, ADR-0019, ADR-0021), the same answer rule byline-area checks:
// a Bulletin's beat's, or none for a beat mapped to none, which leaves the
// Bulletin credited to the Publisher (ADR-0015). It refuses any other
// area site.yaml maps to no byline.
func (in *Intake) byline(p pick) (string, error) {
	area := p.vertical
	if p.isBulletin() {
		area = p.beat
	}
	byline := in.Bylines.For(p.kind, area)
	if byline != "" || p.isBulletin() {
		return byline, nil
	}
	missing := "Vertical " + p.vertical
	if p.isBrief() {
		missing = "Briefs"
	}
	return "", fmt.Errorf("intake: site.yaml bylines names no House Byline for %s; add it (ADR-0019)", missing)
}

// isBrief and isBulletin report whether p makes a Brief or a Bulletin
// rather than an Explainer: the forks in what a pick checks and writes.
func (p pick) isBrief() bool    { return p.kind == briefKind }
func (p pick) isBulletin() bool { return p.kind == bulletinKind }

// planPick applies the options to the Lead and checks every refusal that
// needs no template.
func (in *Intake) planPick(lead Lead, opts PickOptions, now time.Time) (pick, error) {
	p := pick{lead: lead, kind: lead.Kind, vertical: lead.Vertical, now: now}
	if opts.Kind != "" {
		p.kind = opts.Kind
	}
	if !slices.Contains(Kinds, p.kind) {
		return p, fmt.Errorf("intake: unknown kind %q (want one of %s)", p.kind, strings.Join(Kinds, ", "))
	}
	p.slug = slugify(lead.Title)
	if opts.Slug != "" {
		if !isSlug(opts.Slug) {
			return p, fmt.Errorf("intake: SLUG=%q is not a slug (lower-case letters and digits, single hyphens between)", opts.Slug)
		}
		p.slug = opts.Slug
	}
	if p.slug == "" {
		return p, fmt.Errorf("intake: Lead %s's title %q gives no slug", lead.ID, lead.Title)
	}
	if existing, err := in.pieceFile(p.slug); err != nil {
		return p, err
	} else if existing != "" {
		return p, fmt.Errorf("intake: slug %q is already used by %s; a pick never overwrites a Piece", p.slug, existing)
	}

	if p.isBulletin() {
		return in.planBulletin(p, opts)
	}
	if opts.Beat != "" {
		return p, fmt.Errorf("intake: only a Bulletin has a beat (BEAT=), not a %s", p.kind)
	}
	if !p.isBrief() {
		if len(opts.Explainers) > 0 {
			return p, fmt.Errorf("intake: only a Brief names the Explainers it links (EXPLAINER=), not a %s", p.kind)
		}
		if opts.Vertical != "" {
			p.vertical = opts.Vertical
		}
		if p.vertical == "" {
			return p, fmt.Errorf("intake: Lead %s's Source %q names no Vertical; give one with VERTICAL= to pick it as a %s", lead.ID, lead.Source, p.kind)
		}
		if !slices.ContainsFunc(in.Verticals, func(v Vertical) bool { return v.Slug == p.vertical }) {
			return p, fmt.Errorf("intake: unknown Vertical %q (want a site.yaml Vertical slug)", p.vertical)
		}
		p.path = path.Join(explainersDir, p.vertical, p.slug+".md")
		return p, nil
	}

	if opts.Vertical != "" {
		return p, errors.New("intake: a Brief has no Vertical; leave VERTICAL= out")
	}
	p.vertical = ""
	if err := tooOld(lead, now, BriefMaxAge, "a Brief"); err != nil {
		return p, err
	}
	if len(opts.Explainers) == 0 {
		return p, errors.New("intake: a Brief links the Explainer that teaches its lesson: name it (EXPLAINER=slug[,slug]); if none exists yet, the Lead is not a Brief today")
	}
	for _, slug := range opts.Explainers {
		if !isSlug(slug) {
			return p, fmt.Errorf("intake: EXPLAINER=%q is not a slug; name each Explainer by its exact slug (lower-case letters and digits, single hyphens between), no wildcards or paths", slug)
		}
		file, err := in.pieceFile(slug)
		if err != nil {
			return p, err
		}
		if !strings.HasPrefix(file, explainersDir+"/") {
			return p, fmt.Errorf("intake: no Explainer %q in %s; a Brief links an existing Explainer", slug, in.ContentDir)
		}
		if !slices.Contains(p.explainers, slug) {
			p.explainers = append(p.explainers, slug)
		}
	}
	p.path = path.Join(briefsDir, p.slug+".md")
	return p, nil
}

// planBulletin checks a Bulletin pick (ADR-0015): no Vertical and no
// Explainers to name, a beat (the Source's, or BEAT=), and a dated Lead at
// most BulletinMaxAge old, so the skeleton's lead_published is the
// document's own date.
func (in *Intake) planBulletin(p pick, opts PickOptions) (pick, error) {
	if opts.Vertical != "" {
		return p, errors.New("intake: a Bulletin has no Vertical; leave VERTICAL= out")
	}
	if len(opts.Explainers) > 0 {
		return p, errors.New("intake: only a Brief names the Explainers it links (EXPLAINER=); a Bulletin's Explainer link is optional and added by hand")
	}
	p.vertical = ""
	p.beat = p.lead.Beat
	if opts.Beat != "" {
		p.beat = opts.Beat
	}
	switch {
	case p.beat == "":
		return p, fmt.Errorf("intake: Lead %s's Source %q names no beat; give one with BEAT= (one of %s)", p.lead.ID, p.lead.Source, strings.Join(Beats, ", "))
	case !slices.Contains(Beats, p.beat):
		return p, fmt.Errorf("intake: unknown beat %q (want one of %s)", p.beat, strings.Join(Beats, ", "))
	}
	if p.lead.Published.IsZero() {
		return p, fmt.Errorf("intake: Lead %s (%q) has no date; a Bulletin needs a dated Lead, as it is published at most %s after its document (ADR-0015). Pick it as another kind or dismiss it",
			p.lead.ID, p.lead.Title, plural(int(BulletinMaxAge.Hours()), "hour"))
	}
	if err := tooOld(p.lead, p.now, BulletinMaxAge, "a Bulletin"); err != nil {
		return p, err
	}
	p.path = path.Join(bulletinsDir, p.slug+".md")
	return p, nil
}

// tooOld refuses a Lead older than max by its date (published, else first
// seen) at now, for a pick as piece ("a Brief", "a Bulletin"); nil when
// it is fresh enough.
func tooOld(lead Lead, now time.Time, max time.Duration, piece string) error {
	age := now.Sub(lead.date())
	if age <= max {
		return nil
	}
	return fmt.Errorf("intake: Lead %s is %s old (dated %s); %s needs a Lead at most %s (%s) old. Pick it as an Explainer (KIND=case-study, concept or comparison) or dismiss it",
		lead.ID, plural(int(age.Hours()), "hour"), lead.date().UTC().Format(time.RFC3339),
		piece, plural(int(max/(24*time.Hour)), "day"), plural(int(max.Hours()), "hour"))
}

func (in *Intake) templates() string {
	if in.Templates == "" {
		return DefaultTemplates
	}
	return in.Templates
}

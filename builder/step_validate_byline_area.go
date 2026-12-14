package builder

import (
	"maps"
	"slices"
	"time"

	"hastcode.com/site/internal/content"
)

// From site.yaml's bylines.switch_over_day, every Explainer and Brief
// carries its area's House Byline (ADR-0019), so no Piece drifts back to
// Mira Vance. Pieces published before the day keep their byline. A
// Bulletin's byline is checked by step_validate_bulletin_byline.go.
func init() {
	registerStep(phaseValidate, 14, "validate byline areas", validateBylineAreas)
}

const ruleBylineArea = "byline-area"

func validateBylineAreas(s *site) error {
	b := s.cfg.Bylines
	s.checkMappedBylines()
	s.checkBylineVerticals()
	for _, e := range s.explainers {
		kind := string(e.Kind)
		s.checkBylineArea(e.File, e.Published, e.Author, b.For(kind, e.Vertical), bylineFix(kind, e.Vertical))
	}
	for _, br := range s.briefs {
		s.checkBylineArea(br.File, br.Published, br.Author, b.For(BriefKind, ""), bylineFix(BriefKind, ""))
	}
	return nil
}

// checkMappedBylines fails each slug site.yaml's bylines names that is not
// an organization-kind Author file: a typo or a person would credit new
// Pieces to a name that is not a disclosed House Byline. A slug named in
// several areas is one mistake, reported once.
func (s *site) checkMappedBylines() {
	b := s.cfg.Bylines
	slugs := append(slices.Collect(maps.Values(b.Verticals)), b.Briefs, b.RepoProfiles, b.Comparisons)
	slugs = append(slugs, slices.Collect(maps.Values(b.Bulletins))...)
	slices.Sort(slugs)
	for _, slug := range slices.Compact(slugs) {
		if a := s.authors[slug]; slug != "" && (a == nil || !a.IsOrganization()) {
			s.fail("", ruleBylineArea, "site.yaml bylines names %q, which is not a House Byline: add content/authors/%s.md with kind: organization, or fix the slug", slug, slug)
		}
	}
}

// checkBylineVerticals fails each key under site.yaml's bylines.verticals
// that is not a Vertical (a typo, so its Explainers would find no byline)
// and each Vertical with no byline there, whenever the mapping is in use:
// make lead refuses that Vertical, and from the switch-over day so does
// the build.
func (s *site) checkBylineVerticals() {
	b := s.cfg.Bylines
	if len(b.Verticals) == 0 && b.SwitchOverDay.IsZero() {
		return
	}
	for _, key := range slices.Sorted(maps.Keys(b.Verticals)) {
		if _, ok := s.verticals[key]; !ok {
			s.fail("", ruleBylineArea, "site.yaml bylines.verticals names %q, which is not a Vertical: fix the key to a slug under verticals", key)
		}
	}
	for _, v := range s.sortedVerticals() {
		if b.Verticals[v.Slug] == "" {
			s.fail("", ruleBylineArea, "Vertical %s has no House Byline: %s (ADR-0019)", v.Slug, bylineFix("", v.Slug))
		}
	}
}

// bylineFix is how to give an area with no byline one in site.yaml: the
// fix when For(kind, vertical) is "", which no Piece's author can mend.
func bylineFix(kind, vertical string) string {
	switch kind {
	case BriefKind:
		return "set bylines.briefs in site.yaml"
	case string(content.RepoProfile):
		return "set bylines.repo_profiles in site.yaml"
	}
	return "add " + vertical + " under bylines.verticals in site.yaml"
}

// checkBylineArea fails file when its Publication Day (published's
// calendar day in its own offset) is on or after the switch-over day and
// author is not want; fix says how to give the area a byline when want
// is "".
func (s *site) checkBylineArea(file string, published time.Time, author, want, fix string) {
	day := s.cfg.Bylines.SwitchOverDay
	if day.IsZero() || calendarDayUTC(published).Before(day) || author == want {
		return
	}
	if want == "" {
		s.fail(file, ruleBylineArea, "published on or after %s, so it carries its area's House Byline (ADR-0019), but site.yaml names none for its area: %s",
			day.Format(time.DateOnly), fix)
		return
	}
	s.fail(file, ruleBylineArea, "published on or after %s, so it carries its area's House Byline (ADR-0019): author is %q, set `author: %s`",
		day.Format(time.DateOnly), author, want)
}

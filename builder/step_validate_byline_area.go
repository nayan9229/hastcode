package builder

import (
	"maps"
	"slices"
	"time"
)

// From site.yaml's bylines.switch_over_day, every Explainer and Brief
// carries its area's House Byline (ADR-0019), so no Piece drifts back to
// Mira Vance. Pieces published before the day keep their byline, and a
// Bulletin, credited to the Publisher, has none to check.
func init() {
	registerStep(phaseValidate, 14, "validate byline areas", validateBylineAreas)
}

const ruleBylineArea = "byline-area"

func validateBylineAreas(s *site) error {
	b := s.cfg.Bylines
	s.checkMappedBylines()
	for _, e := range s.explainers {
		s.checkBylineArea(e.File, e.Published, e.Author, b.Explainer(e.Kind, e.Vertical))
	}
	for _, br := range s.briefs {
		s.checkBylineArea(br.File, br.Published, br.Author, b.Briefs)
	}
	return nil
}

// checkMappedBylines fails each slug site.yaml's bylines names that is not
// an organization-kind Author file: a typo or a person would credit new
// Pieces to a name that is not a disclosed House Byline.
func (s *site) checkMappedBylines() {
	b := s.cfg.Bylines
	slugs := append(slices.Sorted(maps.Values(b.Verticals)), b.Briefs, b.RepoProfiles)
	for _, slug := range slices.Compact(slugs) {
		if a := s.authors[slug]; slug != "" && (a == nil || !a.IsOrganization()) {
			s.fail("", ruleBylineArea, "site.yaml bylines names %q, which is not a House Byline: add content/authors/%s.md with kind: organization, or fix the slug", slug, slug)
		}
	}
}

// checkBylineArea fails file when its Publication Day (published's
// calendar day in its own offset) is on or after the switch-over day and
// author is not want.
func (s *site) checkBylineArea(file string, published time.Time, author, want string) {
	day := s.cfg.Bylines.SwitchOverDay
	if day.IsZero() || calendarDayUTC(published).Before(day) || author == want {
		return
	}
	s.fail(file, ruleBylineArea, "published on or after %s, so it carries its area's House Byline (ADR-0019): author is %q, set `author: %s`",
		day.Format(time.DateOnly), author, want)
}

package builder

func init() {
	registerStep(phaseValidate, 45, "check each Piece's Reviewer is configured", checkReviewerKnown)
}

// ruleReviewerUnknown: a Piece's reviewer is not an id in site.yaml's
// reviewers (ADR-0021). The site never names a person it cannot back, and
// never quietly falls back to the owner for a record that names someone
// else.
const ruleReviewerUnknown = "reviewer-unknown"

// With the editorial desk set no Reviewer is named, so a reviewer: id an
// earlier Release wrote is left unchecked rather than failing (ADR-0022).
func checkReviewerKnown(s *site) error {
	if s.editorialDesk() != "" {
		return nil
	}
	check := func(file, id string) {
		if id != "" && s.reviewer(id) == nil {
			s.fail(file, ruleReviewerUnknown, "reviewer %q is not in site.yaml's reviewers: the Author adds that Reviewer there, or the release that wrote it named the wrong one", id)
		}
	}
	for _, e := range s.explainers {
		check(e.File, e.Reviewer)
	}
	for _, b := range s.briefs {
		check(b.File, b.Reviewer)
	}
	for _, b := range s.bulletins {
		check(b.File, b.Reviewer)
	}
	return nil
}

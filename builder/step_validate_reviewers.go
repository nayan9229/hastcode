package builder

import (
	"net/url"
	"strings"
)

func init() {
	registerStep(phaseValidate, 9, "reviewers", checkReviewers)
}

// Rules on site.yaml's reviewers (ADR-0021). A Reviewer is a real person a
// Piece names as the one who verified it, so each must be one person the
// site can back.
const (
	// ruleReviewers: a Reviewer without an id or a name, or an id listed
	// twice, which a Release could not tell apart.
	ruleReviewers = "reviewers"
	// ruleReviewerLinks: a Reviewer's profile link that is not an absolute
	// https URL, as the owner's (owner-links): it becomes their reviewedBy
	// sameAs.
	ruleReviewerLinks = "reviewer-links"
	// ruleReviewerNotByline: a Reviewer whose id or name is an Author
	// file's, a House Byline's above all: a house name credits the
	// writing and is never a person who verified it (GLOSSARY: Reviewer).
	ruleReviewerNotByline = "reviewer-not-byline"
)

func checkReviewers(s *site) error {
	seen := map[string]bool{}
	for _, r := range s.cfg.Reviewers {
		id, name := strings.TrimSpace(r.ID), strings.TrimSpace(r.Name)
		switch {
		case id == "" || name == "":
			s.fail("", ruleReviewers, "site.yaml reviewers entry %q has no id or no name: give each Reviewer a short id (the value of reviewer:) and their name as Readers should see it", id+name)
		case seen[id]:
			s.fail("", ruleReviewers, "site.yaml reviewers lists id %q twice: give each Reviewer their own id", id)
		}
		seen[id] = true
		for _, link := range r.SameAs {
			if u, err := url.Parse(link); err != nil || u.Scheme != "https" || u.Host == "" {
				s.fail("", ruleReviewerLinks, "site.yaml reviewers entry %q has profile link %q, not an absolute https URL: write it as https://<site>/<their profile>", id, link)
			}
		}
		s.checkReviewerIsNoByline(id, name)
	}
	return nil
}

// checkReviewerIsNoByline fails a Reviewer who shares an Author file's
// slug or name.
func (s *site) checkReviewerIsNoByline(id, name string) {
	for slug, a := range s.authors {
		if slug == id || strings.EqualFold(strings.TrimSpace(a.Name), name) {
			s.fail("", ruleReviewerNotByline, "site.yaml reviewers entry %q (%s) is the byline content/authors/%s.md: a Reviewer is a real person who verifies, never a byline; give the real person's own id and name", id, name, slug)
		}
	}
}

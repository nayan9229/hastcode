package builder

import "hastcode.com/site/internal/views"

// The About page's "Who writes HastCode" section (ADR-0015, ADR-0019,
// spec "About"), rendered by views.OwnerSection and inserted after About's
// intro, so it sits near the top of the page. It names site.yaml's
// Reviewers with their profiles, when any is listed (ADR-0021), above
// every House Byline from the Author files (kind organization), so a new
// byline appears without editing About. Only when site.yaml's owner_name
// is set does it name the Author, with owner_same_as as their profiles; a
// blank name leaves the bylines and their disclosure, naming nobody (rule
// owner-name in step_validate_owner_name.go says why the name may be
// blank).
func init() {
	registerStep(phaseTransform, 40, "insert the About owner section", insertOwnerSection)
}

// ownerSectionURL is the owner section's address, as pages link it.
const ownerSectionURL = aboutURL + "#" + views.OwnerSectionID

func insertOwnerSection(s *site) error {
	html, err := renderHTML(views.OwnerSection(s.aboutOwner(), s.aboutReviewers(), s.houseBylines()))
	if err != nil {
		return err
	}
	for _, p := range s.publishedPages() {
		if staticPageURL(p) == aboutURL {
			p.Body.InsertHTMLAfterIntro(html)
		}
	}
	return nil
}

// aboutOwner is the Author as About names them, or nil while owner_name
// is blank.
func (s *site) aboutOwner() *views.Owner {
	name := s.ownerName()
	if name == "" {
		return nil
	}
	return &views.Owner{Name: name, Profiles: profileLinks(s.cfg.OwnerSameAs)}
}

// aboutReviewers are site.yaml's Reviewers as About names them, in the
// order site.yaml lists them; none while it lists none.
func (s *site) aboutReviewers() []views.Reviewer {
	var reviewers []views.Reviewer
	for _, r := range s.cfg.Reviewers {
		reviewers = append(reviewers, views.Reviewer{Name: r.Name, Profiles: profileLinks(r.SameAs)})
	}
	return reviewers
}

// houseBylines are the House Bylines with a profile page, in slug order,
// each linking it.
func (s *site) houseBylines() []views.Link {
	var bylines []views.Link
	for _, a := range s.sortedAuthors() {
		if a.IsOrganization() && !s.failed[a.File] {
			bylines = append(bylines, views.Link{Name: a.Name, URL: authorURL(a.Slug)})
		}
	}
	return bylines
}

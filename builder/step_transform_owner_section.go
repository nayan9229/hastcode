package builder

import (
	"strings"

	"hastcode.com/site/internal/views"
)

// The About page's "Who writes HastCode" section (ADR-0015, ADR-0019,
// spec "About"), rendered by views.OwnerSection and inserted after About's
// intro, so it sits near the top of the page. It lists every House Byline
// from the Author files (kind organization), so a new byline appears
// without editing About. Only when site.yaml's owner_name is set does it
// name the Author, with owner_same_as as their profiles; a blank name
// leaves the bylines and their disclosure, naming nobody (rule owner-name
// in step_validate_owner_name.go says why the name may be blank).
func init() {
	registerStep(phaseTransform, 40, "insert the About owner section", insertOwnerSection)
}

// ownerSectionURL is the owner section's address, as pages link it.
const ownerSectionURL = aboutURL + "#" + views.OwnerSectionID

func insertOwnerSection(s *site) error {
	html, err := renderHTML(views.OwnerSection(s.aboutOwner(), s.houseBylines()))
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
	name := strings.TrimSpace(s.cfg.OwnerName)
	if name == "" {
		return nil
	}
	owner := &views.Owner{Name: name}
	for _, u := range s.cfg.OwnerSameAs {
		owner.Profiles = append(owner.Profiles, views.Link{Name: profileLabel(u), URL: u})
	}
	return owner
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

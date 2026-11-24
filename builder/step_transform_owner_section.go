package builder

import (
	"strings"

	"hastcode.com/site/internal/views"
)

// The About page's "Who is behind HastCode" section (ADR-0015, spec "Owner
// on About"): site.yaml's owner_name, rendered by views.OwnerSection and
// inserted after About's intro, so the owner is named near the top of the
// page. A blank name leaves About as written (rule owner-name in
// step_validate_owner_name.go says why), and then no page may point at the
// missing section: every paragraph of a static page or an Author page that
// links ownerSectionURL is left out (Mira Vance's page and the Editorial
// Policy each keep that sentence in a paragraph of its own), so nothing a
// Reader sees says About names the owner until it does.
func init() {
	registerStep(phaseTransform, 40, "insert the About owner section", insertOwnerSection)
}

// ownerSectionURL is the owner section's address, as pages link it.
const ownerSectionURL = aboutURL + "#" + views.OwnerSectionID

func insertOwnerSection(s *site) error {
	owner := strings.TrimSpace(s.cfg.OwnerName)
	if owner == "" {
		for _, p := range s.publishedPages() {
			p.Body.RemoveBlocksLinking(ownerSectionURL)
		}
		for _, a := range s.authors {
			a.Bio.RemoveBlocksLinking(ownerSectionURL)
		}
		return nil
	}
	for _, p := range s.publishedPages() {
		if staticPageURL(p) != aboutURL {
			continue
		}
		html, err := renderHTML(views.OwnerSection(owner))
		if err != nil {
			return err
		}
		p.Body.InsertHTMLAfterIntro(html)
	}
	return nil
}

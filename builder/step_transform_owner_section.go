package builder

import (
	"strings"

	"hastcode.com/site/internal/views"
)

// The About page's "Who is behind HastCode" section (ADR-0015, spec "Owner
// on About"): site.yaml's owner_name, rendered by views.OwnerSection and
// inserted after About's intro, so the owner is named near the top of the
// page. A blank name leaves About as written (rule owner-name in
// step_validate_owner_name.go says why).
func init() {
	registerStep(phaseTransform, 40, "insert the About owner section", insertOwnerSection)
}

func insertOwnerSection(s *site) error {
	owner := strings.TrimSpace(s.cfg.OwnerName)
	if owner == "" {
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

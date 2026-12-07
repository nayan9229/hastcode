package builder

import "net/url"

func init() {
	registerStep(phaseValidate, 9, "owner links", checkOwnerLinks)
}

// ruleOwnerLinks: an entry of site.yaml's owner_same_as is not an absolute
// https URL. Each becomes a sameAs of every verified Piece's reviewedBy
// Person (ADR-0019), so a relative or plain-http link would point search
// engines at nothing, or at a page anyone on the path could change.
const ruleOwnerLinks = "owner-links"

func checkOwnerLinks(s *site) error {
	for _, link := range s.cfg.OwnerSameAs {
		if u, err := url.Parse(link); err != nil || u.Scheme != "https" || u.Host == "" {
			s.fail("", ruleOwnerLinks, "owner_same_as entry %q in site.yaml is not an absolute https URL: write it as https://<site>/<your profile>", link)
		}
	}
	return nil
}

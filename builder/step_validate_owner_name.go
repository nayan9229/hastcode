package builder

import "strings"

func init() {
	registerStep(phaseValidate, 8, "owner name", checkOwnerName)
}

// ruleOwnerName: site.yaml's owner_name is blank, so the About page cannot
// say who is behind HastCode (ADR-0015). Readers of a Bulletin, credited
// to HastCode rather than a byline, need that name: while bulletins_enabled
// is on, a blank name is an error in Production. Otherwise it only warns,
// and About is written without its "Who is behind HastCode" section, so a
// daily release is never blocked.
const ruleOwnerName = "owner-name"

func checkOwnerName(s *site) error {
	if strings.TrimSpace(s.cfg.OwnerName) != "" {
		return nil
	}
	if s.cfg.BulletinsEnabled && s.cfg.Mode == Production {
		s.fail("", ruleOwnerName, "owner_name is blank in site.yaml, and bulletins_enabled is true: enter the AdSense account holder's name, which the About page shows under \"Who is behind HastCode\" (ADR-0015)")
		return nil
	}
	s.warn("", ruleOwnerName, "owner_name is blank in site.yaml, so the About page has no \"Who is behind HastCode\" section: enter the AdSense account holder's name before turning Bulletins on (ADR-0015)")
	return nil
}

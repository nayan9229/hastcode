package builder

import "strings"

func init() {
	registerStep(phaseValidate, 8, "owner name", checkOwnerName)
}

// ruleOwnerName: site.yaml's owner_name is blank, so the About page cannot
// name who is behind HastCode (ADR-0015). Readers of a Bulletin, credited
// to a house byline, need the real person behind it: while
// bulletins_enabled is on, a blank name is an error in Production. Otherwise it only warns,
// and About's "Who writes HastCode" section lists the house bylines and
// names nobody, so a daily release is never blocked.
const ruleOwnerName = "owner-name"

// ownerName is site.yaml's owner_name, "" while it is blank: About's
// owner section, the verifier and this rule all read it here, so a name of
// only spaces counts as blank everywhere.
func (s *site) ownerName() string { return strings.TrimSpace(s.cfg.OwnerName) }

// The editorial desk, when set, answers for every Piece instead (ADR-0022).
func checkOwnerName(s *site) error {
	if s.ownerName() != "" || s.editorialDesk() != "" {
		return nil
	}
	if s.cfg.BulletinsEnabled && s.cfg.Mode == Production {
		s.fail("", ruleOwnerName, "owner_name is blank in site.yaml, and bulletins_enabled is true: enter the AdSense account holder's name, which the About page shows under \"Who writes HastCode\" (ADR-0015)")
		return nil
	}
	s.warn("", ruleOwnerName, "owner_name is blank in site.yaml, so the About page names nobody under \"Who writes HastCode\": enter the AdSense account holder's name before turning Bulletins on (ADR-0015)")
	return nil
}

package builder

func init() {
	registerStep(phaseValidate, 44, "check the bulletins switch", checkBulletinsSwitch)
}

// ruleBulletinsOff: a non-draft Bulletin while site.yaml's
// bulletins_enabled is false (ADR-0015). No Bulletin goes live before the
// lawyer's written answer and Phase 0, so a hand edit that lifts `draft`
// cannot bypass the switch. An error in production, a warning in preview
// (a Preview renders the Bulletin so it can be reviewed).
const ruleBulletinsOff = "bulletins-off"

// checkBulletinsSwitch reports every non-draft Bulletin while the switch
// is off.
func checkBulletinsSwitch(s *site) error {
	if s.cfg.BulletinsEnabled {
		return nil
	}
	report := s.fail
	if s.cfg.Mode == Preview {
		report = s.warn
	}
	for _, b := range s.bulletins {
		if !b.Draft {
			report(b.File, ruleBulletinsOff, "this Bulletin is not a draft, but bulletins_enabled is false in site.yaml: keep draft: true until the Author turns Bulletins on (ADR-0015)")
		}
	}
	return nil
}

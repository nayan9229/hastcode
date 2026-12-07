package builder

import "hastcode.com/site/internal/views"

// Mira Vance stays on the Pieces published before the switch-over day
// (ADR-0019), and its profile says so in one line, dated from the same
// site.yaml setting rule byline-area reads, so the two never disagree.
func init() {
	registerStep(phaseTransform, 41, "add the switch-over line to Mira Vance's profile", addSwitchOverLine)
}

// formerHouseByline is the House Byline of every Piece published before
// the switch-over day (ADR-0019).
const formerHouseByline = "mira-vance"

func addSwitchOverLine(s *site) error {
	day := s.cfg.Bylines.SwitchOverDay
	a := s.authors[formerHouseByline]
	if day.IsZero() || a == nil {
		return nil
	}
	html, err := renderHTML(views.SwitchOverLine(a.Name, day))
	if err != nil {
		return err
	}
	a.Bio.InsertHTMLAfterIntro(html)
	return nil
}

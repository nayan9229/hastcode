package daily

import (
	"strings"
	"testing"
)

// The Bulletin-or-Brief rule as ADR-0020 restates it, and the subjects it
// keeps off both short kinds. The chooser and the drafter carry all of it.
var (
	bulletinOrBriefRule = []string{
		"One Lead becomes at most one Piece",
		"a Brief when a live Explainer teaches the event's lesson",
		"otherwise a Bulletin when the Lead is a technical change",
	}
	bulletinExclusions = []string{
		"funding", "layoffs", "earnings", "acquisitions", "court rulings",
		"government policy", "people stories", "deals", "gadgets",
	}
)

// requireBulletinScope fails unless prompt carries the restated rule and
// every exclusion, and no longer asks that the Reader must act (ADR-0015's
// rule, which ADR-0020 replaced).
func requireBulletinScope(t *testing.T, session, prompt string) {
	t.Helper()
	for _, want := range append(append([]string{}, bulletinOrBriefRule...), bulletinExclusions...) {
		if !strings.Contains(prompt, want) {
			t.Errorf("the %s is not told %q:\n%s", session, want, prompt)
		}
	}
	if strings.Contains(prompt, "must act") {
		t.Errorf("the %s is still told a Bulletin needs a Reader who must act:\n%s", session, prompt)
	}
}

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

// noActionForm is how a Bulletin's middle section reads when the Reader
// has nothing to do (the spec's decision 9).
const noActionForm = "who can ignore it"

// glossaryEntry returns the GLOSSARY.md entry for term, up to its blank line.
func glossaryEntry(t *testing.T, term string) string {
	t.Helper()
	_, rest, ok := strings.Cut(readRepo(t, "GLOSSARY.md"), "\n**"+term+"**:\n")
	if !ok {
		t.Fatalf("GLOSSARY.md has no %q entry", term)
	}
	entry, _, _ := strings.Cut(rest, "\n\n")
	return entry
}

func TestGlossary_ABulletinNeedsNoActionAndReportsOneFirstPartyDocument(t *testing.T) {
	entry := glossaryEntry(t, "Bulletin")
	for _, want := range append([]string{"one first-party document", "never original reporting", "product, platform or specification"}, bulletinOrBriefRule[1:]...) {
		if !strings.Contains(strings.ToLower(entry), strings.ToLower(want)) {
			t.Errorf("GLOSSARY.md Bulletin does not say %q:\n%s", want, entry)
		}
	}
	if strings.Contains(entry, "must act") {
		t.Errorf("GLOSSARY.md Bulletin still chooses it when the Reader must act:\n%s", entry)
	}
}

func TestBulletinGuide_StatesTheScopeTheExclusionsAndTheNoActionForm(t *testing.T) {
	guide := readRepo(t, bulletinGuide)
	requireBulletinScope(t, "Bulletin writing guide", guide)
	for _, want := range []string{"product, platform or specification", noActionForm} {
		if !strings.Contains(guide, want) {
			t.Errorf("%s does not say %q", bulletinGuide, want)
		}
	}
}

func TestBulletinTemplate_StatesTheScopeTheExclusionsAndTheNoActionForm(t *testing.T) {
	const template = "docs/editorial/bulletin-template.md"
	text := readRepo(t, template)
	for _, want := range append([]string{"product, platform or specification", noActionForm}, bulletinExclusions...) {
		if !strings.Contains(text, want) {
			t.Errorf("%s does not say %q", template, want)
		}
	}
}

// ADR-0020 lifted both gates: the runbook keeps the lawyer's question as
// advice, with the wording it already drafted, and makes nothing wait on
// it or on Phase 0's 14 days.
func TestRunbook_TurningBulletinsOnHasNoGateAndKeepsTheLawyerQuestion(t *testing.T) {
	text := section(t, readRepo(t, runbook), bulletinsSection)
	for _, gate := range []string{"### Gate", "both gates", "Phase 0 has ended", "only after"} {
		if strings.Contains(text, gate) {
			t.Errorf("%s %q still makes a gate a condition: says %q", runbook, bulletinsSection, gate)
		}
	}
	for _, want := range []string{
		"Does Part III of the IT Rules 2021 apply to HastCode's Briefs",
		"what must HastCode do, and by when",
		"ADR-0020",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("%s %q does not keep %q", runbook, bulletinsSection, want)
		}
	}
}

// The comment above site.yaml's bulletins_enabled says who turns it on,
// and names neither gate ADR-0020 lifted.
func TestSiteYAML_TheBulletinsSwitchCommentNamesNoGate(t *testing.T) {
	lines := strings.Split(readRepo(t, "site.yaml"), "\n")
	var comment []string
	for i, l := range lines {
		if !strings.HasPrefix(l, "bulletins_enabled:") {
			continue
		}
		for j := i - 1; j >= 0 && strings.HasPrefix(lines[j], "#"); j-- {
			comment = append(comment, lines[j])
		}
	}
	text := strings.Join(comment, " ")
	if text == "" {
		t.Fatal("site.yaml has no comment above bulletins_enabled")
	}
	for _, gate := range []string{"lawyer", "Phase 0", "14 days"} {
		if strings.Contains(text, gate) {
			t.Errorf("site.yaml's Bulletins switch comment still names %q", gate)
		}
	}
	if !strings.Contains(text, "Only the Author turns") {
		t.Errorf("site.yaml's Bulletins switch comment no longer says only the Author turns it on")
	}
}

package daily

// Docs tests: what README.md, the Bulletin template and guide, and
// site.yaml must say for the Bulletins feature (ADR-0015). They read the
// files and build nothing, so they live here beside the runbook's test
// (runbook_test.go: repoRoot, readRepo), not in the Build seam (package
// builder_test), whose tests assert on build output.

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

const bulletinGuide = "docs/editorial/bulletin-writing-guide.md"

// bulletinRules are the Bulletin's shape rules, as the build reports them
// (builder/step_validate_bulletin_shape.go).
var bulletinRules = []string{
	"bulletin-length", "bulletin-sections", "bulletin-source", "bulletin-lead-age",
	"bulletin-beat", "bulletin-keys", "bulletin-explainer-link",
}

func TestBulletinGuideAndREADMEListEveryBulletinRule(t *testing.T) {
	guide := readRepo(t, bulletinGuide)
	_, checks, ok := strings.Cut(guide, "## What the build checks")
	if !ok {
		t.Fatalf("%s has no \"What the build checks\" section", bulletinGuide)
	}
	readme := readRepo(t, "README.md")
	for _, rule := range bulletinRules {
		if !strings.Contains(checks, "`"+rule+"`") {
			t.Errorf("%s \"What the build checks\" does not list `%s`", bulletinGuide, rule)
		}
		if !strings.Contains(readme, "`"+rule+"`") {
			t.Errorf("README.md does not list `%s`", rule)
		}
	}
}

// newsWord is the label ADR-0015 keeps off the site: the section is
// "Bulletins" (the build's own test checks every page it writes).
var newsWord = regexp.MustCompile(`(?i)\bnews\b`)

func TestBulletinTemplateAndGuideNeverSayNews(t *testing.T) {
	for _, doc := range []string{"docs/editorial/bulletin-template.md", bulletinGuide} {
		for i, line := range strings.Split(readRepo(t, doc), "\n") {
			if m := newsWord.FindString(line); m != "" {
				t.Errorf("%s:%d says %q", doc, i+1, m)
			}
		}
	}
}

// site.yaml carries the Bulletins switch, on or off: only the Author turns
// it on (after the lawyer's written answer and Phase 0, ADR-0015), so no
// test asserts its value.
func TestSiteYAMLHasTheBulletinsSwitch(t *testing.T) {
	if !regexp.MustCompile(`(?m)^bulletins_enabled: (true|false)$`).MatchString(readRepo(t, "site.yaml")) {
		t.Error("site.yaml has no bulletins_enabled: true or false line")
	}
}

// Only the Author knows the owner's name: site.yaml carries the key, with
// a comment saying what to enter. The name itself is never asserted, so
// filling it in keeps the tests passing.
func TestSiteYAMLAsksTheAuthorForTheAdSenseAccountHoldersName(t *testing.T) {
	lines := strings.Split(readRepo(t, "site.yaml"), "\n")
	key := slices.IndexFunc(lines, func(l string) bool { return strings.HasPrefix(l, "owner_name:") })
	if key < 0 {
		t.Fatal("site.yaml has no owner_name line")
	}
	var comment []string
	for i := key - 1; i >= 0 && strings.HasPrefix(lines[i], "#"); i-- {
		comment = append([]string{strings.TrimSpace(strings.TrimPrefix(lines[i], "#"))}, comment...)
	}
	if got := strings.Join(comment, " "); !strings.Contains(got, "AdSense account holder") {
		t.Errorf("the comment above owner_name = %q, want it to tell the Author to enter the AdSense account holder's name", got)
	}
}

// Nadia Okafor's style guide (ADR-0021) has the nine sections every
// byline guide has, plus its beat's query templates and artifact, and
// says the version table counts toward a Bulletin's 250 words.
func TestNadiaOkaforsStyleGuideHasTheBylineSectionsQueriesAndTableBudget(t *testing.T) {
	const doc = "docs/editorial/bylines/nadia-okafor.md"
	guide := readRepo(t, doc)
	for _, h := range []string{
		"## Area", "## Lens", "## Voice", "## How a piece opens", "## Structure and the artifact",
		"## Query templates", "## Signature moves", "## What this byline avoids",
		"## How it differs from the other bylines", "## Research basis",
	} {
		if !strings.Contains(guide, "\n"+h+"\n") {
			t.Errorf("%s has no %q section", doc, h)
		}
	}
	for _, want := range []string{
		"Am I affected, and what do I change today?",
		"`<CVE> am I affected`", "`<product> <CVE> fixed version`", "`<CVE> <distro>`", "`<CVE> how to check if compromised`",
		"| Release line | Affected | Fixed in |", "not affected if",
		"The table counts toward the 250 words", "counts every table cell (`bulletin-length`)",
	} {
		if !strings.Contains(guide, want) {
			t.Errorf("%s does not say %q", doc, want)
		}
	}
}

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
// it on (ADR-0020), so no test asserts its value.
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

// bulletinBylineGuide is what one Bulletin beat's style guide must say
// (ADR-0021, the spec's bylines table): its lens, query templates and
// artifact, the neighbour it is set against, and what it rules out.
type bulletinBylineGuide struct {
	slug      string
	lens      string
	says      []string // query templates and the artifact's table header
	neighbour string   // the nearest byline, named in "How it differs"
	avoids    []string // subjects ruled out in "What this byline avoids"
}

var bulletinBylineGuides = []bulletinBylineGuide{
	{
		slug: "nadia-okafor",
		lens: "Am I affected, and what do I change today?",
		says: []string{
			"`<CVE> am I affected`", "`<product> <CVE> fixed version`", "`<CVE> <distro>`", "`<CVE> how to check if compromised`",
			"| Release line | Affected | Fixed in |", "not affected if",
		},
		neighbour: "Selin Ardent",
	},
	{
		slug: "tomas-eklund",
		lens: "What changed, and where are its limits?",
		says: []string{
			"`<service> <feature> how it works`", "`<service> <feature> limits`", "`<product> <version> breaking changes`",
			"| Limit | Value | Scope |",
		},
		neighbour: "Kofi Lindqvist",
	},
	{
		slug: "kenji-hallberg",
		lens: "What breaks when I upgrade?",
		says: []string{
			"`<runtime> <version> security fixes`", "`<runtime> <version> breaking changes`", "`<project> release schedule <year>`",
			"| Release line | Fixed in | CVEs fixed |", "| Behaviour | Before {version} | From {version} |", "| Release line | Status | Support ends |",
		},
		neighbour: "Lennart Ise",
	},
	{
		slug: "anjali-subramanian",
		lens: "What changes for a team running this in production?",
		says: []string{
			"`<engine> <technique> how it works`", "`<model> serving requirements`", "`<platform> deprecation <date>`",
			"| Model or endpoint | Retires on | Replacement |", "| Limit | Value | Scope |",
		},
		neighbour: "Priya Castellan",
		avoids:    []string{"Launch-day pieces", "Pricing", "Model-against-model pieces"},
	},
	{
		slug: "devon-gallagher",
		lens: "What does the specification change, and who must implement it?",
		says: []string{
			"`RFC <n> explained`", "`<RFC> vs <RFC it updates>`", "`<spec> <version> what changed`",
			"| Section | Old rule | New rule |", "who must implement by when",
		},
		neighbour: "Callum Rook",
		avoids:    []string{"Court rulings", "government policy"},
	},
}

// bylineGuideSections are the sections every byline guide has, plus the
// beat's query templates.
var bylineGuideSections = []string{
	"## Area", "## Lens", "## Voice", "## How a piece opens", "## Structure and the artifact",
	"## Query templates", "## Signature moves", "## What this byline avoids",
	"## How it differs from the other bylines", "## Research basis",
}

// Each Bulletin byline's style guide (ADR-0021) defers to the house voice
// and the Bulletin guide, has the byline sections, its beat's lens, query
// templates and artifact, says the table counts toward a Bulletin's 250
// words, sets itself against its neighbour, links its research, and never
// speaks as a person.
func TestBulletinBylineStyleGuidesHaveTheSectionsQueriesArtifactAndTableBudget(t *testing.T) {
	for _, g := range bulletinBylineGuides {
		t.Run(g.slug, func(t *testing.T) {
			doc := "docs/editorial/bylines/" + g.slug + ".md"
			guide := readRepo(t, doc)
			checkGuideDefersToTheSharedGuides(t, doc, guide)
			checkGuideHasTheSectionsLensAndArtifact(t, doc, guide, g)
			if !strings.Contains(guideSection(guide, "## How it differs from the other bylines"), "vs "+g.neighbour) {
				t.Errorf("%s \"How it differs\" does not set it against %s", doc, g.neighbour)
			}
			avoids := guideSection(guide, "## What this byline avoids")
			for _, subject := range g.avoids {
				if !strings.Contains(avoids, subject) {
					t.Errorf("%s \"What this byline avoids\" does not rule out %q", doc, subject)
				}
			}
			if links := strings.Count(guideSection(guide, "## Research basis"), "](https://"); links < 4 {
				t.Errorf("%s \"Research basis\" links %d first-party pages, want at least 4", doc, links)
			}
			if i := firstPersonI(guide); i != "" {
				t.Errorf("%s speaks as a person (\"I\"): %q", doc, i)
			}
		})
	}
}

func checkGuideHasTheSectionsLensAndArtifact(t *testing.T, doc, guide string, g bulletinBylineGuide) {
	t.Helper()
	for _, h := range bylineGuideSections {
		if !strings.Contains(guide, "\n"+h+"\n") {
			t.Errorf("%s has no %q section", doc, h)
		}
	}
	if !strings.HasPrefix(guideSection(guide, "## Lens"), g.lens) {
		t.Errorf("%s \"Lens\" does not open with %q", doc, g.lens)
	}
	for _, want := range append(g.says,
		"The table counts toward the 250 words", "counts every table cell (`bulletin-length`)") {
		if !strings.Contains(guide, want) {
			t.Errorf("%s does not say %q", doc, want)
		}
	}
}

func checkGuideDefersToTheSharedGuides(t *testing.T, doc, guide string) {
	t.Helper()
	_, rest, _ := strings.Cut(guide, "\n\n")
	opening, _, _ := strings.Cut(rest, "\n\n")
	for _, want := range []string{
		"[The house byline voice](../house-byline-voice.md)", "[The Bulletin writing guide](../bulletin-writing-guide.md)",
		"follow them and fix this guide", "not a real individual (ADR-0021)",
	} {
		if !strings.Contains(opening, want) {
			t.Errorf("%s opening paragraph does not say %q", doc, want)
		}
	}
}

// guideSection is the text under heading, up to the next H2.
func guideSection(guide, heading string) string {
	_, after, ok := strings.Cut(guide, "\n"+heading+"\n")
	if !ok {
		return ""
	}
	section, _, _ := strings.Cut(after, "\n## ")
	return strings.TrimSpace(section)
}

// quotedOrCode is text a guide quotes rather than says: inline code (the
// query templates) and quotation marks (a Reader's words, a rule's name).
var (
	quotedOrCode = regexp.MustCompile("`[^`]*`|\"[^\"\n]*\"|“[^”\n]*”")
	pronounI     = regexp.MustCompile(`\bI\b`)
)

// firstPersonI is the first line where the guide says "I" in its own
// voice. The lens is the Reader's question, so it is left out.
func firstPersonI(guide string) string {
	own := strings.Replace(guide, guideSection(guide, "## Lens"), "", 1)
	for _, line := range strings.Split(own, "\n") {
		if pronounI.MatchString(quotedOrCode.ReplaceAllString(line, "")) {
			return line
		}
	}
	return ""
}

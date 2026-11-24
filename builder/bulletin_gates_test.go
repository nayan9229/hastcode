package builder_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"hastcode.com/site/internal/buildtest"
)

// The Bulletin's shape (spec "Build gates", stories 21–27): errors in the
// style of the Brief rules, so a Bulletin that breaks it never ships. A
// Bulletin is a draft while the switch is off, so these build a Preview,
// where drafts render and the gates run on them.

// bulletinGuide is where every Bulletin rule's message sends the Author.
const bulletinGuide = "docs/editorial/bulletin-writing-guide.md"

// requireBulletinFails builds a Preview of ValidTree plus b, and requires
// a build error on the Bulletin with the given rule, a message holding
// substring and pointing at the Bulletin guide, and no Bulletin page.
func requireBulletinFails(t *testing.T, b buildtest.Bulletin, rule, substring string) {
	t.Helper()
	requireBulletinTreeFails(t, buildtest.ValidTree().WithBulletin(b), rule, substring)
}

// withFrontmatter is ValidTree plus b, with raw YAML lines added at the
// end of b's frontmatter: what the Bulletin fixture cannot spell.
func withFrontmatter(b buildtest.Bulletin, lines ...string) buildtest.Tree {
	md := strings.Replace(b.Markdown(), "---\n\n", strings.Join(lines, "\n")+"\n---\n\n", 1)
	return buildtest.ValidTree().With(bulletinFile, []byte(md))
}

// requireBulletinTreeFails is requireBulletinFails for a tree that
// already holds the Bulletin.
func requireBulletinTreeFails(t *testing.T, tree buildtest.Tree, rule, substring string) {
	t.Helper()
	out, res := buildtest.Build(t, previewConfig(), tree)
	buildtest.RequireErrorRule(t, res, bulletinFile, rule, substring)
	buildtest.RequireErrorRule(t, res, bulletinFile, rule, bulletinGuide)
	if buildtest.Exists(out, bulletinURL) {
		t.Errorf("page %s was written for a Bulletin that failed %s", bulletinURL, rule)
	}
}

// requireBulletinPasses builds a Preview of ValidTree plus b, and requires
// no problem under rule and the Bulletin page written.
func requireBulletinPasses(t *testing.T, b buildtest.Bulletin, rule string) {
	t.Helper()
	out, res := buildtest.Build(t, previewConfig(), buildtest.ValidTree().WithBulletin(b))
	buildtest.RequireNoProblemRule(t, res, bulletinFile, rule)
	if len(res.Errors) != 0 || !buildtest.Exists(out, bulletinURL) {
		t.Fatalf("page %s was not written:\n%s", bulletinURL, res)
	}
}

// bulletinRules are the Bulletin's shape rules, as the build reports them.
var bulletinRules = []string{
	"bulletin-length", "bulletin-sections", "bulletin-source", "bulletin-lead-age",
	"bulletin-beat", "bulletin-keys", "bulletin-explainer-link",
}

func TestBulletinGate_TheGuideAndTheREADMEListEveryRule(t *testing.T) {
	guide := readRepoFile(t, bulletinGuide)
	_, checks, ok := strings.Cut(guide, "## What the build checks")
	if !ok {
		t.Fatalf("%s has no \"What the build checks\" section", bulletinGuide)
	}
	readme := readRepoFile(t, "README.md")
	for _, rule := range bulletinRules {
		if !strings.Contains(checks, "`"+rule+"`") {
			t.Errorf("%s \"What the build checks\" does not list `%s`", bulletinGuide, rule)
		}
		if !strings.Contains(readme, "`"+rule+"`") {
			t.Errorf("README.md does not list `%s`", rule)
		}
	}
}

func readRepoFile(t *testing.T, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(buildtest.RepoRoot(), filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// validBulletinWords is the word count of ValidBulletinBody, headings
// included: 2 + 22 + 7 + 23 + 3 + 22.
const validBulletinWords = 79

// paddedBulletin is ValidBulletin with its body padded to n words.
func paddedBulletin(n int) buildtest.Bulletin {
	b := buildtest.ValidBulletin()
	b.Body = strings.Replace(buildtest.ValidBulletinBody, "## Why it matters",
		strings.Repeat("word ", n-validBulletinWords)+"\n\n## Why it matters", 1)
	return b
}

func TestBulletinGate_BodyOver250WordsFails(t *testing.T) {
	requireBulletinFails(t, paddedBulletin(251), "bulletin-length", "251 words")
}

func TestBulletinGate_BodyOf250WordsPasses(t *testing.T) {
	requireBulletinPasses(t, paddedBulletin(250), "bulletin-length")
}

func TestBulletinGate_MissingSectionFails(t *testing.T) {
	b := buildtest.ValidBulletin()
	b.Body = strings.Replace(buildtest.ValidBulletinBody, "## Who is affected and what to do\n", "", 1)

	requireBulletinFails(t, b, "bulletin-sections", "missing ## Who is affected and what to do")
}

func TestBulletinGate_ExtraOrReorderedSectionsFail(t *testing.T) {
	const shape = "exactly ## What changed, ## Who is affected and what to do, ## Why it matters, in that order"
	cases := map[string]struct{ body, message string }{
		"extra section": {
			body:    buildtest.ValidBulletinBody + "\n## What next\n\nWatch for 1.27.4.\n",
			message: "unexpected section ## What next",
		},
		"out of order": {
			body:    "## Who is affected and what to do\n\nUpgrade.\n\n## What changed\n\nGo 1.27.3 shipped.\n\n## Why it matters\n\nSmuggling hides requests.\n",
			message: shape,
		},
		"an opening before What changed": {
			body:    "Go shipped a fix.\n\n" + buildtest.ValidBulletinBody,
			message: "before ## What changed",
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			b := buildtest.ValidBulletin()
			b.Body = c.body
			requireBulletinFails(t, b, "bulletin-sections", c.message)
		})
	}
}

func TestBulletinGate_TheThreeSectionsInOrderPass(t *testing.T) {
	requireBulletinPasses(t, buildtest.ValidBulletin(), "bulletin-sections")
}

func TestBulletinGate_NoSourceURLFails(t *testing.T) {
	b := buildtest.ValidBulletin()
	b.SourceURL = ""

	requireBulletinFails(t, b, "bulletin-source", "missing source_url")
}

func TestBulletinGate_TwoSourceURLsFail(t *testing.T) {
	b := buildtest.ValidBulletin()
	b.SourceURL = ""
	tree := withFrontmatter(b, `source_url: ["https://go.dev/doc/devel/release#go1.27.3", "https://groups.google.com/g/golang-announce"]`)

	requireBulletinTreeFails(t, tree, "bulletin-source", "source_url gives 2 URLs")
}

func TestBulletinGate_RelativeSourceURLFails(t *testing.T) {
	b := buildtest.ValidBulletin()
	b.SourceURL = "/bulletins/elsewhere/"

	requireBulletinFails(t, b, "bulletin-source", "absolute http(s) URL")
}

func TestBulletinGate_OneSourceURLPasses(t *testing.T) {
	requireBulletinPasses(t, buildtest.ValidBulletin(), "bulletin-source")
}

// ValidBulletin is published 2026-11-24T09:30:00+05:30, which is
// 2026-11-24T04:00:00Z; these Lead dates are in UTC, so the rule must
// count across offsets.

func TestBulletinGate_ALead73HoursBeforePublishedFails(t *testing.T) {
	b := buildtest.ValidBulletin()
	b.LeadPublished = "2026-11-21T03:00:00Z"

	requireBulletinFails(t, b, "bulletin-lead-age", "73 hours before published")
}

func TestBulletinGate_ALead72HoursBeforePublishedPasses(t *testing.T) {
	b := buildtest.ValidBulletin()
	b.LeadPublished = "2026-11-21T04:00:00Z"

	requireBulletinPasses(t, b, "bulletin-lead-age")
}

func TestBulletinGate_NoLeadDateFails(t *testing.T) {
	b := buildtest.ValidBulletin()
	b.LeadPublished = ""

	requireBulletinFails(t, b, "bulletin-lead-age", "missing lead_published")
}

func TestBulletinGate_AMissingUnknownOrSecondBeatFails(t *testing.T) {
	for name, c := range map[string]struct {
		tags    []string
		message string
	}{
		"no tags":         {nil, "no beat tag"},
		"no beat":         {[]string{"go", "http"}, `unknown beat "go"`},
		"unknown beat":    {[]string{"vulnerabilities", "go"}, `unknown beat "vulnerabilities"`},
		"misspelled beat": {[]string{"ai-platform", "go"}, `unknown beat "ai-platform"`},
		"two beats":       {[]string{"security", "ai-platforms"}, `two beat tags, "security" and "ai-platforms"`},
		"beat not first":  {[]string{"go", "security"}, `the beat tag "security" comes first`},
	} {
		t.Run(name, func(t *testing.T) {
			b := buildtest.ValidBulletin()
			b.Tags = c.tags
			requireBulletinFails(t, b, "bulletin-beat", c.message)
		})
	}
}

func TestBulletinGate_EachOfTheFiveBeatsPasses(t *testing.T) {
	for _, beat := range []string{"security", "cloud-and-developer-tools", "os-browsers-and-runtimes", "ai-platforms", "standards-and-regulation"} {
		t.Run(beat, func(t *testing.T) {
			b := buildtest.ValidBulletin()
			b.Tags = []string{beat, "go"}
			requireBulletinPasses(t, b, "bulletin-beat")
		})
	}
}

func TestBulletinGate_AnAuthorVerticalOrKindFails(t *testing.T) {
	for key, message := range map[string]string{
		`author: "mira-vance"`:            "remove author: a Bulletin is credited to HastCode",
		`vertical: "distributed-systems"`: "remove vertical: a Bulletin has a beat",
		`kind: "concept"`:                 "remove kind: a Bulletin is its own kind of Piece",
	} {
		t.Run(key, func(t *testing.T) {
			requireBulletinTreeFails(t, withFrontmatter(buildtest.ValidBulletin(), key), "bulletin-keys", message)
		})
	}
}

func TestBulletinGate_ABulletinWithoutThemPasses(t *testing.T) {
	requireBulletinPasses(t, buildtest.ValidBulletin(), "bulletin-keys")
}

// linkingBulletin is ValidBulletin whose "Why it matters" links dest, with
// explainers set to listed.
func linkingBulletin(dest string, listed ...string) buildtest.Bulletin {
	b := buildtest.ValidBulletin()
	b.Body = strings.Replace(buildtest.ValidBulletinBody, "inside the first.",
		"inside the first. See [how Raft elects a leader]("+dest+").", 1)
	b.Explainers = listed
	return b
}

func TestBulletinGate_ABrokenExplainerLinkFails(t *testing.T) {
	for name, c := range map[string]struct {
		b             buildtest.Bulletin
		rule, message string
	}{
		"no such Explainer": {
			linkingBulletin("/distributed-systems/raft-log-compaction/", "raft-log-compaction"),
			"broken-link", `there is no Explainer "raft-log-compaction"`,
		},
		// The slug exists, but not in that Vertical: the URL would 404.
		"wrong vertical": {
			linkingBulletin("/databases-storage/raft-leader-election/", "raft-leader-election"),
			"broken-link", "/databases-storage/raft-leader-election/",
		},
		"listed, no such Explainer": {
			linkingBulletin("/distributed-systems/raft-leader-election/", "raft-leader-election", "raft-log-compaction"),
			"broken-link", `explainers lists "raft-log-compaction", but there is no such Explainer`,
		},
		"listed but not linked": {
			func() buildtest.Bulletin {
				b := buildtest.ValidBulletin()
				b.Explainers = []string{"raft-leader-election"}
				return b
			}(),
			"bulletin-explainer-link", `explainers lists "raft-leader-election", but the body does not link to it`,
		},
		"linked but not listed": {
			linkingBulletin("/distributed-systems/raft-leader-election/"),
			"bulletin-explainer-link", `the body links to Explainer "raft-leader-election"; add it to explainers`,
		},
		"linked by bare slug": {
			linkingBulletin("raft-leader-election", "raft-leader-election"),
			"bulletin-explainer-link", "link it by its path, /distributed-systems/raft-leader-election/",
		},
	} {
		t.Run(name, func(t *testing.T) {
			requireBulletinFails(t, c.b, c.rule, c.message)
		})
	}
}

func TestBulletinGate_ADraftExplainerIsNotALinkTarget(t *testing.T) {
	b, cfg := liveBulletin()
	cfg.BulletinsEnabled = true
	b.Body = linkingBulletin("/distributed-systems/raft-leader-election/").Body
	b.Explainers = []string{"raft-leader-election"}
	draft := buildtest.ValidExplainer()
	draft.Draft = true
	out, res := buildtest.Build(t, cfg, buildtest.NewTree().WithExplainer(draft).WithBulletin(b))

	buildtest.RequireErrorRule(t, res, bulletinFile, "broken-link", `"raft-leader-election"`)
	if buildtest.Exists(out, bulletinURL) {
		t.Errorf("%s was written, linking a draft Explainer", bulletinURL)
	}
}

func TestBulletinGate_AWorkingExplainerLinkPasses(t *testing.T) {
	b := linkingBulletin("/distributed-systems/raft-leader-election/", "raft-leader-election")
	out, res := buildtest.Build(t, previewConfig(), buildtest.ValidTree().WithBulletin(b))

	if len(res.Errors) != 0 {
		t.Fatalf("build failed:\n%s", res)
	}
	if got := buildtest.Page(t, out, bulletinURL).Find(`.e-content a[href="/distributed-systems/raft-leader-election/"]`).Length(); got != 1 {
		t.Errorf("found %d links to the live Explainer, want 1", got)
	}
}

func TestBulletinGate_ALeadAfterPublishedFails(t *testing.T) {
	b := buildtest.ValidBulletin()
	b.LeadPublished = "2026-11-24T05:00:00Z"

	requireBulletinFails(t, b, "bulletin-lead-age", "after published")
}

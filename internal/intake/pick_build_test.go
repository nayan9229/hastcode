package intake_test

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"hastcode.com/site/builder"
	"hastcode.com/site/internal/buildtest"
	"hastcode.com/site/internal/intake"
)

// pickedTree picks one fixture Lead per kind into in's content tree and
// returns a Build-seam tree holding the five skeletons, the house byline
// they name and the Explainer the Brief links, with the skeletons' paths.
func pickedTree(t *testing.T) (buildtest.Tree, []string) {
	t.Helper()
	in := newPickIntake(t)
	linked := buildtest.ValidExplainer() // raft-leader-election
	withExplainer(t, in, linked.Vertical, linked.Slug)

	picks := []struct {
		title string
		opts  intake.PickOptions
	}{
		{regionOutage, intake.PickOptions{}},                     // case-study
		{"Why our B-tree pages are 8 KiB", intake.PickOptions{}}, // concept
		{raftLead, intake.PickOptions{Kind: "comparison"}},       // comparison
		{walLead, intake.PickOptions{Kind: "brief", Explainers: []string{linked.Slug}}},
		{advisoryLead, intake.PickOptions{}}, // bulletin
	}
	tree := buildtest.NewTree().WithExplainer(linked)
	var paths []string
	for _, p := range picks {
		s := readSkeleton(t, in, mustPick(t, in, p.title, p.opts))
		data, err := os.ReadFile(filepath.Join(in.ContentDir, filepath.FromSlash(s.Path)))
		if err != nil {
			t.Fatal(err)
		}
		tree.With(s.Path, data)
		paths = append(paths, s.Path)
		if byline, ok := s.Frontmatter["author"].(string); ok {
			withRepoAuthor(t, tree, byline)
		}
	}
	return tree, paths
}

// withRepoAuthor adds the repository's Author file for slug
// (content/authors/<slug>.md) to tree: the House Byline profile a
// skeleton's author names.
func withRepoAuthor(t *testing.T, tree buildtest.Tree, slug string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(buildtest.RepoRoot(), "content", "authors", slug+".md"))
	if err != nil {
		t.Fatalf("skeleton author %q: %v", slug, err)
	}
	tree.With("authors/"+slug+".md", data)
}

// beatBylinesConfig is the test site with site.yaml's beat → House Byline
// mapping (ADR-0021), the one a Bulletin skeleton's author is checked
// against. It adds each beat byline's profile to tree, since the build
// fails a mapping to a missing Author file.
func beatBylinesConfig(t *testing.T, tree buildtest.Tree) builder.Config {
	t.Helper()
	cfg := buildtest.Config()
	cfg.Bylines.Bulletins = siteBylines(t).Bulletins
	for _, slug := range cfg.Bylines.Bulletins {
		withRepoAuthor(t, tree, slug)
	}
	return cfg
}

func TestPick_SkeletonOfEveryKindBuildsInPreviewWithOnlyTheTODOWarning(t *testing.T) {
	tree, skeletons := pickedTree(t)
	cfg := beatBylinesConfig(t, tree)
	cfg.Mode = builder.Preview

	_, res := buildtest.Build(t, cfg, tree)

	if len(res.Errors) != 0 {
		t.Fatalf("a picked skeleton must build in preview, got errors:\n%s", res)
	}
	for _, file := range skeletons {
		buildtest.RequireWarningRule(t, res, file, "author-placeholder", "TODO(author)")
	}
	for _, w := range res.Warnings {
		if slices.Contains(skeletons, w.File) && w.Rule != "author-placeholder" {
			t.Errorf("skeleton warning other than the TODO(author) one: %s", w)
		}
	}
}

func TestPick_SkeletonsAreDraftsAbsentFromAProductionBuild(t *testing.T) {
	tree, skeletons := pickedTree(t)

	out, res := buildtest.Build(t, buildtest.Config(), tree)

	if len(res.Errors) != 0 {
		t.Fatalf("draft skeletons must not fail a production build:\n%s", res)
	}
	for _, file := range skeletons {
		slug := strings.TrimSuffix(filepath.Base(file), ".md")
		for _, p := range buildtest.OutputFiles(t, out) {
			if strings.Contains(p, slug) {
				t.Errorf("production output %s carries the draft %s", p, file)
			}
		}
	}
}

// A Bulletin skeleton is a draft, so a Production build leaves it out
// (above); once the Author drops draft: true with the Bulletins switch on,
// its unfilled hints fail the build like any other skeleton's.
func TestPick_BulletinSkeletonWithItsHintsLeftFailsProductionOnceNotADraft(t *testing.T) {
	in := newPickIntake(t)
	s := readSkeleton(t, in, mustPick(t, in, advisoryLead, intake.PickOptions{}))
	data, err := os.ReadFile(filepath.Join(in.ContentDir, filepath.FromSlash(s.Path)))
	if err != nil {
		t.Fatal(err)
	}
	live := strings.Replace(string(data), "\ndraft: true\n", "\nverified: 2026-10-26\n", 1)
	tree := buildtest.NewTree().With(s.Path, []byte(live))
	cfg := beatBylinesConfig(t, tree)
	cfg.BulletinsEnabled = true

	_, res := buildtest.Build(t, cfg, tree)

	buildtest.RequireErrorRule(t, res, s.Path, "author-placeholder", "TODO(author)")
}

// Filled the way the guide says (description and free tag written, each
// hint turned into its prose, draft: true dropped), a Bulletin skeleton
// passes every Bulletin shape rule: the beat stays its first tag, its
// lead_published is the Lead's date within 72 hours of published, and the
// three sections stand.
func TestPick_BulletinSkeletonFilledPassesTheBulletinShapeRules(t *testing.T) {
	in := newPickIntake(t)
	s := readSkeleton(t, in, mustPick(t, in, advisoryLead, intake.PickOptions{}))
	data, err := os.ReadFile(filepath.Join(in.ContentDir, filepath.FromSlash(s.Path)))
	if err != nil {
		t.Fatal(err)
	}
	filled := strings.NewReplacer(
		`"TODO(author): one to three lower-case tags after the beat"`, `"http"`,
		"\ndraft: true\n", "\n",
		"TODO(author): ", "",
	).Replace(string(data))
	filled = regexp.MustCompile(`(?m)^description: .*$`).ReplaceAllString(filled,
		`description: "Example Runtime 4.2.1 fixes a flaw in how its HTTP server parses headers. Upgrade every service that runs 4.2.0."`)
	tree := buildtest.NewTree().With(s.Path, []byte(filled))
	cfg := beatBylinesConfig(t, tree)
	cfg.BulletinsEnabled = true

	_, res := buildtest.Build(t, cfg, tree)

	for _, rule := range []string{"byline-area", "bulletin-length", "bulletin-sections", "bulletin-source", "bulletin-lead-age", "bulletin-beat", "bulletin-keys", "bulletin-explainer-link", "author-placeholder", "frontmatter"} {
		buildtest.RequireNoProblemRule(t, res, s.Path, rule)
	}
	if len(res.Errors) != 0 {
		t.Fatalf("a filled Bulletin skeleton must build clean:\n%s", res)
	}
}

// A skeleton writes no prose: every body line is a line of its kind's
// template, except the Lead's line in Sources and a Brief's links to the
// Explainers it names.
func TestPick_SkeletonBodyIsTheTemplatesLinesAndTheLeadOnly(t *testing.T) {
	in := newPickIntake(t)
	withExplainer(t, in, "distributed-systems", "metastable-failures")
	withExplainer(t, in, "apis-networking", "http-connection-reuse")
	for _, tc := range []struct {
		title string
		opts  intake.PickOptions
		kind  string
		added []string // the lines a pick may add to the template's
	}{
		{regionOutage, intake.PickOptions{}, "case-study", []string{"- [" + regionOutage + "](https://engineering.example.com/posts/region-outage), Example Engineering"}},
		{"Why our B-tree pages are 8 KiB", intake.PickOptions{}, "concept", []string{"- [Why our B-tree pages are 8 KiB](https://db.example.org/blog/btree-pages), Example Database Blog"}},
		{raftLead, intake.PickOptions{Kind: "comparison"}, "comparison", []string{"- [" + raftLead + "](https://engineering.example.com/posts/raft-five-years), Example Engineering"}},
		{walLead, intake.PickOptions{Kind: "brief", Explainers: []string{"metastable-failures", "http-connection-reuse"}}, "brief", []string{
			"TODO(author): our own analysis, never the Source restated: the architectural cause, the lesson for a Reader's systems, and a link to the Explainer that teaches it, as [the idea](metastable-failures). Say \"we infer\" for anything the Source does not state.",
			"TODO(author): link [the idea](http-connection-reuse) where the analysis uses it.",
		}},
		{advisoryLead, intake.PickOptions{}, "bulletin", nil}, // the Lead's link is its source_url
	} {
		t.Run(tc.kind, func(t *testing.T) {
			tmpl, err := os.ReadFile(filepath.Join(in.Templates, tc.kind+"-template.md"))
			if err != nil {
				t.Fatal(err)
			}
			_, tmplBody, _ := strings.Cut(strings.TrimPrefix(string(tmpl), "---\n"), "\n---\n")
			allowed := append(strings.Split(tmplBody, "\n"), tc.added...)

			s := readSkeleton(t, in, mustPick(t, in, tc.title, tc.opts))

			for _, line := range strings.Split(s.Body, "\n") {
				if !slices.Contains(allowed, line) {
					t.Errorf("%s body line is not the template's: %q", s.Path, line)
				}
			}
		})
	}
}

package builder_test

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"

	"hastcode.com/site/builder"
	"hastcode.com/site/internal/buildtest"
)

// Owner on About (ADR-0015, spec "Owner on About"): site.yaml's
// owner_name names who is behind HastCode. The About page shows a short
// "Who is behind HastCode" section naming the owner and saying one editor
// verifies every claim; Mira Vance's page and the Editorial Policy link
// to it.

const ownerSection = "#who-is-behind-hastcode"

// ownerSectionText is the text of About's owner section (its heading and
// the blocks up to the next heading), or "" when there is none.
func ownerSectionText(t *testing.T, out string) string {
	t.Helper()
	h := buildtest.Page(t, out, "/about/").Find("main article " + ownerSection)
	if h.Length() == 0 {
		return ""
	}
	return strings.Join(strings.Fields(h.Text()+" "+h.NextUntil("h2").Text()), " ")
}

func TestOwner_AboutNamesTheOwnerAndSaysOneEditorVerifiesEveryClaim(t *testing.T) {
	cfg := buildtest.Config()
	cfg.OwnerName = "Kim Fixture"

	out := buildtest.MustBuild(t, cfg, buildtest.NewTree())

	got := ownerSectionText(t, out)
	for _, want := range []string{
		"Who is behind HastCode",
		"HastCode is owned by Kim Fixture",
		"One editor verifies every claim against its first-party source before release.",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("About's owner section = %q, want it to contain %q", got, want)
		}
	}
}

// repoPagesTree is the fixture tree with the repository's own static pages
// (content/pages/) and house byline (content/authors/mira-vance.md) in
// place of the fixture ones: the wording Readers get.
func repoPagesTree(t *testing.T) buildtest.Tree {
	t.Helper()
	tree := buildtest.NewTree()
	files, err := filepath.Glob(filepath.Join(buildtest.RepoRoot(), "content", "pages", "*.md"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no content/pages/*.md: %v", err)
	}
	files = append(files, filepath.Join(buildtest.RepoRoot(), "content", "authors", "mira-vance.md"))
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		rel, _ := filepath.Rel(filepath.Join(buildtest.RepoRoot(), "content"), f)
		tree.With(filepath.ToSlash(rel), data)
	}
	return tree
}

// humanOnlyClaim is a claim that the Pieces are made by people alone,
// which ADR-0014's honesty guard rules out.
var humanOnlyClaim = regexp.MustCompile(`(?i)\bhuman[- ](?:only|written|made)\b|\b(?:written|drafted|made) (?:entirely |only |solely )?by (?:hand|humans?|people|a person)\b|\bwithout (?:AI|tools|automation)\b|\bno AI\b`)

func TestOwner_TheSitesOwnPagesLinkTheSectionAndDescribeBulletins(t *testing.T) {
	out, res := buildtest.Build(t, buildtest.Config(), repoPagesTree(t))

	for _, file := range []string{"pages/about.md", "pages/editorial-policy.md", "authors/mira-vance.md"} {
		buildtest.RequireNoProblemRule(t, res, file, "ai-note")
	}
	if len(res.Errors) != 0 {
		t.Fatalf("the site's own pages failed the build:\n%s", res)
	}

	about := buildtest.Page(t, out, "/about/")
	if got := about.Find("main article h2").First().AttrOr("id", ""); got != strings.TrimPrefix(ownerSection, "#") {
		t.Errorf("About's first section is #%s, want the owner section %s right after the intro", got, ownerSection)
	}
	if got := ownerSectionText(t, out); !strings.Contains(got, "HastCode is owned by "+buildtest.OwnerName) {
		t.Errorf("About's owner section = %q, want it to name %s", got, buildtest.OwnerName)
	}

	for _, page := range []string{"/authors/mira-vance/", "/editorial-policy/"} {
		if buildtest.Page(t, out, page).Find(`main a[href="/about/`+ownerSection+`"]`).Length() == 0 {
			t.Errorf("%s does not link /about/%s", page, ownerSection)
		}
	}

	policy := buildtest.Page(t, out, "/editorial-policy/")
	h := policy.Find("main article h2").FilterFunction(func(_ int, s *goquery.Selection) bool { return s.Text() == "Bulletins" })
	bulletins := strings.Join(strings.Fields(h.NextUntil("h2").Text()), " ")
	for _, want := range []string{"one first-party document", "credited to HastCode"} {
		if !strings.Contains(bulletins, want) {
			t.Errorf("Editorial Policy's Bulletins section = %q, want it to say %q", bulletins, want)
		}
	}

	for _, u := range []string{"/about/", "/editorial-policy/", "/authors/mira-vance/", "/contact/", "/privacy/"} {
		doc := buildtest.Page(t, out, u)
		doc.Find("script, style").Remove()
		text := doc.Find("title").Text() + " " + doc.Find("body").Text() + " " + doc.Find(`meta[name="description"]`).AttrOr("content", "")
		if m := newsWord.FindString(text); m != "" {
			t.Errorf("%s says %q", u, m)
		}
		if m := humanOnlyClaim.FindString(text); m != "" {
			t.Errorf("%s claims the work is human-only: %q", u, m)
		}
	}
}

// Only the Author knows the owner's name: site.yaml carries the key, with
// a comment saying what to enter. The name itself is never asserted, so
// filling it in keeps the tests passing.
func TestOwner_SiteYAMLAsksTheAuthorForTheAdSenseAccountHoldersName(t *testing.T) {
	path := filepath.Join(buildtest.RepoRoot(), "site.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(data), "\n")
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
	if _, err := builder.LoadConfig(path); err != nil {
		t.Errorf("site.yaml does not load: %v", err)
	}

	tmp := filepath.Join(t.TempDir(), "site.yaml")
	if err := os.WriteFile(tmp, []byte("site_url: https://hastcode.test\nverticals: [{slug: a, name: A, order: 1}]\nowner_name: Kim Fixture\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if cfg, err := builder.LoadConfig(tmp); err != nil || cfg.OwnerName != "Kim Fixture" {
		t.Errorf("owner_name: Kim Fixture loads as %q (%v), want Kim Fixture", cfg.OwnerName, err)
	}
}

// A Bulletin is credited to HastCode, not a byline, so once Bulletins are
// on the About page must name the owner: a Production build stops.
func TestOwner_BlankNameWithBulletinsOnFailsProduction(t *testing.T) {
	cfg := buildtest.Config()
	cfg.OwnerName = ""
	cfg.BulletinsEnabled = true

	_, res := buildtest.Build(t, cfg, buildtest.NewTree())

	buildtest.RequireErrorRule(t, res, "", "owner-name", "owner_name is blank in site.yaml")
}

func TestOwner_BlankNameWithBulletinsOnOnlyWarnsInAPreview(t *testing.T) {
	cfg := previewConfig()
	cfg.OwnerName = ""
	cfg.BulletinsEnabled = true

	_, res := buildtest.Build(t, cfg, buildtest.NewTree())

	if len(res.Errors) != 0 {
		t.Fatalf("a Preview failed on a blank owner_name:\n%s", res)
	}
	buildtest.RequireWarningRule(t, res, "", "owner-name", "owner_name")
}

// While Bulletins are off, a blank name never blocks a daily release: it
// warns, and About is written without the section.
func TestOwner_BlankNameWithBulletinsOffWarnsAndOmitsTheSection(t *testing.T) {
	for name, owner := range map[string]string{"blank": "", "only spaces": "  "} {
		t.Run(name, func(t *testing.T) {
			cfg := buildtest.Config()
			cfg.OwnerName = owner

			out, res := buildtest.Build(t, cfg, buildtest.NewTree())

			if len(res.Errors) != 0 {
				t.Fatalf("a blank owner_name failed the build with Bulletins off:\n%s", res)
			}
			buildtest.RequireWarningRule(t, res, "", "owner-name", "owner_name")
			if got := ownerSectionText(t, out); got != "" {
				t.Errorf("About has an owner section without a name: %q", got)
			}
			if text := buildtest.Page(t, out, "/about/").Find("main").Text(); strings.Contains(text, "Who is behind HastCode") {
				t.Errorf("About says %q without a name", "Who is behind HastCode")
			}
		})
	}
}

// While owner_name is blank, About has no owner section, so no page may
// point at it or say About names the owner: the site's own pages drop the
// paragraph that links the section, and keep the rest. With a name, the
// same pages link it (TestOwner_TheSitesOwnPagesLinkTheSectionAndDescribeBulletins).
func TestOwner_BlankNameLeavesNoPointerToTheMissingSection(t *testing.T) {
	cfg := buildtest.Config()
	cfg.OwnerName = ""

	out, res := buildtest.Build(t, cfg, repoPagesTree(t))

	if len(res.Errors) != 0 {
		t.Fatalf("the site's own pages failed the build:\n%s", res)
	}
	if hits := buildtest.FilesContaining(t, out, ownerSection); len(hits) > 0 {
		t.Errorf("pages link %s while About has no such section: %v", ownerSection, hits)
	}
	for page, keep := range map[string]string{
		"/authors/mira-vance/": "Read how in the Editorial Policy",
		"/editorial-policy/":   "The HastCode editorial team is accountable for every piece.",
	} {
		text := strings.Join(strings.Fields(buildtest.Page(t, out, page).Find("main").Text()), " ")
		for _, claim := range []string{"Who is behind HastCode", "who is behind HastCode", "Who owns HastCode"} {
			if strings.Contains(text, claim) {
				t.Errorf("%s says %q while About names no owner", page, claim)
			}
		}
		if !strings.Contains(text, keep) {
			t.Errorf("%s lost %q, which does not depend on the owner's name", page, keep)
		}
	}
}

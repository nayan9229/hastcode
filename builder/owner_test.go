package builder_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"

	"hastcode.com/site/builder"
	"hastcode.com/site/internal/buildtest"
)

// Who writes HastCode (ADR-0015, ADR-0019, spec "About"): About's owner
// section names the Author, site.yaml's owner_name, with their public
// profiles (owner_same_as) as the one person behind HastCode, then lists
// every House Byline linked to its profile and says they are house names.
// While owner_name is blank it lists the bylines and names nobody. Mira
// Vance's page, the Editorial Policy and every verifier line link it.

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

// ownerSectionLinks are the links in About's owner section, href -> text.
func ownerSectionLinks(t *testing.T, out string) map[string]string {
	t.Helper()
	links := map[string]string{}
	h := buildtest.Page(t, out, "/about/").Find("main article " + ownerSection)
	h.NextUntil("h2").Find("a").Each(func(_ int, a *goquery.Selection) {
		links[a.AttrOr("href", "")] = strings.TrimSpace(a.Text())
	})
	return links
}

// allHouseBylines are Mira Vance and the eight area bylines: what About
// lists, from the repository's own Author files.
func allHouseBylines() []houseByline {
	return append([]houseByline{{"mira-vance", "Mira Vance", ""}}, areaBylines...)
}

// requireEveryHouseBylineDisclosed fails unless About's owner section
// links every House Byline's profile and says they are house names.
func requireEveryHouseBylineDisclosed(t *testing.T, out string) {
	t.Helper()
	links := ownerSectionLinks(t, out)
	for _, b := range allHouseBylines() {
		if got := links["/authors/"+b.slug+"/"]; got != b.name {
			t.Errorf("About's owner section links /authors/%s/ as %q, want %q", b.slug, got, b.name)
		}
	}
	text := ownerSectionText(t, out)
	for _, want := range []string{
		"Who writes HastCode",
		"Every Explainer, Brief and Bulletin is credited to one of HastCode's house bylines:",
		"These bylines are house names, not real individuals.",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("About's owner section = %q, want it to say %q", text, want)
		}
	}
}

func TestOwner_AboutNamesTheAuthorWithTheirLinksAndListsEveryHouseByline(t *testing.T) {
	cfg := buildtest.Config()
	cfg.OwnerName = "Kim Fixture"
	cfg.OwnerSameAs = ownerLinks

	out := buildtest.MustBuild(t, cfg, withRepoBylines(t, repoPagesTree(t)))

	text := ownerSectionText(t, out)
	for _, want := range []string{"HastCode is run by one person, Kim Fixture", "researches, verifies and edits every piece"} {
		if !strings.Contains(text, want) {
			t.Errorf("About's owner section = %q, want it to say %q", text, want)
		}
	}
	links := ownerSectionLinks(t, out)
	for _, u := range ownerLinks {
		if _, ok := links[u]; !ok {
			t.Errorf("About's owner section does not link the Author's profile %s: %v", u, links)
		}
	}
	requireEveryHouseBylineDisclosed(t, out)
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
	if got := ownerSectionText(t, out); !strings.Contains(got, "HastCode is run by one person, "+buildtest.OwnerName) {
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
	for _, want := range []string{"one first-party document", "credited to the house byline for its beat", "(house byline)"} {
		if !strings.Contains(bulletins, want) {
			t.Errorf("Editorial Policy's Bulletins section = %q, want it to say %q", bulletins, want)
		}
	}
	// Every beat has its byline (ADR-0021): no Bulletin is credited to
	// HastCode itself.
	if text := pageText(t, out, "/editorial-policy/"); strings.Contains(text, "HastCode itself") {
		t.Errorf("the Editorial Policy still credits Bulletins to HastCode itself:\n%s", text)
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

// owner_name parses from site.yaml. What the repository's site.yaml says
// about it (the comment asking for the AdSense account holder's name) is
// scripts/daily/docs_test.go's; the name itself is never asserted.
func TestOwner_OwnerNameLoadsFromSiteYAML(t *testing.T) {
	tmp := filepath.Join(t.TempDir(), "site.yaml")
	if err := os.WriteFile(tmp, []byte("site_url: https://hastcode.test\nverticals: [{slug: a, name: A, order: 1}]\nowner_name: Kim Fixture\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if cfg, err := builder.LoadConfig(tmp); err != nil || cfg.OwnerName != "Kim Fixture" {
		t.Errorf("owner_name: Kim Fixture loads as %q (%v), want Kim Fixture", cfg.OwnerName, err)
	}
}

// Once Bulletins are on, the About page must name the owner, who is
// accountable for them (ADR-0015, ADR-0020): a Production build stops.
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

// While owner_name is blank (and Bulletins are off), a daily release is
// never blocked: the build warns, and About still lists every House Byline
// with its disclosure, but names no person and shows no profile links.
// The pages that link the section keep linking it.
func TestOwner_BlankNameListsEveryHouseBylineAndNamesNoPerson(t *testing.T) {
	for name, owner := range map[string]string{"blank": "", "only spaces": "  "} {
		t.Run(name, func(t *testing.T) {
			cfg := buildtest.Config()
			cfg.OwnerName = owner
			cfg.OwnerSameAs = ownerLinks

			out, res := buildtest.Build(t, cfg, withRepoBylines(t, repoPagesTree(t)))

			if len(res.Errors) != 0 {
				t.Fatalf("a blank owner_name failed the build with Bulletins off:\n%s", res)
			}
			buildtest.RequireWarningRule(t, res, "", "owner-name", "owner_name")
			requireEveryHouseBylineDisclosed(t, out)
			if text := ownerSectionText(t, out); strings.Contains(text, "run by one person") || strings.Contains(text, buildtest.OwnerName) {
				t.Errorf("About's owner section names a person without owner_name: %q", text)
			}
			links := ownerSectionLinks(t, out)
			for _, u := range ownerLinks {
				if _, ok := links[u]; ok {
					t.Errorf("About's owner section links %s without owner_name", u)
				}
			}
			for _, page := range []string{"/authors/mira-vance/", "/editorial-policy/"} {
				if buildtest.Page(t, out, page).Find(`main a[href="/about/`+ownerSection+`"]`).Length() == 0 {
					t.Errorf("%s does not link /about/%s", page, ownerSection)
				}
			}
		})
	}
}

// editorialTeam is the phrase ADR-0019 took off the site: one person runs
// HastCode, so no page may say a team does.
var editorialTeam = regexp.MustCompile(`(?i)editorial\s+team`)

func TestOwner_NoPageSaysEditorialTeam(t *testing.T) {
	for name, owner := range map[string]string{"with owner_name": buildtest.OwnerName, "blank owner_name": ""} {
		t.Run(name, func(t *testing.T) {
			cfg := buildtest.Config()
			cfg.OwnerName = owner

			out := buildtest.MustBuild(t, cfg, withRepoBylines(t, repoPagesTree(t)))

			err := filepath.WalkDir(out, func(p string, d os.DirEntry, err error) error {
				if err != nil || d.IsDir() {
					return err
				}
				data, err := os.ReadFile(p)
				if m := editorialTeam.Find(data); m != nil {
					t.Errorf("%s says %q", strings.TrimPrefix(p, out), m)
				}
				return err
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestOwner_EditorialPolicySaysOnePersonVerifiesEveryPiece(t *testing.T) {
	out := buildtest.MustBuild(t, buildtest.Config(), repoPagesTree(t))

	text := strings.Join(strings.Fields(buildtest.Page(t, out, "/editorial-policy/").Find("main").Text()), " ")
	if want := "One person, the Author, verifies every piece"; !strings.Contains(text, want) {
		t.Errorf("Editorial Policy = %q, want it to say %q", text, want)
	}
}

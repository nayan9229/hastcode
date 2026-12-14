package builder_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"hastcode.com/site/builder"
	"hastcode.com/site/internal/buildtest"
)

// The Reviewer record (ADR-0021): a Piece a Release recorded a Reviewer on
// (reviewer: <id>, an entry of site.yaml's reviewers) names that person in
// its "Verified by" line, its Markdown twin and its reviewedBy; a Piece
// without one keeps naming the owner (verified_by_test.go). The Reviewers
// are fixtures; site.yaml ships none.

// fixtureReviewers are two Reviewers, neither the fixture owner.
var fixtureReviewers = []builder.Reviewer{
	{ID: "sam-fixture", Name: "Sam Fixture", SameAs: []string{"https://github.com/sam-fixture", "https://sam.example/"}},
	{ID: "lee-fixture", Name: "Lee Fixture", SameAs: []string{"https://github.com/lee-fixture"}},
}

// reviewedTree is verifiedTree(true) with fixtureReviewers configured and
// every Piece's reviewer set to id ("" sets none).
func reviewedTree(id string) (buildtest.Tree, builder.Config) {
	e, b := buildtest.ValidExplainer(), buildtest.ValidBrief()
	u, cfg := liveBulletin()
	cfg.BulletinsEnabled = true
	cfg.OwnerSameAs = ownerLinks
	cfg.Reviewers = fixtureReviewers
	e.Verified, b.Verified = "2026-10-15", "2026-10-20"
	e.Reviewer, b.Reviewer, u.Reviewer = id, id, id
	return buildtest.NewTree().WithExplainer(e).WithBrief(b).WithBulletin(u), cfg
}

func TestReviewer_AVerifiedPieceNamesItsReviewerLinkingTheirProfile(t *testing.T) {
	tree, cfg := reviewedTree("sam-fixture")
	out := buildtest.MustBuild(t, cfg, tree)

	for _, p := range verifiedPieces {
		line := buildtest.Page(t, out, p.page).Find("article.h-entry header .verified-by")
		want := "Verified by Sam Fixture on " + p.day
		if got := strings.Join(strings.Fields(line.Text()), " "); got != want {
			t.Errorf("%s's verifier line = %q, want %q", p.kind, got, want)
		}
		if a := line.Find("a"); a.Text() != "Sam Fixture" || a.AttrOr("href", "") != "https://github.com/sam-fixture" {
			t.Errorf("%s's verifier link = %q to %q, want Sam Fixture to their first profile", p.kind, a.Text(), a.AttrOr("href", ""))
		}
		if twin := readStatic(t, out, p.twin); !strings.Contains(twin, "\n"+want+"\n") {
			t.Errorf("%s's twin lacks %q:\n%s", p.kind, want, twin)
		}
	}
}

func TestReviewer_AVerifiedPiecesJSONLDNamesItsReviewerAsReviewedByPerson(t *testing.T) {
	tree, cfg := reviewedTree("sam-fixture")
	out := buildtest.MustBuild(t, cfg, tree)

	for _, p := range verifiedPieces {
		reviewer, _ := articleJSONLD(t, out, p.page)["reviewedBy"].(map[string]any)
		if reviewer["@type"] != "Person" || reviewer["name"] != "Sam Fixture" {
			t.Errorf("%s's reviewedBy = %#v, want a Person named Sam Fixture", p.kind, reviewer)
		}
		sameAs, _ := reviewer["sameAs"].([]any)
		if len(sameAs) != 2 || sameAs[0] != "https://github.com/sam-fixture" || sameAs[1] != "https://sam.example/" {
			t.Errorf("%s's reviewedBy sameAs = %#v, want Sam Fixture's profiles", p.kind, reviewer["sameAs"])
		}
	}
}

func TestReviewer_APieceWithoutOneStillNamesTheOwner(t *testing.T) {
	tree, cfg := reviewedTree("")
	out := buildtest.MustBuild(t, cfg, tree)

	for _, p := range verifiedPieces {
		line := buildtest.Page(t, out, p.page).Find("article.h-entry header .verified-by")
		if want := "Verified by " + buildtest.OwnerName + " on " + p.day; strings.Join(strings.Fields(line.Text()), " ") != want {
			t.Errorf("%s's verifier line = %q, want %q", p.kind, line.Text(), want)
		}
		if r, _ := articleJSONLD(t, out, p.page)["reviewedBy"].(map[string]any); r["name"] != buildtest.OwnerName {
			t.Errorf("%s's reviewedBy = %#v, want the owner", p.kind, r)
		}
	}
}

// A Reviewer is named on their own record: the owner's name is not needed.
func TestReviewer_IsNamedWhileOwnerNameIsBlank(t *testing.T) {
	tree, cfg := reviewedTree("lee-fixture")
	cfg.OwnerName = ""
	cfg.BulletinsEnabled = false // a blank owner name fails Production with Bulletins on (owner-name)
	cfg.Mode = builder.Preview
	out := buildtest.MustBuild(t, cfg, tree)

	for _, p := range verifiedPieces {
		if text := buildtest.Page(t, out, p.page).Find("article.h-entry header .verified-by").Text(); !strings.Contains(text, "Lee Fixture") {
			t.Errorf("%s's verifier line = %q, want Lee Fixture", p.kind, text)
		}
	}
}

func TestReviewer_AnUnknownReviewerOnAPieceFailsTheBuild(t *testing.T) {
	for name, configured := range map[string][]builder.Reviewer{"Reviewers configured": fixtureReviewers, "none configured": nil} {
		t.Run(name, func(t *testing.T) {
			b := buildtest.ValidBrief()
			b.Verified, b.Reviewer = "2026-10-20", "kim"
			cfg := buildtest.Config()
			cfg.Reviewers = configured

			_, res := buildtest.Build(t, cfg, buildtest.NewTree().WithBrief(b))

			buildtest.RequireErrorRule(t, res, "briefs/"+b.Slug+".md", "reviewer-unknown", `"kim"`)
		})
	}
}

func TestReviewer_AProfileLinkThatIsNotAFullHTTPSAddressFailsTheBuild(t *testing.T) {
	for _, link := range []string{"http://github.com/sam-fixture", "/about/", "github.com/sam-fixture", "https://", "https:///path"} {
		t.Run(link, func(t *testing.T) {
			cfg := buildtest.Config()
			cfg.Reviewers = []builder.Reviewer{{ID: "sam-fixture", Name: "Sam Fixture", SameAs: []string{"https://github.com/sam-fixture", link}}}

			_, res := buildtest.Build(t, cfg, buildtest.NewTree())

			buildtest.RequireErrorRule(t, res, "", "reviewer-links", link)
		})
	}
}

func TestReviewer_NeedsAnIDAndANameAndEachIDOnce(t *testing.T) {
	for name, c := range map[string]struct {
		reviewers []builder.Reviewer
		want      string
	}{
		"no id":     {[]builder.Reviewer{{Name: "Sam Fixture"}}, "Sam Fixture"},
		"no name":   {[]builder.Reviewer{{ID: "sam-fixture"}}, "sam-fixture"},
		"duplicate": {[]builder.Reviewer{fixtureReviewers[0], {ID: "sam-fixture", Name: "Sam Other"}}, "sam-fixture"},
	} {
		t.Run(name, func(t *testing.T) {
			cfg := buildtest.Config()
			cfg.Reviewers = c.reviewers

			_, res := buildtest.Build(t, cfg, buildtest.NewTree())

			buildtest.RequireErrorRule(t, res, "", "reviewers", c.want)
		})
	}
}

// A House Byline, or any Author file, is a credit for the writing, never
// a person who verified it (GLOSSARY: Reviewer).
func TestReviewer_AHouseBylineCanNeverBeAReviewer(t *testing.T) {
	byline := buildtest.DefaultAuthor()
	byline.Slug, byline.Name, byline.Kind = "selin-ardent", "Selin Ardent", "organization"
	for name, r := range map[string]builder.Reviewer{
		"by id":   {ID: "selin-ardent", Name: "Someone Else"},
		"by name": {ID: "selin", Name: "Selin Ardent"},
	} {
		t.Run(name, func(t *testing.T) {
			cfg := buildtest.Config()
			cfg.Reviewers = []builder.Reviewer{r}

			_, res := buildtest.Build(t, cfg, buildtest.NewTree().WithAuthor(byline))

			buildtest.RequireErrorRule(t, res, "", "reviewer-not-byline", "selin")
		})
	}
}

func TestReviewer_IsNeverRenderedAsAnAuthorPageOrAByline(t *testing.T) {
	tree, cfg := reviewedTree("sam-fixture")
	out := buildtest.MustBuild(t, cfg, tree)

	if _, err := os.Stat(buildtest.StaticPath(out, "/authors/sam-fixture/")); !os.IsNotExist(err) {
		t.Errorf("an Author page exists for the Reviewer (stat: %v)", err)
	}
	for _, p := range verifiedPieces {
		doc := buildtest.Page(t, out, p.page)
		if byline := doc.Find(".byline, .p-author").Text(); strings.Contains(byline, "Sam Fixture") {
			t.Errorf("%s credits the Reviewer as its byline: %q", p.kind, byline)
		}
		if author, _ := articleJSONLD(t, out, p.page)["author"].(map[string]any); author["name"] == "Sam Fixture" {
			t.Errorf("%s's JSON-LD author is the Reviewer: %#v", p.kind, author)
		}
	}
}

func TestReviewers_LoadFromSiteYAML(t *testing.T) {
	tmp := filepath.Join(t.TempDir(), "site.yaml")
	yaml := "site_url: https://hastcode.test\nverticals: [{slug: a, name: A, order: 1}]\nreviewers:\n  - id: sam-fixture\n    name: Sam Fixture\n    same_as:\n      - https://github.com/sam-fixture\n"
	if err := os.WriteFile(tmp, []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := builder.LoadConfig(tmp)
	if err != nil || len(cfg.Reviewers) != 1 || cfg.Reviewers[0].ID != "sam-fixture" || cfg.Reviewers[0].Name != "Sam Fixture" || len(cfg.Reviewers[0].SameAs) != 1 {
		t.Errorf("reviewers load as %+v (%v), want Sam Fixture with one profile", cfg.Reviewers, err)
	}
}

// TestReviewers_SiteYAMLShipsNone: the real Reviewers are the Author's to
// add, each with their agreement (ticket 11).
func TestReviewers_SiteYAMLShipsNone(t *testing.T) {
	cfg, err := builder.LoadConfig(filepath.Join("..", "site.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Reviewers) != 0 {
		t.Errorf("site.yaml lists Reviewers %+v; it ships none until the Author adds them", cfg.Reviewers)
	}
}

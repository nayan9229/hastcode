package builder_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"hastcode.com/site/builder"
	"hastcode.com/site/internal/buildtest"
)

// A security Bulletin carries its beat's House Byline, Nadia Okafor
// (ADR-0021, rule byline-area). A Bulletin on a beat site.yaml maps to no
// byline stays credited to the Publisher (ADR-0015). These tests build the
// repository's own profile (content/authors/nadia-okafor.md).

const nadiaURL = "/authors/nadia-okafor/"

// withSecurityByline is cfg with the security beat mapped to Nadia Okafor,
// as site.yaml maps it.
func withSecurityByline(cfg builder.Config) builder.Config {
	cfg.Bylines.Bulletins = map[string]string{"security": "nadia-okafor"}
	return cfg
}

// nadiaTree is NewTree plus the repository's Nadia Okafor profile and bs.
func nadiaTree(t *testing.T, bs ...buildtest.Bulletin) buildtest.Tree {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(buildtest.RepoRoot(), "content", "authors", "nadia-okafor.md"))
	if err != nil {
		t.Fatal(err)
	}
	tree := buildtest.NewTree().With("authors/nadia-okafor.md", data)
	for _, b := range bs {
		tree.WithBulletin(b)
	}
	return tree
}

// securityBulletin is ValidBulletin (a security Bulletin) credited to
// Nadia Okafor.
func securityBulletin() buildtest.Bulletin {
	b := buildtest.ValidBulletin()
	b.Author = "nadia-okafor"
	return b
}

func TestBulletinByline_AWrongOrMissingBylineOnASecurityBulletinIsABuildError(t *testing.T) {
	for name, author := range map[string]string{"missing": "", "another byline": "selin-ardent"} {
		t.Run(name, func(t *testing.T) {
			b := securityBulletin()
			b.Author = author
			out, res := buildtest.Build(t, withSecurityByline(previewConfig()), nadiaTree(t, b))

			buildtest.RequireErrorRule(t, res, bulletinFile, "byline-area", "a Bulletin on the security beat carries its House Byline")
			buildtest.RequireErrorRule(t, res, bulletinFile, "byline-area", "author is \""+author+"\", set `author: nadia-okafor`")
			if buildtest.Exists(out, bulletinURL) {
				t.Errorf("page %s was written for a Bulletin with the wrong byline", bulletinURL)
			}
		})
	}
}

// Until ticket 08 maps the other four beats, their Bulletins carry no
// author, and an author on one fails, naming the fix.
func TestBulletinByline_AnAuthorOnABeatWithNoBylineIsABuildError(t *testing.T) {
	b := securityBulletin()
	b.Tags = []string{"ai-platforms", "go"}
	_, res := buildtest.Build(t, withSecurityByline(previewConfig()), nadiaTree(t, b))

	buildtest.RequireErrorRule(t, res, bulletinFile, "byline-area", `remove author "nadia-okafor": site.yaml maps no House Byline to the ai-platforms beat`)
}

func TestBulletinByline_ASecurityBulletinWithItsBylineAndAnUnmappedBeatWithNoneBuild(t *testing.T) {
	unmapped := buildtest.ValidBulletin()
	unmapped.Slug = "example-ai-platform-deprecation"
	unmapped.Tags = []string{"ai-platforms", "deprecation"}
	out, res := buildtest.Build(t, withSecurityByline(previewConfig()), nadiaTree(t, securityBulletin(), unmapped))

	for _, file := range []string{bulletinFile, "bulletins/example-ai-platform-deprecation.md"} {
		buildtest.RequireNoProblemRule(t, res, file, "byline-area")
		buildtest.RequireNoProblemRule(t, res, file, "bulletin-keys")
	}
	credit := buildtest.Page(t, out, "/bulletins/example-ai-platform-deprecation/").Find("article.h-entry .credit a.p-author")
	if credit.Text() != "HastCode" {
		t.Errorf("an unmapped beat's Bulletin is credited to %q, want HastCode", credit.Text())
	}
}

func TestBulletinByline_ThePageShowsTheLinkedNameWithHouseByline(t *testing.T) {
	out := buildtest.MustBuild(t, withSecurityByline(previewConfig()), nadiaTree(t, securityBulletin()))
	doc := buildtest.Page(t, out, bulletinURL)

	byline := doc.Find("article.h-entry header .byline")
	link := byline.Find("a.p-author")
	if link.Length() != 1 || link.Text() != "Nadia Okafor" || link.AttrOr("href", "") != nadiaURL {
		t.Errorf("byline link = %d links, text %q, href %q; want one link to %s named Nadia Okafor",
			link.Length(), link.Text(), link.AttrOr("href", ""), nadiaURL)
	}
	if got := strings.Join(strings.Fields(byline.Text()), " "); got != "By Nadia Okafor (house byline)" {
		t.Errorf("byline = %q, want %q", got, "By Nadia Okafor (house byline)")
	}
	if n := doc.Find("article.h-entry .credit").Length(); n != 0 {
		t.Errorf("found %d Publisher credits beside the byline, want none", n)
	}
	twin, err := os.ReadFile(buildtest.StaticPath(out, "/bulletins/go-net-http-request-smuggling.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(twin), "Author: Nadia Okafor (house byline)\n") {
		t.Errorf("Markdown twin lacks the byline line:\n%s", twin)
	}
}

func TestBulletinByline_TheNewsArticleNamesTheBylineAsAnOrganizationAndHastCodeAsPublisher(t *testing.T) {
	out := buildtest.MustBuild(t, withSecurityByline(previewConfig()), nadiaTree(t, securityBulletin()))
	doc := buildtest.Page(t, out, bulletinURL)
	news := buildtest.JSONLDOfType(t, doc, "NewsArticle")
	if news == nil {
		t.Fatal("no NewsArticle JSON-LD block")
	}

	author, _ := news["author"].(map[string]any)
	if author["@type"] != "Organization" || author["name"] != "Nadia Okafor" || author["url"] != "https://hastcode.test"+nadiaURL {
		t.Errorf("author = %#v, want Organization Nadia Okafor with url https://hastcode.test%s", author, nadiaURL)
	}
	if publisher, _ := news["publisher"].(map[string]any); publisher["@type"] != "Organization" || publisher["name"] != "HastCode" {
		t.Errorf("publisher = %#v, want Organization HastCode", publisher)
	}
	if strings.Contains(doc.Find(`script[type="application/ld+json"]`).Text(), `"Person"`) {
		t.Error("the Bulletin's structured data names a Person; a House Byline is an Organization")
	}
}

// The byline's page lists its Bulletins: a draft only in a Preview, a
// live one in Production. Its disclosure is the house-byline one, with no
// photo, personal link or Person. It says named Reviewers verify only
// while site.yaml lists one (ADR-0021, ticket 10); with none it says what
// the nine older profiles say, the one person behind HastCode.
func TestBulletinByline_TheBylinesPageListsItsBulletinsAndSaysItIsAHouseName(t *testing.T) {
	live, cfg := liveBulletin()
	live.Author = "nadia-okafor"
	cfg.BulletinsEnabled = true

	for name, tc := range map[string]struct {
		cfg    builder.Config
		b      buildtest.Bulletin
		listed bool
	}{
		"draft in a Preview":  {previewConfig(), securityBulletin(), true},
		"draft in Production": {buildtest.Config(), securityBulletin(), false},
		"live Bulletin":       {cfg, live, true},
	} {
		for state, reviewers := range map[string][]builder.Reviewer{"no Reviewer": nil, "Reviewers configured": fixtureReviewers} {
			t.Run(name+", "+state, func(t *testing.T) {
				cfg := withSecurityByline(tc.cfg)
				cfg.Reviewers = reviewers
				requireNadiaProfile(t, cfg, tc.b, tc.listed, len(reviewers) > 0)
			})
		}
	}
}

// requireNadiaProfile builds Nadia Okafor's profile with b under cfg and
// checks its listing (wantListed) and its disclosure, which names the
// Reviewers when reviewed and the one person behind HastCode otherwise.
func requireNadiaProfile(t *testing.T, cfg builder.Config, b buildtest.Bulletin, wantListed, reviewed bool) {
	t.Helper()
	out, res := buildtest.Build(t, cfg, nadiaTree(t, b))
	if len(res.Errors) != 0 {
		t.Fatalf("build failed:\n%s", res)
	}
	for _, rule := range []string{"house-byline", "ai-note"} {
		buildtest.RequireNoProblemRule(t, res, "authors/nadia-okafor.md", rule)
	}
	doc := buildtest.Page(t, out, nadiaURL)
	listed := doc.Find(`main .latest a[href="`+bulletinURL+`"]`).Length() == 1
	if listed != wantListed {
		t.Errorf("Bulletin listed on %s = %v, want %v", nadiaURL, listed, wantListed)
	}
	if listed && !strings.Contains(doc.Find("main .latest li").Text(), "Bulletin") {
		t.Errorf("the listing does not say the Piece is a Bulletin: %q", doc.Find("main .latest li").Text())
	}

	card := doc.Find("main .h-card")
	text := strings.Join(strings.Fields(card.Text()), " ")
	who, never := "the one person behind HastCode", "Reviewer"
	if reviewed {
		who, never = "verified by named Reviewers, who check every claim against its Source before release", "one person"
	}
	for _, want := range []string{"house byline", "not a real individual", who, "security"} {
		if !strings.Contains(text, want) {
			t.Errorf("profile = %q, want it to say %q", text, want)
		}
	}
	if strings.Contains(text, never) {
		t.Errorf("profile = %q, want it never to say %q here", text, never)
	}
	if n := card.Find("img").Length() + card.Find(`a[rel~=me]`).Length(); n != 0 {
		t.Errorf("profile has %d photos or personal links, want none", n)
	}
	if buildtest.JSONLDOfType(t, doc, "Person") != nil {
		t.Error("profile has a Person block, want an Organization")
	}
}

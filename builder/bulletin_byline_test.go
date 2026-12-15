package builder_test

import (
	"os"
	"strings"
	"testing"

	"hastcode.com/site/builder"
	"hastcode.com/site/internal/buildtest"
)

// A Bulletin carries its beat's House Byline (ADR-0021, rule byline-area):
// each of the five beats has one, and no Bulletin is credited to the
// Publisher. These tests build the repository's own profiles
// (content/authors/).

// beatByline is a Bulletin beat and the House Byline site.yaml maps it to.
type beatByline struct {
	beat   string
	byline houseByline
}

// beatBylines are the five beats and their bylines (ADR-0021).
var beatBylines = []beatByline{
	{"security", houseByline{"nadia-okafor", "Nadia Okafor", "security Bulletins"}},
	{"cloud-and-developer-tools", houseByline{"tomas-eklund", "Tomas Eklund", "cloud and developer tools Bulletins"}},
	{"os-browsers-and-runtimes", houseByline{"kenji-hallberg", "Kenji Hallberg", "OS, browsers and runtimes Bulletins"}},
	{"ai-platforms", houseByline{"anjali-subramanian", "Anjali Subramanian", "AI platforms Bulletins"}},
	{"standards-and-protocols", houseByline{"devon-gallagher", "Devon Gallagher", "standards and protocols Bulletins"}},
}

// withBeatBylines is cfg with every beat mapped to its byline, as site.yaml
// maps them.
func withBeatBylines(cfg builder.Config) builder.Config {
	cfg.Bylines.Bulletins = map[string]string{}
	for _, bb := range beatBylines {
		cfg.Bylines.Bulletins[bb.beat] = bb.byline.slug
	}
	return cfg
}

// beatBylinesTree is NewTree plus the repository's area and beat byline
// profiles and bs.
func beatBylinesTree(t *testing.T, bs ...buildtest.Bulletin) buildtest.Tree {
	t.Helper()
	tree := withRepoBylines(t, buildtest.NewTree())
	for _, b := range bs {
		tree.WithBulletin(b)
	}
	return tree
}

// beatBulletin is ValidBulletin on bb's beat, credited to its byline.
func beatBulletin(bb beatByline) buildtest.Bulletin {
	b := buildtest.ValidBulletin()
	b.Tags = []string{bb.beat, "go"}
	b.Author = bb.byline.slug
	return b
}

func TestBulletinByline_AWrongOrMissingBylineOnAnyBeatIsABuildError(t *testing.T) {
	for i, bb := range beatBylines {
		other := beatBylines[(i+1)%len(beatBylines)].byline.slug
		for name, author := range map[string]string{"missing": "", "another beat's byline": other} {
			t.Run(bb.beat+"/"+name, func(t *testing.T) {
				b := beatBulletin(bb)
				b.Author = author
				out, res := buildtest.Build(t, withBeatBylines(previewConfig()), beatBylinesTree(t, b))

				buildtest.RequireErrorRule(t, res, bulletinFile, "byline-area", "a Bulletin on the "+bb.beat+" beat carries its House Byline")
				buildtest.RequireErrorRule(t, res, bulletinFile, "byline-area", "author is \""+author+"\", set `author: "+bb.byline.slug+"`")
				if buildtest.Exists(out, bulletinURL) {
					t.Errorf("page %s was written for a Bulletin with the wrong byline", bulletinURL)
				}
			})
		}
	}
}

// Once site.yaml maps any beat, it maps all five: a beat left out fails the
// build, and so does a Bulletin on it, with or without an author, so no
// Bulletin falls back to the Publisher.
func TestBulletinByline_ABeatSiteYAMLLeavesWithoutABylineIsABuildError(t *testing.T) {
	cfg := withBeatBylines(previewConfig())
	delete(cfg.Bylines.Bulletins, "ai-platforms")
	for name, author := range map[string]string{"no author": "", "an author": "anjali-subramanian"} {
		t.Run(name, func(t *testing.T) {
			b := beatBulletin(beatBylines[3])
			b.Author = author
			out, res := buildtest.Build(t, cfg, beatBylinesTree(t, b))

			buildtest.RequireErrorRule(t, res, "", "byline-area", "Bulletin beat ai-platforms has no House Byline: add ai-platforms under bylines.bulletins in site.yaml")
			buildtest.RequireErrorRule(t, res, bulletinFile, "byline-area", "site.yaml names none for the ai-platforms beat: add ai-platforms under bylines.bulletins in site.yaml")
			if buildtest.Exists(out, bulletinURL) {
				t.Errorf("page %s was written for a Bulletin on a beat with no byline", bulletinURL)
			}
		})
	}
}

// A site that maps no beat at all has no byline for any Bulletin, and a
// Bulletin is never credited to the Publisher (GLOSSARY): one fails the
// build with or without an author, naming the fix.
func TestBulletinByline_ABulletinWhereSiteYAMLMapsNoBeatIsABuildError(t *testing.T) {
	cfg := previewConfig()
	cfg.Bylines.Bulletins = nil
	for name, author := range map[string]string{"no author": "", "an author": "nadia-okafor"} {
		t.Run(name, func(t *testing.T) {
			b := beatBulletin(beatBylines[0])
			b.Author = author
			out, res := buildtest.Build(t, cfg, beatBylinesTree(t, b))

			buildtest.RequireErrorRule(t, res, bulletinFile, "byline-area", "site.yaml names none for the security beat: add security under bylines.bulletins in site.yaml")
			if buildtest.Exists(out, bulletinURL) {
				t.Errorf("page %s was written for a Bulletin with no byline", bulletinURL)
			}
		})
	}
}

// A beat mapped to a slug with no Author file fails the site and the
// Bulletin itself, so its page is never rendered without a byline.
func TestBulletinByline_ABylineWithNoAuthorFileFailsTheBulletin(t *testing.T) {
	cfg := previewConfig()
	cfg.Bylines.Bulletins["security"] = "nobody"
	b := buildtest.ValidBulletin()
	b.Author = "nobody"
	out, res := buildtest.Build(t, cfg, buildtest.NewTree().WithBulletin(b))

	buildtest.RequireErrorRule(t, res, "", "byline-area", `site.yaml bylines names "nobody", which is not a House Byline`)
	buildtest.RequireErrorRule(t, res, bulletinFile, "byline-area", `House Byline "nobody" is not an organization-kind Author file`)
	if buildtest.Exists(out, bulletinURL) {
		t.Errorf("page %s was written for a Bulletin whose byline has no Author file", bulletinURL)
	}
}

func TestBulletinByline_EachBeatsBulletinShowsItsLinkedNameWithHouseByline(t *testing.T) {
	for _, bb := range beatBylines {
		t.Run(bb.beat, func(t *testing.T) {
			out := buildtest.MustBuild(t, withBeatBylines(previewConfig()), beatBylinesTree(t, beatBulletin(bb)))
			doc := buildtest.Page(t, out, bulletinURL)
			url := "/authors/" + bb.byline.slug + "/"

			byline := doc.Find("article.h-entry header .byline")
			link := byline.Find("a.p-author")
			if link.Length() != 1 || link.Text() != bb.byline.name || link.AttrOr("href", "") != url {
				t.Errorf("byline link = %d links, text %q, href %q; want one link to %s named %s",
					link.Length(), link.Text(), link.AttrOr("href", ""), url, bb.byline.name)
			}
			want := "By " + bb.byline.name + " (house byline)"
			if got := strings.Join(strings.Fields(byline.Text()), " "); got != want {
				t.Errorf("byline = %q, want %q", got, want)
			}
			if n := doc.Find("article.h-entry .credit").Length(); n != 0 {
				t.Errorf("found %d Publisher credits beside the byline, want none", n)
			}
			twin, err := os.ReadFile(buildtest.StaticPath(out, "/bulletins/go-net-http-request-smuggling.md"))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(twin), "Author: "+bb.byline.name+" (house byline)\n") {
				t.Errorf("Markdown twin lacks the byline line:\n%s", twin)
			}
		})
	}
}

func TestBulletinByline_TheNewsArticleNamesTheBylineAsAnOrganizationAndHastCodeAsPublisher(t *testing.T) {
	for _, bb := range beatBylines {
		t.Run(bb.beat, func(t *testing.T) {
			out := buildtest.MustBuild(t, withBeatBylines(previewConfig()), beatBylinesTree(t, beatBulletin(bb)))
			doc := buildtest.Page(t, out, bulletinURL)
			news := buildtest.JSONLDOfType(t, doc, "NewsArticle")
			if news == nil {
				t.Fatal("no NewsArticle JSON-LD block")
			}

			url := "https://hastcode.test/authors/" + bb.byline.slug + "/"
			author, _ := news["author"].(map[string]any)
			if author["@type"] != "Organization" || author["name"] != bb.byline.name || author["url"] != url {
				t.Errorf("author = %#v, want Organization %s with url %s", author, bb.byline.name, url)
			}
			if publisher, _ := news["publisher"].(map[string]any); publisher["@type"] != "Organization" || publisher["name"] != "HastCode" {
				t.Errorf("publisher = %#v, want Organization HastCode", publisher)
			}
			if strings.Contains(doc.Find(`script[type="application/ld+json"]`).Text(), `"Person"`) {
				t.Error("the Bulletin's structured data names a Person; a House Byline is an Organization")
			}
		})
	}
}

// Each beat byline's page lists its live Bulletins only: like every other
// page it never links a draft, in a Preview either, and lists none while
// bulletins_enabled is off (ADR-0015). Its
// disclosure is the house-byline one, with no photo, personal link or
// Person. It says named Reviewers verify only while site.yaml lists one
// (ADR-0021); with none it says the one person behind HastCode verifies.
func TestBulletinByline_EachBylinesPageListsItsBulletinsAndSaysItIsAHouseName(t *testing.T) {
	live, liveCfg := liveBulletin()
	liveCfg.BulletinsEnabled = true
	previewOn := previewConfig()
	previewOn.BulletinsEnabled = true

	for _, bb := range beatBylines {
		for name, tc := range map[string]struct {
			cfg    builder.Config
			draft  bool
			listed bool
		}{
			"draft in a Preview, switch off": {previewConfig(), true, false},
			"draft in a Preview, switch on":  {previewOn, true, false},
			"draft in Production":            {buildtest.Config(), true, false},
			"live Bulletin":                  {liveCfg, false, true},
		} {
			b := beatBulletin(bb)
			if !tc.draft {
				b.Draft, b.Verified = live.Draft, live.Verified
			}
			for state, reviewers := range map[string][]builder.Reviewer{"no Reviewer": nil, "Reviewers configured": fixtureReviewers} {
				t.Run(bb.beat+"/"+name+", "+state, func(t *testing.T) {
					cfg := withBeatBylines(tc.cfg)
					cfg.Reviewers = reviewers
					requireBeatBylineProfile(t, cfg, bb, b, tc.listed, len(reviewers) > 0)
				})
			}
		}
	}
}

// requireBeatBylineProfile builds bb's byline profile with b under cfg and
// checks its listing (wantListed) and its disclosure, which names the
// Reviewers when reviewed and the one person behind HastCode otherwise.
func requireBeatBylineProfile(t *testing.T, cfg builder.Config, bb beatByline, b buildtest.Bulletin, wantListed, reviewed bool) {
	t.Helper()
	out, res := buildtest.Build(t, cfg, beatBylinesTree(t, b))
	if len(res.Errors) != 0 {
		t.Fatalf("build failed:\n%s", res)
	}
	file := "authors/" + bb.byline.slug + ".md"
	for _, rule := range []string{"house-byline", "ai-note"} {
		buildtest.RequireNoProblemRule(t, res, file, rule)
	}
	url := "/authors/" + bb.byline.slug + "/"
	doc := buildtest.Page(t, out, url)
	listed := doc.Find(`main .latest a[href="`+bulletinURL+`"]`).Length() == 1
	if listed != wantListed {
		t.Errorf("Bulletin listed on %s = %v, want %v", url, listed, wantListed)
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
	for _, want := range []string{"house byline", "not a real individual", who, bb.byline.area} {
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

package builder_test

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/PuerkitoBio/goquery"

	"hastcode.com/site/builder"
	"hastcode.com/site/internal/buildtest"
)

// Bulletins (ADR-0015): a short, dated report of one first-party document,
// built only as drafts until the Author turns site.yaml's bulletins_enabled
// on. buildtest.Config maps each beat to its House Byline, and
// ValidBulletin is a security Bulletin credited to Nadia Okafor;
// bulletin_byline_test.go covers every beat.

const (
	bulletinURL  = "/bulletins/go-net-http-request-smuggling/"
	bulletinFile = "bulletins/go-net-http-request-smuggling.md"
)

func previewConfig() builder.Config {
	cfg := buildtest.Config()
	cfg.Mode = builder.Preview
	return cfg
}

func bulletinTree() buildtest.Tree {
	return buildtest.NewTree().WithBulletin(buildtest.ValidBulletin())
}

func TestBulletin_DraftRendersInAPreviewWithTheThreeSections(t *testing.T) {
	out := buildtest.MustBuild(t, previewConfig(), bulletinTree())

	doc := buildtest.Page(t, out, bulletinURL)
	if got := doc.Find("article.h-entry h1.p-name").Text(); got != "Go 1.27.3 fixes request smuggling in net/http" {
		t.Errorf("h1 = %q, want the Bulletin title", got)
	}
	var headings []string
	doc.Find("article.h-entry .e-content h2").Each(func(_ int, h *goquery.Selection) { headings = append(headings, h.Text()) })
	if got, want := strings.Join(headings, " | "), "What changed | Who is affected and what to do | Why it matters"; got != want {
		t.Errorf("section headings = %q, want %q", got, want)
	}
	if got := doc.Find("article.h-entry .article-label").Text(); got != "Bulletin" {
		t.Errorf("article label = %q, want Bulletin", got)
	}
}

// The switch (spec "The switch"): site.yaml's bulletins_enabled, off by
// default. While off, a Production build fails on a non-draft Bulletin
// and nothing links to Bulletins; Previews render drafts either way.

// liveBulletin is ValidBulletin made live: not a draft, verified on its
// Publication Day, built with the clock later that day.
func liveBulletin() (buildtest.Bulletin, builder.Config) {
	b := buildtest.ValidBulletin()
	b.Draft = false
	b.Verified = "2026-11-24"
	cfg := buildtest.Config()
	cfg.Now = time.Date(2026, 11, 24, 12, 0, 0, 0, time.UTC)
	return b, cfg
}

// linksToBulletins lists every link on a written page (page: href) that
// points under /bulletins/.
func linksToBulletins(t *testing.T, out string) []string {
	t.Helper()
	var hits []string
	for _, u := range buildtest.URLPaths(t, out) {
		if !strings.HasSuffix(u, "/") {
			continue
		}
		buildtest.Page(t, out, u).Find("a[href]").Each(func(_ int, a *goquery.Selection) {
			if href := a.AttrOr("href", ""); strings.Contains(href, "/bulletins/") || strings.HasSuffix(href, "/bulletins") {
				hits = append(hits, u+": "+href)
			}
		})
	}
	return hits
}

// exceptBylinePages drops the hits on Author pages: in a Preview a byline's
// page lists its draft Bulletins, for the review (ticket 06).
func exceptBylinePages(hits []string) []string {
	return slices.DeleteFunc(hits, func(hit string) bool { return strings.HasPrefix(hit, "/authors/") })
}

// The switch parses from site.yaml and is off when absent. Its committed
// value is the Author's to change (ADR-0015), so no test asserts it;
// scripts/daily/docs_test.go checks site.yaml carries the key.
func TestBulletinsSwitch_DefaultsOffAndParsesFromSiteYAML(t *testing.T) {
	dir := t.TempDir()
	for yaml, want := range map[string]bool{
		"":                          false,
		"bulletins_enabled: true\n": true,
	} {
		path := filepath.Join(dir, "site.yaml")
		if err := os.WriteFile(path, []byte("site_url: https://hastcode.test\nverticals: [{slug: a, name: A, order: 1}]\n"+yaml), 0o644); err != nil {
			t.Fatal(err)
		}
		cfg, err := builder.LoadConfig(path)
		if err != nil {
			t.Fatal(err)
		}
		if cfg.BulletinsEnabled != want {
			t.Errorf("site.yaml with %q: BulletinsEnabled = %v, want %v", yaml, cfg.BulletinsEnabled, want)
		}
	}
}

func TestBulletinsSwitchOff_ProductionFailsOnANonDraftBulletin(t *testing.T) {
	b, cfg := liveBulletin()
	out, res := buildtest.Build(t, cfg, buildtest.NewTree().WithBulletin(b))

	buildtest.RequireErrorRule(t, res, bulletinFile, "bulletins-off", "bulletins_enabled")
	if buildtest.Exists(out, bulletinURL) {
		t.Errorf("%s was written while bulletins_enabled is off", bulletinURL)
	}
}

func TestBulletinsSwitchOff_ProductionPassesWithADraftAndNothingLinksToIt(t *testing.T) {
	out := buildtest.MustBuild(t, buildtest.Config(), buildtest.ValidTree().WithBulletin(buildtest.ValidBulletin()))

	if buildtest.Exists(out, bulletinURL) {
		t.Errorf("draft Bulletin %s was written in a production build", bulletinURL)
	}
	for _, needle := range []string{"/bulletins", "go-net-http-request-smuggling", "Go 1.27.3 fixes request smuggling"} {
		if hits := buildtest.FilesContaining(t, out, needle); len(hits) > 0 {
			t.Errorf("%q appears in production output: %v", needle, hits)
		}
	}
}

// Its byline's page lists the draft in a Preview, for the review (ticket
// 06); no other page links it.
func TestBulletinsSwitchOff_PreviewRendersTheDraftButNoPageLinksToIt(t *testing.T) {
	out := buildtest.MustBuild(t, previewConfig(), buildtest.ValidTree().WithBulletin(buildtest.ValidBulletin()))

	if !buildtest.Exists(out, bulletinURL) {
		t.Fatalf("draft Bulletin %s was not written in a Preview", bulletinURL)
	}
	if hits := exceptBylinePages(linksToBulletins(t, out)); len(hits) > 0 {
		t.Errorf("pages link to Bulletins while bulletins_enabled is off: %v", hits)
	}
}

func TestBulletinsSwitchOff_PreviewWarnsOnANonDraftBulletin(t *testing.T) {
	b, cfg := liveBulletin()
	cfg.Mode = builder.Preview
	out, res := buildtest.Build(t, cfg, buildtest.NewTree().WithBulletin(b))

	buildtest.RequireWarningRule(t, res, bulletinFile, "bulletins-off", "bulletins_enabled")
	if len(res.Errors) != 0 || !buildtest.Exists(out, bulletinURL) {
		t.Errorf("a Preview must still render the Bulletin; errors: %v", res.Errors)
	}
}

func TestBulletinsSwitchOn_AVerifiedBulletinRendersInProduction(t *testing.T) {
	b, cfg := liveBulletin()
	cfg.BulletinsEnabled = true
	out, res := buildtest.Build(t, cfg, buildtest.NewTree().WithBulletin(b))

	if len(res.Errors) != 0 {
		t.Fatalf("build failed:\n%s", res)
	}
	buildtest.RequireNoProblemRule(t, res, bulletinFile, "bulletins-off")
	doc := buildtest.Page(t, out, bulletinURL)
	if got := doc.Find("article.h-entry h1.p-name").Text(); got != "Go 1.27.3 fixes request smuggling in net/http" {
		t.Errorf("h1 = %q, want the Bulletin title", got)
	}
	if buildtest.JSONLDOfType(t, doc, "NewsArticle") == nil {
		t.Error("no NewsArticle JSON-LD in production")
	}
}

func TestBulletinsSwitchOn_AnUnverifiedBulletinStillFailsProduction(t *testing.T) {
	b, cfg := liveBulletin()
	b.Verified = ""
	cfg.BulletinsEnabled = true
	_, res := buildtest.Build(t, cfg, buildtest.NewTree().WithBulletin(b))

	buildtest.RequireErrorRule(t, res, bulletinFile, "unverified", "verified")
}

// newsWord is the label ADR-0015 keeps off the site: the section is
// "Bulletins". "NewsArticle" (structured data) and "newsletter" are other
// words.
var newsWord = regexp.MustCompile(`(?i)\bnews\b`)

func TestBulletins_NoPageSaysNews(t *testing.T) {
	b, cfg := liveBulletin()
	cfg.BulletinsEnabled = true
	preview := previewConfig()
	for name, build := range map[string]struct {
		cfg  builder.Config
		tree buildtest.Tree
	}{
		"preview, switch off, a draft": {preview, buildtest.ValidTree().WithBrief(buildtest.ValidBrief()).WithBulletin(buildtest.ValidBulletin())},
		"production, switch on":        {cfg, buildtest.ValidTree().WithBrief(buildtest.ValidBrief()).WithBulletin(b)},
	} {
		t.Run(name, func(t *testing.T) {
			out := buildtest.MustBuild(t, build.cfg, build.tree)
			if !buildtest.Exists(out, bulletinURL) {
				t.Fatalf("%s was not written", bulletinURL)
			}
			for _, u := range buildtest.URLPaths(t, out) {
				if !strings.HasSuffix(u, "/") && !strings.HasSuffix(u, ".md") {
					continue
				}
				var text string
				if strings.HasSuffix(u, ".md") {
					text = readStatic(t, out, u)
				} else {
					doc := buildtest.Page(t, out, u)
					doc.Find("script, style").Remove()
					text = doc.Find("title").Text() + " " + doc.Find("body").Text() + " " + doc.Find(`meta[name="description"]`).AttrOr("content", "")
				}
				if m := newsWord.FindString(text); m != "" {
					t.Errorf("%s says %q", u, m)
				}
			}
		})
	}
}

// A Bulletin is a Piece for the site-wide rules (spec "Content model"):
// unique slugs, internal links, the AI-note rule; the verified gate is
// above.

func TestBulletin_ShareNoSlugWithAnotherPiece(t *testing.T) {
	b := buildtest.ValidBulletin()
	b.Slug = "raft-leader-election"
	_, res := buildtest.Build(t, previewConfig(), buildtest.ValidTree().WithBulletin(b))

	buildtest.RequireErrorRule(t, res, "bulletins/raft-leader-election.md", "duplicate-slug", "explainers/distributed-systems/raft-leader-election.md")
	buildtest.RequireErrorRule(t, res, "explainers/distributed-systems/raft-leader-election.md", "duplicate-slug", "bulletins/raft-leader-election.md")
}

func TestBulletin_ABrokenInternalLinkFailsIt(t *testing.T) {
	b := buildtest.ValidBulletin()
	b.Body = strings.Replace(buildtest.ValidBulletinBody, "inside the first.",
		"inside the first. See [request routing](/apis-networking/no-such-explainer/).", 1)
	out, res := buildtest.Build(t, previewConfig(), buildtest.ValidTree().WithBulletin(b))

	buildtest.RequireErrorRule(t, res, bulletinFile, "broken-link", "/apis-networking/no-such-explainer/")
	if buildtest.Exists(out, bulletinURL) {
		t.Errorf("%s was written with a broken link", bulletinURL)
	}

	b.Body = strings.Replace(buildtest.ValidBulletinBody, "inside the first.",
		"inside the first. See [how Raft elects a leader](/distributed-systems/raft-leader-election/).", 1)
	b.Explainers = []string{"raft-leader-election"}
	out = buildtest.MustBuild(t, previewConfig(), buildtest.ValidTree().WithBulletin(b))
	if got := buildtest.Page(t, out, bulletinURL).Find(`.e-content a[href="/distributed-systems/raft-leader-election/"]`).Length(); got != 1 {
		t.Errorf("found %d links to the live Explainer, want 1", got)
	}
}

func TestBulletin_AnAINoteFailsIt(t *testing.T) {
	for name, wording := range map[string]string{
		"the note's wording": "Drafted with AI assistance and checked by the editor.",
		"about itself":       "This bulletin is AI-generated.",
	} {
		t.Run(name, func(t *testing.T) {
			b := buildtest.ValidBulletin()
			b.Body = buildtest.ValidBulletinBody + "\n" + wording + "\n"
			_, res := buildtest.Build(t, previewConfig(), buildtest.NewTree().WithBulletin(b))
			buildtest.RequireErrorRule(t, res, bulletinFile, "ai-note", "body")
		})
	}
	b := buildtest.ValidBulletin()
	b.HeroAlt = "Generated with Claude."
	b.Hero = "card.png"
	b.HeroImage = buildtest.HeroPNG(1600, 900)
	_, res := buildtest.Build(t, previewConfig(), buildtest.NewTree().WithBulletin(b))
	buildtest.RequireErrorRule(t, res, bulletinFile, "ai-note", "hero_alt")
}

func TestBulletin_ShowsItsDateAndTimeInIndiaTime(t *testing.T) {
	for _, tc := range []struct{ published, shown string }{
		{"2026-11-24T09:30:00+05:30", "24 November 2026, 09:30 IST"},
		// Any offset reads in India time: 20:15 UTC is 01:45 the next day.
		{"2026-11-23T20:15:00Z", "24 November 2026, 01:45 IST"},
	} {
		b := buildtest.ValidBulletin()
		b.Published = tc.published
		out := buildtest.MustBuild(t, previewConfig(), buildtest.NewTree().WithBulletin(b))

		when := buildtest.Page(t, out, bulletinURL).Find("article.h-entry time.dt-published")
		if got := when.Text(); got != tc.shown {
			t.Errorf("published %s shows %q, want %q", tc.published, got, tc.shown)
		}
		if got := when.AttrOr("datetime", ""); got != tc.published {
			t.Errorf("published %s: datetime = %q, want the frontmatter instant as written", tc.published, got)
		}
	}
}

// A Bulletin is never credited to the Publisher (GLOSSARY): its page shows
// its beat's House Byline and no Publisher credit.
func TestBulletin_IsCreditedToItsBeatsBylineNeverThePublisher(t *testing.T) {
	out := buildtest.MustBuild(t, previewConfig(), bulletinTree())
	doc := buildtest.Page(t, out, bulletinURL)

	byline := doc.Find("article.h-entry .byline a.p-author")
	if byline.Length() != 1 || byline.Text() != "Nadia Okafor" || byline.AttrOr("href", "") != "/authors/nadia-okafor/" {
		t.Errorf("byline = %d links, text %q, href %q; want one link to /authors/nadia-okafor/ named Nadia Okafor",
			byline.Length(), byline.Text(), byline.AttrOr("href", ""))
	}
	if n := doc.Find("article.h-entry .credit").Length(); n != 0 {
		t.Errorf("found %d Publisher credits; a Bulletin is credited to its beat's byline", n)
	}
	if n := doc.Find(`article.h-entry header a[href="/about/"]`).Length(); n != 0 {
		t.Errorf("the Bulletin's header links the About page %d times as its credit, want none", n)
	}
}

func TestBulletinJSONLD_NewsArticleByTheBylineOrganizationPublishedByHastCode(t *testing.T) {
	out := buildtest.MustBuild(t, previewConfig(), bulletinTree())
	doc := buildtest.Page(t, out, bulletinURL)
	news := buildtest.JSONLDOfType(t, doc, "NewsArticle")
	if news == nil {
		t.Fatal("no NewsArticle JSON-LD block")
	}

	for key, want := range map[string]string{
		"headline":      "Go 1.27.3 fixes request smuggling in net/http",
		"datePublished": "2026-11-24T09:30:00+05:30",
		"dateModified":  "2026-11-24T09:30:00+05:30",
	} {
		if got := news[key]; got != want {
			t.Errorf("NewsArticle %s = %#v, want %q", key, got, want)
		}
	}
	author, _ := news["author"].(map[string]any)
	if author["@type"] != "Organization" || author["name"] != "Nadia Okafor" || author["url"] != "https://hastcode.test/authors/nadia-okafor/" {
		t.Errorf("author = %#v, want Organization Nadia Okafor with url https://hastcode.test/authors/nadia-okafor/", author)
	}
	publisher, _ := news["publisher"].(map[string]any)
	if publisher["@type"] != "Organization" || publisher["name"] != "HastCode" {
		t.Errorf("publisher = %#v, want Organization HastCode", publisher)
	}
	if page, _ := news["mainEntityOfPage"].(map[string]any); page["@id"] != "https://hastcode.test"+bulletinURL {
		t.Errorf("mainEntityOfPage = %#v, want @id https://hastcode.test%s", page, bulletinURL)
	}
	if buildtest.JSONLDOfType(t, doc, "Article") != nil {
		t.Error("a Bulletin carries an Article block; it must be a NewsArticle only")
	}
	if buildtest.JSONLDOfType(t, doc, "Person") != nil || strings.Contains(doc.Find(`script[type="application/ld+json"]`).Text(), `"Person"`) {
		t.Error("a Bulletin's structured data names a Person; its House Byline is an Organization")
	}
}

func TestBulletin_BreadcrumbRunsHomeThenTheBulletin(t *testing.T) {
	out := buildtest.MustBuild(t, previewConfig(), bulletinTree())
	doc := buildtest.Page(t, out, bulletinURL)

	var visible []string
	doc.Find("nav.breadcrumbs li").Each(func(_ int, li *goquery.Selection) { visible = append(visible, li.Text()) })
	if got := strings.Join(visible, " > "); got != "Home > Go 1.27.3 fixes request smuggling in net/http" {
		t.Errorf("visible breadcrumb = %q", got)
	}
	list := buildtest.JSONLDOfType(t, doc, "BreadcrumbList")
	items, _ := list["itemListElement"].([]any)
	want := []string{"https://hastcode.test/", "https://hastcode.test" + bulletinURL}
	if len(items) != len(want) {
		t.Fatalf("BreadcrumbList has %d items, want %d", len(items), len(want))
	}
	for i, w := range want {
		if item, _ := items[i].(map[string]any); item["item"] != w {
			t.Errorf("BreadcrumbList item %d = %#v, want %s", i, item, w)
		}
	}
}

func TestBulletin_WithoutAHeroGetsTheTitleCard(t *testing.T) {
	cfg := previewConfig()
	cfg.CacheDir = t.TempDir()
	out := buildtest.MustBuild(t, cfg, bulletinTree())
	doc := buildtest.Page(t, out, bulletinURL)

	img := doc.Find("article.h-entry picture img")
	if got := img.AttrOr("alt", ""); got != "Go 1.27.3 fixes request smuggling in net/http" {
		t.Errorf("hero alt = %q, want the title", got)
	}
	if src := img.AttrOr("src", ""); !strings.Contains(src, "go-net-http-request-smuggling-card-") {
		t.Errorf("hero src = %q, want a variant of the drawn card", src)
	}
	card := buildtest.DecodeImage(t, out, "/"+strings.TrimPrefix(doc.Find(`meta[property="og:image"]`).AttrOr("content", ""), "https://hastcode.test/"))
	if card.Width != 1200 || card.Height != 630 {
		t.Errorf("og:image is %dx%d, want the card's 1200x630 crop", card.Width, card.Height)
	}
	if _, err := os.Stat(buildtest.HeroCardFile(cfg.CacheDir, bulletinFile)); err != nil {
		t.Errorf("no drawn card under the build cache for %s: %v", bulletinFile, err)
	}
}

func TestBulletin_HasAMarkdownTwin(t *testing.T) {
	out := buildtest.MustBuild(t, previewConfig(), bulletinTree())

	twin := readStatic(t, out, "/bulletins/go-net-http-request-smuggling.md")
	for _, want := range []string{
		"# Go 1.27.3 fixes request smuggling in net/http\n",
		"Canonical: https://hastcode.test" + bulletinURL + "\n",
		"Kind: Bulletin\n",
		"Published: 2026-11-24\n",
		"Author: Nadia Okafor (house byline)\n",
		"Source: https://go.dev/doc/devel/release#go1.27.3\n",
		"## Who is affected and what to do\n",
	} {
		if !strings.Contains(twin, want) {
			t.Errorf("twin lacks %q:\n%s", want, twin)
		}
	}
	link := buildtest.Page(t, out, bulletinURL).Find(`link[rel="alternate"][type="text/markdown"]`)
	if got := link.AttrOr("href", ""); got != "https://hastcode.test/bulletins/go-net-http-request-smuggling.md" {
		t.Errorf("page's twin link = %q", got)
	}
}

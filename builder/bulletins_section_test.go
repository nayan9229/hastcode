package builder_test

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"

	"hastcode.com/site/builder"
	"hastcode.com/site/internal/buildtest"
)

// The Bulletins section (spec "Pages", "The switch"): with the switch on
// and at least one live Bulletin, Readers and crawlers find Bulletins
// through the index /bulletins/, a "Bulletins" menu link, a feed, the
// sitemaps, the IndexNow and WebSub artefacts and search. With the switch
// off, or only drafts, none of these exist and no page links to them.

const (
	bulletinsIndex = "/bulletins/"
	// The section fixture's two other live Bulletins: one the day before
	// ValidBulletin (inside the two-day window at the build clock), one
	// four days before (outside it).
	chromeBulletinURL = "/bulletins/chrome-fixes-v8-type-confusion/"
	k8sBulletinURL    = "/bulletins/kubernetes-ends-v1-31-support/"
)

// sectionBulletins are three live Bulletins on three Publication Days,
// newest first, and a config that builds them: switch on, clock
// 2026-11-24 12:00 UTC (17:30 in India).
func sectionBulletins() ([]buildtest.Bulletin, builder.Config) {
	newest, cfg := liveBulletin()
	cfg.BulletinsEnabled = true

	chrome := buildtest.ValidBulletin()
	chrome.Slug = "chrome-fixes-v8-type-confusion"
	chrome.Title = "Chrome 143 fixes an exploited V8 type confusion"
	chrome.Description = "Chrome 143.0.7499.61 fixes CVE-2026-13021, exploited in the wild. Update every desktop browser."
	chrome.Tags = []string{"os-browsers-and-runtimes", "chrome"}
	chrome.Author = "kenji-hallberg"
	chrome.Published = "2026-11-23T10:00:00+05:30"
	chrome.LeadPublished = "2026-11-22T21:00:00Z"
	chrome.SourceURL = "https://chromereleases.googleblog.com/2026/11/stable-channel-update-for-desktop.html"
	chrome.Draft, chrome.Verified = false, "2026-11-23"

	k8s := buildtest.ValidBulletin()
	k8s.Slug = "kubernetes-ends-v1-31-support"
	k8s.Title = "Kubernetes 1.31 reaches end of life"
	k8s.Description = "Kubernetes 1.31 gets no more patches after 20 November 2026. Upgrade clusters to 1.32 or later."
	k8s.Tags = []string{"cloud-and-developer-tools", "kubernetes"}
	k8s.Author = "tomas-eklund"
	k8s.Published = "2026-11-20T10:00:00+05:30"
	k8s.LeadPublished = "2026-11-19T18:00:00Z"
	k8s.SourceURL = "https://kubernetes.io/releases/"
	k8s.Draft, k8s.Verified = false, "2026-11-20"

	return []buildtest.Bulletin{newest, chrome, k8s}, cfg
}

// sectionTree is ValidTree with a Brief and the section's live Bulletins.
func sectionTree(bs []buildtest.Bulletin) buildtest.Tree {
	tree := buildtest.ValidTree().WithBrief(buildtest.ValidBrief())
	for _, b := range bs {
		tree.WithBulletin(b)
	}
	return tree
}

// bulletinListing lists the Bulletin URLs an index page links, in order.
func bulletinListing(doc *goquery.Document) []string {
	var urls []string
	doc.Find(".bulletin-list .h-entry a.u-url").Each(func(_ int, a *goquery.Selection) {
		urls = append(urls, a.AttrOr("href", ""))
	})
	return urls
}

func TestBulletinsIndex_ListsEveryLiveBulletinNewestFirst(t *testing.T) {
	bs, cfg := sectionBulletins()
	out := buildtest.MustBuild(t, cfg, sectionTree(bs))

	doc := buildtest.Page(t, out, bulletinsIndex)
	want := []string{bulletinURL, chromeBulletinURL, k8sBulletinURL}
	if got := bulletinListing(doc); strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("index lists %v, want newest first %v", got, want)
	}
	if got := doc.Find("main h1").Text(); got != "Bulletins" {
		t.Errorf("h1 = %q, want Bulletins", got)
	}
	item := doc.Find(".bulletin-list .h-entry").First()
	if got := strings.TrimSpace(item.Find(".p-name").Text()); got != "Go 1.27.3 fixes request smuggling in net/http" {
		t.Errorf("first item title = %q", got)
	}
	if got := item.Find(".p-summary").Text(); !strings.HasPrefix(got, "Go 1.27.3 and 1.26.9 fix") {
		t.Errorf("first item description = %q", got)
	}
	if got := item.Find("time.dt-published").AttrOr("datetime", ""); got != "2026-11-24T09:30:00+05:30" {
		t.Errorf("first item date = %q", got)
	}
}

func TestBulletinsIndex_PagesTwentyAtATime(t *testing.T) {
	_, cfg := sectionBulletins()
	tree := buildtest.ValidTree()
	for d := 1; d <= 21; d++ {
		b := buildtest.ValidBulletin()
		b.Slug = fmt.Sprintf("bulletin-day-%02d", d)
		b.Title = fmt.Sprintf("Bulletin of %d November", d)
		b.Published = fmt.Sprintf("2026-11-%02dT10:00:00+05:30", d)
		b.LeadPublished = fmt.Sprintf("2026-11-%02dT08:00:00+05:30", d)
		b.Draft, b.Verified = false, fmt.Sprintf("2026-11-%02d", d)
		tree.WithBulletin(b)
	}
	out := buildtest.MustBuild(t, cfg, tree)

	first := bulletinListing(buildtest.Page(t, out, bulletinsIndex))
	second := buildtest.Page(t, out, "/bulletins/page/2/")
	if len(first) != 20 || first[0] != "/bulletins/bulletin-day-21/" || first[19] != "/bulletins/bulletin-day-02/" {
		t.Errorf("page 1 = %v, want day 21 down to day 2", first)
	}
	if got := bulletinListing(second); strings.Join(got, " ") != "/bulletins/bulletin-day-01/" {
		t.Errorf("page 2 = %v, want only day 1", got)
	}
	if got := second.Find("main h1").Text(); got != "Bulletins, page 2" {
		t.Errorf("page 2 h1 = %q", got)
	}
	if got := second.Find(`a[rel="prev"]`).AttrOr("href", ""); got != bulletinsIndex {
		t.Errorf("page 2 rel=prev = %q, want %s", got, bulletinsIndex)
	}
}

func TestBulletinsMenu_EveryPageLinksTheSectionNamedBulletins(t *testing.T) {
	bs, cfg := sectionBulletins()
	out := buildtest.MustBuild(t, cfg, sectionTree(bs))

	for _, u := range htmlPages(t, out) {
		var nav []string
		buildtest.Page(t, out, u).Find(`header nav.site-nav a`).Each(func(_ int, a *goquery.Selection) {
			nav = append(nav, a.Text()+" "+a.AttrOr("href", ""))
		})
		if got, want := strings.Join(nav, ", "), "Briefs /briefs/, Bulletins /bulletins/, Search /search/, Newsletter /newsletter/"; got != want {
			t.Errorf("%s menu = %q, want %q", u, got, want)
		}
	}
}

// The menu link is on every page, and the largest live page had 385 bytes
// under the 52 KB html-size gate when it was added (2026-11-24; README
// "Feeds, sitemaps, robots and IndexNow"), so it may cost a page no more
// than the link itself.
func TestBulletinsMenu_CostsAPageAtMost40Bytes(t *testing.T) {
	bs, on := sectionBulletins()
	off := on
	off.BulletinsEnabled = false
	var drafts []buildtest.Bulletin
	for _, b := range bs {
		b.Draft, b.Verified = true, ""
		drafts = append(drafts, b)
	}
	without := buildtest.ContentSize(t, buildtest.MustBuild(t, off, sectionTree(drafts)), explainerPath)
	with := buildtest.ContentSize(t, buildtest.MustBuild(t, on, sectionTree(bs)), explainerPath)

	if cost := with - without; cost <= 0 || cost > 40 {
		t.Errorf("the Bulletins menu link adds %d bytes to %s, want 1 to 40", cost, explainerPath)
	}
}

func TestBulletinsBreadcrumb_RunsHomeBulletinsThenTheBulletin(t *testing.T) {
	bs, cfg := sectionBulletins()
	out := buildtest.MustBuild(t, cfg, sectionTree(bs))

	for urlPath, want := range map[string][]string{
		bulletinsIndex: {"Home", "Bulletins"},
		bulletinURL:    {"Home", "Bulletins", "Go 1.27.3 fixes request smuggling in net/http"},
	} {
		doc := buildtest.Page(t, out, urlPath)
		var visible []string
		doc.Find("nav.breadcrumbs li").Each(func(_ int, li *goquery.Selection) { visible = append(visible, li.Text()) })
		if got := strings.Join(visible, " > "); got != strings.Join(want, " > ") {
			t.Errorf("%s visible breadcrumb = %q, want %q", urlPath, got, strings.Join(want, " > "))
		}
		if href := doc.Find(`nav.breadcrumbs a[href="/bulletins/"]`).Text(); urlPath == bulletinURL && href != "Bulletins" {
			t.Errorf("%s breadcrumb does not link Bulletins to /bulletins/", urlPath)
		}
		items, _ := buildtest.JSONLDOfType(t, doc, "BreadcrumbList")["itemListElement"].([]any)
		if len(items) != len(want) {
			t.Fatalf("%s BreadcrumbList has %d items, want %d", urlPath, len(items), len(want))
		}
		if item, _ := items[1].(map[string]any); item["item"] != siteURL+bulletinsIndex || item["name"] != "Bulletins" {
			t.Errorf("%s BreadcrumbList item 2 = %#v, want Bulletins at %s%s", urlPath, item, siteURL, bulletinsIndex)
		}
	}
}

func TestBulletinsFeed_CarriesEveryLiveBulletinInFullAndTheSiteFeedToo(t *testing.T) {
	bs, cfg := sectionBulletins()
	out := buildtest.MustBuild(t, cfg, sectionTree(bs))

	f := readFeed(t, out, "/bulletins/feed.xml")
	want := []string{siteURL + bulletinURL, siteURL + chromeBulletinURL, siteURL + k8sBulletinURL}
	if got := itemLinks(f); strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("Bulletins feed items = %v, want newest first %v", got, want)
	}
	link, self := f.link()
	if f.Channel.Title != "HastCode: Bulletins" || link != siteURL+bulletinsIndex || self != siteURL+"/bulletins/feed.xml" {
		t.Errorf("channel title/link/self = %q / %q / %q", f.Channel.Title, link, self)
	}
	if f.hub() != webSubHub {
		t.Errorf("Bulletins feed hub = %q, want %q", f.hub(), webSubHub)
	}
	first := f.Channel.Items[0]
	if first.Title != "Go 1.27.3 fixes request smuggling in net/http" || first.PubDate != "Tue, 24 Nov 2026 09:30:00 +0530" {
		t.Errorf("first item title/pubDate = %q / %q", first.Title, first.PubDate)
	}
	for _, s := range []string{"What changed", "Who is affected and what to do", "Why it matters", "rebuild and redeploy each binary"} {
		if !strings.Contains(first.Content, s) {
			t.Errorf("first item content:encoded lacks %q:\n%s", s, first.Content)
		}
	}
	raw := readStatic(t, out, "/bulletins/feed.xml")
	// Each item is credited to its beat's House Byline, never the Publisher.
	for _, byline := range []string{"Nadia Okafor", "Kenji Hallberg", "Tomas Eklund"} {
		if !strings.Contains(raw, "<dc:creator>"+byline+"</dc:creator>") {
			t.Errorf("Bulletins feed credits no item to %s:\n%.1200s", byline, raw)
		}
	}
	if strings.Contains(raw, "<dc:creator>HastCode</dc:creator>") || !strings.Contains(raw, "<category>Bulletins</category>") {
		t.Errorf("Bulletins feed items are credited to HastCode, or not in category Bulletins:\n%.1200s", raw)
	}

	site := itemLinks(readFeed(t, out, "/feed.xml"))
	for _, u := range append(want, siteURL+"/briefs/etcd-raft-rewrite/") {
		if !slices.Contains(site, u) {
			t.Errorf("site feed lacks %s; items %v", u, site)
		}
	}
	if site[0] != siteURL+bulletinURL {
		t.Errorf("site feed starts with %s, want the newest Piece, %s", site[0], bulletinURL)
	}
	for _, u := range itemLinks(readFeed(t, out, "/briefs/feed.xml")) {
		if strings.Contains(u, "/bulletins/") {
			t.Errorf("Briefs feed lists a Bulletin: %s", u)
		}
	}

	// The index advertises the feed after the site feed, under its title.
	if got := feedLinks(buildtest.Page(t, out, bulletinsIndex)); len(got) != 2 || got[0] != siteFeedLink || got[1] != (feedLink{href: "/bulletins/feed.xml", title: "HastCode: Bulletins"}) {
		t.Errorf("/bulletins/ head feed links = %+v", got)
	}
}

func TestBulletinsNewsSitemap_HoldsOnlyBulletinsUnderTwoDaysOldBesideBriefs(t *testing.T) {
	bs, cfg := sectionBulletins()
	fresh := buildtest.ValidBrief()
	fresh.Slug, fresh.Title = "etcd-raft-follow-up", "etcd backports the Raft rewrite"
	fresh.Published, fresh.Verified = "2026-11-23T12:00:00Z", "2026-11-23"
	out := buildtest.MustBuild(t, cfg, sectionTree(bs).WithBrief(fresh))

	sm := readSitemap(t, out, "/news-sitemap.xml")
	// The build clock is 2026-11-24 12:00 UTC: ValidBulletin is 8 h old,
	// the Chrome Bulletin 31 h 30 m; the Kubernetes one (four days) and
	// ValidBrief (October) are out.
	want := []string{siteURL + bulletinURL, siteURL + "/briefs/etcd-raft-follow-up/", siteURL + chromeBulletinURL}
	if got := sm.locs(); strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("news sitemap locs = %v, want newest first %v", got, want)
	}
	n := sm.URLs[0].News
	if n == nil || n.Name != "HastCode" || n.Language != "en" || n.PublicationDate != "2026-11-24T09:30:00+05:30" || n.Title != "Go 1.27.3 fixes request smuggling in net/http" {
		t.Errorf("Bulletin news:news = %+v", n)
	}
}

func TestBulletinsSitemaps_ListTheIndexAndEveryLiveBulletin(t *testing.T) {
	bs, cfg := sectionBulletins()
	out := buildtest.MustBuild(t, cfg, sectionTree(bs))

	sm := readSitemap(t, out, "/sitemap.xml")
	for loc, lastmod := range map[string]string{
		// A Bulletin is never revised in place; the index changes with
		// its newest Bulletin.
		bulletinURL:       "2026-11-24T09:30:00+05:30",
		chromeBulletinURL: "2026-11-23T10:00:00+05:30",
		k8sBulletinURL:    "2026-11-20T10:00:00+05:30",
		bulletinsIndex:    "2026-11-24T09:30:00+05:30",
	} {
		if got := sm.lastmod(siteURL + loc); got != lastmod {
			t.Errorf("sitemap.xml lastmod of %s = %q, want %q (listed: %v)", loc, got, lastmod, slices.Contains(sm.locs(), siteURL+loc))
		}
	}

	md := readStatic(t, out, "/sitemap.md")
	want := "\n## Bulletins\n\n" +
		"- [Go 1.27.3 fixes request smuggling in net/http](https://hastcode.test/bulletins/go-net-http-request-smuggling.md) · Bulletin · 2026-11-24\n" +
		"- [Chrome 143 fixes an exploited V8 type confusion](https://hastcode.test/bulletins/chrome-fixes-v8-type-confusion.md) · Bulletin · 2026-11-23\n" +
		"- [Kubernetes 1.31 reaches end of life](https://hastcode.test/bulletins/kubernetes-ends-v1-31-support.md) · Bulletin · 2026-11-20\n"
	if !strings.Contains(md, want) {
		t.Errorf("sitemap.md lacks the Bulletins section %q:\n%s", want, md)
	}
	if strings.Index(md, "## Briefs") > strings.Index(md, "## Bulletins") {
		t.Errorf("sitemap.md lists Bulletins before Briefs:\n%s", md)
	}
}

func TestBulletinsIndexNowAndWebSub_ListTheSectionOnItsFirstBuild(t *testing.T) {
	bs, cfg := sectionBulletins()
	cfg.IndexNowKey = indexNowKey
	cfg.CacheDir = t.TempDir()

	// Before: the switch is off, the Bulletins drafts.
	before := cfg
	before.BulletinsEnabled = false
	var drafts []buildtest.Bulletin
	for _, b := range bs {
		b.Draft, b.Verified = true, ""
		drafts = append(drafts, b)
	}
	buildtest.MustBuild(t, before, sectionTree(drafts))

	// After: the switch is on and the Bulletins are live.
	out := buildtest.MustBuild(t, cfg, sectionTree(bs))
	body, ok := readIndexNow(t, out)
	if !ok {
		t.Fatal("no IndexNow artefact although the section is new")
	}
	for _, u := range []string{bulletinsIndex, bulletinURL, chromeBulletinURL, k8sBulletinURL} {
		if !slices.Contains(body.URLList, siteURL+u) {
			t.Errorf("IndexNow urlList lacks %s: %v", u, body.URLList)
		}
	}
	web, ok := readWebSub(t, out)
	if !ok {
		t.Fatal("no WebSub artefact although feeds changed")
	}
	for _, topic := range []string{siteURL + "/feed.xml", siteURL + "/bulletins/feed.xml"} {
		if !slices.Contains(web.Topics, topic) {
			t.Errorf("WebSub topics lack %s: %v", topic, web.Topics)
		}
	}
}

func TestBulletinsSearch_IndexesEveryLiveBulletinWithoutItsSourceLine(t *testing.T) {
	bs, cfg := sectionBulletins()
	out := buildtest.MustBuild(t, cfg, sectionTree(bs))
	index := buildtest.SearchIndex(t, out)

	for _, u := range []string{bulletinURL, chromeBulletinURL, k8sBulletinURL} {
		if _, ok := index[u]; !ok {
			t.Errorf("%s not in the search index; indexed: %v", u, keys(index))
		}
	}
	text := index[bulletinURL]
	for _, want := range []string{"Go 1.27.3 fixes request smuggling in net/http", "rebuild and redeploy each binary"} {
		if !strings.Contains(text, want) {
			t.Errorf("indexed Bulletin text lacks %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "Source: go.dev") {
		t.Errorf("indexed Bulletin text holds its source line:\n%s", text)
	}
	if _, ok := index[bulletinsIndex]; ok {
		t.Error("the Bulletins index is in the search index; listings stay out")
	}

	// Without JavaScript the search page links the section for browsing.
	if buildtest.Page(t, out, searchPath).Find(`main a[href="/bulletins/"]`).Not("nav a").Length() == 0 {
		t.Error("search page does not link /bulletins/ for browsing")
	}
}

func TestBulletinsAgentSurface_LlmsTxtNamesTheSectionAndItsFeed(t *testing.T) {
	bs, cfg := sectionBulletins()
	out := buildtest.MustBuild(t, cfg, sectionTree(bs))

	llms := readStatic(t, out, "/llms.txt")
	for _, want := range []string{
		"\n## Bulletins\n\n- [Bulletins](https://hastcode.test/bulletins/): ",
		"- [RSS, Bulletins](https://hastcode.test/bulletins/feed.xml)\n",
	} {
		if !strings.Contains(llms, want) {
			t.Errorf("llms.txt lacks %q:\n%s", want, llms)
		}
	}
	if strings.Contains(llms, "go-net-http-request-smuggling") {
		t.Error("llms.txt lists a Bulletin; it leaves enumeration to sitemap.md")
	}
}

// ADR-0015: the section is "Bulletins" and the word "News" is not used on
// the site. TestBulletins_NoPageSaysNews reads every page and twin; this
// reads what Agents and feed readers get.
func TestBulletins_NoFeedOrAgentFileSaysNews(t *testing.T) {
	bs, cfg := sectionBulletins()
	out := buildtest.MustBuild(t, cfg, sectionTree(bs))

	for _, f := range []string{"/llms.txt", "/sitemap.md", "/feed.xml", "/bulletins/feed.xml"} {
		if m := newsWord.FindString(readStatic(t, out, f)); m != "" {
			t.Errorf("%s says %q", f, m)
		}
	}
}

// With the switch off, or on with only drafts, the section does not exist
// in either mode: a Preview still renders each draft at its own URL for
// review, but no index, menu link, feed, sitemap, IndexNow or WebSub
// entry, or search result leads to it (only its byline's page lists it,
// in a Preview), and the link gate passes.
func TestBulletinsSection_AbsentWhileTheSwitchIsOffOrOnlyDraftsExist(t *testing.T) {
	bs, _ := sectionBulletins()
	var drafts []buildtest.Bulletin
	for _, b := range bs {
		b.Draft, b.Verified = true, ""
		drafts = append(drafts, b)
	}
	for _, tc := range []struct {
		name    string
		mode    builder.Mode
		enabled bool
	}{
		{"production, switch off", builder.Production, false},
		{"production, switch on, only drafts", builder.Production, true},
		{"preview, switch off", builder.Preview, false},
		{"preview, switch on, only drafts", builder.Preview, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, cfg := sectionBulletins()
			cfg.Mode, cfg.BulletinsEnabled = tc.mode, tc.enabled
			cfg.IndexNowKey, cfg.CacheDir = indexNowKey, t.TempDir()
			out := buildtest.MustBuild(t, cfg, sectionTree(drafts))

			if rendered := buildtest.Exists(out, bulletinURL); rendered != (tc.mode == builder.Preview) {
				t.Errorf("draft page written = %v; a Preview renders drafts, production never", rendered)
			}
			for _, u := range []string{bulletinsIndex, "/bulletins/feed.xml"} {
				if buildtest.Exists(out, u) {
					t.Errorf("%s was written", u)
				}
			}
			hits := linksToBulletins(t, out)
			if tc.mode == builder.Preview {
				hits = exceptBylinePages(hits)
			}
			if len(hits) > 0 {
				t.Errorf("pages link to Bulletins: %v", hits)
			}
			for _, u := range htmlPages(t, out) {
				if strings.HasPrefix(u, "/bulletins/") {
					continue // the draft itself, in a Preview
				}
				if tc.mode == builder.Preview && strings.HasPrefix(u, "/authors/") {
					continue // a byline's page lists its drafts in a Preview
				}
				if strings.Contains(readStatic(t, out, u), "/bulletins") {
					t.Errorf("%s mentions /bulletins", u)
				}
			}
			for _, f := range []string{"/feed.xml", "/sitemap.xml", "/news-sitemap.xml", "/sitemap.md", "/llms.txt"} {
				if strings.Contains(readStatic(t, out, f), "/bulletins") {
					t.Errorf("%s mentions /bulletins", f)
				}
			}
			for _, artefact := range []string{"indexnow.json", "websub.json"} {
				if data, err := os.ReadFile(filepath.Join(out, artefact)); err == nil && strings.Contains(string(data), "/bulletins") {
					t.Errorf("%s lists Bulletins:\n%s", artefact, data)
				}
			}
			for u := range buildtest.SearchIndex(t, out) {
				if strings.HasPrefix(u, "/bulletins/") {
					t.Errorf("search index holds %s", u)
				}
			}
		})
	}
}

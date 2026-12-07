package builder_test

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"hastcode.com/site/internal/buildtest"
)

// /newsletter/ (spec "Newsletter page", user stories 11-14 and 17): a page a
// Reader can subscribe from without finishing a Piece.

const newsletterURL = "/newsletter/"

// roundup returns a Brief tagged `roundup` (the Friday roundup, the
// newsletter issue) published at the given time.
func roundup(slug, title, published string) buildtest.Brief {
	b := buildtest.ValidBrief()
	b.Slug, b.Title, b.Published = slug, title, published
	b.Hero = slug + ".png"
	b.Tags = []string{"open-source", "roundup"}
	return b
}

func TestNewsletterPage_FormPostsToSubscribeWithTheNewsletterPageAsSource(t *testing.T) {
	out := buildtest.MustBuild(t, buildtest.Config(), buildtest.ValidTree())
	doc := buildtest.Page(t, out, newsletterURL)

	forms := doc.Find("main form.newsletter-form")
	if forms.Length() != 1 {
		t.Fatalf("found %d newsletter forms in main, want 1", forms.Length())
	}
	if got := forms.AttrOr("action", ""); got != "/api/subscribe" {
		t.Errorf("form action = %q, want /api/subscribe", got)
	}
	if got := forms.Find(`input[type="hidden"][name="source"]`).AttrOr("value", ""); got != newsletterURL {
		t.Errorf("hidden source = %q, want %q", got, newsletterURL)
	}
	if got := doc.Find("main h1").Text(); !strings.Contains(got, "newsletter") {
		t.Errorf("h1 = %q, want it to name the newsletter", got)
	}
}

func TestNewsletterPage_LinksTheMostRecentRoundupAsASample(t *testing.T) {
	older := roundup("trending-repositories-2026-10-16", "Four repositories worth a look", "2026-10-16T09:00:00Z")
	newer := roundup("trending-repositories-2026-10-23", "Five repositories worth a look", "2026-10-23T09:00:00Z")
	notRoundup := buildtest.ValidBrief()
	notRoundup.Published = "2026-10-24T09:00:00Z"
	tree := buildtest.ValidTree().WithBrief(older).WithBrief(newer).WithBrief(notRoundup)

	doc := buildtest.Page(t, buildtest.MustBuild(t, buildtest.Config(), tree), newsletterURL)

	sample := doc.Find(`main a[href="/briefs/trending-repositories-2026-10-23/"]`)
	if sample.Length() != 1 || strings.TrimSpace(sample.Text()) != "Five repositories worth a look" {
		t.Errorf("sample link = %d links, text %q; want the newest roundup by its title", sample.Length(), sample.Text())
	}
	for _, other := range []string{"/briefs/trending-repositories-2026-10-16/", "/briefs/etcd-raft-rewrite/"} {
		if doc.Find(`main a[href="`+other+`"]`).Length() != 0 {
			t.Errorf("page links %s; want only the newest roundup", other)
		}
	}
}

func TestNewsletterPage_WithNoRoundupBuildsAndOmitsTheSample(t *testing.T) {
	tree := buildtest.ValidTree().WithBrief(buildtest.ValidBrief())

	doc := buildtest.Page(t, buildtest.MustBuild(t, buildtest.Config(), tree), newsletterURL)

	if n := doc.Find(`main a[href^="/briefs/"]`).Length(); n != 0 {
		t.Errorf("page links %d Briefs with no roundup published, want none", n)
	}
	if doc.Find("main form.newsletter-form").Length() != 1 {
		t.Errorf("no signup form")
	}
}

func TestNewsletterPage_PromisesNoFrequency(t *testing.T) {
	tree := buildtest.ValidTree().WithBrief(roundup("trending-repositories-2026-10-23", "Five repositories worth a look", "2026-10-23T09:00:00Z"))
	doc := buildtest.Page(t, buildtest.MustBuild(t, buildtest.Config(), tree), newsletterURL)

	text := strings.ToLower(doc.Find("main").Text())
	if w := regexp.MustCompile(`\b(weekly|daily|every)\b`).FindString(text); w != "" {
		t.Errorf("page says %q; it must promise no frequency:\n%s", w, text)
	}
}

func TestNewsletterPage_SponsorLineLinksContact(t *testing.T) {
	doc := buildtest.Page(t, buildtest.MustBuild(t, buildtest.Config(), buildtest.ValidTree()), newsletterURL)

	contact := doc.Find(`main a[href="/contact/"]`)
	if contact.Length() != 1 {
		t.Fatalf("found %d links to /contact/ in main, want 1", contact.Length())
	}
	line := strings.Join(strings.Fields(contact.Parent().Text()), " ")
	if line != "Interested in sponsoring? See Contact." {
		t.Errorf("sponsor line = %q", line)
	}
}

func TestNewsletterPage_IsIndexableAndInTheSitemap(t *testing.T) {
	out := buildtest.MustBuild(t, buildtest.Config(), buildtest.ValidTree())
	doc := buildtest.Page(t, out, newsletterURL)

	if got := doc.Find(`meta[name="robots"]`).AttrOr("content", ""); strings.Contains(got, "noindex") {
		t.Errorf("meta robots = %q, want the page indexable", got)
	}
	if got := doc.Find(`head link[rel="canonical"]`).AttrOr("href", ""); got != "https://hastcode.test"+newsletterURL {
		t.Errorf("canonical = %q", got)
	}
	if locs := readSitemap(t, out, "/sitemap.xml").locs(); !slices.Contains(locs, "https://hastcode.test"+newsletterURL) {
		t.Errorf("sitemap.xml does not list %s: %v", newsletterURL, locs)
	}
}

func TestSiteChrome_FooterAndMenuLinkTheNewsletterOnEveryPage(t *testing.T) {
	tree := buildtest.ValidTree().WithBrief(buildtest.ValidBrief())
	out := buildtest.MustBuild(t, buildtest.Config(), tree)

	pages := 0
	for _, path := range buildtest.URLPaths(t, out) {
		if !strings.HasSuffix(path, "/") && !strings.HasSuffix(path, ".html") {
			continue
		}
		pages++
		doc := buildtest.Page(t, out, path)
		if doc.Find(`header nav.site-nav a[href="/newsletter/"]`).Length() != 1 {
			t.Errorf("%s: menu does not link /newsletter/", path)
		}
		if doc.Find(`body > footer a[href="/newsletter/"]`).Length() != 1 {
			t.Errorf("%s: footer does not link /newsletter/", path)
		}
	}
	if pages < 5 {
		t.Fatalf("checked only %d pages", pages)
	}
}

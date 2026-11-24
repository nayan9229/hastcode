package builder

import (
	"time"

	"hastcode.com/site/internal/views"
)

func init() {
	registerStep(phaseWrite, 35, "write news sitemap", writeNewsSitemap)
}

const (
	newsSitemapNS = "http://www.google.com/schemas/sitemap-news/0.9"

	// Google's news sitemap rules
	// (developers.google.com/search/docs/crawling-indexing/sitemaps/news-sitemap,
	// checked 2026-10-21): only articles created in the last two days, at
	// most 1,000 news:news entries per sitemap.
	newsWindow     = 48 * time.Hour
	newsMaxEntries = 1000
	newsLanguage   = "en" // ISO 639
)

type sitemapNews struct {
	Name            string `xml:"news:publication>news:name"`
	Language        string `xml:"news:publication>news:language"`
	PublicationDate string `xml:"news:publication_date"`
	Title           string `xml:"news:title"`
}

// newsEntry is a dated Piece the news sitemap may list.
type newsEntry struct {
	url, title string
	published  time.Time
}

// writeNewsSitemap writes /news-sitemap.xml: the Briefs and live Bulletins
// published in the 48 hours up to the build clock (s.cfg.Now), newest
// first, at most newsMaxEntries. Explainers are evergreen and never
// appear. With no recent Brief or Bulletin it is an empty urlset (Google:
// a warning, no harm).
func writeNewsSitemap(s *site) error {
	var recent []newsEntry
	since := s.cfg.Now.Add(-newsWindow)
	add := func(url, title string, published time.Time) {
		if published.Before(since) || published.After(s.cfg.Now) || !s.isWritten(url) {
			return
		}
		recent = append(recent, newsEntry{url: url, title: title, published: published})
	}
	for _, b := range s.publishedBriefs() {
		add(briefURL(b), b.Title, b.Published)
	}
	for _, b := range s.liveBulletins() {
		add(bulletinURL(b), b.Title, b.Published)
	}
	recent = newestFirst(recent, func(e newsEntry) (time.Time, string) { return e.published, e.url })

	doc := sitemapDoc{NS: sitemapNS, NewsNS: newsSitemapNS}
	for _, e := range recent[:min(len(recent), newsMaxEntries)] {
		doc.URLs = append(doc.URLs, sitemapEntry{
			Loc: s.absURL(e.url),
			News: &sitemapNews{
				Name:            views.PublicationName,
				Language:        newsLanguage,
				PublicationDate: e.published.Format(time.RFC3339),
				Title:           e.title,
			},
		})
	}
	return s.writeXML(newsSitemapURL, doc)
}

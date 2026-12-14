package builder

import (
	"hastcode.com/site/internal/content"
	"hastcode.com/site/internal/markdown"
	"hastcode.com/site/internal/schema"
	"hastcode.com/site/internal/views"
)

func init() {
	registerStep(phaseRender, 35, "render bulletins", renderBulletins)
}

func renderBulletins(s *site) error {
	for _, b := range s.publishedBulletins() {
		// The first ad slot follows "What changed".
		lead, rest := b.Body.SplitAfterSection(headingWhatChanged)
		leadHTML, err := markdown.RenderBlocks(b.Body, lead)
		if err != nil {
			s.fail(b.File, ruleMarkdown, "%v", err)
			continue
		}
		body, err := markdown.RenderBlocks(b.Body, rest)
		if err != nil {
			s.fail(b.File, ruleMarkdown, "%v", err)
			continue
		}
		if err := s.writePage(bulletinURL(b), views.BulletinArticle(bulletinPage(s, b, leadHTML, body))); err != nil {
			return err
		}
	}
	return nil
}

// bulletinPage maps a Bulletin to its view model. With its beat's House
// Byline, the NewsArticle's author is that byline as an Organization and
// the page shows it, labelled (ADR-0021). Without one it is credited to
// the Publisher: author and publisher are both HastCode, the author's url
// the About page, and the page shows no byline. The publisher is HastCode
// either way.
func bulletinPage(s *site, b *content.Bulletin, lead, body string) views.BulletinPage {
	hero := s.heroView(b.File)
	author := s.publisherCredit()
	var byline *views.Link
	if a := s.authors[b.Author]; a != nil {
		author = s.author(a)
		byline = &views.Link{Name: a.Name, URL: authorURL(a.Slug)}
	}
	page := s.articlePage(articleHead{
		Type:        schema.TypeNewsArticle,
		URL:         bulletinURL(b),
		Headline:    b.Title,
		Description: b.Description,
		Hero:        hero,
		Published:   b.Published,
		Modified:    b.Published, // a Bulletin is never revised in place
		Author:      author,
		Verified:    b.Verified,
		Reviewer:    b.Reviewer,
		Keywords:    b.Tags,
		Breadcrumbs: bulletinTrail(s, b),
	})
	page.MarkdownTwin = s.absURL(twinURL(bulletinURL(b)))
	return views.BulletinPage{
		Page:        page,
		Title:       b.Title,
		Description: b.Description,
		Byline:      byline,
		Credit:      views.Link{Name: views.PublicationName, URL: aboutURL},
		Published:   b.Published,
		Verifier:    s.verifier(b.Verified, b.Reviewer),
		Hero:        hero,
		LeadHTML:    lead,
		BodyHTML:    body,
		Source:      views.Link{Name: sourceName(b.SourceURL), URL: b.SourceURL},
		Newsletter:  views.Newsletter{Source: bulletinURL(b)},
		Searchable:  s.isLive(b),
	}
}

// bulletinTrail is a Bulletin's breadcrumb trail: Home, Bulletins, the
// Bulletin while the section is live; Home, the Bulletin otherwise (a
// draft in a Preview), since /bulletins/ is then not written.
func bulletinTrail(s *site, b *content.Bulletin) []views.Link {
	trail := []views.Link{{Name: "Home", URL: homeURL}}
	if s.bulletinsSectionOn() {
		trail = append(trail, views.Link{Name: bulletinsLabel, URL: bulletinsIndexURL})
	}
	return append(trail, views.Link{Name: b.Title, URL: bulletinURL(b)})
}

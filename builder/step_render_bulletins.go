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

// bulletinPage maps a Bulletin to its view model. It is credited to the
// Publisher: the NewsArticle's author and publisher are both HastCode,
// the author's url the About page, and the page shows no byline.
func bulletinPage(s *site, b *content.Bulletin, lead, body string) views.BulletinPage {
	hero := s.heroView(b.File)
	page := s.articlePage(articleHead{
		Type:        schema.TypeNewsArticle,
		URL:         bulletinURL(b),
		Headline:    b.Title,
		Description: b.Description,
		Hero:        hero,
		Published:   b.Published,
		Modified:    b.Published, // a Bulletin is never revised in place
		Author:      s.publisherCredit(),
		Keywords:    b.Tags,
		Breadcrumbs: bulletinTrail(b),
	})
	page.MarkdownTwin = s.absURL(twinURL(bulletinURL(b)))
	return views.BulletinPage{
		Page:        page,
		Title:       b.Title,
		Description: b.Description,
		Credit:      views.Link{Name: views.PublicationName, URL: aboutURL},
		Published:   b.Published,
		Hero:        hero,
		LeadHTML:    lead,
		BodyHTML:    body,
		Source:      views.Link{Name: sourceName(b.SourceURL), URL: b.SourceURL},
		Newsletter:  views.Newsletter{Source: bulletinURL(b)},
	}
}

// bulletinTrail is a Bulletin's breadcrumb trail. The Bulletins section's
// index is not written yet, so the trail runs Home, then the Bulletin.
func bulletinTrail(b *content.Bulletin) []views.Link {
	return []views.Link{
		{Name: "Home", URL: homeURL},
		{Name: b.Title, URL: bulletinURL(b)},
	}
}

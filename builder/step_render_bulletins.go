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

// bulletinPage maps a Bulletin to its view model. The NewsArticle's author
// is its beat's House Byline as an Organization, and the page shows it,
// labelled (ADR-0021); the publisher is HastCode.
func bulletinPage(s *site, b *content.Bulletin, lead, body string) views.BulletinPage {
	hero := s.heroView(b.File)
	byline := s.bulletinByline(b)
	page := s.articlePage(articleHead{
		Type:        schema.TypeNewsArticle,
		URL:         bulletinURL(b),
		Headline:    b.Title,
		Description: b.Description,
		Hero:        hero,
		Published:   b.Published,
		Modified:    b.Published, // a Bulletin is never revised in place
		Author:      s.author(byline),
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
		Byline:      views.Link{Name: byline.Name, URL: authorURL(byline.Slug)},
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

// bulletinByline is b's House Byline. Rule byline-area fails every
// Bulletin without one, so a Bulletin that passed the gates has it.
func (s *site) bulletinByline(b *content.Bulletin) *content.Author {
	return s.authors[b.Author]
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

package builder

import (
	"cmp"
	"net/url"
	"strings"

	"hastcode.com/site/internal/content"
	"hastcode.com/site/internal/markdown"
	"hastcode.com/site/internal/schema"
	"hastcode.com/site/internal/views"
)

func init() {
	registerStep(phaseRender, 30, "render briefs", renderBriefs)
}

func renderBriefs(s *site) error {
	for _, b := range s.publishedBriefs() {
		// The first ad slot follows "What happened" (a Brief has no TL;DR).
		lead, rest := b.Body.SplitAfterSection(headingWhatHappened)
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
		if err := s.writePage(briefURL(b), views.BriefArticle(briefPage(s, b, leadHTML, body))); err != nil {
			return err
		}
	}
	return nil
}

// briefPage maps a Brief to its view model.
func briefPage(s *site, b *content.Brief, lead, body string) views.BriefPage {
	hero := s.heroView(b.File)
	author := s.authors[b.Author]
	page := s.articlePage(articleHead{
		Type:        schema.TypeNewsArticle,
		URL:         briefURL(b),
		Headline:    b.Title,
		Description: b.Description,
		Hero:        hero,
		Published:   b.Published,
		Modified:    b.Published, // a Brief is never revised in place
		Author:      s.author(author),
		Verified:    b.Verified,
		Reviewer:    b.Reviewer,
		Keywords:    b.Tags,
		Breadcrumbs: []views.Link{
			{Name: "Home", URL: homeURL},
			{Name: "Briefs", URL: briefsIndexURL},
			{Name: b.Title, URL: briefURL(b)},
		},
	})
	page.MarkdownTwin = s.absURL(twinURL(briefURL(b)))
	return views.BriefPage{
		Page:        page,
		Title:       b.Title,
		Description: b.Description,
		Author:      views.Link{Name: author.Name, URL: authorURL(author.Slug)},
		Published:   b.Published,
		Verifier:    s.verifier(b.Verified, b.Reviewer),
		Hero:        hero,
		LeadHTML:    lead,
		BodyHTML:    body,
		Sources:     briefSources(b),
		Newsletter:  views.Newsletter{Source: briefURL(b)},
	}
}

// briefSources are a Brief's source_url (shown as its host) followed by its
// frontmatter `sources` (shown by title), once per URL.
func briefSources(b *content.Brief) []views.Link {
	links := []views.Link{{Name: sourceName(b.SourceURL), URL: b.SourceURL}}
	for _, src := range newSources([]string{b.SourceURL}, b.Sources) {
		links = append(links, views.Link{Name: cmp.Or(src.Title, sourceName(src.URL)), URL: src.URL})
	}
	return links
}

// sourceName is the host a source URL points at, without "www.".
func sourceName(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return raw
	}
	return strings.TrimPrefix(u.Host, "www.")
}

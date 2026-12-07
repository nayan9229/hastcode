package builder

import (
	"slices"

	"hastcode.com/site/internal/views"
)

func init() {
	registerStep(phaseRender, 46, "render newsletter page", renderNewsletter)
}

// roundupTag marks the Friday roundup Brief, the newsletter issue
// (ADR-0005); the newest one is the newsletter page's sample.
const roundupTag = "roundup"

const newsletterDescription = "Subscribe to HastCode by email: a roundup of what trended in tech and why it matters, with the new Explainers on how real systems are built."

// renderNewsletter writes /newsletter/, a page a Reader can subscribe from
// without finishing a Piece. Written on every build, since every page's
// menu and footer link it.
func renderNewsletter(s *site) error {
	title := "Newsletter"
	page := s.page(newsletterURL, title+" | "+views.PublicationName, newsletterDescription)
	page.Breadcrumbs = []views.Link{{Name: "Home", URL: homeURL}, {Name: title, URL: newsletterURL}}
	page.StructuredData = []any{s.breadcrumbs(page.Breadcrumbs)}
	v := views.NewsletterPageView{Page: page, Newsletter: views.Newsletter{Source: newsletterURL}, ContactURL: contactURL}
	for _, b := range newestBriefs(s.publishedBriefs()) {
		if slices.Contains(b.Tags, roundupTag) {
			v.Sample = views.Link{Name: b.Title, URL: briefURL(b)}
			break
		}
	}
	return s.writePage(newsletterURL, views.NewsletterPage(v))
}

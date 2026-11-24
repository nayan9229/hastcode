package builder

import (
	"fmt"

	"hastcode.com/site/internal/content"
	"hastcode.com/site/internal/views"
)

func init() {
	registerStep(phaseRender, 41, "render bulletins index", renderBulletinsIndex)
}

const bulletinsIndexDescription = "Short, dated reports of one first-party document each: what changed, who is affected and what to do."

// renderBulletinsIndex writes /bulletins/ and /bulletins/page/{n}/: every
// live Bulletin, newest first, listingPageSize per page. Unlike /briefs/
// it is written only while the section is live (switch on, at least one
// live Bulletin), so no Reader lands on an empty section.
func renderBulletinsIndex(s *site) error {
	if !s.bulletinsSectionOn() {
		return nil
	}
	for _, lp := range paginate(newestBulletins(s.liveBulletins()), listingPageSize, bulletinsIndexURL) {
		if err := s.writePage(lp.URL, views.BulletinsIndex(bulletinsIndexPage(s, lp))); err != nil {
			return err
		}
	}
	return nil
}

func bulletinsIndexPage(s *site, lp listingPage[*content.Bulletin]) views.BulletinsIndexPage {
	heading := bulletinsLabel
	trail := []views.Link{{Name: "Home", URL: homeURL}, {Name: bulletinsLabel, URL: bulletinsIndexURL}}
	if n := lp.Pagination.Current; n > 1 {
		heading = fmt.Sprintf("%s, page %d", bulletinsLabel, n)
		trail = append(trail, views.Link{Name: fmt.Sprintf("Page %d", n), URL: lp.URL})
	}
	page := s.page(lp.URL, heading+" | "+views.PublicationName, bulletinsIndexDescription)
	page.Breadcrumbs = trail
	page.StructuredData = append(page.StructuredData, s.breadcrumbs(trail))
	page.Feeds = append(page.Feeds, bulletinsFeed()) // after the site feed
	return views.BulletinsIndexPage{Page: page, Heading: heading, Items: s.bulletinItems(lp.Items), Pagination: lp.Pagination}
}

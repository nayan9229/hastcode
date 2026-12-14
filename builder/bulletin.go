package builder

import (
	"time"

	"hastcode.com/site/internal/content"
	"hastcode.com/site/internal/views"
)

// Bulletins (ADR-0015, GLOSSARY "Bulletin"): a short, dated report of one
// first-party document, credited to its beat's House Byline (ADR-0021).
// Content is content/bulletins/<slug>.md (content.ParseBulletin), the page
// /bulletins/<slug>/ (step_render_bulletins.go). This file holds what the
// Bulletin steps share: its label, the spelling of its sections and the
// switch.

// bulletinLabel is a Bulletin as Readers see it: the page's label, the
// title card's kind and the Markdown twin's kind.
const bulletinLabel = "Bulletin"

// bulletinsLabel names the section: the menu link, the index's heading,
// its breadcrumb and its feed. Never "News" (ADR-0015).
const bulletinsLabel = "Bulletins"

// The Bulletin's H2 sections, in order: What changed, Who is affected and
// what to do, Why it matters (headingWhyItMatters, spelled as a Brief's).
// docs/editorial/bulletin-template.md is built against them.
const (
	headingWhatChanged   = "What changed"
	headingWhoIsAffected = "Who is affected and what to do"
)

// liveBulletins are the Bulletins Readers and crawlers may find, in load
// order: none while site.yaml's bulletins_enabled is off, else every
// non-draft Bulletin that passed every gate so far. A draft is never live,
// in a Preview either (a Preview still renders it at its own URL for
// review, but nothing lists or links it). Every step that lists, links,
// feeds, maps or indexes Bulletins uses this, not publishedBulletins.
func (s *site) liveBulletins() []*content.Bulletin {
	var live []*content.Bulletin
	for _, b := range s.publishedBulletins() {
		if s.isLive(b) {
			live = append(live, b)
		}
	}
	return live
}

// isLive reports whether Readers may find b once it passes every gate:
// the switch is on and b is not a draft.
func (s *site) isLive(b *content.Bulletin) bool {
	return s.cfg.BulletinsEnabled && !b.Draft
}

// bulletinsSectionOn reports whether the Bulletins section exists: the switch
// is on and at least one Bulletin is live. Only then are its index, menu
// link and feed written (spec "Pages"), so no Reader lands on an empty
// section.
func (s *site) bulletinsSectionOn() bool {
	return len(s.liveBulletins()) > 0
}

// newestBulletins returns a copy of bs, newest published first.
func newestBulletins(bs []*content.Bulletin) []*content.Bulletin {
	return newestFirst(bs, func(b *content.Bulletin) (time.Time, string) { return b.Published, b.Slug })
}

// bulletinItems maps Bulletins, in order, to listing items.
func (s *site) bulletinItems(bs []*content.Bulletin) []views.ListingItem {
	items := make([]views.ListingItem, len(bs))
	for i, b := range bs {
		items[i] = views.ListingItem{
			Title:       b.Title,
			URL:         bulletinURL(b),
			Description: b.Description,
			Published:   b.Published,
			Thumb:       s.thumbnail(b.File),
		}
	}
	return items
}

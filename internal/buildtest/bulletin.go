package buildtest

import (
	"path/filepath"
	"strings"
)

// Bulletin is a fixture Bulletin. Zero-value fields are omitted from the
// frontmatter, so tests can blank a field to make it invalid. A Bulletin
// has no kind, Vertical or review date.
type Bulletin struct {
	Slug        string
	Title       string
	Description string
	// Author is the beat's House Byline (ADR-0021); "" credits the
	// Publisher on a site that maps no beat, as Config does (ADR-0015).
	Author string
	// Tags are the `tags`; one names the Bulletin's beat.
	Tags      []string
	Published string
	// LeadPublished is the `lead_published` instant: the date of the
	// document the Bulletin reports, at most 72 hours before Published.
	LeadPublished string
	// Verified is the `verified` date (YYYY-MM-DD); see Explainer.Verified.
	Verified string
	// Reviewer is the `reviewer` id (site.yaml reviewers) a Release writes
	// beside verified; fixtures set it to test the Reviewer record.
	Reviewer   string
	SourceURL  string
	Explainers []string
	Hero       string
	HeroAlt    string
	HeroImage  []byte
	Draft      bool
	Body       string
}

// ValidBulletin returns a draft Bulletin, as every Bulletin is while
// site.yaml's bulletins_enabled is off: the three sections, a beat tag,
// one source_url, published in India time and no hero, so the build draws
// its title card. Set Draft false, Verified and cfg.BulletinsEnabled to
// test a live one.
func ValidBulletin() Bulletin {
	return Bulletin{
		Slug:        "go-net-http-request-smuggling",
		Title:       "Go 1.27.3 fixes request smuggling in net/http",
		Description: "Go 1.27.3 and 1.26.9 fix a request smuggling flaw in net/http servers. Upgrade and rebuild every HTTP service.",
		Tags:        []string{"security", "go"},
		Published:   "2026-11-24T09:30:00+05:30",
		// The release, 23 November in the US: 11 hours before Published.
		LeadPublished: "2026-11-23T17:00:00Z",
		SourceURL:     "https://go.dev/doc/devel/release#go1.27.3",
		Draft:         true,
		Body:          ValidBulletinBody,
	}
}

// ValidBulletinBody is the Markdown body of ValidBulletin.
const ValidBulletinBody = `## What changed

Go 1.27.3 and 1.26.9, [released on 23 November 2026](https://go.dev/doc/devel/release#go1.27.3), fix a request smuggling flaw in net/http servers that read chunked request bodies.

## Who is affected and what to do

Every HTTP/1.1 server built with an earlier Go release is affected. Upgrade the toolchain to 1.27.3 or 1.26.9, rebuild and redeploy each binary.

## Why it matters

A proxy and a server that disagree on where one request ends let an attacker hide a second request inside the first.
`

// WithBulletin adds a Bulletin at bulletins/<slug>.md and, when b.Hero is
// set and HeroImage is non-nil, its hero raster beside it.
func (t Tree) WithBulletin(b Bulletin) Tree {
	t[filepath.Join("bulletins", b.Slug+".md")] = []byte(b.Markdown())
	if b.Hero != "" && b.HeroImage != nil {
		t[filepath.Join("bulletins", b.Hero)] = b.HeroImage
	}
	return t
}

// Markdown renders the fixture as a content file.
func (b Bulletin) Markdown() string {
	var s strings.Builder
	s.WriteString("---\n")
	field(&s, "title", b.Title)
	field(&s, "description", b.Description)
	field(&s, "author", b.Author)
	list(&s, "tags", b.Tags)
	field(&s, "published", b.Published)
	field(&s, "lead_published", b.LeadPublished)
	field(&s, "verified", b.Verified)
	field(&s, "reviewer", b.Reviewer)
	field(&s, "source_url", b.SourceURL)
	list(&s, "explainers", b.Explainers)
	field(&s, "hero", b.Hero)
	field(&s, "hero_alt", b.HeroAlt)
	if b.Draft {
		s.WriteString("draft: true\n")
	}
	s.WriteString("---\n\n")
	s.WriteString(b.Body)
	return s.String()
}

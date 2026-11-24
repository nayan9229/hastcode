package content

import (
	"path/filepath"
	"strings"
	"time"

	"hastcode.com/site/internal/markdown"
)

// Bulletin is a short, dated report of one first-party document (a
// release, security advisory, changelog, filing or regulator's decision):
// what changed, who is affected and what to do (ADR-0015). It is credited
// to the Publisher, HastCode, so it has no author; it has no kind,
// Vertical or review date either. File is relative to the content
// directory; the slug is its basename.
type Bulletin struct {
	File        string
	Slug        string
	Title       string
	Description string
	// Tags are free-form labels; one of them names the Bulletin's beat.
	Tags      []string
	Published time.Time
	// LeadPublished is the date of the Lead the Bulletin reports (its
	// document's own date; `make lead KIND=bulletin` writes it), zero when
	// absent: the Bulletin is published at most 72 hours after it.
	LeadPublished time.Time
	// Verified: see Explainer.Verified.
	Verified time.Time
	// SourceURL is the one first-party document the Bulletin reports.
	SourceURL string
	// Explainers are the slugs of the Explainers the body links to, if
	// any (optional, unlike a Brief's).
	Explainers []string
	Hero       string
	HeroAlt    string
	Draft      bool
	Body       *markdown.Document
}

type bulletinFrontmatter struct {
	Title         string   `yaml:"title"`
	Description   string   `yaml:"description"`
	Tags          []string `yaml:"tags"`
	Published     string   `yaml:"published"`
	LeadPublished string   `yaml:"lead_published"`
	Verified      string   `yaml:"verified"`
	SourceURL     string   `yaml:"source_url"`
	Explainers    []string `yaml:"explainers"`
	Hero          string   `yaml:"hero"`
	HeroAlt       string   `yaml:"hero_alt"`
	Draft         bool     `yaml:"draft"`
}

// ParseBulletin parses a Bulletin file (content/bulletins/<slug>.md). Any
// other key (author, kind, vertical, reviewed, related, sources) is an
// unknown key and rejected: a Bulletin is credited to the Publisher and
// rests on its one source_url.
func ParseBulletin(file string, data []byte) (*Bulletin, error) {
	front, body, err := splitFrontmatter(data)
	if err != nil {
		return nil, err
	}
	var fm bulletinFrontmatter
	if err := decodeStrict(front, &fm); err != nil {
		return nil, err
	}
	published, err := parseTime("published", fm.Published)
	if err != nil {
		return nil, err
	}
	var leadPublished time.Time // optional: RFC 3339 with offset when present
	if fm.LeadPublished != "" {
		if leadPublished, err = parseTime("lead_published", fm.LeadPublished); err != nil {
			return nil, err
		}
	}
	verified, err := parseDate("verified", fm.Verified)
	if err != nil {
		return nil, err
	}
	return &Bulletin{
		File:          file,
		Slug:          strings.TrimSuffix(filepath.Base(file), filepath.Ext(file)),
		Title:         fm.Title,
		Description:   fm.Description,
		Tags:          fm.Tags,
		Published:     published,
		LeadPublished: leadPublished,
		Verified:      verified,
		SourceURL:     fm.SourceURL,
		Explainers:    fm.Explainers,
		Hero:          fm.Hero,
		HeroAlt:       fm.HeroAlt,
		Draft:         fm.Draft,
		Body:          markdown.Parse(body),
	}, nil
}

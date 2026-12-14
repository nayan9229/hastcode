package content

import (
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"hastcode.com/site/internal/markdown"
)

// Bulletin is a short, dated report of one first-party document (a
// release, security advisory, changelog, deprecation notice, root-cause
// report or specification): what changed, who is affected and, when there
// is anything to do, what to do (ADR-0015, ADR-0020). It carries its
// beat's House Byline where site.yaml maps one (ADR-0021), else it is
// credited to the Publisher, HastCode; it has no kind, Vertical or review
// date. File is relative to the content directory; the slug is its
// basename.
type Bulletin struct {
	File        string
	Slug        string
	Title       string
	Description string
	// Author is the Author file slug of the beat's House Byline, or ""
	// for a Bulletin credited to the Publisher. The build checks it
	// against site.yaml's bylines.bulletins (rule byline-area).
	Author string
	// Tags are free-form labels; the first names the Bulletin's beat, one
	// of BulletinBeats.
	Tags      []string
	Published time.Time
	// LeadPublished is the date of the document the Bulletin reports (its
	// Lead's date, `lead_published`, RFC 3339 with an offset like
	// published; `make lead KIND=bulletin` writes it); zero when the
	// frontmatter has none. Optional here; the build requires it, at most
	// 72 hours before Published.
	LeadPublished time.Time
	// Verified: see Explainer.Verified.
	Verified time.Time
	// Reviewer: see Explainer.Reviewer.
	Reviewer string
	// SourceURL is the one first-party document the Bulletin reports: the
	// first of SourceURLs, or "" when there is none.
	SourceURL string
	// SourceURLs is every URL `source_url` gives, one or a list, so the
	// build can fail a Bulletin that gives none or more than one.
	SourceURLs []string
	// Explainers are the slugs of the Explainers the body links to, if
	// any (optional, unlike a Brief's).
	Explainers []string
	Hero       string
	HeroAlt    string
	Draft      bool
	// ForeignKeys are the keys of other kinds the frontmatter carries,
	// of vertical and kind, in that order. They parse, so the
	// build can say plainly why a Bulletin has none of them.
	ForeignKeys []string
	Body        *markdown.Document
}

// BulletinBeats are the five beats a Bulletin covers (ADR-0015, the fifth
// renamed by ADR-0020), each spelled as the one tag that names it, in the
// guide's order: security; cloud and developer tools; OS, browsers and
// runtimes; AI platforms; standards and protocols. A beat is not a
// Vertical. scripts/daily/session.sh (SELECT_SCHEMA) and
// scripts/daily/select.md copy this list.
var BulletinBeats = []string{
	"security",
	"cloud-and-developer-tools",
	"os-browsers-and-runtimes",
	"ai-platforms",
	"standards-and-protocols",
}

type bulletinFrontmatter struct {
	Title         string    `yaml:"title"`
	Description   string    `yaml:"description"`
	Author        string    `yaml:"author"`
	Tags          []string  `yaml:"tags"`
	Published     string    `yaml:"published"`
	LeadPublished string    `yaml:"lead_published"`
	Verified      string    `yaml:"verified"`
	Reviewer      string    `yaml:"reviewer"`
	SourceURL     oneOrMore `yaml:"source_url"`
	Explainers    []string  `yaml:"explainers"`
	Hero          string    `yaml:"hero"`
	HeroAlt       string    `yaml:"hero_alt"`
	Draft         bool      `yaml:"draft"`
	// Keys of other kinds, read only to be reported (ForeignKeys).
	Vertical yaml.Node `yaml:"vertical"`
	Kind     yaml.Node `yaml:"kind"`
}

// foreignKeys lists the keys of other kinds fm carries.
func (fm *bulletinFrontmatter) foreignKeys() []string {
	var keys []string
	for _, k := range []struct {
		name string
		node yaml.Node
	}{{"vertical", fm.Vertical}, {"kind", fm.Kind}} {
		if k.node.Kind != 0 {
			keys = append(keys, k.name)
		}
	}
	return keys
}

// oneOrMore is a frontmatter value written as one string or as a list of
// them; an empty or null value is none.
type oneOrMore []string

func (v *oneOrMore) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.ScalarNode {
		if n.Value == "" {
			*v = nil
			return nil
		}
		*v = oneOrMore{n.Value}
		return nil
	}
	var list []string
	if err := n.Decode(&list); err != nil {
		return err
	}
	*v = list
	return nil
}

// ParseBulletin parses a Bulletin file (content/bulletins/<slug>.md).
// vertical and kind parse into ForeignKeys, for the build to reject by
// name; any other key (reviewed, related, sources) is an unknown key and
// rejected here: a Bulletin rests on its one source_url.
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
	verified, err := parseDate("verified", fm.Verified)
	if err != nil {
		return nil, err
	}
	var lead time.Time
	if fm.LeadPublished != "" {
		if lead, err = parseTime("lead_published", fm.LeadPublished); err != nil {
			return nil, err
		}
	}
	var source string
	if len(fm.SourceURL) > 0 {
		source = fm.SourceURL[0]
	}
	return &Bulletin{
		File:          file,
		Slug:          strings.TrimSuffix(filepath.Base(file), filepath.Ext(file)),
		Title:         fm.Title,
		Description:   fm.Description,
		Author:        fm.Author,
		Tags:          fm.Tags,
		Published:     published,
		LeadPublished: lead,
		Verified:      verified,
		Reviewer:      fm.Reviewer,
		SourceURL:     source,
		SourceURLs:    fm.SourceURL,
		Explainers:    fm.Explainers,
		Hero:          fm.Hero,
		HeroAlt:       fm.HeroAlt,
		Draft:         fm.Draft,
		ForeignKeys:   fm.foreignKeys(),
		Body:          markdown.Parse(body),
	}, nil
}

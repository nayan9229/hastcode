package intake

import (
	"bytes"
	"errors"
	"fmt"
	"net/url"
	"os"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"hastcode.com/site/builder"
	"hastcode.com/site/internal/content"
)

// DefaultWatchlist is the Source Watchlist's file name at the repo root.
const DefaultWatchlist = "sources.yaml"

// Kinds a Source may suggest for its Leads: the three Explainer kinds a
// Lead can become, a Brief and a Bulletin. Repo Profiles are chosen by
// other means (docs/editorial/repo-profile-selection.md).
var Kinds = []string{string(content.CaseStudy), string(content.Concept), string(content.Comparison), briefKind, bulletinKind}

// briefKind is the kind a Lead becomes when it is picked as a Brief: the
// builder's, so Bylines.For reads the same word.
const briefKind = builder.BriefKind

// bulletinKind is the kind a Lead becomes when it is picked as a Bulletin
// (ADR-0015).
const bulletinKind = builder.BulletinKind

// Beats are the five beats of a Bulletin (ADR-0015, ADR-0020): content.BulletinBeats,
// the one list the build checks a Bulletin's first tag against. A bulletin
// Source names the beat of its Leads; a Bulletin skeleton carries it as its
// first tag.
var Beats = content.BulletinBeats

// SourceType is how a Source is fetched: the key of the fetcher registry
// (fetch.go).
type SourceType string

const (
	// FeedSource has a feed URL (RSS 2.0 or Atom).
	FeedSource SourceType = "feed"
	// RepositorySource has a GitHub repository (owner/name) whose releases
	// are its items.
	RepositorySource SourceType = "repository"
	// KEVSource has a json URL serving the CISA Known Exploited
	// Vulnerabilities catalogue (format cisa-kev; fetch_kev.go).
	KEVSource SourceType = "cisa-kev"
	// AdvisorySource is the GitHub Advisory Database, read through the
	// GitHub REST API (format github-advisories; fetch_advisories.go).
	AdvisorySource SourceType = "github-advisories"
)

// JSONFormats are the JSON formats a Source may declare (format, beside
// its json URL), each the name of its Source type: a JSON API is read
// only by the code written for its documented shape, never guessed.
var JSONFormats = []string{string(KEVSource), string(AdvisorySource)}

// AdvisoryAPI is the one json URL a github-advisories Source may give: the
// REST endpoint it is read from, through Intake.GitHubURL with the GitHub
// token, so the token only ever goes to GitHub's API.
const AdvisoryAPI = "https://api.github.com/advisories"

// AdvisoryEcosystems are the package ecosystems the GitHub Advisory
// Database files advisories under (the ecosystem values of
// https://docs.github.com/en/rest/security-advisories/global-advisories,
// read 2026-11-24): a github-advisories Source lists the ones it follows.
var AdvisoryEcosystems = []string{"rubygems", "npm", "pip", "maven", "nuget", "composer", "go", "rust", "erlang", "actions", "pub", "other", "swift"}

// Watchlist is the Source Watchlist file.
type Watchlist struct {
	Sources []Source `yaml:"sources"`
}

// Source is one Watchlist entry (GLOSSARY "Source"). Exactly one of Feed,
// Repository and JSON is set; Vertical, Kind and Beat are copied onto every
// Lead it yields, never guessed.
type Source struct {
	// Name identifies the Source in the queue and the state; it is part of
	// every Lead ID, so renaming a Source lists its items again.
	Name string `yaml:"name"`
	// Site is the publisher's home page.
	Site string `yaml:"site"`
	// Feed is an RSS 2.0 or Atom feed URL.
	Feed string `yaml:"feed"`
	// Repository is a GitHub repository, owner/name.
	Repository string `yaml:"repository"`
	// JSON is the URL of a JSON API, read in its declared Format.
	JSON string `yaml:"json"`
	// Format is the JSON format of JSON (JSONFormats): required with
	// JSON, refused without it.
	Format string `yaml:"format"`
	// Ecosystems are the package ecosystems (AdvisoryEcosystems) whose
	// advisories a github-advisories Source lists: required there,
	// refused on any other Source.
	Ecosystems []string `yaml:"ecosystems"`
	// Vertical is a Vertical slug from site.yaml; optional on a bulletin
	// Source, since a Bulletin has no Vertical (its Leads are filed under
	// "Bulletins" in the queue).
	Vertical string `yaml:"vertical"`
	// Kind is the kind its Leads usually become (Kinds).
	Kind string `yaml:"kind"`
	// Beat is the beat its Leads belong to when picked as a Bulletin
	// (Beats): required on a bulletin Source, optional on any other.
	Beat string `yaml:"beat"`
	// Terms says where the Source's terms of use were read, when, and what
	// they allow: required on a bulletin Source (spec story 41).
	Terms string `yaml:"terms"`
	// Reason is the one line saying why the Source is on the Watchlist.
	Reason string `yaml:"reason"`
}

// Type is how the Source is fetched.
func (s Source) Type() SourceType {
	switch {
	case s.Repository != "":
		return RepositorySource
	case s.JSON != "":
		return SourceType(s.Format)
	}
	return FeedSource
}

// LoadWatchlist reads and validates the Watchlist file against the known
// Verticals. Every problem is reported, each naming its Source: an unknown
// Vertical, kind or beat, more or fewer than one of feed, repository and
// json, a json without a known format (or a format without json), a
// github-advisories Source not at AdvisoryAPI or without known
// ecosystems (or ecosystems on any other Source), a duplicate name, a
// missing name, site or reason, a missing Vertical (an Explainer or Brief
// Source), beat or terms (a bulletin Source), a malformed URL or
// repository, a discovery-only site, an unknown key.
func LoadWatchlist(file string, verticals []Vertical) (*Watchlist, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("watchlist: %w", err)
	}
	var wl Watchlist
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&wl); err != nil {
		return nil, fmt.Errorf("watchlist %s: %w", file, err)
	}
	if err := wl.validate(verticals); err != nil {
		return nil, fmt.Errorf("watchlist %s:\n%w", file, err)
	}
	return &wl, nil
}

func (wl *Watchlist) validate(verticals []Vertical) error {
	var errs []error
	if len(wl.Sources) == 0 {
		errs = append(errs, errors.New("no sources"))
	}
	seen := map[string]bool{}
	for i, s := range wl.Sources {
		name := s.Name
		if name == "" {
			name = fmt.Sprintf("#%d", i+1)
		}
		bad := func(format string, args ...any) {
			errs = append(errs, fmt.Errorf("source %q: %s", name, fmt.Sprintf(format, args...)))
		}
		switch {
		case s.Name == "":
			bad("name is required")
		case seen[s.Name]:
			bad("duplicate name")
		}
		seen[s.Name] = true
		if !isHTTPURL(s.Site) {
			bad("site %q must be an absolute http(s) URL", s.Site)
		}
		var given []string
		for _, f := range []struct{ field, value string }{{"feed", s.Feed}, {"repository", s.Repository}, {"json", s.JSON}} {
			if f.value != "" {
				given = append(given, f.field)
			}
		}
		switch {
		case len(given) == 0:
			bad("has neither feed nor repository nor json; give one")
		case len(given) == 2:
			bad("has both %s and %s; give one", given[0], given[1])
		case len(given) > 2:
			bad("has feed, repository and json; give one")
		case s.Feed != "" && !isHTTPURL(s.Feed):
			bad("feed %q must be an absolute http(s) URL", s.Feed)
		case s.JSON != "" && !isHTTPURL(s.JSON):
			bad("json %q must be an absolute http(s) URL", s.JSON)
		case s.Repository != "":
			if _, err := content.ParseRepo(s.Repository); err != nil {
				bad("repository %v", err)
			}
		}
		switch {
		case s.JSON != "" && s.Format == "":
			bad("a json Source needs a format (one of %s)", strings.Join(JSONFormats, ", "))
		case s.Format != "" && s.JSON == "":
			bad("format %q goes with json, the JSON API's URL", s.Format)
		case s.Format != "" && !slices.Contains(JSONFormats, s.Format):
			bad("unknown format %q (one of %s)", s.Format, strings.Join(JSONFormats, ", "))
		}
		if s.Format == string(AdvisorySource) {
			if s.JSON != AdvisoryAPI {
				bad("json must be %s: a github-advisories Source is read through the GitHub REST API with GITHUB_TOKEN, never elsewhere", AdvisoryAPI)
			}
			if len(s.Ecosystems) == 0 {
				bad("a github-advisories Source needs ecosystems: the ones whose advisories it lists (of %s)", strings.Join(AdvisoryEcosystems, ", "))
			}
			for _, e := range s.Ecosystems {
				if !slices.Contains(AdvisoryEcosystems, e) {
					bad("unknown ecosystem %q (one of %s)", e, strings.Join(AdvisoryEcosystems, ", "))
				}
			}
		} else if len(s.Ecosystems) > 0 {
			bad("ecosystems go with format github-advisories")
		}
		for _, u := range []struct{ field, url string }{{"site", s.Site}, {"feed", s.Feed}, {"json", s.JSON}} {
			if site := discoveryOnlySite(u.url); site != "" {
				bad("%s %q is %s, a discovery-only site: never a Source (docs/research/tech-news-section.md §2.7–§2.8); add the first-party publisher it points to instead", u.field, u.url, site)
			}
		}
		bulletin := s.Kind == bulletinKind
		switch {
		case s.Vertical == "" && !bulletin:
			bad("vertical is required (only a bulletin Source may leave it out; site.yaml has %s)", verticalSlugs(verticals))
		case s.Vertical != "" && !knownVertical(verticals, s.Vertical):
			bad("unknown vertical %q (site.yaml has %s)", s.Vertical, verticalSlugs(verticals))
		}
		if !slices.Contains(Kinds, s.Kind) {
			bad("unknown kind %q (one of %s)", s.Kind, strings.Join(Kinds, ", "))
		}
		switch {
		case s.Beat != "" && !slices.Contains(Beats, s.Beat):
			bad("unknown beat %q (one of %s)", s.Beat, strings.Join(Beats, ", "))
		case s.Beat == "" && bulletin:
			bad("a bulletin Source needs a beat (one of %s)", strings.Join(Beats, ", "))
		}
		if bulletin && strings.TrimSpace(s.Terms) == "" {
			bad("a bulletin Source needs terms: where its terms of use were read, on what date, and what they allow")
		}
		if strings.TrimSpace(s.Reason) == "" {
			bad("reason is required")
		}
	}
	return errors.Join(errs...)
}

// discoveryOnly are the sites that may point the Author to a document but
// never become a Source (docs/research/tech-news-section.md §2.7–§2.8):
// link aggregators and forums whose terms or robots.txt forbid automated
// or AI use, or whose headlines are other publishers' reporting, and wire
// services whose terms forbid rewriting. Each host matches itself and its
// subdomains; the Author cites the first-party document instead.
var discoveryOnly = []struct{ host, site string }{
	{"news.ycombinator.com", "Hacker News"},
	{"hacker-news.firebaseio.com", "Hacker News"},
	{"hn.algolia.com", "Hacker News"},
	{"lobste.rs", "Lobsters"},
	{"techmeme.com", "Techmeme"},
	{"reddit.com", "Reddit"},
	{"redd.it", "Reddit"},
	{"news.google.com", "Google News"},
	{"apnews.com", "AP"},
	{"ap.org", "AP"},
	{"reuters.com", "Reuters"},
	{"ptinews.com", "PTI"},
}

// discoveryOnlySite names the discovery-only site rawURL is on, or "" when
// it is on none (or is not a URL).
func discoveryOnlySite(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	for _, d := range discoveryOnly {
		if host == d.host || strings.HasSuffix(host, "."+d.host) {
			return d.site
		}
	}
	return ""
}

func isHTTPURL(s string) bool {
	u, err := url.Parse(s)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

func knownVertical(verticals []Vertical, slug string) bool {
	return slices.ContainsFunc(verticals, func(v Vertical) bool { return v.Slug == slug })
}

func verticalSlugs(verticals []Vertical) string {
	var s []string
	for _, v := range verticals {
		s = append(s, v.Slug)
	}
	return strings.Join(s, ", ")
}

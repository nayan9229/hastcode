package intake_test

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"hastcode.com/site/internal/intake"
)

// validSource is a Watchlist entry that passes; each case breaks it.
const validSource = `
  - name: Example Engineering
    site: https://engineering.example.com/
    feed: "{{server}}/rss.xml"
    vertical: distributed-systems
    kind: case-study
    reason: Postmortems with timelines.
`

func TestRun_RejectsAnInvalidWatchlistBeforeAnyRequest(t *testing.T) {
	cases := []struct {
		name    string
		sources string
		want    []string // each must appear in the error
	}{
		{"unknown vertical", strings.Replace(validSource, "distributed-systems", "distributed-sytems", 1),
			[]string{`source "Example Engineering"`, `unknown vertical "distributed-sytems"`}},
		{"unknown kind", strings.Replace(validSource, "kind: case-study", "kind: casestudy", 1),
			[]string{`source "Example Engineering"`, `unknown kind "casestudy"`}},
		{"repo-profile is not a Lead kind", strings.Replace(validSource, "kind: case-study", "kind: repo-profile", 1),
			[]string{`unknown kind "repo-profile"`}},
		{"both feed and repository", strings.Replace(validSource, "    vertical:", "    repository: example/runtime\n    vertical:", 1),
			[]string{`source "Example Engineering"`, "both feed and repository"}},
		{"neither feed nor repository", strings.Replace(validSource, `    feed: "{{server}}/rss.xml"`+"\n", "", 1),
			[]string{`source "Example Engineering"`, "neither feed nor repository"}},
		{"duplicate names", validSource + strings.Replace(validSource, "rss.xml", "atom.xml", 1),
			[]string{`source "Example Engineering"`, "duplicate name"}},
		{"missing reason", strings.Replace(validSource, "    reason: Postmortems with timelines.\n", "", 1),
			[]string{`source "Example Engineering"`, "reason is required"}},
		{"unknown key", strings.Replace(validSource, "    reason:", "    verticle: databases-storage\n    reason:", 1),
			[]string{"verticle"}},
		{"every problem reported", strings.Replace(strings.Replace(validSource, "kind: case-study", "kind: casestudy", 1), "distributed-systems", "nope", 1),
			[]string{`unknown kind "casestudy"`, `unknown vertical "nope"`}},
		{"missing vertical on an Explainer Source", strings.Replace(validSource, "    vertical: distributed-systems\n", "", 1),
			[]string{`source "Example Engineering"`, "vertical is required"}},
		{"unknown beat", strings.Replace(bulletinSource, "beat: security", "beat: secruity", 1),
			[]string{`source "Example Runtime advisories"`, `unknown beat "secruity"`, "security, cloud-and-developer-tools, os-browsers-and-runtimes, ai-platforms, standards-and-regulation"}},
		{"unknown beat on a brief Source", strings.Replace(validSource, "kind: case-study", "kind: brief\n    beat: runtimes", 1),
			[]string{`source "Example Engineering"`, `unknown beat "runtimes"`}},
		{"bulletin Source without a beat", strings.Replace(bulletinSource, "    beat: security\n", "", 1),
			[]string{`source "Example Runtime advisories"`, "a bulletin Source needs a beat"}},
		{"bulletin Source without terms", strings.Replace(bulletinSource, bulletinTerms, "", 1),
			[]string{`source "Example Runtime advisories"`, "a bulletin Source needs terms"}},
		{"bulletin Source with blank terms", strings.Replace(bulletinSource, bulletinTerms, "    terms: \" \"\n", 1),
			[]string{`source "Example Runtime advisories"`, "a bulletin Source needs terms"}},
		{"discovery-only host on an Explainer Source", strings.Replace(validSource, "https://engineering.example.com/", "https://news.ycombinator.com/", 1),
			[]string{`source "Example Engineering"`, `site "https://news.ycombinator.com/"`, "Hacker News", "discovery-only"}},
		// JSON Sources (json_test.go): a json URL in a declared format.
		{"feed and json", strings.Replace(kevSource, "    format:", "    feed: \"{{server}}/rss.xml\"\n    format:", 1),
			[]string{`source "CISA KEV"`, "has both feed and json"}},
		{"json without a format", strings.Replace(kevSource, "    format: cisa-kev\n", "", 1),
			[]string{`source "CISA KEV"`, "a json Source needs a format (one of cisa-kev, github-advisories)"}},
		{"format without json", strings.Replace(bulletinSource, "    kind:", "    format: cisa-kev\n    kind:", 1),
			[]string{`source "Example Runtime advisories"`, `format "cisa-kev" goes with json`}},
		{"unknown format", strings.Replace(kevSource, "format: cisa-kev", "format: kev", 1),
			[]string{`source "CISA KEV"`, `unknown format "kev"`}},
		{"json not a URL", strings.Replace(kevSource, `json: "{{server}}/kev.json"`, "json: kev.json", 1),
			[]string{`source "CISA KEV"`, `json "kev.json" must be an absolute http(s) URL`}},
		{"advisories without ecosystems", strings.Replace(advisorySource, "    ecosystems: [npm, pip, go]\n", "", 1),
			[]string{`source "GitHub Advisory Database"`, "a github-advisories Source needs ecosystems"}},
		{"unknown ecosystem", strings.Replace(advisorySource, "[npm, pip, go]", "[npm, pypi]", 1),
			[]string{`source "GitHub Advisory Database"`, `unknown ecosystem "pypi"`, "rubygems, npm, pip"}},
		{"ecosystems on another Source", strings.Replace(kevSource, "    kind:", "    ecosystems: [npm]\n    kind:", 1),
			[]string{`source "CISA KEV"`, "ecosystems go with format github-advisories"}},
		// The token goes to GitHub's API only: the advisories endpoint is fixed.
		{"advisories elsewhere", strings.Replace(advisorySource, "https://api.github.com/advisories", "https://advisories.example.com/api", 1),
			[]string{`source "GitHub Advisory Database"`, `json must be https://api.github.com/advisories`}},
	}
	// Discovery-only sites and wires never become Sources (research
	// tech-news-section.md §2.7–§2.8), whichever URL names them.
	for _, d := range []struct{ field, url, name string }{
		{"feed", "https://news.ycombinator.com/rss", "Hacker News"},
		{"feed", "https://hacker-news.firebaseio.com/v0/topstories.json", "Hacker News"},
		{"feed", "https://hn.algolia.com/api/v1/search_by_date?tags=story", "Hacker News"},
		{"feed", "https://lobste.rs/rss", "Lobsters"},
		{"feed", "https://www.techmeme.com/feed.xml", "Techmeme"},
		{"feed", "https://www.reddit.com/r/programming/.rss", "Reddit"},
		{"feed", "https://news.google.com/rss/search?q=kubernetes", "Google News"},
		{"site", "https://apnews.com/hub/technology", "AP"},
		{"site", "https://www.ap.org/", "AP"},
		{"site", "https://www.reuters.com/technology/", "Reuters"},
		{"site", "https://www.ptinews.com/", "PTI"},
		{"site", "HTTPS://WWW.Reuters.COM./technology/", "Reuters"},
		{"json", "https://hacker-news.firebaseio.com/v0/newstories.json", "Hacker News"},
	} {
		source, name := bulletinSource, "Example Runtime advisories"
		switch d.field {
		case "site":
			source = strings.Replace(bulletinSource, "https://security.example.com/", d.url, 1)
		case "feed":
			source = strings.Replace(bulletinSource, `"{{server}}/advisories.xml"`, d.url, 1)
		case "json":
			source, name = strings.Replace(kevSource, `"{{server}}/kev.json"`, d.url, 1), "CISA KEV"
		}
		cases = append(cases, struct {
			name    string
			sources string
			want    []string
		}{"discovery-only " + d.url, source,
			[]string{`source "` + name + `"`, d.field + ` "` + d.url + `"`, d.name, "discovery-only", "never a Source"}})
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			feeds := newFeedServer(t)
			in := newIntake(t, writeWatchlist(t, feeds, "sources:\n"+tc.sources))
			// No request may leave the test, even when the check is broken
			// and a discovery-only URL gets through.
			var outside []string
			in.HTTP = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				outside = append(outside, r.URL.String())
				return nil, errors.New("a Watchlist test makes no request")
			})}

			_, err := in.Run(context.Background())

			if err == nil {
				t.Fatal("Run passed an invalid Watchlist")
			}
			for _, w := range tc.want {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("error does not say %q:\n%v", w, err)
				}
			}
			if n := feeds.requestCount() + len(outside); n != 0 {
				t.Errorf("Run made %d requests before failing on the Watchlist: %q", n, outside)
			}
			if _, err := os.Stat(in.StateDir); !os.IsNotExist(err) {
				t.Errorf("Run wrote the state directory before failing on the Watchlist (%v)", err)
			}
		})
	}
}

// bulletinSource is a Bulletin Source that passes (ADR-0015): kind
// bulletin, a beat, the terms note, and no Vertical (a Bulletin has none).
const bulletinSource = `
  - name: Example Runtime advisories
    site: https://security.example.com/
    feed: "{{server}}/advisories.xml"
    kind: bulletin
    beat: security
` + bulletinTerms + `    reason: The runtime vendor's own security advisories, each one a patch a Reader must apply.
`

// bulletinTerms is bulletinSource's terms line.
const bulletinTerms = "    terms: \"Read 2026-11-24 at https://security.example.com/terms: advisories may be linked and reported with credit.\"\n"

// Only the discovery-only hosts are refused: a first-party page on a
// neighbouring host of the same company passes.
func TestRun_AcceptsFirstPartyHostsBesideTheDiscoveryOnlyOnes(t *testing.T) {
	feeds := newFeedServer(t)
	sources := strings.Replace(bulletinSource, "https://security.example.com/", "https://security.googleblog.com/", 1) +
		strings.Replace(validSource, "https://engineering.example.com/", "https://www.ycombinator.com/blog/", 1)
	in := newIntake(t, writeWatchlist(t, feeds, "sources:\n"+sources))

	if _, err := in.Run(context.Background()); err != nil {
		t.Fatalf("Run refused first-party Sources: %v", err)
	}
}

// The committed Source Watchlist passes the check against site.yaml's
// Verticals, so a bad edit to it fails make test, not the Author's run.
func TestLoadWatchlist_TheCommittedWatchlistPasses(t *testing.T) {
	verticals, err := intake.LoadVerticals(filepath.Join("..", "..", "site.yaml"))
	if err != nil {
		t.Fatal(err)
	}

	if _, err := intake.LoadWatchlist(filepath.Join("..", "..", intake.DefaultWatchlist), verticals); err != nil {
		t.Fatal(err)
	}
}

// Ticket 09: the starting Bulletin Sources put at least one Source on
// every beat (a bulletin Source, or a reused release feed that names one),
// so intake can list Bulletin Leads on all five (spec stories 40, 46).
func TestLoadWatchlist_TheCommittedWatchlistHasASourceOnEveryBeat(t *testing.T) {
	verticals, err := intake.LoadVerticals(filepath.Join("..", "..", "site.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	wl, err := intake.LoadWatchlist(filepath.Join("..", "..", intake.DefaultWatchlist), verticals)
	if err != nil {
		t.Fatal(err)
	}

	// The spec's five beats, spelled as the Bulletin tags (ticket 03).
	for _, beat := range []string{"security", "cloud-and-developer-tools", "os-browsers-and-runtimes", "ai-platforms", "standards-and-regulation"} {
		if !slices.ContainsFunc(wl.Sources, func(s intake.Source) bool { return s.Beat == beat }) {
			t.Errorf("no Source on beat %s", beat)
		}
	}
}

func TestRun_LoadsABulletinSourceAndListsItsLeadsWithTheirBeat(t *testing.T) {
	feeds := newFeedServer(t)
	in := newIntake(t, writeWatchlist(t, feeds, "sources:\n"+validSource+bulletinSource))

	mustRun(t, in)

	var bulletins []queuedLead
	for _, l := range readQueue(t, in) {
		if l.Source == "Example Runtime advisories" {
			bulletins = append(bulletins, l)
		}
	}
	// Its undated item is never a Bulletin Lead (json_test.go).
	if len(bulletins) != 1 || bulletins[0].Title != "Example Runtime 4.2.1 fixes a header parsing flaw" {
		t.Fatalf("queue lists %d Leads from the Bulletin Source, want its one dated item:\n%+v", len(bulletins), bulletins)
	}
	state := readState(t, in)
	for _, l := range bulletins {
		if l.Kind != "bulletin" {
			t.Errorf("Lead %q has kind %q, want the Source's bulletin", l.Title, l.Kind)
		}
		// A Bulletin has no Vertical: its Leads are filed under their own heading.
		if l.Vertical != "Bulletins" {
			t.Errorf("Lead %q is filed under %q, want Bulletins", l.Title, l.Vertical)
		}
		if got := state[l.ID].Beat; got != "security" {
			t.Errorf("Lead %q has beat %q in the seen-state, want the Source's security", l.Title, got)
		}
	}
}

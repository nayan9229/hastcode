package intake

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"
)

func init() { registerFetcher(AdvisorySource, advisoryFetcher{}) }

// advisoryFetcher fetches a github-advisories Source: the GitHub Advisory
// Database through the GitHub REST API (GET /advisories), with the
// repository Sources' client (githubClient: the GITHUB_TOKEN, Intake's
// User-Agent and timeout, the rate-limit handling), never a github.com
// page.
//
// One request per run, conditional on the stored ETag (a 304 lists
// nothing and, authenticated, costs no rate limit): the advisoriesPerPage
// newest reviewed advisories by publication date, about a week of them.
// An older one is past the 72-hour rule a Bulletin Lead must meet, so
// there is no paging.
//
// Fixed rule (ADR-0007), in code whatever the API filtered: an advisory
// is an entry when its type is reviewed (by GitHub's curators), its
// severity high or critical, it is not withdrawn, and at least one of its
// packages is in an ecosystem the Source lists. Each is keyed on its
// GHSA ID, titled by its summary, linked to its github.com/advisories
// page, dated by published_at.
type advisoryFetcher struct{}

// advisoriesPerPage is how many advisories the one request reads (the
// API's maximum).
const advisoriesPerPage = 100

// advisoriesPath is the one request: reviewed advisories, newest
// published first.
var advisoriesPath = fmt.Sprintf("/advisories?type=reviewed&sort=published&direction=desc&per_page=%d", advisoriesPerPage)

// advisory is the part of GitHub's global advisory object a Lead and the
// filter need.
type advisory struct {
	GHSAID          string                  `json:"ghsa_id"`
	HTMLURL         string                  `json:"html_url"`
	Summary         string                  `json:"summary"`
	Type            string                  `json:"type"`
	Severity        string                  `json:"severity"`
	PublishedAt     *time.Time              `json:"published_at"`
	WithdrawnAt     *time.Time              `json:"withdrawn_at"`
	Vulnerabilities []advisoryVulnerability `json:"vulnerabilities"`
}

// advisoryVulnerability is one affected package of an advisory.
type advisoryVulnerability struct {
	Package struct {
		Ecosystem string `json:"ecosystem"`
	} `json:"package"`
}

// advisorySeverities are the severities an advisory must have to be listed.
var advisorySeverities = []string{"high", "critical"}

func (advisoryFetcher) fetch(ctx context.Context, in *Intake, src Source, prev SourceState) (Fetched, error) {
	client, err := in.githubClient()
	if err != nil {
		return Fetched{}, err
	}
	var advisories []advisory
	header, notModified, err := client.GetIfNoneMatch(ctx, advisoriesPath, prev.ETag, &advisories)
	if err != nil {
		return Fetched{}, err
	}
	state := prev
	if notModified {
		state.ETag = revalidated(header, "ETag", prev.ETag)
		return Fetched{State: state}, nil
	}
	state.ETag = header.Get("ETag")
	var entries []Entry
	for _, a := range advisories {
		if a.listed(src.Ecosystems) {
			entries = append(entries, a.entry())
		}
	}
	return Fetched{Entries: entries, State: state}, nil
}

// listed is the fixed filter: reviewed, high or critical, not withdrawn,
// in one of ecosystems.
func (a advisory) listed(ecosystems []string) bool {
	if !strings.EqualFold(a.Type, "reviewed") || a.WithdrawnAt != nil ||
		!slices.Contains(advisorySeverities, strings.ToLower(a.Severity)) || strings.TrimSpace(a.GHSAID) == "" {
		return false
	}
	return slices.ContainsFunc(a.Vulnerabilities, func(v advisoryVulnerability) bool {
		return slices.Contains(ecosystems, strings.ToLower(v.Package.Ecosystem))
	})
}

func (a advisory) entry() Entry {
	e := Entry{
		Key:   strings.TrimSpace(a.GHSAID),
		Title: oneLine(a.Summary),
		Link:  a.HTMLURL,
	}
	if a.PublishedAt != nil {
		e.Published = a.PublishedAt.UTC()
	}
	return e
}

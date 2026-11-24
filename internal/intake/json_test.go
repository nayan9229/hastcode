package intake_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"hastcode.com/site/internal/intake"
)

// JSON Sources (ticket 08; spec "Intake"): the CISA Known Exploited
// Vulnerabilities catalogue and the GitHub Advisory Database, read with
// fixed, code-level filters (ADR-0007), against in-process stand-ins
// serving fixtures shaped like the documented JSON (testdata/json/,
// testdata/github/advisories.json). No request leaves the test (offline).

// kevSource is a CISA KEV Source pointed at the feed server's /kev.json.
const kevSource = `
  - name: CISA KEV
    site: https://www.cisa.gov/known-exploited-vulnerabilities-catalog
    json: "{{server}}/kev.json"
    format: cisa-kev
    kind: bulletin
    beat: security
    terms: "Read 2026-11-24 at https://www.cisa.gov/sites/default/files/licenses/kev/license.txt: CC0 1.0."
    reason: Vulnerabilities exploited now, each with a required action.
`

// offline sends in's requests (feeds, and GitHub through the same
// transport) only to the in-process stand-ins; any other request fails
// without leaving the machine, and fails the test.
func offline(t *testing.T, in *intake.Intake, standIns ...*httptest.Server) {
	t.Helper()
	allowed := map[string]bool{}
	for _, s := range standIns {
		u, err := url.Parse(s.URL)
		if err != nil {
			t.Fatal(err)
		}
		allowed[u.Host] = true
	}
	var mu sync.Mutex
	var blocked []string
	in.HTTP = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if allowed[r.URL.Host] {
			return http.DefaultTransport.RoundTrip(r)
		}
		mu.Lock()
		blocked = append(blocked, r.URL.String())
		mu.Unlock()
		return nil, errors.New("offline: a test makes no live request")
	})}
	t.Cleanup(func() {
		mu.Lock()
		defer mu.Unlock()
		for _, u := range blocked {
			t.Errorf("Intake requested %s, outside the in-process stand-ins", u)
		}
	})
}

// serveJSON answers path with testdata/json/<name> as JSON.
func (f *feedServer) serveJSON(path, name string) {
	f.t.Helper()
	body, err := os.ReadFile(filepath.Join("testdata", "json", name))
	if err != nil {
		f.t.Fatal(err)
	}
	f.handle(path, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(body)
	})
}

// bulletinLeads are the queue's Leads under "Bulletins", where a bulletin
// Source with no Vertical files them.
func bulletinLeads(q []queuedLead) []queuedLead {
	var out []queuedLead
	for _, l := range q {
		if l.Vertical == "Bulletins" {
			out = append(out, l)
		}
	}
	return out
}

func TestRun_ListsEveryKEVEntryAsABulletinLead(t *testing.T) {
	feeds := newFeedServer(t)
	feeds.serveJSON("/kev.json", "kev.json")
	in := newIntake(t, writeWatchlist(t, feeds, "sources:\n"+kevSource))
	offline(t, in, feeds.srv)

	report := mustRun(t, in)

	// KEV takes every entry, whatever its vendor, ransomware use or age of
	// CVE; each is linked to its CVE record, as the catalogue page links
	// it, and dated by dateAdded.
	want := []queuedLead{
		{Vertical: "Bulletins", Title: "Example Networks EdgeGate Authentication Bypass Vulnerability (CVE-2026-41234)",
			Link: "https://www.cve.org/CVERecord?id=CVE-2026-41234", Source: "CISA KEV", Kind: "bulletin",
			Date: "2026-10-25 (1 day old)", New: true},
		{Vertical: "Bulletins", Title: "Example Runtime Use-After-Free Vulnerability (CVE-2026-39001)",
			Link: "https://www.cve.org/CVERecord?id=CVE-2026-39001", Source: "CISA KEV", Kind: "bulletin",
			Date: "2026-10-23 (3 days old)", New: true},
		{Vertical: "Bulletins", Title: "Example Corp Legacy VPN Arbitrary File Read Vulnerability (CVE-2019-11510)",
			Link: "https://www.cve.org/CVERecord?id=CVE-2019-11510", Source: "CISA KEV", Kind: "bulletin",
			Date: "2026-10-20 (6 days old)", New: true},
	}
	got := readQueue(t, in)
	if len(got) != len(want) {
		t.Fatalf("queue lists %d Leads %q, want the catalogue's %d entries", len(got), titles(got), len(want))
	}
	for i := range want {
		if g := withoutID(got[i]); g != want[i] {
			t.Errorf("KEV Lead %d:\n got %+v\nwant %+v", i, g, want[i])
		}
	}
	if len(report.New) != 3 || len(report.Failed) != 0 {
		t.Errorf("report: %d new, failed %+v; want 3 new, none failed", len(report.New), report.Failed)
	}
	state := readState(t, in)
	for _, l := range got {
		if state[l.ID].Beat != "security" {
			t.Errorf("Lead %q has beat %q, want the Source's security", l.Title, state[l.ID].Beat)
		}
	}
	reqs := feeds.requestsTo("/kev.json")
	if len(reqs) != 1 {
		t.Fatalf("/kev.json requested %d times, want once", len(reqs))
	}
	if ua := reqs[0].UserAgent(); ua != intake.UserAgent {
		t.Errorf("KEV request User-Agent = %q, want Intake's %q", ua, intake.UserAgent)
	}
}

// The 72-hour rule needs the document's date (spec story 44): an undated
// item of a bulletin Source is never a Lead, and the run that first sees
// it says so once.
func TestRun_NeverOffersAnUndatedItemAsABulletinLeadAndReportsItOnce(t *testing.T) {
	feeds := newFeedServer(t)
	feeds.handle("/kev.json", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"title": "CISA Catalog of Known Exploited Vulnerabilities", "catalogVersion": "2026.10.25",
  "dateReleased": "2026-10-25T18:02:11.0420Z", "count": 2, "vulnerabilities": [
    {"cveID": "CVE-2026-41234", "vendorProject": "Example Networks", "product": "EdgeGate",
     "vulnerabilityName": "Example Networks EdgeGate Authentication Bypass Vulnerability", "dateAdded": "2026-10-25",
     "shortDescription": "…", "requiredAction": "…", "dueDate": "2026-11-15"},
    {"cveID": "CVE-2026-41300", "vendorProject": "Example Networks", "product": "EdgeGate",
     "vulnerabilityName": "Example Networks EdgeGate Command Injection Vulnerability", "dateAdded": "",
     "shortDescription": "…", "requiredAction": "…", "dueDate": "2026-11-15"}]}`))
	})
	in, gh := newIntakeWithGitHub(t, writeWatchlist(t, feeds, "sources:\n"+kevSource+advisorySource))
	gh.setAdvisories([]byte(`[
  {"ghsa_id": "GHSA-q9m2-5cxw-7hrv", "html_url": "https://github.com/advisories/GHSA-q9m2-5cxw-7hrv",
   "summary": "example-session fixation after login", "type": "reviewed", "severity": "high",
   "published_at": null, "withdrawn_at": null,
   "vulnerabilities": [{"package": {"ecosystem": "npm", "name": "example-session"}}]}
]`))
	offline(t, in, feeds.srv, gh.srv)

	first := mustRun(t, in)

	if got := titles(readQueue(t, in)); len(got) != 1 || got[0] != "Example Networks EdgeGate Authentication Bypass Vulnerability (CVE-2026-41234)" {
		t.Errorf("queue lists %q, want only the dated KEV entry", got)
	}
	if len(first.New) != 1 {
		t.Errorf("first run: %d new Leads, want 1 (undated items are not Leads)", len(first.New))
	}
	var summary strings.Builder
	first.WriteSummary(&summary)
	for _, want := range []string{
		`undated CISA KEV: "Example Networks EdgeGate Command Injection Vulnerability (CVE-2026-41300)" (https://www.cve.org/CVERecord?id=CVE-2026-41300)`,
		`undated GitHub Advisory Database: "example-session fixation after login" (https://github.com/advisories/GHSA-q9m2-5cxw-7hrv)`,
	} {
		if !strings.Contains(summary.String(), want+" not listed: a Bulletin Lead needs its document's date\n") {
			t.Errorf("first run's summary does not report %s:\n%s", want, summary.String())
		}
	}

	second := mustRun(t, in)

	summary.Reset()
	second.WriteSummary(&summary)
	if strings.Contains(summary.String(), "undated") {
		t.Errorf("second run reports the undated items again:\n%s", summary.String())
	}
	if len(second.New) != 0 {
		t.Errorf("second run lists %+v, want nothing", second.New)
	}
}

// A publisher that adds the missing date gets its item listed then.
func TestRun_ListsAnUndatedItemOnceItIsDated(t *testing.T) {
	feeds := newFeedServer(t)
	kev := func(dateAdded string) []byte {
		return []byte(`{"title": "CISA Catalog of Known Exploited Vulnerabilities", "vulnerabilities": [
  {"cveID": "CVE-2026-41300", "vendorProject": "Example Networks", "product": "EdgeGate",
   "vulnerabilityName": "Example Networks EdgeGate Command Injection Vulnerability", "dateAdded": "` + dateAdded + `"}]}`)
	}
	feeds.setBody("/kev.json", kev(""))
	in := newIntake(t, writeWatchlist(t, feeds, "sources:\n"+kevSource))
	offline(t, in, feeds.srv)
	if r := mustRun(t, in); len(r.New) != 0 || len(r.Undated) != 1 {
		t.Fatalf("first run: %d new, %d undated; want the undated entry reported, not listed", len(r.New), len(r.Undated))
	}
	feeds.setBody("/kev.json", kev("2026-10-26"))

	report := mustRun(t, in)

	if len(report.New) != 1 || report.New[0].Title != "Example Networks EdgeGate Command Injection Vulnerability (CVE-2026-41300)" {
		t.Errorf("run after the date was added lists %+v, want the now dated entry", report.New)
	}
}

// advisorySource is a GitHub Advisory Database Source following npm, pip
// and go; it is read through the GitHub REST API (the test's fake).
const advisorySource = `
  - name: GitHub Advisory Database
    site: https://github.com/advisories
    json: https://api.github.com/advisories
    format: github-advisories
    ecosystems: [npm, pip, go]
    kind: bulletin
    beat: security
    terms: "Read 2026-11-24 at https://github.com/github/advisory-database: CC-BY 4.0."
    reason: Reviewed advisories for the packages our Readers install.
`

// The fixed filter (ADR-0007): reviewed, high or critical, in a listed
// ecosystem, not withdrawn. The fake serves every advisory whatever the
// query, so only Intake's own filter can drop one.
func TestRun_ListsOnlyReviewedHighOrCriticalAdvisoriesInTheListedEcosystems(t *testing.T) {
	feeds := newFeedServer(t)
	in, gh := newIntakeWithGitHub(t, writeWatchlist(t, feeds, "sources:\n"+advisorySource))
	gh.serveAdvisories("advisories.json")
	offline(t, in, gh.srv)

	report := mustRun(t, in)

	want := []queuedLead{
		{Vertical: "Bulletins", Title: "example-router allows path traversal through encoded slashes", // critical, npm
			Link: "https://github.com/advisories/GHSA-2c3m-7wq4-x9fh", Source: "GitHub Advisory Database", Kind: "bulletin",
			Date: "2026-10-26 (today)", New: true},
		{Vertical: "Bulletins", Title: "exampleyaml loads arbitrary objects from untrusted input", // high, pip
			Link: "https://github.com/advisories/GHSA-9v4q-hm6p-3wrj", Source: "GitHub Advisory Database", Kind: "bulletin",
			Date: "2026-10-25 (today)", New: true},
		{Vertical: "Bulletins", Title: "Example gRPC bridge skips TLS verification", // high, maven and go
			Link: "https://github.com/advisories/GHSA-r8pm-4f6c-9qjw", Source: "GitHub Advisory Database", Kind: "bulletin",
			Date: "2026-10-24 (2 days old)", New: true},
	}
	got := readQueue(t, in)
	if len(got) != len(want) {
		t.Fatalf("queue lists %d advisories %q, want %d: not the medium, low, maven-only, unreviewed or withdrawn ones",
			len(got), titles(got), len(want))
	}
	for i := range want {
		if g := withoutID(got[i]); g != want[i] {
			t.Errorf("advisory Lead %d:\n got %+v\nwant %+v", i, g, want[i])
		}
	}
	if len(report.New) != 3 || len(report.Failed) != 0 {
		t.Errorf("report: %d new, failed %+v; want 3 new, none failed", len(report.New), report.Failed)
	}
	reqs := gh.requestLog()
	if len(reqs) != 1 {
		t.Fatalf("GitHub got %d requests, want one", len(reqs))
	}
	r := reqs[0]
	if want := "/advisories?type=reviewed&sort=published&direction=desc&per_page=100"; r.URI != want {
		t.Errorf("GitHub got GET %s, want GET %s", r.URI, want)
	}
	if got := r.Header.Get("Authorization"); got != "Bearer "+testToken {
		t.Errorf("Authorization = %q, want the GitHub token", got)
	}
	if ua := r.Header.Get("User-Agent"); ua != intake.UserAgent {
		t.Errorf("User-Agent = %q, want Intake's %q", ua, intake.UserAgent)
	}
}

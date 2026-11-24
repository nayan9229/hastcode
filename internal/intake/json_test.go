package intake_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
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

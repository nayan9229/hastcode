package builder_test

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"hastcode.com/site/internal/buildtest"
)

// Bulletin scope (ADR-0020): a Bulletin reports any technical change from
// its first-party document, even when the Reader has nothing to do. Its
// middle section then says who is affected and who can ignore it.

// noActionBulletinBody reports a limit raised in a platform: nobody has
// anything to do, and the middle section says so.
const noActionBulletinBody = `## What changed

Cloudflare Workers [raised the CPU time limit](https://developers.cloudflare.com/workers/platform/changelog/) for paid plans from 30 seconds to 5 minutes per request on 10 December 2026.

## Who is affected and what to do

Teams on a paid Workers plan whose requests run long CPU work are affected; the new limit applies without a change. Free plans and requests that finish within 30 seconds can ignore it. Nothing needs to be done.

## Why it matters

Work that once had to move to a queue or a container can now finish inside one request, which keeps the request path simpler.
`

func TestBulletin_WithNothingForTheReaderToDoStillBuilds(t *testing.T) {
	b, cfg := liveBulletin()
	cfg.BulletinsEnabled = true
	b.Title = "Cloudflare Workers raises the CPU limit to 5 minutes"
	b.Description = "Cloudflare Workers paid plans now allow 5 minutes of CPU time per request, up from 30 seconds. Nothing needs to change."
	b.Tags = []string{"cloud-and-developer-tools", "workers"}
	b.Author = "tomas-eklund"
	b.SourceURL = "https://developers.cloudflare.com/workers/platform/changelog/"
	b.Body = noActionBulletinBody

	out, res := buildtest.Build(t, cfg, buildtest.NewTree().WithBulletin(b))

	if len(res.Errors) != 0 {
		t.Fatalf("a Bulletin whose Reader has nothing to do does not build:\n%s", res)
	}
	doc := buildtest.Page(t, out, bulletinURL)
	if got := doc.Find("article.h-entry h1.p-name").Text(); got != b.Title {
		t.Errorf("h1 = %q, want %q", got, b.Title)
	}
}

// versionTable is the one artifact a Bulletin usually carries (spec "The
// five bylines"): wide enough that a phone has to scroll it.
const versionTable = `
| Release line | Affected | Fixed in | Released |
|---|---|---|---|
| 1.27 | 1.27.0 to 1.27.2 | 1.27.3 | 2026-11-23 |
| 1.26 | 1.26.0 to 1.26.8 | 1.26.9 | 2026-11-23 |
`

// tableScrollsInsideTheColumn matches a stylesheet rule for table that
// makes the table its own horizontal scroller, never wider than its column.
var tableScrollsInsideTheColumn = regexp.MustCompile(`(?:^|[}\s,])table\s*\{[^}]*\}`)

// tableStaysInsideThePage reports why a page's body table would push past
// a phone's width, or "" when it stays inside the column.
func tableStaysInsideThePage(t *testing.T, out, url string) string {
	t.Helper()
	doc := buildtest.Page(t, out, url)
	if doc.Find("article.h-entry .e-content table td").Length() == 0 {
		return "no table rendered in the article body"
	}
	rule := tableScrollsInsideTheColumn.FindString(doc.Find("style").Text())
	for _, decl := range []string{"display: block", "max-width: 100%", "overflow-x: auto"} {
		if !strings.Contains(rule, decl) {
			return fmt.Sprintf("the page's stylesheet table rule %q lacks %q", rule, decl)
		}
	}
	return ""
}

func TestBulletin_ATableStaysInsideThePageAtAPhonesWidthLikeAnExplainers(t *testing.T) {
	b := buildtest.ValidBulletin()
	b.Body = strings.Replace(b.Body, "## Who is affected", versionTable+"\n## Who is affected", 1)
	e := buildtest.ValidExplainer()
	e.Body += versionTable

	out := buildtest.MustBuild(t, previewConfig(), buildtest.NewTree().WithExplainer(e).WithBulletin(b))

	if why := tableStaysInsideThePage(t, out, "/distributed-systems/raft-leader-election/"); why != "" {
		t.Fatalf("the Explainer, the reference: %s", why)
	}
	if why := tableStaysInsideThePage(t, out, bulletinURL); why != "" {
		t.Errorf("the Bulletin: %s", why)
	}
}

package daily

// Query-first drafting (ADR-0021, docs/editorial/query-first-guide.md):
// every pick make daily makes carries its aim (the primary query, four to
// six follow-up queries, the gap in today's results and the one artifact
// that fills it). These tests run scripts/daily.sh at the daily-script
// seam, with Claude Code stood in for.

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const queryFirstGuide = "docs/editorial/query-first-guide.md"

// anAim is a whole aim, for tests about something else: without one,
// plan.py refuses the pick.
var anAim = map[string]any{
	"primary_query":     "retry budget how it works",
	"follow_up_queries": []string{"retry budget vs backoff", "retry budget numbers", "retry storm cause", "when to add a retry budget"},
	"gap":               "No result shows the budget's arithmetic with real numbers.",
	"artifact":          "Retry amplification table per layer",
}

// goFixAim is the aim the stand-in chooser gives the Go Bulletin.
var goFixAim = map[string]any{
	"primary_query": "go 1.27.3 request smuggling fix",
	"follow_up_queries": []string{
		"CVE-2026-0001 am I affected",
		"go net/http CVE-2026-0001 fixed version",
		"go request smuggling how to check if exploited",
		"go 1.26 request smuggling backport",
	},
	"gap":      "No result gives the fixed version per release line beside the advisory.",
	"artifact": "Affected-to-fixed version table per Go release line",
}

func TestDryRun_TheChooserMustGiveEveryPickItsAimAndTheDryRunPrintsIt(t *testing.T) {
	r := dryRun(t, dryRunSetup{
		bulletinsEnabled: true,
		leads:            []lead{goFix},
		picks: []pickJSON{{"id": goFix.ID, "kind": "bulletin", "beat": "security",
			"slug": "go-net-http-request-smuggling", "angle": "patch to 1.27.3", "aim": goFixAim}},
	})

	var schema struct {
		Properties struct {
			Picks struct {
				Items struct {
					Required   []string `json:"required"`
					Properties struct {
						Aim struct {
							Required   []string `json:"required"`
							Properties struct {
								FollowUps struct {
									MinItems int `json:"minItems"`
									MaxItems int `json:"maxItems"`
								} `json:"follow_up_queries"`
							} `json:"properties"`
						} `json:"aim"`
					} `json:"properties"`
				} `json:"items"`
			} `json:"picks"`
		} `json:"properties"`
	}
	if err := json.Unmarshal([]byte(r.schema), &schema); err != nil {
		t.Fatalf("the chooser's schema is not JSON: %v\n%s", err, r.schema)
	}
	pick := schema.Properties.Picks.Items
	if !slices.Contains(pick.Required, "aim") {
		t.Errorf("the chooser's schema does not require an aim on every pick: required %v", pick.Required)
	}
	for _, field := range []string{"primary_query", "follow_up_queries", "gap", "artifact"} {
		if !slices.Contains(pick.Properties.Aim.Required, field) {
			t.Errorf("the aim does not require %s: required %v", field, pick.Properties.Aim.Required)
		}
	}
	if f := pick.Properties.Aim.Properties.FollowUps; f.MinItems != 4 || f.MaxItems != 6 {
		t.Errorf("follow-up queries: want 4 to 6, schema says %d to %d", f.MinItems, f.MaxItems)
	}
	if !strings.Contains(r.prompt, queryFirstGuide) {
		t.Errorf("the chooser is not pointed at %s:\n%s", queryFirstGuide, r.prompt)
	}

	for _, want := range []string{
		"Primary query: go 1.27.3 request smuggling fix",
		"Follow-up queries: CVE-2026-0001 am I affected; go net/http CVE-2026-0001 fixed version; " +
			"go request smuggling how to check if exploited; go 1.26 request smuggling backport",
		"Gap: No result gives the fixed version per release line beside the advisory.",
		"Artifact: Affected-to-fixed version table per Go release line",
	} {
		if !regexp.MustCompile(`(?m)^ +` + regexp.QuoteMeta(want) + `$`).MatchString(r.out) {
			t.Errorf("the dry run does not print %q under the pick:\n%s", want, r.out)
		}
	}
}

// A chooser that ignores the schema gets its pick refused, by name, before
// any make lead: no draft is aimed at nothing.
func TestDryRun_APickWithoutItsAimIsRefusedByName(t *testing.T) {
	r := dryRun(t, dryRunSetup{
		picks: []pickJSON{
			{"id": "leade001", "kind": "concept", "vertical": "distributed-systems", "slug": "retry-budgets", "angle": "a"},
			{"id": "leade002", "kind": "concept", "vertical": "databases-storage", "slug": "write-ahead-logs", "angle": "b",
				"aim": map[string]any{"primary_query": "write-ahead log how it works", "follow_up_queries": []string{"a", "b"}, "gap": "g", "artifact": "x"}},
		},
	})
	for _, want := range []string{
		`✗ concept +leade001  retry-budgets: no aim`,
		`✗ concept +leade002  write-ahead-logs: no aim`,
	} {
		if !regexp.MustCompile(want).MatchString(r.out) {
			t.Errorf("the plan does not match %s:\n%s", want, r.out)
		}
	}
	if !strings.Contains(r.out, "0 picked, 2 refused") {
		t.Errorf("want 0 picked, 2 refused:\n%s", r.out)
	}
}

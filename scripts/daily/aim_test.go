package daily

// Query-first drafting (ADR-0021, docs/editorial/query-first-guide.md):
// every pick make daily makes carries its aim (the primary query, four to
// six follow-up queries, the gap in today's results and the one artifact
// that fills it). These tests run scripts/daily.sh at the daily-script
// seam, with Claude Code stood in for.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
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

// Each kind through daily.sh's per-Piece step (`daily.sh __piece <run>
// <n>`): the drafter is handed the aim, the query-first guide and the
// kind's own limits; the fact-checker checks what it checked before and is
// never handed the aim; nothing of the aim reaches the Piece's file.
func TestPiece_TheDrafterCompilesIntoTheAimAndTheFactCheckerChecksAsBefore(t *testing.T) {
	for _, k := range []struct {
		kind, path string
		extra      string // the pick's other fields, JSON
		limits     []string
	}{
		{"brief", "content/briefs/acme-queue-outage.md", `"explainers": ["metastable-failures"]`,
			[]string{"250 words at most", "sections exactly What happened and Why it matters"}},
		{"bulletin", "content/bulletins/go-net-http-request-smuggling.md", `"beat": "security"`,
			[]string{"250 words at most", "exactly three sections, in order: What changed, Who is affected and what to do, Why it matters"}},
		{"concept", "content/explainers/distributed-systems/retry-storms.md", `"vertical": "distributed-systems"`,
			[]string{"SIZE LIMIT", "51,500"}},
	} {
		t.Run(k.kind, func(t *testing.T) {
			root := scratchRoot(t)
			skeleton := "---\ntitle: \"TODO(author)\"\ndraft: true\n---\n\nTODO(author)\n"
			writeFile(t, filepath.Join(root, k.path), skeleton, 0o644)
			aim, _ := json.Marshal(goFixAim)
			run := filepath.Join(".intake", "daily", "r")
			writeFile(t, filepath.Join(root, run, "picked.json"), `[{"id": "lead0001", "kind": "`+k.kind+`", `+k.extra+`,
 "slug": "`+strings.TrimSuffix(filepath.Base(k.path), ".md")+`", "angle": "the angle", "aim": `+string(aim)+`, "path": "`+k.path+`"}]`, 0o644)
			drafted := `{"structured_output": {"status": "drafted", "title": "T", "reason": "", "words": 200, "author_checks": [], "build": "ok"}}`
			checked := `{"structured_output": {"claims_checked": 7, "fixed": [], "removed": [], "unconfirmed": [], "build": "ok"}}`
			out, log := runDaily(t, root, []string{drafted, checked}, nil, "__piece", run, "0")
			if !strings.Contains(out, "✓ ") {
				t.Fatalf("the %s was not drafted and checked:\n%s", k.kind, out)
			}
			draft, check := prompt(t, log, 0), prompt(t, log, 1)
			aimLines := append([]string{
				goFixAim["primary_query"].(string), goFixAim["gap"].(string), goFixAim["artifact"].(string),
			}, goFixAim["follow_up_queries"].([]string)...)
			for _, want := range append(append(aimLines, queryFirstGuide, "60 to 80 words", "opens with its answer",
				"Keep the aim out of the Piece"), k.limits...) {
				if !strings.Contains(draft, want) {
					t.Errorf("the drafting session is not told %q:\n%s", want, draft)
				}
			}
			for _, not := range append(aimLines, queryFirstGuide) {
				if strings.Contains(check, not) {
					t.Errorf("the fact-checking session is handed %q, which is the drafter's:\n%s", not, check)
				}
			}
			for _, want := range append([]string{"docs/editorial/" + k.kind + "-writing-guide.md", "open the Source it links",
				"scripts/daily/check-page.sh " + k.path}, k.limits...) {
				if !strings.Contains(check, want) {
					t.Errorf("the fact-checking session is no longer told %q:\n%s", want, check)
				}
			}
			got, _ := os.ReadFile(filepath.Join(root, k.path))
			if string(got) != skeleton {
				t.Errorf("the per-Piece step wrote into the Piece itself:\n%s", got)
			}
		})
	}
}

// googleOnFanOut is Google's warning, word for word from its AI
// optimization guide (docs/research/query-first-news-desk-seo-aeo-gaps.md,
// Part B §2).
const googleOnFanOut = "While it might be tempting to create separate content for every possible variation of how " +
	"people might search (for example, by focusing on other queries that people have asked, or fan-out queries), " +
	"doing so primarily to manipulate rankings or generative AI responses in Google Search violates Google's " +
	"scaled content abuse spam policy."

// The method is written once (spec "Query-first lives in one guide"): the
// guide states it, and the chooser, the drafter and the editorial skill
// point at it.
func TestTheQueryFirstGuideStatesTheMethodOnceAndEveryDraftingRunPointsAtIt(t *testing.T) {
	guide := readRepo(t, queryFirstGuide)
	// The seven steps, in the spec's order, as a numbered list.
	at := 0
	for i, step := range []string{"Source", "Primary query", "Follow-up queries", "Gap", "Artifact", "Overlap", "Skeleton"} {
		heading := regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(strconv.Itoa(i+1)+". **"+step+".**"))
		loc := heading.FindStringIndex(guide)
		if loc == nil || loc[0] < at {
			t.Errorf("%s does not state step %d, %q, in order", queryFirstGuide, i+1, step)
			continue
		}
		at = loc[0]
	}
	flat := strings.Join(strings.Fields(guide), " ")
	for _, want := range []string{
		googleOnFanOut,
		"One event becomes one Piece",
		"the Source's own fields",
		"checked by web search",
		"never fetch a search results page by program",
		"four to six",
		"60 to 80 words",
		"every kind",
		"new drafts only",
	} {
		if !strings.Contains(strings.ToLower(flat), strings.ToLower(want)) {
			t.Errorf("%s does not say %q", queryFirstGuide, want)
		}
	}
	for _, doc := range []string{"scripts/daily/select.md", "scripts/daily/draft.md", ".claude/skills/hastcode-editorial/SKILL.md"} {
		if !strings.Contains(readRepo(t, doc), queryFirstGuide) {
			t.Errorf("%s does not point at %s", doc, queryFirstGuide)
		}
	}
	// The skill points at the guide instead of repeating the method.
	skill := readRepo(t, ".claude/skills/hastcode-editorial/SKILL.md")
	_, step3, _ := strings.Cut(skill, "\n## 3. ")
	step3, _, _ = strings.Cut(step3, "\n## ")
	if regexp.MustCompile(`(?m)^\d\. `).MatchString(step3) {
		t.Errorf("the editorial skill's step 3 still lists the method's steps; point at %s instead:\n%s", queryFirstGuide, step3)
	}
}

// The Author learns from the runbook and README that each draft's entry
// in the review queue lists its aim.
func TestRunbookAndREADMEDescribeTheAimInTheReviewQueue(t *testing.T) {
	verify := section(t, readRepo(t, runbook), "### Step 2: verify")
	for _, want := range []string{"primary query", "follow-up queries", "gap", "artifact", "query-first-guide.md"} {
		if !strings.Contains(strings.ToLower(verify), want) {
			t.Errorf("%s \"Step 2: verify\" does not say the queue lists %q", runbook, want)
		}
	}
	readme := strings.Join(strings.Fields(readRepo(t, "README.md")), " ")
	_, daily, _ := strings.Cut(readme, "**The daily rhythm**")
	daily, _, _ = strings.Cut(daily, "**When Bulletins are drafted (")
	for _, want := range []string{"aim", "primary query", queryFirstGuide, "review queue"} {
		if !strings.Contains(strings.ToLower(daily), strings.ToLower(want)) {
			t.Errorf("README.md's daily rhythm does not mention %q", want)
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

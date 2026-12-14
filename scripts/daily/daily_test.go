package daily

// make daily's dry run (scripts/daily.sh, DRY=1) on a scratch repo root,
// with only its outside calls stood in for: Claude Code (the choosing
// session, CLAUDE=) and the network Intake (`make -s intake`). The
// Bulletin allowance and the Gap Days come from the real cmd/release,
// built once and handed to the script as RELEASE=, over a scratch content
// tree and the repo's own site.yaml with bulletins_enabled set per test.
// No Claude session, no network, nothing written outside the scratch root.

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

var (
	releaseOnce sync.Once
	releaseBin  string
	releaseErr  error
)

// releaseCommand builds cmd/release once per test run.
func releaseCommand(t *testing.T) string {
	t.Helper()
	releaseOnce.Do(func() {
		dir, err := os.MkdirTemp("", "daily-release-")
		if err != nil {
			releaseErr = err
			return
		}
		releaseBin = filepath.Join(dir, "release")
		out, err := exec.Command("go", "build", "-o", releaseBin, "hastcode.com/site/cmd/release").CombinedOutput()
		if err != nil {
			releaseErr = fmt.Errorf("go build cmd/release: %v\n%s", err, out)
		}
	})
	if releaseErr != nil {
		t.Fatal(releaseErr)
	}
	return releaseBin
}

// lead is one Lead in the scratch intake state.
type lead struct {
	ID, Source, Title, Link, Kind, Vertical, Beat string
	// Age is how long ago the document was published; 0 = undated.
	Age time.Duration
}

// pickJSON is one pick the stand-in chooser returns.
type pickJSON map[string]any

// dryRunSetup is one dry run's scratch world.
type dryRunSetup struct {
	bulletinsEnabled bool
	leads            []lead
	picks            []pickJSON
	// pieces are extra content files, path -> frontmatter lines.
	pieces map[string][]string
}

// dryRunResult is what a dry run printed, what it showed the chooser and
// the structured result it asked the chooser for.
type dryRunResult struct {
	root, out, prompt, schema string
	calls                     []string
}

// copyInto copies the files matching pattern into dir.
func copyInto(t *testing.T, dir, pattern string, mode os.FileMode) {
	t.Helper()
	files, err := filepath.Glob(pattern)
	if err != nil || len(files) == 0 {
		t.Fatalf("nothing matches %s: %v", pattern, err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, filepath.Base(f)), b, mode); err != nil {
			t.Fatal(err)
		}
	}
}

func writeFile(t *testing.T, path, text string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), mode); err != nil {
		t.Fatal(err)
	}
}

// liveExplainer is a live Concept a Brief may link.
var liveExplainer = []string{
	`title: "Metastable failures"`,
	`kind: concept`,
	`published: "2026-11-01T09:00:00Z"`,
}

// dryRun runs `make daily DRY=1` (scripts/daily.sh) on a scratch root.
func dryRun(t *testing.T, s dryRunSetup) dryRunResult {
	t.Helper()
	for _, tool := range []string{"bash", "python3"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Fatalf("%s is not on PATH; make daily needs it", tool)
		}
	}
	release := releaseCommand(t)
	root := scratchRoot(t)

	site, err := os.ReadFile(filepath.Join("..", "..", "site.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	sw := regexp.MustCompile(`(?m)^bulletins_enabled:.*$`)
	if !sw.Match(site) {
		t.Fatal("site.yaml has no bulletins_enabled line")
	}
	site = sw.ReplaceAll(site, []byte(fmt.Sprintf("bulletins_enabled: %t", s.bulletinsEnabled)))
	writeFile(t, filepath.Join(root, "site.yaml"), string(site), 0o644)

	pieces := map[string][]string{"content/explainers/distributed-systems/metastable-failures.md": liveExplainer}
	for p, fm := range s.pieces {
		pieces[p] = fm
	}
	for p, fm := range pieces {
		writeFile(t, filepath.Join(root, filepath.FromSlash(p)), "---\n"+strings.Join(fm, "\n")+"\n---\n\nBody.\n", 0o644)
	}

	now := time.Now().UTC()
	state := map[string]any{}
	queue := []string{"# Leads", ""}
	for _, l := range s.leads {
		m := map[string]any{"id": l.ID, "source": l.Source, "title": l.Title, "link": l.Link, "kind": l.Kind,
			"vertical": l.Vertical, "first_seen": now.Add(-time.Hour).Format(time.RFC3339), "decision": "open"}
		if l.Beat != "" {
			m["beat"] = l.Beat
		}
		if l.Age > 0 {
			m["published"] = now.Add(-l.Age).Format(time.RFC3339)
		}
		state[l.ID] = m
		queue = append(queue, fmt.Sprintf("- `%s` %s", l.ID, l.Title))
	}
	b, _ := json.Marshal(map[string]any{"leads": state})
	writeFile(t, filepath.Join(root, ".intake", "state.json"), string(b), 0o644)
	writeFile(t, filepath.Join(root, ".intake", "queue.md"), strings.Join(queue, "\n")+"\n", 0o644)

	if s.picks == nil {
		s.picks = []pickJSON{}
	}
	choices, _ := json.Marshal(map[string]any{"total_cost_usd": 0.5,
		"structured_output": map[string]any{"picks": s.picks, "skipped": []any{}}})
	out, log := runDaily(t, root, []string{string(choices)}, []string{"RELEASE=" + release, "DRY=1"})
	calls, _ := os.ReadFile(filepath.Join(log, "calls"))
	schema, _ := os.ReadFile(filepath.Join(log, "schema-0.json"))
	return dryRunResult{root: root, out: out, prompt: prompt(t, log, 0), schema: string(schema),
		calls: strings.Split(strings.TrimSpace(string(calls)), "\n")}
}

// scratchRoot is a scratch repo root holding scripts/daily.sh,
// scripts/write.sh and scripts/daily/ as they are in the repo.
func scratchRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	copyInto(t, filepath.Join(root, "scripts"), filepath.Join("..", "daily.sh"), 0o755)
	copyInto(t, filepath.Join(root, "scripts"), filepath.Join("..", "write.sh"), 0o755)
	for _, p := range []string{"*.py", "*.md", "*.sh"} {
		copyInto(t, filepath.Join(root, "scripts", "daily"), p, 0o755)
	}
	return root
}

// runDaily runs scripts/daily.sh with args from root, with Claude Code and
// make stood in for: the n-th Claude session gets answers[n] (claude -p's
// JSON output) and its prompt is kept (see prompt); make runs only the
// network Intake, as a no-op, and fails on anything else. It returns the
// output and the stand-ins' log directory.
func runDaily(t *testing.T, root string, answers []string, env []string, args ...string) (string, string) {
	t.Helper()
	stubs := filepath.Join(root, "stubs")
	log := filepath.Join(root, "stub-log")
	for i, a := range answers {
		writeFile(t, filepath.Join(log, fmt.Sprintf("answer-%d.json", i)), a, 0o644)
	}
	// claude -p <prompt> --output-format json --json-schema <schema> ...:
	// keep the prompt and the schema, give the next answer.
	writeFile(t, filepath.Join(stubs, "claude"), `#!/usr/bin/env bash
n=$(ls "$STUB_LOG" | grep -c '^prompt-' || true)
echo "claude" >>"$STUB_LOG/calls"
printf '%s' "$2" >"$STUB_LOG/prompt-$n.txt"
printf '%s' "$6" >"$STUB_LOG/schema-$n.json"
cat "$STUB_LOG/answer-$n.json"
`, 0o755)
	writeFile(t, filepath.Join(stubs, "make"), `#!/usr/bin/env bash
echo "make $*" >>"$STUB_LOG/calls"
[ "$*" = "-s intake" ] || { echo "stand-in make: unexpected make $*" >&2; exit 9; }
echo "intake: stand-in run, no network"
`, 0o755)
	cmd := exec.Command("bash", append([]string{filepath.Join(root, "scripts", "daily.sh")}, args...)...)
	cmd.Dir = root
	cmd.Env = append(append(withoutGitVariables(os.Environ()), "PATH="+stubs+string(os.PathListSeparator)+os.Getenv("PATH"),
		"CLAUDE="+filepath.Join(stubs, "claude"), "STUB_LOG="+log,
		"BRIEFS=", "EXPLAINERS=", "BACKLOG=", "PARALLEL=", "LOOKBACK=", "TOTAL="), env...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("scripts/daily.sh %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return string(out), log
}

// withoutGitVariables is env without its GIT_* variables. Inside a Git hook
// GIT_DIR and GIT_INDEX_FILE point at the real repository, so a scratch
// repo's git would otherwise init over it (setting core.bare) and commit
// onto the checked-out branch. Callers add back the identity they need.
func withoutGitVariables(env []string) []string {
	return slices.DeleteFunc(slices.Clone(env), func(kv string) bool {
		return strings.HasPrefix(kv, "GIT_")
	})
}

// prompt is the n-th Claude session's prompt ("" when there was none).
func prompt(t *testing.T, log string, n int) string {
	t.Helper()
	b, _ := os.ReadFile(filepath.Join(log, fmt.Sprintf("prompt-%d.txt", n)))
	return string(b)
}

// A fresh, dated Lead from a bulletin Source: a security fix the Reader
// must patch.
var goFix = lead{ID: "leadb001", Source: "Go releases", Title: "Go 1.27.3 fixes request smuggling",
	Link: "https://go.dev/doc/devel/release#go1.27.3", Kind: "bulletin", Beat: "security", Age: 5 * time.Hour}

func TestDryRun_SwitchOffPrintsBulletinsZeroAndPicksNone(t *testing.T) {
	r := dryRun(t, dryRunSetup{
		bulletinsEnabled: false,
		leads:            []lead{goFix},
		// The chooser picks a Bulletin anyway: make daily still drafts none.
		picks: []pickJSON{{"id": goFix.ID, "kind": "bulletin", "beat": "security", "slug": "go-net-http-request-smuggling", "angle": "patch to 1.27.3", "aim": anAim}},
	})
	if !strings.Contains(r.out, "Bulletins: 0") {
		t.Errorf("the dry run does not print \"Bulletins: 0\":\n%s", r.out)
	}
	if !strings.Contains(r.prompt, "Bulletins: pick none") {
		t.Errorf("the chooser is not told to pick no Bulletin:\n%s", r.prompt)
	}
	// The Bulletin-or-Brief rule and the exclusions (ADR-0015) hold for the
	// Briefs it still picks.
	for _, want := range []string{"Reader must act", "architecture lesson a live Explainer teaches",
		"One Lead becomes at most one Piece", "deals, layoffs, funding, earnings and gadgets"} {
		if !strings.Contains(r.prompt, want) {
			t.Errorf("the chooser is not told %q:\n%s", want, r.prompt)
		}
	}
	if !regexp.MustCompile(`✗ bulletin +leadb001 .*allowance`).MatchString(r.out) {
		t.Errorf("the Bulletin pick over the allowance is not refused by name:\n%s", r.out)
	}
	if strings.Contains(r.out, "KIND=bulletin") {
		t.Errorf("the dry run plans a Bulletin pick while the switch is off:\n%s", r.out)
	}
	if !strings.Contains(r.out, "0 picked") {
		t.Errorf("the dry run does not say it picked none:\n%s", r.out)
	}
	for _, c := range r.calls {
		if strings.HasPrefix(c, "make") && c != "make -s intake" {
			t.Errorf("the dry run ran %q", c)
		}
	}
	if _, err := os.Stat(filepath.Join(r.root, "content", "bulletins")); err == nil {
		t.Errorf("the dry run wrote content/bulletins/")
	}
}

// runJSON reads one of the files the dry run wrote for the chooser
// (<run>/leads.json, <run>/explainers.json): the chooser's inputs.
func runJSON(t *testing.T, r dryRunResult, name string) []map[string]any {
	t.Helper()
	files, _ := filepath.Glob(filepath.Join(r.root, ".intake", "daily", "*", name))
	if len(files) != 1 {
		t.Fatalf("want one run with %s, got %v", name, files)
	}
	b, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	var v []map[string]any
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestDryRun_TheChooserSeesEachLeadsBeatAndBulletinWindowAndEveryBulletin(t *testing.T) {
	undated := lead{ID: "leadb003", Source: "Vendor changelog", Title: "Undated changelog entry",
		Link: "https://example.com/changelog", Kind: "bulletin", Beat: "cloud-and-developer-tools"}
	stale := lead{ID: "leadb004", Source: "Go releases", Title: "Go 1.27.2", Link: "https://go.dev/doc/devel/release#go1.27.2",
		Kind: "bulletin", Beat: "security", Age: 80 * time.Hour}
	r := dryRun(t, dryRunSetup{
		bulletinsEnabled: true,
		leads:            []lead{goFix, undated, stale},
		pieces: map[string][]string{"content/bulletins/chrome-142-zero-day.md": {
			`title: "Chrome 142 fixes an exploited zero-day"`, `tags: ["security", "chrome"]`,
			`published: "2026-11-20T09:30:00+05:30"`, `draft: true`}},
	})
	leads := map[string]map[string]any{}
	for _, l := range runJSON(t, r, "leads.json") {
		leads[l["id"].(string)] = l
	}
	for id, want := range map[string]struct {
		beat string
		ok   bool
	}{goFix.ID: {"security", true}, undated.ID: {"cloud-and-developer-tools", false}, stale.ID: {"security", false}} {
		l := leads[id]
		if l == nil {
			t.Errorf("Lead %s is not in leads.json", id)
			continue
		}
		if l["beat"] != want.beat || l["bulletin_ok"] != want.ok {
			t.Errorf("Lead %s: beat %v, bulletin_ok %v; want %q, %v", id, l["beat"], l["bulletin_ok"], want.beat, want.ok)
		}
	}
	found := false
	for _, p := range runJSON(t, r, "explainers.json") {
		if p["slug"] == "chrome-142-zero-day" {
			found = true
			if p["type"] != "bulletin" || p["live"] != false {
				t.Errorf("the draft Bulletin is listed as type %v, live %v; want bulletin, false", p["type"], p["live"])
			}
		}
	}
	if !found {
		t.Errorf("explainers.json does not list the Bulletin, so the chooser could reuse its slug")
	}
}

func TestDryRun_SwitchOnPlansOneBulletinAndNeverOnAGapDay(t *testing.T) {
	second := lead{ID: "leadb002", Source: "Node.js blog", Title: "Node.js 24.9.1 security release",
		Link: "https://nodejs.org/en/blog/vulnerability/node-24-9-1", Kind: "bulletin", Beat: "os-browsers-and-runtimes", Age: 2 * time.Hour}
	r := dryRun(t, dryRunSetup{
		bulletinsEnabled: true,
		leads:            []lead{goFix, second},
		// Two Explainers for today (no Brief is picked, so both of today's
		// slots go to Explainers, ADR-0016), then a Bulletin, then
		// Explainers for Gap Days, inside the four slots TOTAL leaves (6 -
		// today's 2: a Bulletin is outside the six, ADR-0015), then a
		// second Bulletin over the allowance.
		picks: []pickJSON{
			{"id": "leade001", "kind": "concept", "vertical": "distributed-systems", "slug": "retry-budgets", "angle": "a", "aim": anAim},
			{"id": "leade002", "kind": "concept", "vertical": "databases-storage", "slug": "write-ahead-logs", "angle": "b", "aim": anAim},
			{"id": goFix.ID, "kind": "bulletin", "beat": "security", "slug": "go-net-http-request-smuggling", "angle": "patch to 1.27.3", "aim": anAim},
			{"id": "leade003", "kind": "case-study", "vertical": "infrastructure-cloud", "slug": "acme-cells", "angle": "c", "aim": anAim},
			{"id": "leade004", "kind": "concept", "vertical": "apis-networking", "slug": "request-hedging", "angle": "d", "aim": anAim},
			{"id": second.ID, "kind": "bulletin", "beat": "os-browsers-and-runtimes", "slug": "node-24-9-1-security-release", "angle": "upgrade", "aim": anAim},
		},
	})
	if !strings.Contains(r.out, "Bulletins: up to 1") {
		t.Errorf("the dry run does not print \"Bulletins: up to 1\":\n%s", r.out)
	}
	if !strings.Contains(r.prompt, "Bulletins: pick at most 1") {
		t.Errorf("the chooser is not told it may pick one Bulletin:\n%s", r.prompt)
	}
	want := regexp.MustCompile(`(?m)^  bulletin +leadb001  go-net-http-request-smuggling  \(make lead ID=leadb001 KIND=bulletin BEAT=security\)$`)
	if !want.MatchString(r.out) {
		t.Errorf("the Bulletin is not planned as make lead ID=leadb001 KIND=bulletin BEAT=security, on today:\n%s", r.out)
	}
	// The Bulletin takes nothing from the Gap Days: the same four slots
	// as with the switch off.
	if !strings.Contains(r.out, "Explainers: up to 2 today plus 4 for Gap Days") {
		t.Errorf("the Bulletin reduced the Gap Day room (want \"Explainers: up to 2 today plus 4 for Gap Days\"):\n%s", r.out)
	}
	for _, id := range []string{"case-study +leade003", "concept +leade004"} {
		if !regexp.MustCompile(`(?m)^  ` + id + ` .*fills Gap Day \d{4}-\d\d-\d\d\)$`).MatchString(r.out) {
			t.Errorf("a Gap Day slot does not go to %s:\n%s", id, r.out)
		}
	}
	if !regexp.MustCompile(`✗ bulletin +leadb002 .*allowance \(1\)`).MatchString(r.out) {
		t.Errorf("the second Bulletin is not refused by name:\n%s", r.out)
	}
	if !strings.Contains(r.out, "5 picked, 1 refused") {
		t.Errorf("want 5 picked, 1 refused:\n%s", r.out)
	}
}

// One Bulletin pick through daily.sh's per-Piece step (`daily.sh __piece
// <run> <n>`, which make daily runs PARALLEL at a time): a drafting
// session, then a fact-checking one, both stood in for.
func TestPiece_ABulletinIsDraftedAndFactCheckedByTheBulletinGuide(t *testing.T) {
	root := scratchRoot(t)
	path := "content/bulletins/go-net-http-request-smuggling.md"
	writeFile(t, filepath.Join(root, path), "---\ndraft: true\n---\n", 0o644)
	run := filepath.Join(".intake", "daily", "r")
	aim, _ := json.Marshal(goFixAim)
	writeFile(t, filepath.Join(root, run, "picked.json"), `[{"id": "leadb001", "kind": "bulletin", "beat": "security",
 "slug": "go-net-http-request-smuggling", "angle": "Every Go server on 1.27.2 or older should patch to 1.27.3", "aim": `+string(aim)+`, "path": "`+path+`"}]`, 0o644)
	drafted := `{"structured_output": {"status": "drafted", "title": "Go 1.27.3 fixes request smuggling", "reason": "", "words": 212, "author_checks": [], "build": "ok"}}`
	checked := `{"structured_output": {"claims_checked": 7, "fixed": [], "removed": [], "unconfirmed": [], "build": "ok"}}`
	out, log := runDaily(t, root, []string{drafted, checked}, nil, "__piece", run, "0")
	if !strings.Contains(out, "✓ go-net-http-request-smuggling") {
		t.Fatalf("the Bulletin was not drafted and checked:\n%s", out)
	}
	draft, check := prompt(t, log, 0), prompt(t, log, 1)
	for _, want := range []string{
		"docs/editorial/bulletin-writing-guide.md",
		"docs/editorial/bulletin-template.md",
		"Every Go server on 1.27.2 or older should patch to 1.27.3",
		"250 words",
		"What changed, Who is affected and what to do, Why it matters",
		"lead_published",
		"beat tag",
		// ticket 04's bulletin-beat and bulletin-source rules
		"none of them another beat",
		"one absolute http(s) URL",
		"Reader must act",
		"layoffs, funding, earnings and gadgets",
	} {
		if !strings.Contains(draft, want) {
			t.Errorf("the drafting session is not told %q:\n%s", want, draft)
		}
	}
	for _, want := range []string{"docs/editorial/bulletin-writing-guide.md", "250 words", "lead_published", "scripts/daily/check-page.sh " + path} {
		if !strings.Contains(check, want) {
			t.Errorf("the fact-checking session is not told %q:\n%s", want, check)
		}
	}
}

// india is the clock make daily dates drafts in (content.India).
var india = time.FixedZone("IST", 5*3600+1800)

// fullDays are live Explainers filling each of the n days before today in
// India, so the look-back has no Gap Day.
func fullDays(n int) map[string][]string {
	pieces := map[string][]string{}
	today := time.Now().In(india)
	for i := 1; i <= n; i++ {
		day := today.AddDate(0, 0, -i).Format(time.DateOnly)
		for _, slot := range []string{"a", "b"} {
			pieces[fmt.Sprintf("content/explainers/apis-networking/full-%d%s.md", i, slot)] = []string{
				`title: "Full"`, `kind: concept`, `published: "` + day + `T09:00:00+05:30"`}
		}
	}
	return pieces
}

// Two Brief picks and two Explainer picks: a Publication Day's two slots
// go one to a Brief and one to an Explainer (ADR-0016), so today gets the
// first of each and, with no Gap Day open, the others are refused by name
// before any make lead.
func TestDryRun_TodayGetsOneBriefAndOneExplainerAndRefusesTheRest(t *testing.T) {
	brief := func(id, slug string) pickJSON {
		return pickJSON{"id": id, "kind": "brief", "slug": slug, "explainers": []string{"metastable-failures"}, "angle": "a", "aim": anAim}
	}
	r := dryRun(t, dryRunSetup{
		pieces: fullDays(3),
		picks: []pickJSON{
			brief("leadr001", "lfs-overload"),
			{"id": "leade001", "kind": "concept", "vertical": "distributed-systems", "slug": "retry-budgets", "angle": "a", "aim": anAim},
			brief("leadr002", "vllm-plugin"),
			{"id": "leade002", "kind": "concept", "vertical": "databases-storage", "slug": "write-ahead-logs", "angle": "b", "aim": anAim},
		},
	})
	today := time.Now().In(india).Format(time.DateOnly)
	if !strings.Contains(r.out, "Today "+today+": 2 slots open") {
		t.Errorf("the dry run does not print today's open slots (want \"Today %s: 2 slots open\"):\n%s", today, r.out)
	}
	for _, want := range []string{
		`(?m)^  brief +leadr001  lfs-overload  \(make lead ID=leadr001 KIND=brief EXPLAINER=metastable-failures\)$`,
		`(?m)^  concept +leade001  retry-budgets  \(make lead ID=leade001 KIND=concept VERTICAL=distributed-systems\)$`,
		`✗ brief +leadr002  vllm-plugin: over today's two slots \(ADR-0010, ADR-0016\); not picked`,
		`✗ concept +leade002  write-ahead-logs: over today's two slots \(ADR-0010, ADR-0016\); not picked`,
	} {
		if !regexp.MustCompile(want).MatchString(r.out) {
			t.Errorf("the plan does not match %s:\n%s", want, r.out)
		}
	}
	if !strings.Contains(r.out, "2 picked, 2 refused") {
		t.Errorf("want 2 picked, 2 refused:\n%s", r.out)
	}
}

// With a Gap Day open, the Explainer that today has no slot for fills it
// as before (ADR-0012); a second Brief still has nowhere to go. Today
// already holding a live Brief leaves only the Explainer's slot.
func TestDryRun_ALiveBriefTodayLeavesOnlyTheExplainersSlot(t *testing.T) {
	pieces := fullDays(2) // the day 3 back is a Gap Day
	pieces["content/briefs/live-today.md"] = []string{`title: "Live"`,
		`published: "` + time.Now().In(india).Format(time.DateOnly) + `T00:01:00+05:30"`, `explainers: ["metastable-failures"]`}
	r := dryRun(t, dryRunSetup{
		pieces: pieces,
		picks: []pickJSON{
			{"id": "leadr001", "kind": "brief", "slug": "lfs-overload", "explainers": []string{"metastable-failures"}, "angle": "a", "aim": anAim},
			{"id": "leade001", "kind": "concept", "vertical": "distributed-systems", "slug": "retry-budgets", "angle": "a", "aim": anAim},
			{"id": "leade002", "kind": "concept", "vertical": "databases-storage", "slug": "write-ahead-logs", "angle": "b", "aim": anAim},
		},
	})
	gap := time.Now().In(india).AddDate(0, 0, -3).Format(time.DateOnly)
	for _, want := range []string{
		`✗ brief +leadr001  lfs-overload: over today's two slots`,
		`(?m)^  concept +leade001  retry-budgets  \(make lead ID=leade001 KIND=concept VERTICAL=distributed-systems\)$`,
		`(?m)^  concept +leade002  write-ahead-logs  \(.*; fills Gap Day ` + gap + `\)$`,
	} {
		if !regexp.MustCompile(want).MatchString(r.out) {
			t.Errorf("the plan does not match %s:\n%s", want, r.out)
		}
	}
	if !strings.Contains(r.out, "Today "+time.Now().In(india).Format(time.DateOnly)+": 1 slot open") {
		t.Errorf("want \"1 slot open\" today:\n%s", r.out)
	}
}

// An Explainer draft make release would hold for its day's cap is moved
// to an open day before today's drafts are planned (ADR-0016). A dry run
// only says what it would move, and moves nothing.
func TestDryRun_SaysWhichHeldExplainerItWouldMoveAndMovesNothing(t *testing.T) {
	old := time.Now().In(india).AddDate(0, 0, -5).Format(time.DateOnly)
	gap := time.Now().In(india).AddDate(0, 0, -3).Format(time.DateOnly)
	pieces := map[string][]string{}
	for _, f := range []string{"a 08", "b 09", "c 10"} {
		name, hour, _ := strings.Cut(f, " ")
		pieces["content/explainers/databases-storage/"+name+".md"] = []string{
			`title: "` + name + `"`, `kind: concept`, `published: "` + old + `T` + hour + `:00:00+05:30"`, `draft: true`}
	}
	r := dryRun(t, dryRunSetup{pieces: pieces})
	want := "Would move held Explainer content/explainers/databases-storage/c.md from " + old + " to " + gap + " (DRY=1: not moved)"
	if !strings.Contains(r.out, want) {
		t.Errorf("the dry run does not say %q:\n%s", want, r.out)
	}
	got, _ := os.ReadFile(filepath.Join(r.root, "content", "explainers", "databases-storage", "c.md"))
	if !strings.Contains(string(got), `published: "`+old+`T10:00:00+05:30"`) {
		t.Errorf("the dry run moved the held Explainer:\n%s", got)
	}
}

// A real run moves the held Explainer and commits the move, here with
// nothing picked today, so the move is the run's whole commit.
func TestRun_CommitsTheMovedHeldExplainerEvenWhenNothingIsPicked(t *testing.T) {
	release := releaseCommand(t)
	// A Git hook (lefthook's pre-push make test) runs this with GIT_DIR and
	// GIT_INDEX_FILE set to the real repository; the scratch repo's git must
	// never follow them there.
	hookRepo := t.TempDir()
	t.Setenv("GIT_DIR", filepath.Join(hookRepo, ".git"))
	t.Setenv("GIT_INDEX_FILE", filepath.Join(hookRepo, ".git", "index"))
	root := scratchRoot(t)
	site, err := os.ReadFile(filepath.Join("..", "..", "site.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, "site.yaml"), string(site), 0o644)
	old := time.Now().In(india).AddDate(0, 0, -5).Format(time.DateOnly)
	gap := time.Now().In(india).AddDate(0, 0, -3).Format(time.DateOnly)
	for _, f := range []string{"a 08", "b 09", "c 10"} {
		name, hour, _ := strings.Cut(f, " ")
		writeFile(t, filepath.Join(root, "content", "explainers", "databases-storage", name+".md"),
			"---\ntitle: \""+name+"\"\nkind: concept\npublished: \""+old+"T"+hour+":00:00+05:30\"\ndraft: true\n---\n\nBody.\n", 0o644)
	}
	writeFile(t, filepath.Join(root, ".intake", "state.json"), `{"leads": {}}`, 0o644)
	writeFile(t, filepath.Join(root, ".intake", "queue.md"), "# Leads\n", 0o644)
	writeFile(t, filepath.Join(root, ".gitignore"), ".intake/\nstubs/\nstub-log/\n", 0o644)
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...)
		cmd.Dir = root
		cmd.Env = withoutGitVariables(os.Environ())
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return string(out)
	}
	git("init", "-q")
	git("add", "-A")
	git("commit", "-q", "-m", "scratch")
	// runDaily's git commit needs an identity in the environment.
	env := []string{"RELEASE=" + release, "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com"}
	choices := `{"structured_output": {"picks": [], "skipped": []}}`
	out, _ := runDaily(t, root, []string{choices}, env)

	if want := "Moved held Explainer content/explainers/databases-storage/c.md from " + old + " to " + gap; !strings.Contains(out, want) {
		t.Errorf("the run does not say %q:\n%s", want, out)
	}
	if status := git("status", "--porcelain", "content"); status != "" {
		t.Errorf("the moved draft is not committed:\n%s\n%s", status, out)
	}
	if show := git("show", "--stat", "--format=%s", "HEAD"); !strings.Contains(show, "databases-storage/c.md") || !strings.Contains(show, "moved") {
		t.Errorf("the last commit does not carry the move:\n%s", show)
	}
	got, _ := os.ReadFile(filepath.Join(root, "content", "explainers", "databases-storage", "c.md"))
	if !strings.Contains(string(got), `published: "`+gap+`T10:00:00+05:30"`) || !strings.Contains(string(got), "draft: true") {
		t.Errorf("the held Explainer wants published on %s at its own clock time, still a draft:\n%s", gap, got)
	}
	if _, err := os.Stat(filepath.Join(hookRepo, ".git")); !os.IsNotExist(err) {
		t.Errorf("the scratch repo's git wrote to the hook's GIT_DIR %s (stat: %v)", hookRepo, err)
	}
}

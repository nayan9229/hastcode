package daily

// make write (ADR-0021, ticket 05): one Piece from a link, a keyword or a
// topic. These tests run scripts/write.sh at the daily-script seam, on a
// scratch repo root, with Claude Code stood in for (CLAUDE=) and, where a
// run writes a skeleton, the real cmd/intake and cmd/release built once
// and handed to it (INTAKE=, RELEASE=). No Claude session, no network.

import (
	"encoding/json"
	"errors"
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

// runWrite runs scripts/write.sh from root with the Author's values in env,
// the n-th Claude session answering answers[n]. It returns the output, the
// exit code and the stand-ins' log directory.
func runWrite(t *testing.T, root string, answers []string, env ...string) (string, int, string) {
	t.Helper()
	stubs := filepath.Join(root, "stubs")
	log := filepath.Join(root, "stub-log")
	if err := os.MkdirAll(log, 0o755); err != nil {
		t.Fatal(err)
	}
	for i, a := range answers {
		writeFile(t, filepath.Join(log, fmt.Sprintf("answer-%d.json", i)), a, 0o644)
	}
	writeFile(t, filepath.Join(stubs, "claude"), `#!/usr/bin/env bash
n=$(ls "$STUB_LOG" | grep -c '^prompt-' || true)
echo "claude" >>"$STUB_LOG/calls"
printf '%s' "$2" >"$STUB_LOG/prompt-$n.txt"
printf '%s' "$6" >"$STUB_LOG/schema-$n.json"
printf '%s' "${10}" >"$STUB_LOG/tools-$n.txt"
cat "$STUB_LOG/answer-$n.json"
`, 0o755)
	// make write never runs make: any call is a failure.
	writeFile(t, filepath.Join(stubs, "make"), `#!/usr/bin/env bash
echo "make $*" >>"$STUB_LOG/calls"
echo "stand-in make: unexpected make $*" >&2; exit 9
`, 0o755)
	cmd := exec.Command("bash", filepath.Join(root, "scripts", "write.sh"))
	cmd.Dir = root
	base := []string{"PATH=" + stubs + string(os.PathListSeparator) + os.Getenv("PATH"),
		"CLAUDE=" + filepath.Join(stubs, "claude"), "STUB_LOG=" + log,
		"LINK=", "KEYWORD=", "TOPIC=", "KIND=", "VERTICAL=", "BEAT=", "EXPLAINER=", "SLUG=", "DRY="}
	cmd.Env = append(append(withoutGitVariables(os.Environ()), base...), env...)
	out, err := cmd.CombinedOutput()
	code := 0
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		code = exit.ExitCode()
	} else if err != nil {
		t.Fatalf("scripts/write.sh: %v\n%s", err, out)
	}
	return string(out), code, log
}

// sessions is how many Claude sessions a run started.
func sessions(log string) int {
	b, _ := os.ReadFile(filepath.Join(log, "calls"))
	return strings.Count(string(b), "claude\n")
}

func TestWrite_NoInputIsAUsageError(t *testing.T) {
	root := scratchRoot(t)
	out, code, log := runWrite(t, root, nil)
	if code != 2 || !strings.Contains(out, "usage: make write") {
		t.Errorf("no link, keyword or topic: want exit 2 and the usage, got %d:\n%s", code, out)
	}
	if n := sessions(log); n != 0 {
		t.Errorf("a usage error started %d Claude sessions", n)
	}
}

func TestWrite_RefusesALinkThatIsNotAnHTTPAddressBeforeAnySession(t *testing.T) {
	for _, link := range []string{
		"ftp://example.com/advisory",
		"javascript:alert(1)",
		"file:///etc/passwd",
		"/etc/passwd",
		"example.com/advisory",
		"https://",
		"https:///no-host",
		"https://exa mple.com/a",
		"https://example.com/a\nKIND=bulletin",
		"-kind=brief",
		"HTTPS://example.com/advisory",
		"https://example.com/a$(touch pwned)",
		"https://example.com/a`touch pwned`",
		"https://user@example.com/advisory",
	} {
		t.Run(link, func(t *testing.T) {
			root := scratchRoot(t)
			out, code, log := runWrite(t, root, nil, "LINK="+link)
			if code != 2 || !strings.Contains(out, "http or https") {
				t.Errorf("LINK=%q: want exit 2 naming http or https, got %d:\n%s", link, code, out)
			}
			if n := sessions(log); n != 0 {
				t.Errorf("LINK=%q started %d Claude sessions", link, n)
			}
		})
	}
}

// Spec story 31: a link that is already an open or picked Lead is refused
// before the paid resolving session, not after it.
func TestWrite_RefusesALinkThatIsAlreadyALeadBeforeAnySession(t *testing.T) {
	for _, decision := range []string{"open", "picked"} {
		t.Run(decision, func(t *testing.T) {
			root := writeRoot(t, nil)
			writeFile(t, filepath.Join(root, ".intake", "state.json"), `{"version": 1, "leads": {"abc123": {
  "id": "abc123", "source": "Go blog", "title": "Go 1.27.3 is released",
  "link": "https://go.dev/doc/devel/release#go1.27.3", "kind": "bulletin", "vertical": "",
  "first_seen": "2026-12-14T09:00:00Z", "decision": "`+decision+`"}}, "sources": {}}`, 0o644)
			// The same document, as the Author might paste it.
			out, code, log := runWrite(t, root, []string{resolved(t, goAdvisory())},
				"LINK=https://www.go.dev/doc/devel/release/?utm_source=x#go1.27.3", "DRY=1",
				"RELEASE="+releaseCommand(t), "INTAKE="+intakeCommand(t))
			if code == 0 || !strings.Contains(out, "is already Lead abc123") || !strings.Contains(out, decision) {
				t.Errorf("want a refusal naming Lead abc123, %s, got %d:\n%s", decision, code, out)
			}
			if n := sessions(log); n != 0 {
				t.Errorf("a link already a Lead started %d Claude sessions", n)
			}
		})
	}
}

// writeRoot is a scratch repo root for make write: the scripts, the repo's
// site.yaml and a content tree holding the live Concept metastable-failures
// plus pieces (path -> frontmatter lines).
func writeRoot(t *testing.T, pieces map[string][]string) string {
	t.Helper()
	root := scratchRoot(t)
	site, err := os.ReadFile(filepath.Join("..", "..", "site.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, "site.yaml"), string(site), 0o644)
	all := map[string][]string{"content/explainers/distributed-systems/metastable-failures.md": liveExplainer}
	for p, fm := range pieces {
		all[p] = fm
	}
	for p, fm := range all {
		writeFile(t, filepath.Join(root, filepath.FromSlash(p)), "---\n"+strings.Join(fm, "\n")+"\n---\n\nBody.\n", 0o644)
	}
	return root
}

// resolved is the resolving session's answer: pick resolved from the
// Author's input.
func resolved(t *testing.T, pick map[string]any) string {
	t.Helper()
	b, err := json.Marshal(map[string]any{"total_cost_usd": 0.4,
		"structured_output": map[string]any{"status": "resolved", "reason": "", "pick": pick}})
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// goAdvisory is the Go fix as the resolving session returns it.
func goAdvisory() map[string]any {
	return map[string]any{"source_url": "https://go.dev/doc/devel/release#go1.27.3",
		"published": time.Now().UTC().Add(-5 * time.Hour).Format(time.RFC3339),
		"kind":      "bulletin", "beat": "security", "slug": "go-net-http-request-smuggling",
		"angle": "Every Go server on 1.27.2 or older should patch to 1.27.3", "aim": goFixAim}
}

// retryBudgets is a Concept as the resolving session returns it.
func retryBudgets() map[string]any {
	return map[string]any{"source_url": "https://sre.example.com/retry-budgets",
		"kind": "concept", "vertical": "distributed-systems", "slug": "retry-budgets",
		"angle": "A retry budget caps retries per client so a slow dependency cannot be stampeded", "aim": anAim}
}

func TestWriteDryRun_ALinkAKeywordAndATopicEachProduceAPlan(t *testing.T) {
	release := releaseCommand(t)
	for _, c := range []struct {
		name, input string
		pick        map[string]any
		want        []string
	}{
		{"link", "LINK=https://go.dev/doc/devel/release#go1.27.3", goAdvisory(), []string{
			"Source: https://go.dev/doc/devel/release#go1.27.3", "Kind: bulletin", "Beat: security",
			"Slug: go-net-http-request-smuggling", "Primary query: go 1.27.3 request smuggling fix",
			"Follow-up queries: CVE-2026-0001 am I affected;", "Gap: No result gives the fixed version",
			"Artifact: Affected-to-fixed version table"}},
		{"keyword", "KEYWORD=retry budget", retryBudgets(), []string{
			"Source: https://sre.example.com/retry-budgets", "Kind: concept", "Vertical: distributed-systems",
			"Slug: retry-budgets", "Primary query: retry budget how it works", "Gap: No result shows the budget's arithmetic",
			"Artifact: Retry amplification table per layer"}},
		{"topic", "TOPIC=how services stop retry storms", retryBudgets(), []string{
			"Source: https://sre.example.com/retry-budgets", "Kind: concept", "Vertical: distributed-systems",
			"Slug: retry-budgets", "Primary query: retry budget how it works"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := writeRoot(t, nil)
			out, code, log := runWrite(t, root, []string{resolved(t, c.pick)}, c.input, "DRY=1", "RELEASE="+release, "INTAKE="+intakeCommand(t))
			if code != 0 {
				t.Fatalf("make write DRY=1 %s: exit %d\n%s", c.input, code, out)
			}
			for _, want := range c.want {
				if !strings.Contains(out, want) {
					t.Errorf("the plan does not say %q:\n%s", want, out)
				}
			}
			_, value, _ := strings.Cut(c.input, "=")
			if p := prompt(t, log, 0); !strings.Contains(p, value) {
				t.Errorf("the resolving session is not given the Author's %s %q:\n%s", c.name, value, p)
			}
			if n := sessions(log); n != 1 {
				t.Errorf("a dry run started %d Claude sessions, want only the resolving one", n)
			}
			// The resolving session reads and searches; it never writes or
			// runs a command, whatever the request says.
			if tools, _ := os.ReadFile(filepath.Join(log, "tools-0.txt")); string(tools) != "Read Glob Grep WebFetch WebSearch" {
				t.Errorf("the resolving session may use %q, want only Read Glob Grep WebFetch WebSearch", tools)
			}
			schema, _ := os.ReadFile(filepath.Join(log, "schema-0.json"))
			for _, want := range []string{`"no-source"`, `"source_url"`, `"primary_query"`, `"required": ["kind", "slug", "angle", "aim", "source_url"]`} {
				if !strings.Contains(string(schema), want) {
					t.Errorf("the resolving session's schema lacks %s: %s", want, schema)
				}
			}
		})
	}
}

// gitIdentity lets the scratch repo's git commit, in tests and in the
// script.
var gitIdentity = []string{"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com"}

// gitInit makes root a Git repository with everything committed, as the
// Author's checkout is, and returns a git runner for it.
func gitInit(t *testing.T, root string) func(args ...string) string {
	t.Helper()
	// __pycache__/ as the repo's .gitignore has it: the scripts import aim.py.
	writeFile(t, filepath.Join(root, ".gitignore"), ".intake/\nstubs/\nstub-log/\n__pycache__/\n", 0o644)
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		cmd.Env = append(withoutGitVariables(os.Environ()), gitIdentity...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return string(out)
	}
	git("init", "-q")
	git("add", "-A")
	git("commit", "-q", "-m", "scratch")
	return git
}

func TestWrite_AKeywordWithNoFirstPartySourceStopsAndLeavesTheTreeClean(t *testing.T) {
	root := writeRoot(t, nil)
	git := gitInit(t, root)
	head := git("rev-parse", "HEAD")
	noSource := `{"structured_output": {"status": "no-source", "reason": "Only news coverage found; the vendor has published nothing on it."}}`
	out, code, log := runWrite(t, root, []string{noSource}, append(gitIdentity, "KEYWORD=acme outage", "RELEASE="+releaseCommand(t))...)
	if code != 1 || !strings.Contains(out, "no first-party Source") || !strings.Contains(out, "the vendor has published nothing on it") {
		t.Errorf("want exit 1 with the reason, got %d:\n%s", code, out)
	}
	if status := git("status", "--porcelain", "--untracked-files=all"); status != "" {
		t.Errorf("the working tree is not clean:\n%s", status)
	}
	if git("rev-parse", "HEAD") != head {
		t.Errorf("a run with no Source made a commit")
	}
	if n := sessions(log); n != 1 {
		t.Errorf("a run with no Source started %d sessions, want only the resolving one", n)
	}
}

func TestWriteDryRun_WritesNoFileAndMakesNoCommit(t *testing.T) {
	root := writeRoot(t, nil)
	git := gitInit(t, root)
	head := git("rev-parse", "HEAD")
	out, code, _ := runWrite(t, root, []string{resolved(t, retryBudgets())},
		append(gitIdentity, "KEYWORD=retry budget", "DRY=1", "RELEASE="+releaseCommand(t))...)
	if code != 0 || !strings.Contains(out, "DRY=1: nothing written") {
		t.Fatalf("want the dry run to end with \"DRY=1: nothing written\", got %d:\n%s", code, out)
	}
	if status := git("status", "--porcelain", "--untracked-files=all"); status != "" {
		t.Errorf("the dry run wrote files:\n%s", status)
	}
	if git("rev-parse", "HEAD") != head {
		t.Errorf("the dry run made a commit")
	}
	if _, err := os.Stat(filepath.Join(root, ".intake", "state.json")); err == nil {
		t.Errorf("the dry run recorded the link as picked in the intake state")
	}
}

func TestWrite_RefusesToStartWithUncommittedTrackedChanges(t *testing.T) {
	root := writeRoot(t, nil)
	gitInit(t, root)
	writeFile(t, filepath.Join(root, "site.yaml"), "changed: true\n", 0o644)
	out, code, log := runWrite(t, root, nil, "KEYWORD=retry budget")
	if code != 2 || !strings.Contains(out, "commit or stash your tracked changes first") {
		t.Errorf("want exit 2 asking to commit first, got %d:\n%s", code, out)
	}
	if n := sessions(log); n != 0 {
		t.Errorf("started %d sessions with uncommitted changes", n)
	}
}

func TestWrite_RefusesASlugAnyPieceAlreadyUses(t *testing.T) {
	release := releaseCommand(t)
	bulletin := map[string][]string{"content/bulletins/go-net-http-request-smuggling.md": {
		`title: "Go fix"`, `tags: ["security", "go"]`, `published: "2026-11-20T09:30:00+05:30"`, `draft: true`}}
	t.Run("the session's slug", func(t *testing.T) {
		root := writeRoot(t, bulletin)
		out, code, _ := runWrite(t, root, []string{resolved(t, goAdvisory())},
			"LINK=https://go.dev/doc/devel/release#go1.27.3", "DRY=1", "RELEASE="+release, "INTAKE="+intakeCommand(t))
		if code == 0 || !strings.Contains(out, "slug go-net-http-request-smuggling is already used by a Piece") {
			t.Errorf("want the used slug refused, got %d:\n%s", code, out)
		}
	})
	t.Run("the Author's SLUG=", func(t *testing.T) {
		root := writeRoot(t, nil)
		out, code, log := runWrite(t, root, nil, "KEYWORD=retry budget", "SLUG=metastable-failures", "DRY=1", "RELEASE="+release)
		if code != 2 || !strings.Contains(out, "slug metastable-failures is already used by a Piece") {
			t.Errorf("want SLUG= of a live Explainer refused, got %d:\n%s", code, out)
		}
		if n := sessions(log); n != 0 {
			t.Errorf("a used SLUG= started %d sessions", n)
		}
	})
}

func TestWrite_TheAuthorsOverridesWinAndOutsideTheirClosedSetsAreRefused(t *testing.T) {
	release := releaseCommand(t)
	root := writeRoot(t, nil)
	// The session suggests a Concept; the Author asked for a Brief linking
	// metastable-failures, under another slug.
	out, code, log := runWrite(t, root, []string{resolved(t, retryBudgets())}, "KEYWORD=retry budget",
		"EXPLAINER=metastable-failures", "SLUG=acme-retry-storm", "DRY=1", "RELEASE="+release)
	if code != 0 {
		t.Fatalf("exit %d:\n%s", code, out)
	}
	for _, want := range []string{"Kind: brief", "Explainers: metastable-failures", "Slug: acme-retry-storm"} {
		if !strings.Contains(out, want) {
			t.Errorf("the plan does not say %q:\n%s", want, out)
		}
	}
	if p := prompt(t, log, 0); !strings.Contains(p, "kind: brief; explainers: metastable-failures; slug: acme-retry-storm") {
		t.Errorf("the resolving session is not told the overrides:\n%s", p)
	}

	for _, bad := range [][]string{
		{"KIND=essay", "KIND= is one of"},
		{"BEAT=gadgets", "BEAT= is one of"},
		{"VERTICAL=gossip", "VERTICAL= is one of site.yaml's Verticals"},
		{"EXPLAINER=retry-budgets", "not live: retry-budgets"},
		{"EXPLAINER=../../etc", "EXPLAINER= is Explainer slugs"},
		{"SLUG=Retry Budgets", "SLUG= is lower-case words"},
		{"SLUG=$(touch pwned)", "SLUG= is lower-case words"},
		{"KIND=concept\nBEAT=security", "KIND= is one of"},
		{"KEYWORD=retry\nbudget", "control character"},
	} {
		root := writeRoot(t, nil)
		env := []string{"TOPIC=retry storms", "DRY=1", "RELEASE=" + release}
		name, value, _ := strings.Cut(bad[0], "=")
		out, code, log := runWrite(t, root, nil, append(env, name+"="+value)...)
		if code != 2 || !strings.Contains(out, bad[1]) {
			t.Errorf("%q: want exit 2 saying %q, got %d:\n%s", bad[0], bad[1], code, out)
		}
		if n := sessions(log); n != 0 {
			t.Errorf("%q started %d sessions", bad[0], n)
		}
		if _, err := os.Stat(filepath.Join(root, "pwned")); err == nil {
			t.Errorf("%q was run by a shell", bad[0])
		}
	}
}

var (
	intakeOnce sync.Once
	intakeBin  string
	intakeErr  error
)

// intakeCommand builds cmd/intake, the skeleton writer, once per test run.
func intakeCommand(t *testing.T) string {
	t.Helper()
	intakeOnce.Do(func() {
		dir, err := os.MkdirTemp("", "write-intake-")
		if err != nil {
			intakeErr = err
			return
		}
		intakeBin = filepath.Join(dir, "intake")
		out, err := exec.Command("go", "build", "-o", intakeBin, "hastcode.com/site/cmd/intake").CombinedOutput()
		if err != nil {
			intakeErr = fmt.Errorf("go build cmd/intake: %v\n%s", err, out)
		}
	})
	if intakeErr != nil {
		t.Fatal(intakeErr)
	}
	return intakeBin
}

// fullRoot is a writeRoot the skeleton writer can write in: the kinds'
// templates, in a Git repository with everything committed.
func fullRoot(t *testing.T, pieces map[string][]string) (string, func(args ...string) string) {
	t.Helper()
	root := writeRoot(t, pieces)
	copyInto(t, filepath.Join(root, "docs", "editorial"), filepath.Join("..", "..", "docs", "editorial", "*-template.md"), 0o644)
	return root, gitInit(t, root)
}

// drafted and factChecked are the drafting and fact-checking sessions'
// answers.
const (
	drafted     = `{"structured_output": {"status": "drafted", "title": "Retry budgets: how a cap on retries stops a retry storm", "reason": "", "words": 2210, "author_checks": ["Confirm the 10% budget figure"], "build": "ok"}}`
	factChecked = `{"structured_output": {"claims_checked": 31, "fixed": ["the budget window is 10 s, not 1 s"], "removed": [], "unconfirmed": ["the 2019 incident date"], "build": "ok"}}`
)

func TestWrite_DraftsWithTheDailyStepAndCommitsTheDraftWithItsReviewPacket(t *testing.T) {
	root, git := fullRoot(t, nil)
	// Shell metacharacters an http address may carry: none may be
	// evaluated on the way to the skeleton writer.
	link := "https://sre.example.com/retry-budgets?a=$HOME&b=;touch${IFS}pwned|x"
	pick := retryBudgets()
	out, code, log := runWrite(t, root, []string{resolved(t, pick), drafted, factChecked},
		append(gitIdentity, "LINK="+link, "KEYWORD=retry budget", "RELEASE="+releaseCommand(t), "INTAKE="+intakeCommand(t))...)
	if code != 0 {
		t.Fatalf("make write: exit %d\n%s", code, out)
	}
	path := "content/explainers/distributed-systems/retry-budgets.md"
	skeleton, err := os.ReadFile(filepath.Join(root, path))
	if err != nil {
		t.Fatalf("no draft at %s:\n%s", path, out)
	}
	if !strings.Contains(string(skeleton), "\ndraft: true\n") || regexp.MustCompile(`(?m)^verified:`).Match(skeleton) {
		t.Errorf("the draft must keep draft: true and have no verified:\n%s", skeleton)
	}
	if !strings.Contains(string(skeleton), link) {
		t.Errorf("the skeleton does not carry the link as given, %q:\n%s", link, skeleton)
	}
	if _, err := os.Stat(filepath.Join(root, "pwned")); err == nil {
		t.Errorf("a shell evaluated the link")
	}

	// The drafting and fact-checking instructions are the daily ones, read
	// from the same files.
	for n, file := range map[int]string{1: "draft.md", 2: "check.md"} {
		b, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		first, _, _ := strings.Cut(string(b), "{{")
		if p := prompt(t, log, n); !strings.HasPrefix(p, first) || !strings.Contains(p, path) {
			t.Errorf("session %d is not scripts/daily/%s for %s:\n%s", n, file, path, p)
		}
	}
	if !strings.Contains(prompt(t, log, 1), "Primary query: retry budget how it works") {
		t.Errorf("the drafter is not given the aim:\n%s", prompt(t, log, 1))
	}

	if status := git("status", "--porcelain"); status != "" {
		t.Errorf("the run left changes uncommitted:\n%s", status)
	}
	day := time.Now().In(india).Format(time.DateOnly)
	packet := ".scratch/daily/" + day + "/review-queue.md"
	show := git("show", "--stat", "--format=%s", "HEAD")
	for _, want := range []string{"Write " + day + ": retry-budgets from make write (draft: true, unverified)", "retry-budgets.md", "review-queue.md"} {
		if !strings.Contains(show, want) {
			t.Errorf("the commit does not carry %q:\n%s", want, show)
		}
	}
	b, err := os.ReadFile(filepath.Join(root, packet))
	if err != nil {
		t.Fatal(err)
	}
	// What the daily review queue lists for a draft, plus the Author's input.
	for _, want := range []string{
		"### Retry budgets: how a cap on retries stops a retry storm",
		"`" + path + "` · concept · 2210 words · fact-checker: 31 claims checked, 1 fixed, 0 removed",
		"- Primary query: retry budget how it works",
		"- Gap: No result shows the budget's arithmetic with real numbers.",
		"- [ ] Confirm the 10% budget figure",
		"- [ ] the 2019 incident date",
		"Minutes spent: __",
		"- Fixed: the budget window is 10 s, not 1 s",
		"**Asked for** (`make write`)",
		"- Link: `" + link + "`",
		"- Keyword: `retry budget`",
	} {
		if !strings.Contains(string(b), want) {
			t.Errorf("the review packet does not list %q:\n%s", want, b)
		}
	}
}

// A day already full of live Pieces: the draft make write leaves is dated
// today like any other, and the release step moves it to an open day for
// the cap (ADR-0023).
func TestWrite_TheDraftCountsAgainstTheDailyCaps(t *testing.T) {
	today := time.Now().In(india).Format(time.DateOnly)
	root, _ := fullRoot(t, map[string][]string{
		"content/briefs/live-today.md": {`title: "Live"`, `published: "` + today + `T00:01:00+05:30"`,
			`explainers: ["metastable-failures"]`},
		"content/explainers/apis-networking/live-today.md": {`title: "Live"`, `kind: concept`,
			`published: "` + today + `T00:02:00+05:30"`},
		"content/explainers/apis-networking/live-today-2.md": {`title: "Live 2"`, `kind: concept`,
			`published: "` + today + `T00:03:00+05:30"`},
	})
	release := releaseCommand(t)
	out, code, _ := runWrite(t, root, []string{resolved(t, retryBudgets()), drafted, factChecked},
		append(gitIdentity, "TOPIC=retry storms", "RELEASE="+release, "INTAKE="+intakeCommand(t))...)
	if code != 0 {
		t.Fatalf("make write: exit %d\n%s", code, out)
	}
	if want := "today " + today + " has 0 Explainer and Brief slot(s) open"; !strings.Contains(out, want) {
		t.Errorf("the plan does not say %q:\n%s", want, out)
	}
	cmd := exec.Command(release, append([]string{"-content", "content", "-site", "site.yaml", "-dry"}, reviewerFlag(t, root)...)...)
	cmd.Dir = root
	moved, _ := cmd.CombinedOutput()
	if want := "move\texplainers/distributed-systems/retry-budgets.md\t" + today + "\t"; !strings.Contains(string(moved), want) {
		t.Errorf("the release step does not move the draft off the full day (want %q):\n%s", want, moved)
	}
}

// reviewerFlag names the first Reviewer the repo's site.yaml (copied into
// root) lists, which a release requires once any is listed (ADR-0021); none
// while it lists none.
func reviewerFlag(t *testing.T, root string) []string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, "site.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if m := regexp.MustCompile(`(?m)^reviewers:\n\s+- id: (\S+)`).FindSubmatch(data); m != nil {
		return []string{"-reviewer", string(m[1])}
	}
	return nil
}

// The Makefile passes the Author's values to make write, to the skeleton
// writer and to the release step through the environment: make never
// expands them and no recipe's text holds them, so neither make nor a
// shell evaluates them. It runs the repo's Makefile in a scratch
// directory, with stand-ins for scripts/write.sh, scripts/release.sh and
// go that print what they were given.
func TestMake_TheAuthorsValuesReachWriteLeadAndReleaseUnevaluated(t *testing.T) {
	if _, err := exec.LookPath("make"); err != nil {
		t.Skip("make is not on PATH")
	}
	dir := t.TempDir()
	copyInto(t, dir, filepath.Join("..", "..", "Makefile"), 0o644)
	writeFile(t, filepath.Join(dir, "scripts", "write.sh"), `#!/usr/bin/env bash
for v in LINK KEYWORD TOPIC KIND VERTICAL BEAT EXPLAINER SLUG DRY; do printf '%s=%s\n' "$v" "${!v}"; done
`, 0o755)
	writeFile(t, filepath.Join(dir, "scripts", "release.sh"), `#!/usr/bin/env bash
for v in FILES REVIEWER DRY; do printf '%s=%s\n' "$v" "${!v}"; done
`, 0o755)
	stubs := filepath.Join(dir, "stubs")
	writeFile(t, filepath.Join(stubs, "go"), "#!/usr/bin/env bash\nprintf 'arg=%s\\n' \"$@\"\n", 0o755)
	evil := func(name string) string {
		return "a$(shell touch " + name + ")b$(touch${IFS}" + name + "-sh)`touch${IFS}" + name + "-bq`"
	}
	run := func(target string, vars ...string) string {
		t.Helper()
		cmd := exec.Command("make", append([]string{"-s", "-o", "generate", target}, vars...)...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "PATH="+stubs+string(os.PathListSeparator)+os.Getenv("PATH"))
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("make %s: %v\n%s", target, err, out)
		}
		return string(out)
	}
	names := []string{"LINK", "KEYWORD", "TOPIC", "KIND", "VERTICAL", "BEAT", "EXPLAINER", "SLUG", "DRY"}
	var vars []string
	for _, n := range names {
		vars = append(vars, n+"="+evil(strings.ToLower(n)))
	}
	out := run("write", vars...)
	for _, n := range names {
		if want := n + "=" + evil(strings.ToLower(n)); !strings.Contains(out, want+"\n") {
			t.Errorf("make write did not pass %s through as given (want %q):\n%s", n, want, out)
		}
	}
	out = run("lead", "ID="+evil("id"), "KIND="+evil("kind"), "VERTICAL="+evil("vertical"),
		"EXPLAINER="+evil("explainer"), "BEAT="+evil("beat"), "SLUG="+evil("slug"))
	for _, n := range []string{"id", "kind", "vertical", "explainer", "beat", "slug"} {
		if !strings.Contains(out, "arg="+evil(n)+"\n") {
			t.Errorf("make lead did not pass %s to the skeleton writer as given (want %q):\n%s", n, evil(n), out)
		}
	}
	// The Author's release step: FILES and REVIEWER are typed by hand too.
	out = run("release", "FILES="+evil("files"), "REVIEWER="+evil("reviewer"), "DRY="+evil("dry"))
	for _, n := range []string{"FILES", "REVIEWER", "DRY"} {
		if want := n + "=" + evil(strings.ToLower(n)); !strings.Contains(out, want+"\n") {
			t.Errorf("the release step did not get %s as given (want %q):\n%s", n, want, out)
		}
	}
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if !slices.Contains([]string{"Makefile", "scripts", "stubs"}, e.Name()) {
			t.Errorf("make or a shell evaluated a value: %s was created", e.Name())
		}
	}
}

// Package daily tests the Author's check list that `make daily` writes
// (scripts/daily/report.py, ADR-0009). report.py is Python, so this test
// runs it with python3 on a fixture run directory (testdata/sample-run):
// no Claude session, no network. `make test` runs it with the Go tests,
// in GitHub Actions too.
package daily

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const day = "2026-11-17"

// writeQueue runs report.py on the sample run (one Concept and one Brief
// drafted, one Case Study not viable) from a scratch repo root and returns
// the review queue it wrote.
func writeQueue(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeQueueIn(t, root, day)
	b, err := os.ReadFile(filepath.Join(root, ".scratch", "daily", day, "review-queue.md"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// writeQueueIn runs report.py on the sample run for day from the scratch
// repo root root, so several days' queues can share one root.
func writeQueueIn(t *testing.T, root, day string) {
	t.Helper()
	// The two drafted Pieces exist on disk; the not-viable one was removed.
	writeRunQueue(t, root, day, "sample-run",
		"content/explainers/distributed-systems/retry-storms.md", "content/briefs/acme-queue-outage.md")
}

// writeRunQueue runs report.py on the fixture run testdata/<fixture> for
// day from the scratch repo root root, with the drafted Pieces' files on
// disk.
func writeRunQueue(t *testing.T, root, day, fixture string, drafted ...string) {
	t.Helper()
	py, err := exec.LookPath("python3")
	if err != nil {
		t.Fatal("make daily's check list is written by python3, which is not on PATH")
	}
	report, err := filepath.Abs("report.py")
	if err != nil {
		t.Fatal(err)
	}
	run := filepath.Join(root, ".intake", "daily", fixture)
	if err := os.MkdirAll(run, 0o755); err != nil {
		t.Fatal(err)
	}
	fixtures, err := filepath.Glob(filepath.Join("testdata", fixture, "*.json"))
	if err != nil || len(fixtures) == 0 {
		t.Fatalf("no fixtures: %v", err)
	}
	for _, f := range fixtures {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(run, filepath.Base(f)), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range drafted {
		full := filepath.Join(root, p)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte("---\ndraft: true\n---\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command(py, report, filepath.Join(".intake", "daily", fixture), day)
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("report.py: %v\n%s", err, out)
	}
}

// entry returns the queue's text from the "### <title prefix>" heading to
// the next "### " heading or the end of the run.
func entry(t *testing.T, queue, title string) string {
	t.Helper()
	i := strings.Index(queue, "\n### "+title)
	if i < 0 {
		t.Fatalf("no entry %q in the queue:\n%s", title, queue)
	}
	rest := queue[i+1:]
	if j := strings.Index(rest[4:], "\n### "); j >= 0 {
		rest = rest[:4+j]
	}
	return rest
}

// The self-edit lines a test looks for, as docs/research/article-writing-craft.md
// §4 words them, unticked.
const (
	pointBox   = "- [ ] Point: I can say the point in one sentence"
	titleBox   = "- [ ] Top of the page: Title: key term in the first two words"
	hookBox    = "- [ ] Top of the page: Hook: one real, linked moment"
	nutGrafBox = "- [ ] Top of the page: Nut graf:"
	tldrBox    = "- [ ] Top of the page: TL;DR:"
	perH2Box   = "- [ ] Structure: Each H2 is under 250 words"
	workedBox  = "- [ ] Teaching: At least one worked example with real numbers"
	diagramBox = "- [ ] Teaching: The text walks the diagram box by box"
	readAloud  = "- [ ] Last pass: Read it aloud once."
	link       = "](../../../docs/editorial/self-edit-checklist.md)"
	// Brief-only lines (the Brief writing guide's rules).
	briefCapBox  = "- [ ] Structure: The whole Brief is 250 words at most"
	briefOpenBox = `- [ ] Top of the page: Nothing comes before "What happened".`
)

func TestBriefEntryLeavesOutLinesThatDoNotApplyToBriefs(t *testing.T) {
	e := entry(t, writeQueue(t), "Acme's queue outage")
	for _, want := range []string{pointBox, titleBox, readAloud, briefCapBox, briefOpenBox, link} {
		if !strings.Contains(e, want) {
			t.Errorf("Brief entry lacks %q:\n%s", want, e)
		}
	}
	for _, not := range []string{hookBox, nutGrafBox, tldrBox, perH2Box, workedBox, diagramBox} {
		if strings.Contains(e, not) {
			t.Errorf("Brief entry carries %q, which does not apply to a Brief:\n%s", not, e)
		}
	}
}

func TestNotDraftedLeadGetsNoSelfEditBoxes(t *testing.T) {
	q := writeQueue(t)
	e := entry(t, q, "Not drafted")
	if !strings.Contains(e, "thin-source") {
		t.Fatalf("the not-viable Lead is not listed under Not drafted:\n%s", e)
	}
	if strings.Contains(e, "- [ ]") || strings.Contains(e, "Self-edit") {
		t.Errorf("the Not drafted entry carries self-edit boxes:\n%s", e)
	}
	// One self-edit block per drafted Piece, two in all.
	if n := strings.Count(q, "**Self-edit before you verify**"); n != 2 {
		t.Errorf("want 2 self-edit blocks (Concept and Brief), got %d:\n%s", n, q)
	}
}

func TestOpeningSaysSelfEditComesBeforeVerificationAndDoesNotReplaceIt(t *testing.T) {
	q := writeQueue(t)
	open := q[:strings.Index(q, "\n## Run ")]
	for _, want := range []string{
		"self-edit boxes",
		"before you verify",
		"does not replace verification",
		"self-edit-checklist.md",
	} {
		if !strings.Contains(open, want) {
			t.Errorf("opening paragraph lacks %q:\n%s", want, open)
		}
	}
}

// make daily's drafter self-edits with the same checklist before the
// fact-check session runs.
func TestDrafterInstructionsNameTheChecklist(t *testing.T) {
	b, err := os.ReadFile("draft.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "docs/editorial/self-edit-checklist.md") {
		t.Errorf("scripts/daily/draft.md does not name docs/editorial/self-edit-checklist.md")
	}
}

// A Bulletin on a beat with a House Byline carries it in author
// (ADR-0021), so the drafter reads that byline's style guide as it does
// for every other kind, and never takes a Bulletin to have none.
func TestDrafterInstructionsReadABulletinsBylineStyleGuide(t *testing.T) {
	b, err := os.ReadFile("draft.md")
	if err != nil {
		t.Fatal(err)
	}
	prompt := string(b)
	if !strings.Contains(prompt, "docs/editorial/bylines/<that slug>.md; a Bulletin has one when its beat has a byline") {
		t.Errorf("scripts/daily/draft.md does not send a Bulletin's drafter to its byline's style guide")
	}
	if strings.Contains(prompt, "a Bulletin has none") {
		t.Errorf("scripts/daily/draft.md still says a Bulletin has no byline")
	}
}

// The boxes are the Author's: make daily writes every one unticked.
func TestNoBoxIsTicked(t *testing.T) {
	q := writeQueue(t)
	for _, ticked := range []string{"- [x]", "- [X]"} {
		if strings.Contains(q, ticked) {
			t.Errorf("the queue carries a ticked box %q:\n%s", ticked, q)
		}
	}
}

func TestExplainerEntryLeavesOutBriefOnlyLinesAndNotes(t *testing.T) {
	e := entry(t, writeQueue(t), "Retry storms")
	for _, not := range []string{briefCapBox, briefOpenBox, "not in a Brief", "Repo Profile:", "*("} {
		if strings.Contains(e, not) {
			t.Errorf("Concept entry carries %q:\n%s", not, e)
		}
	}
}

// Phase 0 (ADR-0015): every drafted Piece gets one blank "Minutes spent"
// line for the Author, straight after its self-edit boxes.
const minutesLine = "Minutes spent: __"

func TestEachDraftGetsOneBlankMinutesLineAfterItsSelfEditBoxes(t *testing.T) {
	q := writeQueue(t)
	for _, title := range []string{"Retry storms", "Acme's queue outage"} {
		e := entry(t, q, title)
		if n := strings.Count(e, minutesLine); n != 1 {
			t.Errorf("%q entry: want one %q line, got %d:\n%s", title, minutesLine, n, e)
			continue
		}
		// The line follows the last self-edit box, with only blank lines between.
		before := strings.TrimRight(e[:strings.Index(e, minutesLine)], "\n")
		last := before[strings.LastIndex(before, "\n")+1:]
		if !strings.HasPrefix(last, "- [ ] Last pass: ") {
			t.Errorf("%q entry: the %q line does not follow the self-edit boxes; the line before it is %q:\n%s", title, minutesLine, last, e)
		}
	}
	if n := strings.Count(q, "\nMinutes spent:"); n != 2 {
		t.Errorf("want 2 Minutes spent lines (one per drafted Piece, none for the Lead not drafted), got %d:\n%s", n, q)
	}
}

// Named Reviewers (ADR-0021): every drafted Piece gets one blank
// "Reviewer" line, straight after its Minutes spent line, for the person
// who takes it, so the Author sees who verified what before releasing.
const reviewerLine = "Reviewer: __"

func TestEachDraftGetsOneBlankReviewerLineBesideItsMinutesLine(t *testing.T) {
	q := writeQueue(t)
	for _, title := range []string{"Retry storms", "Acme's queue outage"} {
		e := entry(t, q, title)
		if n := strings.Count(e, reviewerLine); n != 1 {
			t.Errorf("%q entry: want one %q line, got %d:\n%s", title, reviewerLine, n, e)
			continue
		}
		if !strings.Contains(e, "\n"+minutesLine+"\n"+reviewerLine+"\n") {
			t.Errorf("%q entry: the %q line does not follow the %q line:\n%s", title, reviewerLine, minutesLine, e)
		}
	}
	if n := strings.Count(q, "\nReviewer:"); n != 2 {
		t.Errorf("want 2 Reviewer lines (one per drafted Piece, none for the Lead not drafted), got %d:\n%s", n, q)
	}
}

func TestOpeningSaysAReviewerVerifiesAndTheAuthorReleases(t *testing.T) {
	q := writeQueue(t)
	open := q[:strings.Index(q, "\n## Run ")]
	for _, want := range []string{
		"a Reviewer verifies every claim against its Source",
		"`Reviewer: __` line",
		"the Author releases",
		"REVIEWER=",
	} {
		if !strings.Contains(open, want) {
			t.Errorf("opening paragraph lacks %q:\n%s", want, open)
		}
	}
}

func TestOpeningSaysTheMinutesLineNeverStandsInForVerified(t *testing.T) {
	q := writeQueue(t)
	open := q[:strings.Index(q, "\n## Run ")]
	for _, sentence := range strings.Split(open, ". ") {
		if strings.Contains(sentence, "Minutes spent") && strings.Contains(sentence, "never stands in for `verified:`") {
			return
		}
	}
	t.Errorf("no sentence of the opening says the Minutes spent line never stands in for `verified:`:\n%s", open)
}

func TestExplainerEntryCarriesUntickedSelfEditBoxes(t *testing.T) {
	e := entry(t, writeQueue(t), "Retry storms")
	for _, want := range []string{pointBox, titleBox, hookBox, nutGrafBox, tldrBox, perH2Box, workedBox, diagramBox, readAloud, link} {
		if !strings.Contains(e, want) {
			t.Errorf("Explainer entry lacks %q:\n%s", want, e)
		}
	}
}

// Query-first drafting (ADR-0021): each draft's entry lists the aim it was
// drafted to, so a Reviewer can judge whether the page answers it.
func TestEachDraftsEntryListsItsAim(t *testing.T) {
	q := writeQueue(t)
	for title, want := range map[string][]string{
		"Retry storms": {
			"- Primary query: retry storm how it happens",
			"  - retry storm vs thundering herd", "  - retry amplification numbers",
			"  - retry budget how it works", "  - how to stop a retry storm",
			"- Gap: No result works the amplification through with real numbers per layer.",
			"- Artifact: Retry amplification table per layer",
		},
		"Acme's queue outage": {
			"- Primary query: acme queue outage root cause",
			"  - acme outage timeline utc", "  - acme postmortem fix",
			"- Gap: No result names the cause beyond the status page.",
			"- Artifact: The architectural cause in one sentence, linked to retry-storms",
		},
	} {
		e := entry(t, q, title)
		for _, line := range append([]string{"**Aim**", "](../../../docs/editorial/query-first-guide.md)", "- Follow-up queries:"}, want...) {
			if !strings.Contains(e, line) {
				t.Errorf("%q entry lacks %q:\n%s", title, line, e)
			}
		}
		// The Reviewer reads the aim before the checks: it comes ahead of them.
		if strings.Index(e, "**Aim**") > strings.Index(e, "**Self-edit before you verify**") {
			t.Errorf("%q entry lists the aim after its self-edit boxes:\n%s", title, e)
		}
	}
	if e := entry(t, q, "Not drafted"); strings.Contains(e, "Primary query") {
		t.Errorf("a Lead that was not drafted lists an aim:\n%s", e)
	}
}

func TestBulletinEntryListsItsAimAndAnOlderPickWithoutOneListsNone(t *testing.T) {
	q := writeBulletinQueue(t)
	e := entry(t, q, "Go 1.27.3 fixes request smuggling")
	for _, want := range []string{"- Primary query: go 1.27.3 request smuggling fix", "  - CVE-2026-0001 am I affected",
		"- Artifact: Affected-to-fixed version table per Go release line"} {
		if !strings.Contains(e, want) {
			t.Errorf("Bulletin entry lacks %q:\n%s", want, e)
		}
	}
	if brief := entry(t, q, "Acme's queue outage"); strings.Contains(brief, "**Aim**") {
		t.Errorf("a pick from before query-first drafting lists an aim it never had:\n%s", brief)
	}
}

// A Bulletin (ADR-0015) is listed like a Brief. The fixture run
// testdata/bulletin-run drafted one Bulletin and one Brief; the Bulletin's
// Lead is dated 2026-11-23T09:00:00Z, 14:30 in India.
func writeBulletinQueue(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeRunQueue(t, root, day, "bulletin-run",
		"content/bulletins/go-net-http-request-smuggling.md", "content/briefs/acme-queue-outage.md")
	b, err := os.ReadFile(filepath.Join(root, ".scratch", "daily", day, "review-queue.md"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// The Bulletin-only self-edit lines (the Bulletin writing guide's rules).
const (
	bulletinOpenBox = `- [ ] Top of the page: Nothing comes before "What changed".`
	bulletinCapBox  = "- [ ] Structure: The whole Bulletin is 250 words at most"
)

func TestBulletinEntryListsSourceBeatDeadlineChecksAndMinutes(t *testing.T) {
	e := entry(t, writeBulletinQueue(t), "Go 1.27.3 fixes request smuggling")
	for _, want := range []string{
		"`content/bulletins/go-net-http-request-smuggling.md` · bulletin · 212 words",
		"Source: https://go.dev/doc/devel/release#go1.27.3",
		"beat `security`",
		// 72 hours after the Lead's date, in India time.
		"**Publish within 72 hours of the Lead's date**, by 2026-11-26 14:30 IST",
		"**Drafter asks you to check:**",
		"- [ ] Check the fixed versions 1.27.3 and 1.26.9 against the release notes",
		"**Fact-checker could not confirm:**",
		"- [ ] The advisory's severity rating was not on the release page",
		"never moved to a Gap Day",
	} {
		if !strings.Contains(e, want) {
			t.Errorf("Bulletin entry lacks %q:\n%s", want, e)
		}
	}
	if n := strings.Count(e, minutesLine); n != 1 {
		t.Fatalf("want one %q line in the Bulletin entry, got %d:\n%s", minutesLine, n, e)
	}
	before := strings.TrimRight(e[:strings.Index(e, minutesLine)], "\n")
	if last := before[strings.LastIndex(before, "\n")+1:]; !strings.HasPrefix(last, "- [ ] Last pass: ") {
		t.Errorf("the %q line does not follow the self-edit boxes; the line before it is %q:\n%s", minutesLine, last, e)
	}
}

// A Bulletin self-edits as a Brief does (bulletin-writing-guide.md, "The
// flow"): no hook, nut graf, TL;DR, per-H2 cap, worked example or diagram;
// its own opening and 250-word lines instead of the Brief's.
func TestBulletinEntryCarriesTheBriefsShortListWithItsOwnLines(t *testing.T) {
	q := writeBulletinQueue(t)
	e := entry(t, q, "Go 1.27.3 fixes request smuggling")
	for _, want := range []string{pointBox, titleBox, readAloud, bulletinOpenBox, bulletinCapBox, link} {
		if !strings.Contains(e, want) {
			t.Errorf("Bulletin entry lacks %q:\n%s", want, e)
		}
	}
	for _, not := range []string{hookBox, nutGrafBox, tldrBox, perH2Box, workedBox, diagramBox, briefCapBox, briefOpenBox} {
		if strings.Contains(e, not) {
			t.Errorf("Bulletin entry carries %q, which does not apply to a Bulletin:\n%s", not, e)
		}
	}
	brief := entry(t, q, "Acme's queue outage")
	for _, not := range []string{bulletinOpenBox, bulletinCapBox, "Source: ", "beat `"} {
		if strings.Contains(brief, not) {
			t.Errorf("the Brief entry carries %q, which is a Bulletin's:\n%s", not, brief)
		}
	}
}

// No input.json is a make daily run; a malformed one is a broken make
// write run, and the review packet must not quietly lose the Author's
// input: report.py fails, naming the file.
func TestReport_AMalformedInputJSONFailsNamingItsPath(t *testing.T) {
	root := t.TempDir()
	run := filepath.Join(root, ".intake", "daily", "sample-run")
	copyInto(t, run, filepath.Join("testdata", "sample-run", "*.json"), 0o644)
	writeFile(t, filepath.Join(run, "input.json"), `{"link": "https://example.com/a"`, 0o644)
	report, err := filepath.Abs("report.py")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("python3", report, filepath.Join(".intake", "daily", "sample-run"), day)
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(out), filepath.Join(".intake", "daily", "sample-run", "input.json")) {
		t.Errorf("want report.py to fail naming input.json, got %v:\n%s", err, out)
	}
}

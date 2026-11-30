// Phase 0 (ADR-0015): `make minutes` (scripts/daily/minutes.py) reads the
// Author's "Minutes spent" lines back out of every review queue. These
// tests write the queues with report.py (writeQueueIn), fill the lines as
// the Author would (fillMinutes), then run minutes.py with a fixed clock
// from the same scratch repo root (runMinutes).
package daily

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// fillMinutes replaces the day's "Minutes spent: __" lines, in queue order,
// with values; an empty value leaves that line blank.
func fillMinutes(t *testing.T, root, day string, values ...string) {
	t.Helper()
	q := filepath.Join(root, ".scratch", "daily", day, "review-queue.md")
	b, err := os.ReadFile(q)
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.Split(string(b), "\n"+minutesLine+"\n")
	if len(parts)-1 != len(values) {
		t.Fatalf("%s has %d blank Minutes spent lines, the test fills %d", q, len(parts)-1, len(values))
	}
	var s strings.Builder
	s.WriteString(parts[0])
	for i, v := range values {
		if v == "" {
			v = "__"
		}
		s.WriteString("\nMinutes spent: " + v + "\n" + parts[i+1])
	}
	if err := os.WriteFile(q, []byte(s.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}

// runMinutes runs minutes.py from root with today as the clock and returns
// what it printed.
func runMinutes(t *testing.T, root, today string) string {
	t.Helper()
	py, err := exec.LookPath("python3")
	if err != nil {
		t.Fatal("make minutes is python3, which is not on PATH")
	}
	script, err := filepath.Abs("minutes.py")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(py, script, "--today", today)
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("minutes.py: %v\n%s", err, out)
	}
	return string(out)
}

// line returns the first printed line that starts with prefix.
func line(t *testing.T, out, prefix string) string {
	t.Helper()
	for _, l := range strings.Split(out, "\n") {
		if strings.HasPrefix(l, prefix) {
			return l
		}
	}
	t.Fatalf("no line starting %q in:\n%s", prefix, out)
	return ""
}

func TestMinutesArePrintedPerDay(t *testing.T) {
	root := t.TempDir()
	writeQueueIn(t, root, "2026-11-25")
	fillMinutes(t, root, "2026-11-25", "30", "40")
	writeQueueIn(t, root, "2026-11-26")
	fillMinutes(t, root, "2026-11-26", "25", "5")

	out := runMinutes(t, root, "2026-11-26")
	if l := line(t, out, "2026-11-25"); !strings.Contains(l, " 70 minutes") {
		t.Errorf("2026-11-25 (30 + 40): want 70 minutes, got %q", l)
	}
	if l := line(t, out, "2026-11-26"); !strings.Contains(l, " 30 minutes") {
		t.Errorf("2026-11-26 (25 + 5): want 30 minutes, got %q", l)
	}
}

// The last 14 days on 2026-11-30 are 2026-11-17 to 2026-11-30, both kept;
// 2026-11-16 falls outside. The average is over the days that had drafts,
// not every day of the window (a day without drafts costs no minutes and
// says nothing of the pace): 70 + 70 minutes over those 2 days is 70 a day,
// and the total stays beside it.
func TestAverageCoversTheDaysWithDraftsInTheLast14Days(t *testing.T) {
	root := t.TempDir()
	for day, minutes := range map[string][]string{
		"2026-11-16": {"50", "0"},
		"2026-11-17": {"30", "40"},
		"2026-11-30": {"60", "10"},
	} {
		writeQueueIn(t, root, day)
		fillMinutes(t, root, day, minutes...)
	}

	l := line(t, runMinutes(t, root, "2026-11-30"), "14-day average:")
	for _, want := range []string{"70 minutes a day with drafts", "140 minutes over 2 days with drafts", "2026-11-17 to 2026-11-30"} {
		if !strings.Contains(l, want) {
			t.Errorf("want %q in %q", want, l)
		}
	}
}

// A line left blank, or filled with something that is not a whole number
// of minutes, is reported by file and never counted as a guess.
func TestLinesNotFilledInAreReportedByFileAndMakeTheDayIncomplete(t *testing.T) {
	root := t.TempDir()
	for day, minutes := range map[string][]string{
		"2026-11-28": {"30", "40"},
		"2026-11-29": {"45", ""},         // the Brief left blank
		"2026-11-30": {"about 30", "20"}, // the Concept not a number
	} {
		writeQueueIn(t, root, day)
		fillMinutes(t, root, day, minutes...)
	}
	out := runMinutes(t, root, "2026-11-30")

	if l := line(t, out, "2026-11-28"); strings.Contains(l, "incomplete") {
		t.Errorf("2026-11-28 has every line filled in, yet: %q", l)
	}
	for day, want := range map[string]string{"2026-11-29": " 45 minutes", "2026-11-30": " 20 minutes"} {
		l := line(t, out, day)
		if !strings.Contains(l, want) || !strings.Contains(l, "incomplete") {
			t.Errorf("%s: want %q and incomplete, got %q", day, want, l)
		}
	}
	for queue, draft := range map[string]string{
		".scratch/daily/2026-11-29/review-queue.md": "content/briefs/acme-queue-outage.md",
		".scratch/daily/2026-11-30/review-queue.md": "content/explainers/distributed-systems/retry-storms.md",
	} {
		if l := line(t, out, "- "+queue); !strings.Contains(l, draft) {
			t.Errorf("the line not filled in in %s should name %s, got %q", queue, draft, l)
		}
	}
	if l := line(t, out, "- .scratch/daily/2026-11-30/"); !strings.Contains(l, `"about 30"`) {
		t.Errorf("the unreadable value should be quoted, got %q", l)
	}
	if l := line(t, out, "Average over the 3 days so far:"); !strings.Contains(l, "incomplete") {
		t.Errorf("the average counts days with lines not filled in, so it is incomplete: %q", l)
	}
}

// Queues written before the line existed (every queue up to 2026-11-23)
// are left out. Phase 0 starts on the first queue that has the line, so on
// its fourth day the average covers those four days, and the 14 days end
// 13 days after the start.
func TestPhase0StartsAtTheFirstQueueWithTheLine(t *testing.T) {
	root := t.TempDir()
	writeQueueIn(t, root, "2026-11-23")
	old := filepath.Join(root, ".scratch", "daily", "2026-11-23", "review-queue.md")
	b, err := os.ReadFile(old)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(old, []byte(strings.ReplaceAll(string(b), "\n"+minutesLine+"\n", "\n")), 0o644); err != nil {
		t.Fatal(err)
	}
	writeQueueIn(t, root, "2026-11-25")
	fillMinutes(t, root, "2026-11-25", "30", "40")

	out := runMinutes(t, root, "2026-11-28")
	if strings.Contains(out, "2026-11-23") {
		t.Errorf("the queue from before Phase 0 is listed:\n%s", out)
	}
	l := line(t, out, "Average over the 4 days so far:")
	for _, want := range []string{"70 minutes a day with drafts", "70 minutes over 1 day with drafts", "2026-11-25 to 2026-11-28"} {
		if !strings.Contains(l, want) {
			t.Errorf("want %q in %q", want, l)
		}
	}
	l = line(t, out, "Phase 0:")
	for _, want := range []string{"day 4 of 14", "started 2026-11-25", "end on 2026-12-08"} {
		if !strings.Contains(l, want) {
			t.Errorf("want %q in %q", want, l)
		}
	}
	// On the 14th day the window is the full 14 days and Phase 0 has ended.
	out = runMinutes(t, root, "2026-12-08")
	line(t, out, "14-day average: 70 minutes a day with drafts")
	if l := line(t, out, "Phase 0:"); !strings.Contains(l, "ended on 2026-12-08") {
		t.Errorf("on 2026-12-08 Phase 0's 14 days are over: %q", l)
	}
}

// Weeks after the last queue, the window holds no drafts: it says so and
// never divides by zero.
func TestAverageWithNoDraftsInTheWindowSaysSo(t *testing.T) {
	root := t.TempDir()
	writeQueueIn(t, root, "2026-11-25")
	fillMinutes(t, root, "2026-11-25", "30", "40")

	l := line(t, runMinutes(t, root, "2027-01-30"), "14-day average:")
	if !strings.Contains(l, "no drafts") || !strings.Contains(l, "2027-01-17 to 2027-01-30") {
		t.Errorf("want the window named and no drafts in it, got %q", l)
	}
}

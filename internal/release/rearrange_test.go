package release_test

import (
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"

	"hastcode.com/site/internal/release"
)

// fullDay writes two live Explainers on day (YYYY-MM-DD), the cap.
func fullDay(t *testing.T, dir, day string) {
	t.Helper()
	for i := range 2 {
		piece(t, dir, fmt.Sprintf("explainers/apis-networking/live-%s-%d.md", day, i), day+"T06:0"+fmt.Sprint(i)+":00+05:30", false)
	}
}

// moves is each Move as "path→day", in order.
func moves(pl *release.Placement) []string {
	var s []string
	for _, m := range pl.Moves {
		s = append(s, m.Path+"→"+m.To)
	}
	return s
}

// A release of every draft moves each Explainer its day cannot take to
// the open Publication Day nearest today (ADR-0023), never to a clock
// time after the release: here today has room only for a draft whose
// clock time has passed, so the later one goes to the day before
// yesterday. Planning writes nothing; Apply re-dates, keeping clock time
// and offset, and the plan then releases both.
func TestRelease_MovesAHeldExplainerToTheNearestOpenDay(t *testing.T) {
	dir := t.TempDir()
	fullDay(t, dir, "2026-11-25")
	piece(t, dir, "explainers/apis-networking/live-26.md", "2026-11-26T06:00:00+05:30", false)
	piece(t, dir, "explainers/apis-networking/live-24.md", "2026-11-24T06:00:00+05:30", false)
	piece(t, dir, "explainers/apis-networking/early.md", "2026-11-25T09:00:00+05:30", true)
	late := piece(t, dir, "explainers/apis-networking/late.md", "2026-11-25T11:00:00+05:30", true)
	now := clock("2026-11-26T10:00:00+05:30")
	before := snapshot(t, dir)

	pl, err := release.Rearrange(dir, now, release.BulletinsOff)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := moves(pl), []string{"explainers/apis-networking/early.md→2026-11-26", "explainers/apis-networking/late.md→2026-11-24"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("moves %v, want %v", got, want)
	}
	if !reflect.DeepEqual(snapshot(t, dir), before) {
		t.Fatal("Rearrange wrote to the content directory")
	}
	plan, err := release.NewPlanAfterMoves(dir, nil, now, release.BulletinsOff, pl.Moves)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := paths(plan.Releases), []string{"explainers/apis-networking/early.md", "explainers/apis-networking/late.md"}; !reflect.DeepEqual(got, want) {
		t.Errorf("plan after moves releases %v, want %v", got, want)
	}
	if !reflect.DeepEqual(snapshot(t, dir), before) {
		t.Fatal("planning after moves wrote to the content directory")
	}
	if err := pl.Apply(); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(late)
	if !strings.Contains(string(got), "published: \"2026-11-24T11:00:00+05:30\"") || !strings.Contains(string(got), "reviewed: \"2026-11-24T11:00:00+05:30\"") {
		t.Errorf("late.md not re-dated to 2026-11-24 keeping 11:00 +05:30:\n%s", got)
	}
}

// The search runs day by day back to content.CapStart (2026-10-30), past
// the 3-day look-back make daily uses.
func TestRelease_SearchesBackToCapStart(t *testing.T) {
	dir := t.TempDir()
	for _, d := range []string{"2026-10-31", "2026-11-01", "2026-11-02", "2026-11-03", "2026-11-04", "2026-11-05"} {
		fullDay(t, dir, d)
	}
	piece(t, dir, "explainers/apis-networking/e.md", "2026-11-05T09:00:00+05:30", true)

	pl, err := release.Rearrange(dir, clock("2026-11-05T10:00:00+05:30"), release.BulletinsOff)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := moves(pl), []string{"explainers/apis-networking/e.md→2026-10-30"}; !reflect.DeepEqual(got, want) {
		t.Errorf("moves %v, want %v", got, want)
	}
}

// With every day since CapStart full, the Explainer stays held (the days
// before CapStart are never a target), and a release with nothing else
// fails saying what to do.
func TestRelease_HoldsAnExplainerOnlyWhenNoDaySinceCapStartIsOpen(t *testing.T) {
	dir := t.TempDir()
	for _, d := range []string{"2026-10-30", "2026-10-31", "2026-11-01"} {
		fullDay(t, dir, d)
	}
	piece(t, dir, "explainers/apis-networking/e.md", "2026-11-01T09:00:00+05:30", true)
	now := clock("2026-11-01T10:00:00+05:30")

	pl, err := release.Rearrange(dir, now, release.BulletinsOff)
	if err != nil {
		t.Fatal(err)
	}
	if len(pl.Moves) != 0 || !reflect.DeepEqual(paths(pl.Waiting), []string{"explainers/apis-networking/e.md"}) {
		t.Fatalf("moves %v, waiting %v; want e.md waiting", moves(pl), paths(pl.Waiting))
	}
	_, err = release.NewPlanAfterMoves(dir, nil, now, release.BulletinsOff, pl.Moves)
	for _, want := range []string{"nothing to release", "explainers/apis-networking/e.md", "2026-10-30", "delete it (git rm)", "FILES="} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("plan error = %v, want it to say %q", err, want)
		}
	}
}

// A held Bulletin moves only inside its Lead's window: on or after
// lead_published and at most content.MaxLeadAge after it (ADR-0015,
// ADR-0023), to the open Bulletin day nearest today. One whose only open
// day falls before its Lead stays held.
func TestRelease_MovesAHeldBulletinInsideItsLeadWindow(t *testing.T) {
	dir := t.TempDir()
	piece(t, dir, "bulletins/live.md", "2026-11-26T05:00:00+05:30", false)
	u := bulletin(t, dir, "bulletins/u.md", "2026-11-26T08:00:00+05:30", "2026-11-24T20:00:00+05:30")
	bulletin(t, dir, "bulletins/w.md", "2026-11-26T09:00:00+05:30", "2026-11-25T20:00:00+05:30")
	now := clock("2026-11-26T10:00:00+05:30")

	pl, err := release.Rearrange(dir, now, release.BulletinsOn)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := moves(pl), []string{"bulletins/u.md→2026-11-25"}; !reflect.DeepEqual(got, want) {
		t.Errorf("moves %v, want %v", got, want)
	}
	if got, want := paths(pl.Waiting), []string{"bulletins/w.md"}; !reflect.DeepEqual(got, want) {
		t.Errorf("waiting %v, want %v", got, want)
	}
	if err := pl.Apply(); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(u)
	if !strings.Contains(string(got), "published: \"2026-11-25T08:00:00+05:30\"") || !strings.Contains(string(got), "lead_published: \"2026-11-24T20:00:00+05:30\"") {
		t.Errorf("u.md not re-dated to 2026-11-25 with its Lead kept:\n%s", got)
	}

	// With Bulletins switched off, none is moved.
	off, err := release.Rearrange(dir, now, release.BulletinsOff)
	if err != nil {
		t.Fatal(err)
	}
	if len(off.Moves)+len(off.Waiting) != 0 {
		t.Errorf("switched off: moves %v, waiting %v; want none", moves(off), paths(off.Waiting))
	}
}

// An expired Bulletin is never moved: the release still refuses it.
func TestRelease_StillRefusesAnExpiredBulletin(t *testing.T) {
	dir := t.TempDir()
	piece(t, dir, "bulletins/live.md", "2026-11-26T05:00:00+05:30", false)
	bulletin(t, dir, "bulletins/old.md", "2026-11-26T08:00:00+05:30", "2026-11-22T20:00:00+05:30")
	now := clock("2026-11-26T10:00:00+05:30")

	pl, err := release.Rearrange(dir, now, release.BulletinsOn)
	if err != nil {
		t.Fatal(err)
	}
	if len(pl.Moves) != 0 {
		t.Errorf("moves %v, want none for an expired Bulletin", moves(pl))
	}
	_, err = release.NewPlanAfterMoves(dir, nil, now, release.BulletinsOn, pl.Moves)
	if err == nil || !strings.Contains(err.Error(), "bulletins/old.md has expired") {
		t.Errorf("plan error = %v, want the expired Bulletin refused", err)
	}
}

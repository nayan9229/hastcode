package release_test

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"hastcode.com/site/internal/release"
)

// piece writes a minimal Piece file under dir (content/explainers/<vertical>/,
// content/briefs/ or content/bulletins/) with the given published timestamp
// and draft flag. A Bulletin has no author: it is credited to the Publisher;
// its Lead is dated an hour before published (lead_published; bulletin
// sets another date).
func piece(t *testing.T, dir, rel, published string, draft bool) string {
	t.Helper()
	fm := "---\ntitle: \"T " + filepath.Base(rel) + "\"\n"
	if strings.HasPrefix(rel, "explainers") {
		fm += "kind: concept\n"
	}
	fm += "published: \"" + published + "\"\n"
	if strings.HasPrefix(rel, "bulletins") {
		lead := clock(published).Add(-time.Hour).Format(time.RFC3339)
		fm += "lead_published: \"" + lead + "\"\n"
		fm += "source_url: https://go.dev/doc/devel/release\n"
	} else {
		fm += "author: ada\n"
	}
	if strings.HasPrefix(rel, "explainers") {
		fm += "reviewed: \"" + published + "\"\n"
	}
	if draft {
		fm += "draft: true\n"
	}
	fm += "---\n\nBody.\n"
	p := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(fm), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// bulletin writes a draft Bulletin like piece, with its Lead dated lead
// ("" leaves lead_published out).
func bulletin(t *testing.T, dir, rel, published, lead string) string {
	t.Helper()
	p := piece(t, dir, rel, published, true)
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	line := regexp.MustCompile(`(?m)^lead_published: .*\n`)
	if lead != "" {
		data = line.ReplaceAll(data, []byte("lead_published: \""+lead+"\"\n"))
	} else {
		data = line.ReplaceAll(data, nil)
	}
	if err := os.WriteFile(p, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func clock(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestGapDays_CountsLiveAndDraftedPiecesPerPublicationDayInsideTheLookBack(t *testing.T) {
	dir := t.TempDir()
	piece(t, dir, "explainers/distributed-systems/a.md", "2026-11-12T09:00:00Z", false)
	piece(t, dir, "briefs/b.md", "2026-11-12T10:00:00Z", false)
	piece(t, dir, "explainers/databases-storage/c.md", "2026-11-13T23:30:00-05:00", false) // 13 Nov in its own offset
	piece(t, dir, "explainers/apis-networking/d.md", "2026-11-14T09:00:00Z", true)         // a draft already fills one slot
	piece(t, dir, "explainers/apis-networking/old.md", "2026-11-10T09:00:00Z", false)      // outside the look-back

	got, err := release.GapDays(dir, clock("2026-11-15T10:00:00Z"), 3)
	if err != nil {
		t.Fatal(err)
	}
	want := []release.Gap{{Day: "2026-11-13", Slots: 1}, {Day: "2026-11-14", Slots: 1}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("GapDays = %+v, want %+v", got, want)
	}
}

func TestGapDays_NeverBeforeTheCapStartedAndNeverToday(t *testing.T) {
	dir := t.TempDir()
	got, err := release.GapDays(dir, clock("2026-10-31T08:00:00Z"), 3)
	if err != nil {
		t.Fatal(err)
	}
	want := []release.Gap{{Day: "2026-10-30", Slots: 2}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("GapDays = %+v, want only the cap's first day %+v", got, want)
	}
}

// A Bulletin fills no Explainer slot (ADR-0015), so a day with one
// Bulletin, live or drafted, is still a Gap Day with both slots open.
func TestGapDays_IgnoreBulletins(t *testing.T) {
	dir := t.TempDir()
	piece(t, dir, "bulletins/live.md", "2026-11-22T09:30:00+05:30", false)
	piece(t, dir, "bulletins/draft.md", "2026-11-23T09:30:00+05:30", true)
	piece(t, dir, "explainers/distributed-systems/a.md", "2026-11-23T08:00:00+05:30", false)
	piece(t, dir, "bulletins/today.md", "2026-11-24T09:30:00+05:30", true)

	got, err := release.GapDays(dir, clock("2026-11-24T10:00:00+05:30"), 3)
	if err != nil {
		t.Fatal(err)
	}
	want := []release.Gap{{Day: "2026-11-21", Slots: 2}, {Day: "2026-11-22", Slots: 2}, {Day: "2026-11-23", Slots: 1}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("GapDays = %+v, want %+v", got, want)
	}
}

func TestRelease_ReleasesEveryDraftKeepingItsPublicationDay(t *testing.T) {
	dir := t.TempDir()
	e := piece(t, dir, "explainers/distributed-systems/a.md", "2026-11-13T09:17:00Z", true)
	b := piece(t, dir, "briefs/b.md", "2026-11-15T06:00:00+05:30", true)
	piece(t, dir, "explainers/databases-storage/live.md", "2026-11-12T09:00:00Z", false)
	now := clock("2026-11-15T20:00:00Z") // already 16 Nov in +05:30

	plan, err := release.NewPlan(dir, nil, now, release.BulletinsOff)
	if err != nil {
		t.Fatal(err)
	}
	var paths []string
	for _, p := range plan.Releases {
		paths = append(paths, p.Path)
	}
	if want := []string{"briefs/b.md", "explainers/distributed-systems/a.md"}; !reflect.DeepEqual(paths, want) {
		t.Fatalf("plan releases %v, want %v", paths, want)
	}
	if err := plan.Apply(); err != nil {
		t.Fatal(err)
	}

	explainer, _ := os.ReadFile(e)
	for _, want := range []string{"published: \"2026-11-13T09:17:00Z\"\nverified: 2026-11-15\n", "reviewed: \"2026-11-15T20:00:00Z\"\n", "author: ada\n", "---\n\nBody.\n"} {
		if !strings.Contains(string(explainer), want) {
			t.Errorf("released Explainer lacks %q:\n%s", want, explainer)
		}
	}
	if strings.Contains(string(explainer), "draft: true") {
		t.Error("released Explainer still carries draft: true")
	}
	brief, _ := os.ReadFile(b)
	for _, want := range []string{"published: \"2026-11-15T06:00:00+05:30\"\nverified: 2026-11-16\n"} {
		if !strings.Contains(string(brief), want) {
			t.Errorf("released Brief lacks %q (verified is the day in the Piece's own offset):\n%s", want, brief)
		}
	}
	if strings.Contains(string(brief), "draft: true") || strings.Contains(string(brief), "reviewed:") {
		t.Errorf("released Brief carries draft or reviewed:\n%s", brief)
	}
}

// Drafts are dated in India time (+05:30) since 2026-11-24; older Pieces
// carry UTC. A release just after midnight in India writes verified and
// reviewed in each Piece's own offset: the India day for the first, the
// UTC day for the second, as before.
func TestRelease_WritesVerifiedAndReviewedInEachPiecesOwnOffset(t *testing.T) {
	dir := t.TempDir()
	india := piece(t, dir, "explainers/distributed-systems/india.md", "2026-11-24T00:10:00+05:30", true)
	utc := piece(t, dir, "explainers/databases-storage/utc.md", "2026-11-23T09:00:00Z", true)
	now := clock("2026-11-23T18:54:04Z") // 00:24 on 24 Nov in India

	plan, err := release.NewPlan(dir, nil, now, release.BulletinsOff)
	if err != nil {
		t.Fatal(err)
	}
	if err := plan.Apply(); err != nil {
		t.Fatal(err)
	}

	for file, want := range map[string][]string{
		india: {"published: \"2026-11-24T00:10:00+05:30\"\nverified: 2026-11-24\n", "reviewed: \"2026-11-24T00:24:04+05:30\"\n"},
		utc:   {"published: \"2026-11-23T09:00:00Z\"\nverified: 2026-11-23\n", "reviewed: \"2026-11-23T18:54:04Z\"\n"},
	} {
		got, _ := os.ReadFile(file)
		for _, w := range want {
			if !strings.Contains(string(got), w) {
				t.Errorf("released %s lacks %q:\n%s", filepath.Base(file), w, got)
			}
		}
	}
}

func TestRelease_RefusesADayOverTheCapNamingTheFiles(t *testing.T) {
	dir := t.TempDir()
	piece(t, dir, "explainers/distributed-systems/x.md", "2026-11-13T09:00:00Z", false)
	piece(t, dir, "briefs/y.md", "2026-11-13T10:00:00Z", false)
	piece(t, dir, "explainers/databases-storage/z.md", "2026-11-13T11:00:00Z", true)

	_, err := release.NewPlan(dir, nil, clock("2026-11-15T10:00:00Z"), release.BulletinsOff)
	if err == nil || !strings.Contains(err.Error(), "2026-11-13") || !strings.Contains(err.Error(), "explainers/databases-storage/z.md") {
		t.Fatalf("Plan error = %v, want a refusal naming 2026-11-13 and z.md", err)
	}
}

// Bulletins have their own cap (ADR-0015): one a Publication Day, on top
// of the two Explainers and Briefs.

func TestRelease_RefusesASecondBulletinOnADayNamingTheFiles(t *testing.T) {
	dir := t.TempDir()
	piece(t, dir, "bulletins/live.md", "2026-11-24T09:30:00+05:30", false)
	second := piece(t, dir, "bulletins/second.md", "2026-11-24T18:00:00+05:30", true)
	before, _ := os.ReadFile(second)

	// Named in FILES=, it is refused: the Author asked for it explicitly.
	_, err := release.NewPlan(dir, []string{second}, clock("2026-11-24T14:00:00Z"), release.BulletinsOn)
	if err == nil {
		t.Fatal("Plan released a second Bulletin on 2026-11-24")
	}
	for _, want := range []string{"2026-11-24", "2 Bulletins", "bulletins/second.md", "bulletins/live.md", "ADR-0015"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("Plan error = %v, want it to name %q", err, want)
		}
	}
	if after, _ := os.ReadFile(second); string(after) != string(before) {
		t.Error("a refused plan changed the draft")
	}

	// A release of every draft holds it (ADR-0016); with nothing else to
	// release, it fails saying why and what to do.
	_, err = release.NewPlan(dir, nil, clock("2026-11-24T14:00:00Z"), release.BulletinsOn)
	if err == nil {
		t.Fatal("Plan released a second Bulletin on 2026-11-24")
	}
	for _, want := range []string{"nothing to release", "bulletins/second.md", "2026-11-24", "cap of 1 a day for Bulletins", "ADR-0015", "delete it (git rm)", "FILES="} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("Plan error = %v, want it to say %q", err, want)
		}
	}
	if after, _ := os.ReadFile(second); string(after) != string(before) {
		t.Error("a refused plan changed the draft")
	}
}

func TestRelease_ABulletinBesideTwoExplainersAndBriefsIsReleased(t *testing.T) {
	dir := t.TempDir()
	piece(t, dir, "explainers/distributed-systems/x.md", "2026-11-24T08:00:00+05:30", false)
	piece(t, dir, "briefs/y.md", "2026-11-24T10:00:00+05:30", false)
	piece(t, dir, "bulletins/b.md", "2026-11-24T09:30:00+05:30", true)

	plan, err := release.NewPlan(dir, nil, clock("2026-11-24T14:00:00Z"), release.BulletinsOn)
	if err != nil {
		t.Fatalf("a Bulletin must not count toward the two Explainers and Briefs: %v", err)
	}
	if len(plan.Releases) != 1 || plan.Releases[0].Path != "bulletins/b.md" {
		t.Fatalf("plan releases %+v, want bulletins/b.md", plan.Releases)
	}
	if err := plan.Apply(); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(filepath.Join(dir, "bulletins", "b.md"))
	if !strings.Contains(string(got), "published: \"2026-11-24T09:30:00+05:30\"\nverified: 2026-11-24\n") ||
		strings.Contains(string(got), "draft: true") || strings.Contains(string(got), "reviewed:") {
		t.Errorf("released Bulletin wants verified after published, no draft and no reviewed:\n%s", got)
	}
}

func TestRelease_FilesLimitsTheReleaseAndMustBeDrafts(t *testing.T) {
	dir := t.TempDir()
	a := piece(t, dir, "explainers/distributed-systems/a.md", "2026-11-13T09:00:00Z", true)
	b := piece(t, dir, "briefs/b.md", "2026-11-14T09:00:00Z", true)
	live := piece(t, dir, "briefs/live.md", "2026-11-12T09:00:00Z", false)
	now := clock("2026-11-15T10:00:00Z")

	plan, err := release.NewPlan(dir, []string{b}, now, release.BulletinsOff)
	if err != nil {
		t.Fatal(err)
	}
	if err := plan.Apply(); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(a); !strings.Contains(string(data), "draft: true") {
		t.Error("a.md was released though FILES named only b.md")
	}
	if data, _ := os.ReadFile(b); strings.Contains(string(data), "draft: true") {
		t.Error("b.md was not released")
	}
	if _, err := release.NewPlan(dir, []string{live}, now, release.BulletinsOff); err == nil || !strings.Contains(err.Error(), "briefs/live.md") {
		t.Errorf("Plan with a live file = %v, want an error naming it", err)
	}
}

func TestGapDays_TodayIsTheClocksOwnDayNotUTC(t *testing.T) {
	dir := t.TempDir()
	piece(t, dir, "explainers/distributed-systems/a.md", "2026-11-15T09:00:00+05:30", false)
	piece(t, dir, "briefs/b.md", "2026-11-15T10:00:00+05:30", false)

	// 03:00 on 16 Nov in +05:30 is still 15 Nov in UTC; the look-back
	// must count from 16 Nov, so 15 Nov (full) is checked and 12 Nov is not.
	got, err := release.GapDays(dir, clock("2026-11-16T03:00:00+05:30"), 3)
	if err != nil {
		t.Fatal(err)
	}
	want := []release.Gap{{Day: "2026-11-13", Slots: 2}, {Day: "2026-11-14", Slots: 2}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("GapDays = %+v, want %+v", got, want)
	}
}

func TestRelease_ADraftAlreadyCarryingVerifiedGetsExactlyOneVerifiedLine(t *testing.T) {
	dir := t.TempDir()
	path := piece(t, dir, "explainers/distributed-systems/a.md", "2026-11-13T09:00:00Z", true)
	data, _ := os.ReadFile(path)
	data = []byte(strings.Replace(string(data), "published: \"2026-11-13T09:00:00Z\"\n", "published: \"2026-11-13T09:00:00Z\"\nverified: 2026-11-13\n", 1))
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}

	plan, err := release.NewPlan(dir, []string{"explainers/distributed-systems/a.md"}, clock("2026-11-15T10:00:00Z"), release.BulletinsOff) // content-relative form
	if err != nil {
		t.Fatal(err)
	}
	if err := plan.Apply(); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(path)
	if n := strings.Count(string(got), "verified:"); n != 1 || !strings.Contains(string(got), "verified: 2026-11-15\n") {
		t.Errorf("released file has %d verified lines, want one reading 2026-11-15:\n%s", n, got)
	}
}

func TestRedate_MovesAnExplainersDayKeepingTheClockTimeAndRefusesABrief(t *testing.T) {
	dir := t.TempDir()
	e := piece(t, dir, "explainers/distributed-systems/a.md", "2026-11-15T07:05:49+05:30", true)
	b := piece(t, dir, "briefs/b.md", "2026-11-15T07:05:49Z", true)

	if err := release.Redate(dir, e, "2026-11-13"); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(e)
	for _, want := range []string{"published: \"2026-11-13T07:05:49+05:30\"\n", "reviewed: \"2026-11-13T07:05:49+05:30\"\n", "draft: true\n"} {
		if !strings.Contains(string(got), want) {
			t.Errorf("re-dated Explainer lacks %q:\n%s", want, got)
		}
	}
	if err := release.Redate(dir, b, "2026-11-13"); err == nil || !strings.Contains(err.Error(), "Brief") {
		t.Errorf("Redate on a Brief = %v, want a refusal naming Briefs", err)
	}
}

// While site.yaml's bulletins_enabled is off, no Bulletin goes live
// (ADR-0015): a release of every draft leaves the Bulletins as drafts and
// releases the rest.
func TestRelease_SwitchOffHoldsBulletinsBackAndReleasesTheRest(t *testing.T) {
	dir := t.TempDir()
	e := piece(t, dir, "explainers/distributed-systems/a.md", "2026-11-24T08:00:00+05:30", true)
	b := piece(t, dir, "bulletins/b.md", "2026-11-24T09:30:00+05:30", true)
	before, _ := os.ReadFile(b)

	plan, err := release.NewPlan(dir, nil, clock("2026-11-24T14:00:00Z"), release.BulletinsOff)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Releases) != 1 || plan.Releases[0].Path != "explainers/distributed-systems/a.md" {
		t.Errorf("plan releases %+v, want only the Explainer", plan.Releases)
	}
	if len(plan.Held) != 1 || plan.Held[0].Path != "bulletins/b.md" {
		t.Errorf("plan holds back %+v, want bulletins/b.md", plan.Held)
	}
	if err := plan.Apply(); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(e); strings.Contains(string(got), "draft: true") {
		t.Error("the Explainer was not released")
	}
	if after, _ := os.ReadFile(b); string(after) != string(before) {
		t.Errorf("the Bulletin changed while bulletins_enabled is off:\n%s", after)
	}
}

func TestRelease_SwitchOffRefusesANamedBulletin(t *testing.T) {
	dir := t.TempDir()
	piece(t, dir, "explainers/distributed-systems/a.md", "2026-11-24T08:00:00+05:30", true)
	b := piece(t, dir, "bulletins/b.md", "2026-11-24T09:30:00+05:30", true)
	now := clock("2026-11-24T14:00:00Z")

	_, err := release.NewPlan(dir, []string{b, "explainers/distributed-systems/a.md"}, now, release.BulletinsOff)
	if err == nil || !strings.Contains(err.Error(), "bulletins/b.md") || !strings.Contains(err.Error(), "bulletins_enabled") {
		t.Errorf("Plan with the Bulletin in FILES = %v, want a refusal naming bulletins/b.md and bulletins_enabled", err)
	}

	onlyBulletins := t.TempDir()
	piece(t, onlyBulletins, "bulletins/b.md", "2026-11-24T09:30:00+05:30", true)
	_, err = release.NewPlan(onlyBulletins, nil, now, release.BulletinsOff)
	if err == nil || !strings.Contains(err.Error(), "bulletins/b.md") || !strings.Contains(err.Error(), "bulletins_enabled") {
		t.Errorf("Plan with only a Bulletin draft = %v, want a refusal naming bulletins/b.md and bulletins_enabled", err)
	}

	plan, err := release.NewPlan(dir, []string{b}, now, release.BulletinsOn)
	if err != nil || len(plan.Releases) != 1 {
		t.Errorf("with the switch on, Plan = %+v, %v; want the Bulletin released", plan, err)
	}
}

// Today's Bulletin allowance is what make daily may draft (spec "Daily
// allowance"): 0 while the switch is off or when today already has a
// Bulletin, live or drafted; otherwise 1. A 0 comes with its reason, the
// one make daily prints.
func TestBulletinAllowance(t *testing.T) {
	now := clock("2026-11-24T10:00:00+05:30")
	for _, tc := range []struct {
		name     string
		bulletin func(t *testing.T, dir string)
		switched release.Bulletins
		want     int
		reason   string
	}{
		{"switch off", nil, release.BulletinsOff, 0, "bulletins_enabled is false in site.yaml"},
		{"switch on, none today", nil, release.BulletinsOn, 1, ""},
		{"switch on, a live Bulletin today", func(t *testing.T, dir string) {
			piece(t, dir, "bulletins/live.md", "2026-11-24T07:00:00+05:30", false)
		}, release.BulletinsOn, 0, "2026-11-24 already has one, live or drafted"},
		{"switch on, a drafted Bulletin today", func(t *testing.T, dir string) {
			piece(t, dir, "bulletins/draft.md", "2026-11-24T09:30:00+05:30", true)
		}, release.BulletinsOn, 0, "2026-11-24 already has one, live or drafted"},
		{"switch on, Bulletins on other days only", func(t *testing.T, dir string) {
			piece(t, dir, "bulletins/yesterday.md", "2026-11-23T23:50:00+05:30", false)
			piece(t, dir, "bulletins/tomorrow.md", "2026-11-25T00:10:00+05:30", true)
		}, release.BulletinsOn, 1, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			piece(t, dir, "explainers/distributed-systems/a.md", "2026-11-24T08:00:00+05:30", false)
			piece(t, dir, "briefs/b.md", "2026-11-24T08:30:00+05:30", true)
			if tc.bulletin != nil {
				tc.bulletin(t, dir)
			}
			got, reason, err := release.BulletinAllowance(dir, now, tc.switched)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want || reason != tc.reason {
				t.Errorf("BulletinAllowance = %d, %q; want %d, %q", got, reason, tc.want, tc.reason)
			}
		})
	}
}

// Today is the clock's own day: 00:10 on 25 November in India is still
// 24 November in UTC, and a Bulletin drafted for 24 November leaves 25
// November's allowance open.
func TestBulletinAllowance_TodayIsTheClocksOwnDay(t *testing.T) {
	dir := t.TempDir()
	piece(t, dir, "bulletins/b.md", "2026-11-24T09:30:00+05:30", true)

	got, _, err := release.BulletinAllowance(dir, clock("2026-11-25T00:10:00+05:30"), release.BulletinsOn)
	if err != nil || got != 1 {
		t.Errorf("BulletinAllowance = %d, %v; want 1", got, err)
	}
}

func TestBulletinAllowance_WritesNothing(t *testing.T) {
	dir := t.TempDir()
	piece(t, dir, "explainers/distributed-systems/a.md", "2026-11-24T08:00:00+05:30", true)
	piece(t, dir, "bulletins/b.md", "2026-11-23T09:30:00+05:30", true)
	before := snapshot(t, dir)

	for _, s := range []release.Bulletins{release.BulletinsOff, release.BulletinsOn} {
		if _, _, err := release.BulletinAllowance(dir, clock("2026-11-24T10:00:00+05:30"), s); err != nil {
			t.Fatal(err)
		}
	}
	if after := snapshot(t, dir); !reflect.DeepEqual(after, before) {
		t.Errorf("the allowance query changed the content tree:\nbefore %v\nafter  %v", before, after)
	}
}

// snapshot is every file under dir with its contents and modification
// time.
func snapshot(t *testing.T, dir string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		files[path] = info.ModTime().String() + "\n" + string(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// A Bulletin is released at most 72 hours after its Lead's date
// (lead_published), counted to the release clock, or not at all (ADR-0015):
// a draft that waited past that has expired, whatever its published says.
// make release refuses it by name, changing nothing.
func TestRelease_RefusesAnExpiredBulletinNamingTheFile(t *testing.T) {
	dir := t.TempDir()
	e := piece(t, dir, "explainers/distributed-systems/a.md", "2026-11-24T08:00:00+05:30", true)
	b := bulletin(t, dir, "bulletins/b.md", "2026-11-24T09:30:00+05:30", "2026-11-23T08:00:00+05:30")
	before := snapshot(t, dir)

	// 73 hours after the Lead: 2026-11-26 09:00 in India.
	_, err := release.NewPlan(dir, nil, clock("2026-11-26T03:30:00Z"), release.BulletinsOn)
	if err == nil {
		t.Fatal("Plan released a Bulletin 73 hours after its Lead")
	}
	for _, want := range []string{"bulletins/b.md", "expired", "73 hours", "72 hours"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("Plan error = %v, want it to say %q", err, want)
		}
	}
	if after := snapshot(t, dir); !reflect.DeepEqual(after, before) {
		t.Error("a refused plan changed the content tree")
	}

	// Released on its own by FILES=, it is refused the same way; the
	// Explainer alone is released.
	if _, err := release.NewPlan(dir, []string{b}, clock("2026-11-26T03:30:00Z"), release.BulletinsOn); err == nil || !strings.Contains(err.Error(), "expired") {
		t.Errorf("Plan with the expired Bulletin in FILES = %v, want it refused as expired", err)
	}
	if plan, err := release.NewPlan(dir, []string{e}, clock("2026-11-26T03:30:00Z"), release.BulletinsOn); err != nil || len(plan.Releases) != 1 {
		t.Errorf("Plan with only the Explainer = %+v, %v; want it released", plan, err)
	}
}

func TestRelease_ABulletinExactly72HoursAfterItsLeadIsReleased(t *testing.T) {
	dir := t.TempDir()
	bulletin(t, dir, "bulletins/b.md", "2026-11-24T09:30:00+05:30", "2026-11-23T08:00:00+05:30")

	plan, err := release.NewPlan(dir, nil, clock("2026-11-26T08:00:00+05:30"), release.BulletinsOn)
	if err != nil || len(plan.Releases) != 1 {
		t.Errorf("Plan 72 hours after the Lead = %+v, %v; want the Bulletin released", plan, err)
	}
}

// Without lead_published the 72 hours cannot be counted, so the release
// refuses the Bulletin before the build would.
func TestRelease_RefusesABulletinWithoutItsLeadsDate(t *testing.T) {
	dir := t.TempDir()
	bulletin(t, dir, "bulletins/b.md", "2026-11-24T09:30:00+05:30", "")

	_, err := release.NewPlan(dir, nil, clock("2026-11-24T10:00:00+05:30"), release.BulletinsOn)
	if err == nil || !strings.Contains(err.Error(), "bulletins/b.md") || !strings.Contains(err.Error(), "lead_published") {
		t.Errorf("Plan = %v, want a refusal naming bulletins/b.md and lead_published", err)
	}
}

// A Bulletin, like a Brief, is never backfilled to a Gap Day (ADR-0012,
// ADR-0015): it expires.
func TestRedate_RefusesABulletinAndLeavesItAsDrafted(t *testing.T) {
	dir := t.TempDir()
	b := piece(t, dir, "bulletins/b.md", "2026-11-24T09:30:00+05:30", true)
	before, _ := os.ReadFile(b)

	err := release.Redate(dir, b, "2026-11-22")
	if err == nil || !strings.Contains(err.Error(), "bulletins/b.md") || !strings.Contains(err.Error(), "a Bulletin") {
		t.Errorf("Redate on a Bulletin = %v, want a refusal naming the file and saying it is a Bulletin", err)
	}
	if after, _ := os.ReadFile(b); string(after) != string(before) {
		t.Errorf("a refused Redate changed the Bulletin:\n%s", after)
	}
}

// paths is the Pieces' paths, in order.
func paths(pieces []release.Piece) []string {
	var s []string
	for _, p := range pieces {
		s = append(s, p.Path)
	}
	return s
}

// A Publication Day's two Explainer-and-Brief slots go one to a Brief and
// one to an Explainer (ADR-0016). A release of every draft releases what
// fits and holds the rest as drafts, untouched: here the earlier Brief and
// the earlier Explainer go live, the later of each waits.
func TestRelease_ADayWithTwoBriefsAndTwoExplainersReleasesOneOfEachAndHoldsTheRest(t *testing.T) {
	dir := t.TempDir()
	piece(t, dir, "briefs/early.md", "2026-11-26T07:00:00+05:30", true)
	late := piece(t, dir, "briefs/late.md", "2026-11-26T08:00:00+05:30", true)
	piece(t, dir, "explainers/apis-networking/first.md", "2026-11-26T07:30:00+05:30", true)
	second := piece(t, dir, "explainers/distributed-systems/second.md", "2026-11-26T07:45:00+05:30", true)
	beforeLate, _ := os.ReadFile(late)
	beforeSecond, _ := os.ReadFile(second)

	plan, err := release.NewPlan(dir, nil, clock("2026-11-26T10:00:00+05:30"), release.BulletinsOff)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := paths(plan.Releases), []string{"briefs/early.md", "explainers/apis-networking/first.md"}; !reflect.DeepEqual(got, want) {
		t.Errorf("plan releases %v, want %v", got, want)
	}
	if got, want := paths(plan.OverCap), []string{"briefs/late.md", "explainers/distributed-systems/second.md"}; !reflect.DeepEqual(got, want) {
		t.Errorf("plan holds for the cap %v, want %v", got, want)
	}
	if len(plan.Held) != 0 {
		t.Errorf("Held (Bulletins switched off) = %v, want none", paths(plan.Held))
	}
	if err := plan.Apply(); err != nil {
		t.Fatal(err)
	}
	if after, _ := os.ReadFile(late); string(after) != string(beforeLate) {
		t.Errorf("the held Brief changed:\n%s", after)
	}
	if after, _ := os.ReadFile(second); string(after) != string(beforeSecond) {
		t.Errorf("the held Explainer changed:\n%s", after)
	}
}

// The split counts live Pieces first: a day with a live Brief has only its
// Explainer slot open, so the Explainer draft goes live and the Brief
// draft waits.
func TestRelease_ADayWithALiveBriefReleasesTheExplainerAndHoldsTheBrief(t *testing.T) {
	dir := t.TempDir()
	piece(t, dir, "briefs/live.md", "2026-11-26T06:00:00+05:30", false)
	piece(t, dir, "briefs/draft.md", "2026-11-26T07:00:00+05:30", true)
	piece(t, dir, "explainers/apis-networking/e.md", "2026-11-26T09:00:00+05:30", true)

	plan, err := release.NewPlan(dir, nil, clock("2026-11-26T10:00:00+05:30"), release.BulletinsOff)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := paths(plan.Releases), []string{"explainers/apis-networking/e.md"}; !reflect.DeepEqual(got, want) {
		t.Errorf("plan releases %v, want %v", got, want)
	}
	if got, want := paths(plan.OverCap), []string{"briefs/draft.md"}; !reflect.DeepEqual(got, want) {
		t.Errorf("plan holds %v, want %v", got, want)
	}
}

// A slot one kind cannot fill goes to the other: with no Brief on the day,
// two Explainers go live, the earliest published first, and a third waits.
// A day of Briefs only takes two Briefs the same way.
func TestRelease_ASlotOneKindCannotFillGoesToTheOther(t *testing.T) {
	dir := t.TempDir()
	piece(t, dir, "explainers/apis-networking/c.md", "2026-11-25T09:00:00+05:30", true)
	piece(t, dir, "explainers/apis-networking/a.md", "2026-11-25T11:00:00+05:30", true)
	piece(t, dir, "explainers/distributed-systems/b.md", "2026-11-25T08:00:00+05:30", true)
	piece(t, dir, "briefs/x.md", "2026-11-26T07:00:00+05:30", true)
	piece(t, dir, "briefs/y.md", "2026-11-26T08:00:00+05:30", true)

	plan, err := release.NewPlan(dir, nil, clock("2026-11-26T10:00:00+05:30"), release.BulletinsOff)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := paths(plan.Releases), []string{"briefs/x.md", "briefs/y.md", "explainers/apis-networking/c.md", "explainers/distributed-systems/b.md"}; !reflect.DeepEqual(got, want) {
		t.Errorf("plan releases %v, want %v", got, want)
	}
	if got, want := paths(plan.OverCap), []string{"explainers/apis-networking/a.md"}; !reflect.DeepEqual(got, want) {
		t.Errorf("plan holds %v, want %v", got, want)
	}
}

// FILES= is the Author's explicit request: over a cap, it is refused as
// before, naming the day and the files, and nothing is held.
func TestRelease_FilesOverTheCapIsRefused(t *testing.T) {
	dir := t.TempDir()
	b1 := piece(t, dir, "briefs/b1.md", "2026-11-26T07:00:00+05:30", true)
	b2 := piece(t, dir, "briefs/b2.md", "2026-11-26T08:00:00+05:30", true)
	e := piece(t, dir, "explainers/apis-networking/e.md", "2026-11-26T09:00:00+05:30", true)

	_, err := release.NewPlan(dir, []string{b1, b2, e}, clock("2026-11-26T10:00:00+05:30"), release.BulletinsOff)
	if err == nil {
		t.Fatal("Plan released three Explainers and Briefs on 2026-11-26")
	}
	for _, want := range []string{"2026-11-26 would hold 3 Explainers and Briefs", "briefs/b1.md", "briefs/b2.md", "explainers/apis-networking/e.md"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("Plan error = %v, want it to say %q", err, want)
		}
	}
}

// What a held draft tells the Author: an Explainer waits for make daily to
// move it; a Brief or a Bulletin never moves, so delete it or swap it in.
func TestHold_SaysWhatToDoByKind(t *testing.T) {
	dir := t.TempDir()
	piece(t, dir, "briefs/live.md", "2026-11-26T06:00:00+05:30", false)
	piece(t, dir, "explainers/apis-networking/live.md", "2026-11-26T06:30:00+05:30", false)
	piece(t, dir, "briefs/b.md", "2026-11-26T07:00:00+05:30", true)
	piece(t, dir, "explainers/apis-networking/e.md", "2026-11-26T09:00:00+05:30", true)
	piece(t, dir, "bulletins/live.md", "2026-11-26T05:00:00+05:30", false)
	piece(t, dir, "bulletins/u.md", "2026-11-26T08:00:00+05:30", true)
	piece(t, dir, "explainers/distributed-systems/other.md", "2026-11-25T09:00:00+05:30", true)

	plan, err := release.NewPlan(dir, nil, clock("2026-11-26T10:00:00+05:30"), release.BulletinsOn)
	if err != nil {
		t.Fatal(err)
	}
	held := map[string]string{}
	for _, p := range plan.OverCap {
		held[p.Path] = release.Hold(p)
	}
	for path, want := range map[string][]string{
		"explainers/apis-networking/e.md": {"2026-11-26", "the next make daily moves it to an open day"},
		"briefs/b.md":                     {"2026-11-26", "a Brief is never moved to another day", "delete it (git rm)", "FILES="},
		"bulletins/u.md":                  {"2026-11-26", "a Bulletin is never moved to another day", "delete it (git rm)", "FILES="},
	} {
		got, ok := held[path]
		if !ok {
			t.Errorf("%s is not held; held: %v", path, held)
			continue
		}
		for _, w := range want {
			if !strings.Contains(got, w) {
				t.Errorf("Hold(%s) = %q, want it to say %q", path, got, w)
			}
		}
	}
	if got, want := paths(plan.Releases), []string{"explainers/distributed-systems/other.md"}; !reflect.DeepEqual(got, want) {
		t.Errorf("plan releases %v, want %v", got, want)
	}
}

// An Explainer draft a release of every draft would hold for its day's cap
// is stranded; make daily moves it to an open day (ADR-0016): oldest
// stranded first, to the Gap Days in the look-back, oldest first, then to
// today while today's Explainer share has room (today's Brief slot stays
// free). One that finds no open day waits. Planning writes nothing;
// Apply moves each, keeping its clock time and offset.
func TestPlacement_MovesStrandedExplainersToGapDaysThenToday(t *testing.T) {
	dir := t.TempDir()
	piece(t, dir, "explainers/apis-networking/full23a.md", "2026-11-23T09:00:00+05:30", false)
	piece(t, dir, "explainers/apis-networking/full23b.md", "2026-11-23T10:00:00+05:30", false)
	piece(t, dir, "briefs/live24.md", "2026-11-24T09:00:00+05:30", false) // 2026-11-24 has one slot
	piece(t, dir, "explainers/apis-networking/full25a.md", "2026-11-25T09:00:00+05:30", true)
	piece(t, dir, "explainers/apis-networking/full25b.md", "2026-11-25T10:00:00+05:30", true)
	for _, f := range []string{"a 08:00", "b 09:00", "c 10:00"} {
		name, at, _ := strings.Cut(f, " ")
		piece(t, dir, "explainers/distributed-systems/n19"+name+".md", "2026-11-19T"+at+":00+05:30", true)
	}
	for _, f := range []string{"a 08:00", "b 09:00", "c 10:00", "d 11:00"} {
		name, at, _ := strings.Cut(f, " ")
		piece(t, dir, "explainers/databases-storage/n20"+name+".md", "2026-11-20T"+at+":00+05:30", true)
	}
	now := clock("2026-11-26T07:00:00+05:30")
	before := snapshot(t, dir)

	place, err := release.NewPlacement(dir, now, 3)
	if err != nil {
		t.Fatal(err)
	}
	var moves []string
	for _, m := range place.Moves {
		moves = append(moves, m.Path+" "+m.Day()+" -> "+m.To)
	}
	want := []string{
		"explainers/distributed-systems/n19c.md 2026-11-19 -> 2026-11-24",
		"explainers/databases-storage/n20c.md 2026-11-20 -> 2026-11-26",
	}
	if !reflect.DeepEqual(moves, want) {
		t.Errorf("moves = %v, want %v", moves, want)
	}
	if got, want := paths(place.Waiting), []string{"explainers/databases-storage/n20d.md"}; !reflect.DeepEqual(got, want) {
		t.Errorf("waiting = %v, want %v", got, want)
	}
	if after := snapshot(t, dir); !reflect.DeepEqual(after, before) {
		t.Error("planning the placement changed the content tree")
	}

	if err := place.Apply(); err != nil {
		t.Fatal(err)
	}
	moved, _ := os.ReadFile(filepath.Join(dir, "explainers/distributed-systems/n19c.md"))
	if !strings.Contains(string(moved), "published: \"2026-11-24T10:00:00+05:30\"\n") || !strings.Contains(string(moved), "draft: true\n") {
		t.Errorf("the moved Explainer wants published 2026-11-24 at its own clock time, still a draft:\n%s", moved)
	}
	plan, err := release.NewPlan(dir, nil, now, release.BulletinsOff)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := paths(plan.OverCap), []string{"explainers/databases-storage/n20d.md"}; !reflect.DeepEqual(got, want) {
		t.Errorf("after the moves a release holds %v, want only %v", got, want)
	}
}

// The morning of 2026-11-26: make daily drafted two Briefs and two
// Explainers for today, and 2026-11-25 already holds two Explainer drafts.
// Today's later Explainer is stranded; the only open day in the look-back
// is 2026-11-24, so it goes there, never back onto today.
func TestPlacement_TodaysStrandedExplainerGoesToAnOpenGapDayNotToday(t *testing.T) {
	dir := t.TempDir()
	piece(t, dir, "briefs/lfs.md", "2026-11-26T07:10:00+05:30", true)
	piece(t, dir, "briefs/vllm.md", "2026-11-26T07:20:00+05:30", true)
	piece(t, dir, "explainers/apis-networking/rpki.md", "2026-11-26T07:30:00+05:30", true)
	piece(t, dir, "explainers/distributed-systems/skew.md", "2026-11-26T07:40:00+05:30", true)
	piece(t, dir, "explainers/apis-networking/y1.md", "2026-11-25T07:00:00+05:30", true)
	piece(t, dir, "explainers/apis-networking/y2.md", "2026-11-25T08:00:00+05:30", true)
	piece(t, dir, "explainers/apis-networking/d23a.md", "2026-11-23T08:00:00+05:30", false)
	piece(t, dir, "briefs/d23b.md", "2026-11-23T09:00:00+05:30", false)
	now := clock("2026-11-26T09:00:00+05:30")

	place, err := release.NewPlacement(dir, now, 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(place.Moves) != 1 || place.Moves[0].Path != "explainers/distributed-systems/skew.md" || place.Moves[0].To != "2026-11-24" {
		t.Errorf("moves = %+v, want skew.md to 2026-11-24", place.Moves)
	}
	if len(place.Waiting) != 0 {
		t.Errorf("waiting = %v, want none", paths(place.Waiting))
	}

	// With 2026-11-24 full too, it waits where it is.
	piece(t, dir, "explainers/apis-networking/d24a.md", "2026-11-24T08:00:00+05:30", false)
	piece(t, dir, "explainers/apis-networking/d24b.md", "2026-11-24T09:00:00+05:30", false)
	place, err = release.NewPlacement(dir, now, 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(place.Moves) != 0 || !reflect.DeepEqual(paths(place.Waiting), []string{"explainers/distributed-systems/skew.md"}) {
		t.Errorf("moves %+v, waiting %v; want no move and skew.md waiting", place.Moves, paths(place.Waiting))
	}
}

// Today's slots for make daily (ADR-0016): the cap less every Explainer
// and Brief already dated today in India, live or draft, and of those
// open slots, whether the Brief's and the Explainer's own are still free.
// A Bulletin takes none. It writes nothing.
func TestToday_CountsLiveAndDraftedPiecesOnTodayByKind(t *testing.T) {
	now := clock("2026-11-26T00:20:00+05:30") // still 25 November in UTC
	for _, tc := range []struct {
		name   string
		pieces map[string]bool // path -> draft, all dated today unless named y-
		want   release.TodaySlots
	}{
		{"empty", nil, release.TodaySlots{Day: "2026-11-26", Open: 2, Briefs: 1, Explainers: 1}},
		{"a live Brief", map[string]bool{"briefs/b.md": false}, release.TodaySlots{Day: "2026-11-26", Open: 1, Briefs: 0, Explainers: 1}},
		{"a drafted Explainer and a Bulletin", map[string]bool{"explainers/apis-networking/e.md": true, "bulletins/u.md": true},
			release.TodaySlots{Day: "2026-11-26", Open: 1, Briefs: 1, Explainers: 0}},
		{"two Explainers", map[string]bool{"explainers/apis-networking/e.md": true, "explainers/apis-networking/f.md": false},
			release.TodaySlots{Day: "2026-11-26", Open: 0, Briefs: 0, Explainers: 0}},
		{"yesterday's only", map[string]bool{"briefs/y-b.md": false, "explainers/apis-networking/y-e.md": true},
			release.TodaySlots{Day: "2026-11-26", Open: 2, Briefs: 1, Explainers: 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			for path, draft := range tc.pieces {
				at := "2026-11-26T00:10:00+05:30"
				if strings.Contains(path, "/y-") {
					at = "2026-11-25T23:50:00+05:30"
				}
				piece(t, dir, path, at, draft)
			}
			before := snapshot(t, dir)
			got, err := release.Today(dir, now)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("Today = %+v, want %+v", got, tc.want)
			}
			if after := snapshot(t, dir); !reflect.DeepEqual(after, before) {
				t.Error("Today changed the content tree")
			}
		})
	}
}

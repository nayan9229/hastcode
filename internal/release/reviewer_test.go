package release_test

import (
	"os"
	"strings"
	"testing"

	"hastcode.com/site/internal/release"
)

// The Reviewer record (ADR-0021): a Release names the Reviewer who verified
// the Pieces it releases and writes them beside verified:, the only writer
// of that line. The Reviewers here are fixtures; site.yaml ships none.

var (
	pat  = release.Reviewer{ID: "pat-example", Name: "Pat Example"}
	sam  = release.Reviewer{ID: "sam-fixture", Name: "Sam Fixture"}
	both = []release.Reviewer{pat, sam}
)

func TestRelease_AReviewerIsWrittenBesideVerifiedOnEveryPieceItReleases(t *testing.T) {
	dir := t.TempDir()
	e := piece(t, dir, "explainers/distributed-systems/a.md", "2026-11-13T09:17:00Z", true)
	b := piece(t, dir, "briefs/b.md", "2026-11-15T06:00:00+05:30", true)
	u := bulletin(t, dir, "bulletins/c.md", "2026-11-15T07:00:00+05:30", "2026-11-15T06:00:00+05:30")

	plan, err := release.NewPlan(dir, nil, clock("2026-11-15T20:00:00Z"), release.BulletinsOn)
	if err != nil {
		t.Fatal(err)
	}
	plan.Reviewer = &sam
	if err := plan.Apply(); err != nil {
		t.Fatal(err)
	}

	for file, verified := range map[string]string{e: "2026-11-15", b: "2026-11-16", u: "2026-11-16"} {
		got, _ := os.ReadFile(file)
		if want := "verified: " + verified + "\nreviewer: sam-fixture\n"; !strings.Contains(string(got), want) {
			t.Errorf("released %s lacks %q:\n%s", file, want, got)
		}
	}
}

func TestRelease_ADraftAlreadyCarryingAReviewerGetsExactlyTheReleasesOne(t *testing.T) {
	dir := t.TempDir()
	path := piece(t, dir, "briefs/b.md", "2026-11-15T06:00:00+05:30", true)
	data, _ := os.ReadFile(path)
	if err := os.WriteFile(path, []byte(strings.Replace(string(data), "draft: true\n", "draft: true\nreviewer: pat-example\n", 1)), 0o644); err != nil {
		t.Fatal(err)
	}

	plan, err := release.NewPlan(dir, nil, clock("2026-11-15T10:00:00Z"), release.BulletinsOff)
	if err != nil {
		t.Fatal(err)
	}
	plan.Reviewer = &sam
	if err := plan.Apply(); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(path)
	if n := strings.Count(string(got), "reviewer:"); n != 1 || !strings.Contains(string(got), "reviewer: sam-fixture\n") {
		t.Errorf("released file has %d reviewer lines, want one naming sam-fixture:\n%s", n, got)
	}
}

func TestRelease_WithoutAReviewerWritesNoReviewerLine(t *testing.T) {
	dir := t.TempDir()
	path := piece(t, dir, "briefs/b.md", "2026-11-15T06:00:00+05:30", true)

	plan, err := release.NewPlan(dir, nil, clock("2026-11-15T10:00:00Z"), release.BulletinsOff)
	if err != nil {
		t.Fatal(err)
	}
	if err := plan.Apply(); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(path); strings.Contains(string(got), "reviewer") {
		t.Errorf("a Release without a Reviewer wrote one:\n%s", got)
	}
}

func TestChooseReviewer(t *testing.T) {
	for _, c := range []struct {
		name       string
		id         string
		configured []release.Reviewer
		want       *release.Reviewer
		err        string // a word the refusal must contain; "" for none
	}{
		{name: "none configured, none given: as before the Reviewer record", id: "", configured: nil, want: nil},
		{name: "a configured Reviewer", id: "sam-fixture", configured: both, want: &sam},
		{name: "configured, none given", id: "", configured: both, err: "pat-example, sam-fixture"},
		{name: "unknown", id: "kim", configured: both, err: "kim"},
		{name: "given while none is configured", id: "pat-example", configured: nil, err: "no Reviewers"},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := release.ChooseReviewer(c.id, c.configured)
			if c.err != "" {
				if err == nil || !strings.Contains(err.Error(), c.err) {
					t.Fatalf("ChooseReviewer(%q) error = %v, want one naming %q", c.id, err, c.err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if (got == nil) != (c.want == nil) || (got != nil && *got != *c.want) {
				t.Errorf("ChooseReviewer(%q) = %v, want %v", c.id, got, c.want)
			}
		})
	}
}

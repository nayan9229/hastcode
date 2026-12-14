package intake_test

import (
	"path/filepath"
	"testing"

	"hastcode.com/site/internal/intake"
)

// A skeleton carries its area's House Byline in author (ADR-0019, spec
// "make lead"), from the repository's own site.yaml: the Author never
// picks one by hand. The expected slugs are ADR-0019's.

// withSiteVerticals gives in every Vertical in the repository's site.yaml,
// so a pick may name any of them.
func withSiteVerticals(t *testing.T, in *intake.Intake) {
	t.Helper()
	vs, err := intake.LoadVerticals(filepath.Join("..", "..", "site.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	in.Verticals = vs
}

func TestPick_AnExplainerSkeletonCarriesItsVerticalsByline(t *testing.T) {
	for i, c := range []struct{ vertical, byline string }{
		{"distributed-systems", "idris-calloway"},
		{"databases-storage", "noor-halvorsen"},
		{"apis-networking", "callum-rook"},
		{"infrastructure-cloud", "kofi-lindqvist"},
		{"ai-ml-systems", "priya-castellan"},
		{"languages-runtimes", "lennart-ise"},
	} {
		kind := []string{"concept", "case-study"}[i%2]
		t.Run(c.vertical+"/"+kind, func(t *testing.T) {
			in := newPickIntake(t)
			withSiteVerticals(t, in)

			s := readSkeleton(t, in, mustPick(t, in, regionOutage, intake.PickOptions{Kind: kind, Vertical: c.vertical}))

			if got := s.Frontmatter["author"]; got != c.byline {
				t.Errorf("a %s in %s has author %#v, want its Vertical's byline %q", kind, c.vertical, got, c.byline)
			}
		})
	}
}

// Mira Vance covers every Comparison, whatever its Vertical (ADR-0019,
// amended 2026-12-07).
func TestPick_AComparisonSkeletonCarriesTheComparisonsByline(t *testing.T) {
	for _, vertical := range []string{"apis-networking", "languages-runtimes"} {
		t.Run(vertical, func(t *testing.T) {
			in := newPickIntake(t)
			withSiteVerticals(t, in)

			s := readSkeleton(t, in, mustPick(t, in, regionOutage, intake.PickOptions{Kind: "comparison", Vertical: vertical}))

			if got := s.Frontmatter["author"]; got != "mira-vance" {
				t.Errorf("a comparison in %s has author %#v, want the Comparisons byline mira-vance", vertical, got)
			}
		})
	}
}

func TestPick_RefusesAVerticalSiteYAMLGivesNoByline(t *testing.T) {
	in := newPickIntake(t)
	delete(in.Bylines.Verticals, "distributed-systems")

	requireRefused(t, in, regionOutage, intake.PickOptions{}, "site.yaml bylines names no House Byline for Vertical distributed-systems")
}

func TestPick_ABriefSkeletonCarriesTheBriefsByline(t *testing.T) {
	in := newPickIntake(t)
	withExplainer(t, in, "databases-storage", "write-ahead-logging")

	s := readSkeleton(t, in, mustPick(t, in, walLead, intake.PickOptions{Kind: "brief", Explainers: []string{"write-ahead-logging"}}))

	if got := s.Frontmatter["author"]; got != "selin-ardent" {
		t.Errorf("a Brief has author %#v, want the Briefs byline selin-ardent", got)
	}
}

// A Bulletin skeleton carries its beat's House Byline (ADR-0021), from the
// repository's own site.yaml, on every one of the five beats.
func TestPick_ABulletinSkeletonCarriesItsBeatsByline(t *testing.T) {
	for _, c := range []struct{ beat, byline string }{
		{"security", "nadia-okafor"},
		{"cloud-and-developer-tools", "tomas-eklund"},
		{"os-browsers-and-runtimes", "kenji-hallberg"},
		{"ai-platforms", "anjali-subramanian"},
		{"standards-and-protocols", "devon-gallagher"},
	} {
		t.Run(c.beat, func(t *testing.T) {
			in := newPickIntake(t)

			s := readSkeleton(t, in, mustPick(t, in, advisoryLead, intake.PickOptions{Beat: c.beat}))

			if got := s.Frontmatter["author"]; got != c.byline {
				t.Errorf("a Bulletin on the %s beat has author %#v, want its byline %q", c.beat, got, c.byline)
			}
		})
	}
}

// No Bulletin is credited to the Publisher any more: make lead refuses a
// beat site.yaml gives no byline, as it refuses such a Vertical.
func TestPick_RefusesABeatSiteYAMLGivesNoByline(t *testing.T) {
	in := newPickIntake(t)
	delete(in.Bylines.Bulletins, "ai-platforms")

	requireRefused(t, in, advisoryLead, intake.PickOptions{Beat: "ai-platforms"}, "site.yaml bylines names no House Byline for beat ai-platforms")
}

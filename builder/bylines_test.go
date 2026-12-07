package builder_test

import (
	"path/filepath"
	"testing"

	"hastcode.com/site/builder"
	"hastcode.com/site/internal/buildtest"
	"hastcode.com/site/internal/content"
)

// The area → House Byline mapping (ADR-0019) is site.yaml's bylines, the
// one place make lead and the build read it from. The expected slugs are
// ADR-0019's.

func siteConfig(t *testing.T) builder.Config {
	t.Helper()
	cfg, err := builder.LoadConfig(filepath.Join(buildtest.RepoRoot(), "site.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

func TestBylines_SiteYAMLCreditsEveryVerticalAndBriefsTheirByline(t *testing.T) {
	cfg := siteConfig(t)
	want := map[string]string{
		"distributed-systems":  "idris-calloway",
		"databases-storage":    "noor-halvorsen",
		"apis-networking":      "callum-rook",
		"infrastructure-cloud": "kofi-lindqvist",
		"ai-ml-systems":        "priya-castellan",
		"languages-runtimes":   "lennart-ise",
	}
	if len(cfg.Verticals) != len(want) {
		t.Fatalf("site.yaml has %d Verticals, this test knows %d", len(cfg.Verticals), len(want))
	}
	for _, v := range cfg.Verticals {
		for _, kind := range []content.Kind{content.CaseStudy, content.Concept} {
			if got := cfg.Bylines.For(string(kind), v.Slug); got != want[v.Slug] {
				t.Errorf("a %s in %s is credited to %q, want %q", kind, v.Slug, got, want[v.Slug])
			}
		}
	}
	if got := cfg.Bylines.For(builder.BriefKind, ""); got != "selin-ardent" {
		t.Errorf("Briefs are credited to %q, want selin-ardent", got)
	}
}

// A Bulletin is credited to the Publisher (ADR-0015), so no area byline,
// whatever its Vertical.
func TestBylines_ABulletinTakesNoByline(t *testing.T) {
	cfg := siteConfig(t)
	for _, v := range append(cfg.Verticals, builder.Vertical{}) {
		if got := cfg.Bylines.For(builder.BulletinKind, v.Slug); got != "" {
			t.Errorf("a Bulletin in %q is credited to %q, want no byline", v.Slug, got)
		}
	}
}

func TestBylines_ARepoProfileTakesTheRepoProfilesBylineWhateverItsVertical(t *testing.T) {
	cfg := siteConfig(t)
	for _, v := range cfg.Verticals {
		if got := cfg.Bylines.For(string(content.RepoProfile), v.Slug); got != "elio-brandt" {
			t.Errorf("a Repo Profile in %s is credited to %q, want the Repo Profiles byline elio-brandt", v.Slug, got)
		}
	}
}

// Mira Vance covers every Comparison, whatever its Vertical (ADR-0019,
// amended 2026-12-07), the way Elio Brandt covers every Repo Profile.
func TestBylines_AComparisonTakesTheComparisonsBylineWhateverItsVertical(t *testing.T) {
	cfg := siteConfig(t)
	for _, v := range cfg.Verticals {
		if got := cfg.Bylines.For(string(content.Comparison), v.Slug); got != "mira-vance" {
			t.Errorf("a Comparison in %s is credited to %q, want the Comparisons byline mira-vance", v.Slug, got)
		}
	}
}

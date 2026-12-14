package builder_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"hastcode.com/site/builder"
	"hastcode.com/site/internal/buildtest"
)

// From the switch-over day (site.yaml bylines.switch_over_day, ADR-0019),
// an Explainer or Brief carries its area's House Byline (rule
// byline-area). Pieces published before it keep theirs.

const iggyFile = "explainers/distributed-systems/apache-iggy.md"

// bylinesConfig is the test site with ADR-0019's mapping and a
// switch-over day of 8 December 2026.
func bylinesConfig() builder.Config {
	cfg := buildtest.Config()
	cfg.Bylines = builder.Bylines{
		SwitchOverDay: time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC),
		Verticals: map[string]string{
			"distributed-systems":  "idris-calloway",
			"databases-storage":    "noor-halvorsen",
			"apis-networking":      "callum-rook",
			"infrastructure-cloud": "kofi-lindqvist",
			"ai-ml-systems":        "priya-castellan",
			"languages-runtimes":   "lennart-ise",
		},
		Briefs:       "selin-ardent",
		RepoProfiles: "elio-brandt",
	}
	return cfg
}

func TestBylineArea_APieceOnOrAfterTheDayWithAnotherBylineIsABuildError(t *testing.T) {
	raft := buildtest.ValidExplainer()
	// 8 December in its own offset, though still 7 December in UTC.
	raft.Published = "2026-12-08T00:30:00+05:30"
	brief := buildtest.ValidBrief()
	brief.Published = "2026-12-09T08:15:00-04:00"
	profile := buildtest.ValidRepoProfile()
	profile.Published = "2026-12-08T09:00:00Z"
	profile.Author = "idris-calloway"
	tree := withRepoBylines(t, buildtest.ValidTree().WithExplainer(raft).WithBrief(brief).WithRepoProfile(profile))

	_, res := buildtest.Build(t, bylinesConfig(), tree)

	for file, want := range map[string][]string{
		raftFile:  {`"ada"`, "idris-calloway"},
		briefFile: {`"ada"`, "selin-ardent"},
		iggyFile:  {`"idris-calloway"`, "elio-brandt"},
	} {
		for _, w := range want {
			buildtest.RequireErrorRule(t, res, file, "byline-area", w)
		}
	}
}

// A Piece before the day keeps any valid byline; one on or after it with
// its area's byline passes; a Bulletin has no byline to check.
func TestBylineArea_APieceBeforeTheDayOrWithItsAreasBylinePasses(t *testing.T) {
	before := buildtest.ValidExplainer()
	// 7 December in its own offset, though already 8 December in UTC.
	before.Published = "2026-12-07T23:00:00-05:00"
	brief := buildtest.ValidBrief()
	brief.Published = "2026-12-08T08:15:00-04:00"
	brief.Author = "selin-ardent"
	profile := buildtest.ValidRepoProfile()
	profile.Published = "2026-12-08T09:00:00Z"
	profile.Author = "elio-brandt"
	bulletin := buildtest.ValidBulletin()
	bulletin.Published = "2026-12-08T09:30:00+05:30"
	bulletin.LeadPublished = "2026-12-07T17:00:00Z"
	tree := withRepoBylines(t, buildtest.ValidTree().WithExplainer(before).WithBrief(brief).WithRepoProfile(profile).WithBulletin(bulletin))

	_, res := buildtest.Build(t, bylinesConfig(), tree)

	for _, file := range []string{raftFile, briefFile, iggyFile, "bulletins/go-net-http-request-smuggling.md"} {
		buildtest.RequireNoProblemRule(t, res, file, "byline-area")
	}
}

// Every slug site.yaml's bylines names must be a House Byline: an
// organization-kind Author file. A typo or a person fails the build,
// naming the slug.
func TestBylineArea_AMappedBylineThatIsNotAnOrganizationAuthorIsABuildError(t *testing.T) {
	for name, slug := range map[string]string{
		"missing": "idris-caloway",
		"person":  "ada",
	} {
		t.Run(name, func(t *testing.T) {
			cfg := bylinesConfig()
			cfg.Bylines.Verticals["distributed-systems"] = slug
			_, res := buildtest.Build(t, cfg, withRepoBylines(t, buildtest.ValidTree()))
			buildtest.RequireErrorRule(t, res, "", "byline-area", `"`+slug+`"`)
		})
	}
}

// A beat's byline (bylines.bulletins, ADR-0021) is checked like an area's:
// a typo or a person fails the build, naming the slug; a key that is not
// a beat fails it naming the key.
func TestBylineArea_ABulletinBeatMappedToNoHouseBylineIsABuildError(t *testing.T) {
	for name, tc := range map[string]struct{ beat, slug, want string }{
		"missing":      {"security", "nadia-okafr", `"nadia-okafr", which is not a House Byline`},
		"person":       {"security", "ada", `"ada", which is not a House Byline`},
		"unknown beat": {"securty", "idris-calloway", `bylines.bulletins names "securty", which is not a Bulletin beat`},
	} {
		t.Run(name, func(t *testing.T) {
			cfg := bylinesConfig()
			cfg.Bylines.Bulletins = map[string]string{tc.beat: tc.slug}
			_, res := buildtest.Build(t, cfg, withRepoBylines(t, buildtest.ValidTree()))
			buildtest.RequireErrorRule(t, res, "", "byline-area", tc.want)
		})
	}
}

// Mira Vance's profile says which Pieces it covers, with the day from
// site.yaml, the same setting the rule reads.
func TestBylineArea_MiraVancesProfileSaysItCoversPiecesBeforeTheSwitchOverDay(t *testing.T) {
	mira, err := os.ReadFile(filepath.Join(buildtest.RepoRoot(), "content", "authors", "mira-vance.md"))
	if err != nil {
		t.Fatal(err)
	}
	cfg := buildtest.Config()
	cfg.Bylines = siteConfig(t).Bylines
	tree := withRepoBylines(t, buildtest.ValidTree()).With("authors/mira-vance.md", mira)

	out := buildtest.MustBuild(t, cfg, tree)

	text := strings.Join(strings.Fields(buildtest.Page(t, out, "/authors/mira-vance/").Find("main .h-card").Text()), " ")
	if want := "Pieces published before 8 December 2026"; !strings.Contains(text, want) {
		t.Errorf("Mira Vance's profile = %q, want it to say %q", text, want)
	}
}

// A Piece whose Vertical site.yaml maps to no byline cannot be fixed in
// the Piece: the message names site.yaml's bylines.verticals, not an
// empty `author:`.
func TestBylineArea_APieceInAVerticalWithNoBylineNamesTheSiteYAMLFix(t *testing.T) {
	cfg := bylinesConfig()
	delete(cfg.Bylines.Verticals, "distributed-systems")
	raft := buildtest.ValidExplainer()
	raft.Published = "2026-12-08T09:00:00Z"

	_, res := buildtest.Build(t, cfg, withRepoBylines(t, buildtest.ValidTree().WithExplainer(raft)))

	buildtest.RequireErrorRule(t, res, raftFile, "byline-area", "add distributed-systems under bylines.verticals in site.yaml")
	for _, p := range res.Errors {
		if p.File == raftFile && strings.Contains(p.Message, "set `author: `") {
			t.Errorf("error %q tells the Author to set an empty author", p.Message)
		}
	}
}

// Every key under site.yaml's bylines.verticals is a known Vertical, and
// every known Vertical has a byline: a typo or a missing line fails the
// build, naming the key or the Vertical.
func TestBylineArea_AnUnknownVerticalKeyOrAVerticalWithNoBylineIsABuildError(t *testing.T) {
	t.Run("unknown key", func(t *testing.T) {
		cfg := bylinesConfig()
		cfg.Bylines.Verticals["distributed-sytems"] = "idris-calloway"
		_, res := buildtest.Build(t, cfg, withRepoBylines(t, buildtest.ValidTree()))
		buildtest.RequireErrorRule(t, res, "", "byline-area", `bylines.verticals names "distributed-sytems", which is not a Vertical`)
	})
	t.Run("no byline", func(t *testing.T) {
		cfg := bylinesConfig()
		delete(cfg.Bylines.Verticals, "databases-storage")
		_, res := buildtest.Build(t, cfg, withRepoBylines(t, buildtest.ValidTree()))
		buildtest.RequireErrorRule(t, res, "", "byline-area", "Vertical databases-storage has no House Byline: add databases-storage under bylines.verticals in site.yaml")
	})
}

// A bad slug named in several areas is one mistake, reported once.
func TestBylineArea_ABadSlugNamedInSeveralAreasIsReportedOnce(t *testing.T) {
	cfg := bylinesConfig()
	cfg.Bylines.Verticals["distributed-systems"] = "ada"
	cfg.Bylines.Briefs = "ada"
	cfg.Bylines.RepoProfiles = "ada"

	_, res := buildtest.Build(t, cfg, withRepoBylines(t, buildtest.ValidTree()))

	n := 0
	for _, p := range res.Errors {
		if p.File == "" && p.Rule == "byline-area" && strings.Contains(p.Message, `"ada"`) {
			n++
		}
	}
	if n != 1 {
		t.Errorf("found %d byline-area errors for \"ada\", want 1:\n%s", n, res)
	}
}

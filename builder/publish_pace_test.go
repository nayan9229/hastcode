package builder_test

import (
	"fmt"
	"testing"
	"time"

	"hastcode.com/site/builder"
	"hastcode.com/site/internal/buildtest"
)

// pacedExplainer is a verified, non-draft Explainer published at the given
// time, with a slug of its own.
func pacedExplainer(n int, published string) buildtest.Explainer {
	e := newExplainer()
	e.Slug = fmt.Sprintf("raft-log-compaction-%d", n)
	e.Title = fmt.Sprintf("How Raft compacts its log, part %d", n)
	e.Published, e.Reviewed = published, published
	e.Verified = published[:10]
	return e
}

func pacedTree(published ...string) buildtest.Tree {
	tree := buildtest.ValidTree()
	for i, p := range published {
		tree = tree.WithExplainer(pacedExplainer(i, p))
	}
	return tree
}

func TestPublishPace_ThreeOnOneDayFailsProductionNamingTheDay(t *testing.T) {
	tree := pacedTree("2026-10-31T08:00:00Z", "2026-10-31T12:00:00Z", "2026-10-31T20:00:00Z")

	_, res := buildtest.Build(t, verifiedConfig(), tree)

	buildtest.RequireErrorRule(t, res, "", "publish-pace", "2026-10-31")
	buildtest.RequireErrorRule(t, res, "", "publish-pace", "raft-log-compaction-2.md")
}

func TestPublishPace_TwoADayPasses(t *testing.T) {
	tree := pacedTree("2026-10-31T08:00:00Z", "2026-10-31T20:00:00Z", "2026-11-01T08:00:00Z", "2026-11-01T09:00:00Z")

	buildtest.MustBuild(t, verifiedConfig(), tree)
}

// The cap starts on 2026-10-30: Pieces published before it stay.
func TestPublishPace_DaysBeforeTheCapAreExempt(t *testing.T) {
	tree := pacedTree("2026-10-28T08:00:00Z", "2026-10-28T09:00:00Z", "2026-10-28T10:00:00Z")

	buildtest.MustBuild(t, verifiedConfig(), tree)
}

func TestPublishPace_DraftsDoNotCount(t *testing.T) {
	tree := buildtest.ValidTree()
	for i := 0; i < 4; i++ {
		e := pacedExplainer(i, "2026-10-31T08:00:00Z")
		e.Draft = i >= 2
		tree = tree.WithExplainer(e)
	}

	buildtest.MustBuild(t, verifiedConfig(), tree)
}

// Briefs count toward the same cap as Explainers.
func TestPublishPace_BriefsCountToo(t *testing.T) {
	b := buildtest.ValidBrief()
	b.Published = "2026-10-31T10:00:00Z"
	b.Verified = "2026-10-31"
	tree := pacedTree("2026-10-31T08:00:00Z", "2026-10-31T20:00:00Z").WithBrief(b)

	_, res := buildtest.Build(t, verifiedConfig(), tree)

	buildtest.RequireErrorRule(t, res, "", "publish-pace", "3 Pieces are published on 2026-10-31")
}

// indiaDayConfig is verifiedConfig with the build clock after the
// 2026-11-24 make daily run, so its verified days are not in the future.
func indiaDayConfig() builder.Config {
	cfg := verifiedConfig()
	cfg.Now = time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)
	return cfg
}

// Drafts are dated in India time: 00:24 on 24 November in +05:30 is
// still 23 November in UTC, and it counts against 24 November, its own
// Publication Day.
func TestPublishPace_APlus0530PieceCountsAgainstItsIndiaDay(t *testing.T) {
	const afterMidnightInIndia = "2026-11-24T00:24:04+05:30"

	t.Run("not against the UTC day before", func(t *testing.T) {
		tree := pacedTree("2026-11-23T08:00:00Z", "2026-11-23T12:00:00Z", afterMidnightInIndia)

		buildtest.MustBuild(t, indiaDayConfig(), tree)
	})
	t.Run("against the India day", func(t *testing.T) {
		tree := pacedTree("2026-11-24T08:00:00Z", "2026-11-24T12:00:00Z", afterMidnightInIndia)

		_, res := buildtest.Build(t, indiaDayConfig(), tree)

		buildtest.RequireErrorRule(t, res, "", "publish-pace", "3 Pieces are published on 2026-11-24")
		buildtest.RequireErrorRule(t, res, "", "publish-pace", "raft-log-compaction-2.md")
	})
}

func TestPublishPace_PreviewOnlyWarns(t *testing.T) {
	cfg := verifiedConfig()
	cfg.Mode = builder.Preview
	tree := pacedTree("2026-10-31T08:00:00Z", "2026-10-31T12:00:00Z", "2026-10-31T20:00:00Z")

	_, res := buildtest.Build(t, cfg, tree)

	if len(res.Errors) != 0 {
		t.Fatalf("preview build errors: %v", res.Errors)
	}
	buildtest.RequireWarningRule(t, res, "", "publish-pace", "2026-10-31")
}

package builder_test

import (
	"fmt"
	"strings"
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

// Briefs leave the cap (ADR-0023): a Brief beside two Explainers passes,
// and a third Explainer still fails.
func TestPublishPace_IgnoresBriefsAndCapsExplainersAtTwo(t *testing.T) {
	b := buildtest.ValidBrief()
	b.Published = "2026-10-31T10:00:00Z"
	b.Verified = "2026-10-31"

	t.Run("a Brief beside two Explainers passes", func(t *testing.T) {
		tree := pacedTree("2026-10-31T08:00:00Z", "2026-10-31T20:00:00Z").WithBrief(b)

		_, res := buildtest.Build(t, verifiedConfig(), tree)

		buildtest.RequireNoProblemRule(t, res, "", "publish-pace")
	})
	t.Run("a third Explainer fails", func(t *testing.T) {
		tree := pacedTree("2026-10-31T08:00:00Z", "2026-10-31T12:00:00Z", "2026-10-31T20:00:00Z").WithBrief(b)

		_, res := buildtest.Build(t, verifiedConfig(), tree)

		buildtest.RequireErrorRule(t, res, "", "publish-pace", "3 Explainers are published on 2026-10-31")
		for _, p := range res.Errors {
			if p.Rule == "publish-pace" && strings.Contains(p.Message, "briefs/") {
				t.Errorf("a publish-pace error counts the Brief: %s", p.Message)
			}
		}
	})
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

		buildtest.RequireErrorRule(t, res, "", "publish-pace", "3 Explainers are published on 2026-11-24")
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

// Bulletins have their own cap (ADR-0015): at most one a Publication Day,
// on top of the two Explainers.

// pacedBulletin is a verified, non-draft Bulletin published at the given
// time, with a slug and title of its own.
func pacedBulletin(n int, published string) buildtest.Bulletin {
	b := buildtest.ValidBulletin()
	b.Slug = fmt.Sprintf("go-net-http-request-smuggling-%d", n)
	b.Title = fmt.Sprintf("Go 1.27.%d fixes request smuggling in net/http", n+3)
	b.Published = published
	b.Verified = published[:10]
	b.Draft = false
	return b
}

// bulletinPaceConfig is indiaDayConfig with Bulletins switched on, so the
// pace rule is the only gate a live Bulletin meets.
func bulletinPaceConfig() builder.Config {
	cfg := indiaDayConfig()
	cfg.BulletinsEnabled = true
	return cfg
}

func TestPublishPace_ASecondBulletinOnADayFailsProductionNamingBoth(t *testing.T) {
	tree := buildtest.ValidTree().
		WithBulletin(pacedBulletin(0, "2026-11-24T09:30:00+05:30")).
		WithBulletin(pacedBulletin(1, "2026-11-24T18:00:00+05:30"))

	_, res := buildtest.Build(t, bulletinPaceConfig(), tree)

	buildtest.RequireErrorRule(t, res, "", "publish-pace", "2 Bulletins are published on 2026-11-24, over the cap of 1 a day")
	buildtest.RequireErrorRule(t, res, "", "publish-pace", "bulletins/go-net-http-request-smuggling-0.md, bulletins/go-net-http-request-smuggling-1.md")
	// A Bulletin is never re-dated (ADR-0015), so the advice is to release
	// one and keep the rest as drafts, never to move them to later days.
	buildtest.RequireErrorRule(t, res, "", "publish-pace", "release one and keep the rest as drafts")
	for _, p := range res.Errors {
		if p.Rule == "publish-pace" && strings.Contains(p.Message, "later") {
			t.Errorf("the Bulletin publish-pace error suggests moving Bulletins to later days: %s", p.Message)
		}
	}
}

func TestPublishPace_TwoExplainersABriefAndOneBulletinPass(t *testing.T) {
	brief := buildtest.ValidBrief()
	brief.Published = "2026-11-24T12:00:00+05:30"
	brief.Verified = "2026-11-24"
	tree := pacedTree("2026-11-24T08:00:00+05:30").
		WithBrief(brief).
		WithBulletin(pacedBulletin(0, "2026-11-24T09:30:00+05:30"))

	_, res := buildtest.Build(t, bulletinPaceConfig(), tree)

	if len(res.Errors) != 0 {
		t.Fatalf("two Explainers, a Brief and one Bulletin on a day must pass:\n%s", res)
	}
	buildtest.RequireNoProblemRule(t, res, "", "publish-pace")
}

func TestPublishPace_ASecondBulletinOnlyWarnsInPreview(t *testing.T) {
	cfg := bulletinPaceConfig()
	cfg.Mode = builder.Preview
	tree := buildtest.ValidTree().
		WithBulletin(pacedBulletin(0, "2026-11-24T09:30:00+05:30")).
		WithBulletin(pacedBulletin(1, "2026-11-24T18:00:00+05:30"))

	_, res := buildtest.Build(t, cfg, tree)

	if len(res.Errors) != 0 {
		t.Fatalf("preview build errors: %v", res.Errors)
	}
	buildtest.RequireWarningRule(t, res, "", "publish-pace", "2 Bulletins are published on 2026-11-24")
}

// A Bulletin never fills (or frees) an Explainer slot: three Explainers
// beside a Bulletin are still three over a cap of two, and the Bulletin is
// not among the files named.
func TestPublishPace_ABulletinDoesNotCountTowardTheTwo(t *testing.T) {
	tree := pacedTree("2026-11-24T08:00:00+05:30", "2026-11-24T12:00:00+05:30", "2026-11-24T20:00:00+05:30").
		WithBulletin(pacedBulletin(0, "2026-11-24T09:30:00+05:30"))

	_, res := buildtest.Build(t, bulletinPaceConfig(), tree)

	buildtest.RequireErrorRule(t, res, "", "publish-pace", "3 Explainers are published on 2026-11-24, over the cap of 2 a day")
	for _, p := range res.Errors {
		if p.Rule == "publish-pace" && strings.Contains(p.Message, "bulletins/") {
			t.Errorf("a publish-pace error counts the Bulletin: %s", p.Message)
		}
	}
}

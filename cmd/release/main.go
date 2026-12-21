// Command release is the Author's release step (ADR-0012), run by
// scripts/release.sh (make release): flags and exit codes only; the work is
// internal/release.
//
//	release -content content                 # release every draft, moving held ones to open days first
//	release -content content -files "a b"    # only these (repo-relative or absolute)
//	release -content content -dry            # print the plan, write nothing
//	release -content content -gaps -lookback 3   # Gap Days before today in India, one "day slots" line each, for make daily
//	release -content content -redate 2026-11-13 -files path   # move a draft Explainer to a Gap Day
//	release -content content -bulletin-allowance # today's Bulletin allowance in India, one line "0" or "1", for make daily
//	release -content content -today              # today's slots in India, one line "day open briefs explainers", for make daily
//	release -content content -place -lookback 3  # move held Explainer drafts to an open day, for make daily (-dry: print only)
//
// A release and -bulletin-allowance read site.yaml's bulletins_enabled
// (-site): while it is false no Bulletin is released (a release of every
// draft leaves them as drafts and says so on stderr; one named in -files
// is refused) and the allowance is 0.
//
// A release records the Reviewer who verified its drafts (ADR-0021):
// -reviewer is an id from site.yaml's reviewers, written as reviewer:
// beside each Piece's verified:. While site.yaml lists no Reviewers a
// release takes none, as before; once one is listed, a release without
// -reviewer, or with one not listed, is refused with the usage (exit 2)
// before any file changes.
//
// A release prints one line per Piece, tab-separated: "release" (dry) or
// "released", the content-relative path, the Publication Day, the verified
// day it gets, the title, and, with a Reviewer, their name (the release
// commit names them). A release of every draft first moves each draft its
// day has no slot for to an open day (ADR-0023): an Explainer back to
// 2026-10-30, a Bulletin inside its Lead's 72 hours. It prints one
// tab-separated line per move before the release lines: "moved" ("move"
// with -dry), path, from day, to day. It then takes what fits each day's
// caps (Briefs are not capped) and prints one stderr line per draft it
// still holds, saying what to do; with -files nothing moves and a day
// over a cap is refused.
// -bulletin-allowance prints only the number on stdout and, when it is 0,
// the reason on stderr; it never writes a file. -today prints today's day,
// its open Explainer-and-Brief slots, and how many of those are still the
// Brief's and the Explainer's own; it never writes. -place prints one
// tab-separated line per stranded Explainer draft (one a release of every
// draft would hold): "moved" ("move" with -dry), path, from day, to day;
// or "waiting", path, day, when no day inside -lookback or today is open.
// Exit codes: 0 done; 1 the plan was refused or a file could not be read
// or written (reason on stderr); 2 bad flags.
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"hastcode.com/site/builder"
	"hastcode.com/site/internal/content"
	"hastcode.com/site/internal/release"
)

func main() {
	contentDir := flag.String("content", "content", "content directory")
	site := flag.String("site", "site.yaml", "site config, for bulletins_enabled")
	files := flag.String("files", "", "drafts to release, space- or comma-separated; empty = every draft")
	dry := flag.Bool("dry", false, "print the plan and write nothing")
	gaps := flag.Bool("gaps", false, "print the Gap Days inside -lookback, one \"day slots\" line each, and exit")
	lookBack := flag.Int("lookback", 3, "days before today to check for Gap Days")
	redate := flag.String("redate", "", "move the draft Explainer in -files to this Publication Day (YYYY-MM-DD) and exit")
	todayFlag := flag.Bool("today", false, "print today's Explainer-and-Brief slots in India, one line \"day open briefs explainers\", for make daily, and exit")
	place := flag.Bool("place", false, "move each stranded Explainer draft (held for its day's cap) to an open day inside -lookback, else today, and exit; with -dry print only")
	allowance := flag.Bool("bulletin-allowance", false, "print how many Bulletins make daily may draft today (0 or 1), write nothing, and exit")
	nowFlag := flag.String("now", "", "the clock, RFC 3339 (default: now), read in India time")
	reviewerID := flag.String("reviewer", "", "the id, in site.yaml's reviewers, of the Reviewer who verified the drafts released; required once one is configured")
	flag.Parse()

	// The clock is read in India time (content.India), the one make lead
	// dates drafts in, so -gaps and -bulletin-allowance read today as the
	// same India day a skeleton carries. verified and reviewed are written
	// in each Piece's own offset regardless.
	now := time.Now().In(content.India)
	if *nowFlag != "" {
		t, err := time.Parse(time.RFC3339, *nowFlag)
		if err != nil {
			fmt.Fprintf(os.Stderr, "release: -now %q is not RFC 3339\n", *nowFlag)
			os.Exit(2)
		}
		now = t.In(content.India)
	}
	if *gaps {
		g, err := release.GapDays(*contentDir, now, *lookBack)
		if err != nil {
			fail(err)
		}
		for _, gap := range g {
			fmt.Printf("%s %d\n", gap.Day, gap.Slots)
		}
		return
	}
	if *todayFlag {
		t, err := release.Today(*contentDir, now)
		if err != nil {
			fail(err)
		}
		fmt.Printf("%s %d %d %d\n", t.Day, t.Open, t.Briefs, t.Explainers)
		return
	}
	if *place {
		pl, err := release.NewPlacement(*contentDir, now, *lookBack)
		if err != nil {
			fail(err)
		}
		verb := "moved"
		if *dry {
			verb = "move"
		} else if err := pl.Apply(); err != nil {
			fail(err)
		}
		for _, m := range pl.Moves {
			fmt.Printf("%s\t%s\t%s\t%s\n", verb, m.Path, m.Day(), m.To)
		}
		for _, p := range pl.Waiting {
			fmt.Printf("waiting\t%s\t%s\n", p.Path, p.Day())
		}
		return
	}
	if *redate != "" {
		files := strings.Fields(strings.ReplaceAll(*files, ",", " "))
		if len(files) != 1 {
			fmt.Fprintln(os.Stderr, "release: -redate takes exactly one -files path")
			os.Exit(2)
		}
		if err := release.Redate(*contentDir, files[0], *redate); err != nil {
			fail(err)
		}
		return
	}
	// The Bulletins switch, read through the builder's own loader so the
	// release and the build read the same site.yaml the same way.
	cfg, err := builder.LoadConfig(*site)
	if err != nil {
		fail(err)
	}
	bulletins := release.Bulletins(cfg.BulletinsEnabled)
	if *allowance {
		n, reason, err := release.BulletinAllowance(*contentDir, now, bulletins)
		if err != nil {
			fail(err)
		}
		fmt.Println(n)
		if reason != "" {
			fmt.Fprintln(os.Stderr, "release: no Bulletin today:", reason)
		}
		return
	}
	reviewer, err := release.ChooseReviewer(*reviewerID, reviewers(cfg))
	if err != nil {
		fmt.Fprintln(os.Stderr, "release:", err)
		flag.Usage()
		os.Exit(2)
	}
	named := strings.Fields(strings.ReplaceAll(*files, ",", " "))
	// A release of every draft first moves each draft its day cannot take
	// to an open day (ADR-0023); -files releases exactly what it names.
	moves := &release.Placement{}
	if len(named) == 0 {
		if moves, err = release.Rearrange(*contentDir, now, bulletins); err != nil {
			fail(err)
		}
	}
	plan, err := release.NewPlanAfterMoves(*contentDir, named, now, bulletins, moves.Moves)
	if err != nil {
		fail(err)
	}
	plan.Reviewer = reviewer
	if len(plan.Held) > 0 {
		fmt.Fprintf(os.Stderr, "release: left as drafts, because bulletins_enabled is false in %s (ADR-0015): %s\n", *site, release.Paths(plan.Held))
	}
	for _, p := range plan.OverCap {
		fmt.Fprintln(os.Stderr, "release:", release.Hold(p))
	}
	verb, moved := "released", "moved"
	if *dry {
		verb, moved = "release", "move"
	} else {
		// Moves are written only once the plan is accepted, so a refused
		// release leaves every draft where it was.
		if err := moves.Apply(); err != nil {
			fail(err)
		}
		if err := plan.Apply(); err != nil {
			fail(err)
		}
	}
	for _, m := range moves.Moves {
		fmt.Printf("%s\t%s\t%s\t%s\n", moved, m.Path, m.Day(), m.To)
	}
	for _, p := range plan.Releases {
		line := fmt.Sprintf("%s\t%s\t%s\t%s\t%s", verb, p.Path, p.Day(), plan.Verified(p), p.Title)
		if reviewer != nil {
			line += "\t" + reviewer.Name
		}
		fmt.Println(line)
	}
}

// reviewers are site.yaml's Reviewers as the release records them.
func reviewers(cfg builder.Config) []release.Reviewer {
	var out []release.Reviewer
	for _, r := range cfg.Reviewers {
		out = append(out, release.Reviewer{ID: r.ID, Name: r.Name})
	}
	return out
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "release:", err)
	os.Exit(1)
}

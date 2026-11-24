// Command release is the Author's release step (ADR-0012), run by
// scripts/release.sh (make release): flags and exit codes only; the work is
// internal/release.
//
//	release -content content                 # release every draft
//	release -content content -files "a b"    # only these (repo-relative or absolute)
//	release -content content -dry            # print the plan, write nothing
//	release -content content -gaps -lookback 3   # Gap Days before today in India, one "day slots" line each, for make daily
//	release -content content -redate 2026-11-13 -files path   # move a draft Explainer to a Gap Day
//	release -content content -bulletin-allowance # today's Bulletin allowance in India, one line "0" or "1", for make daily
//
// A release and -bulletin-allowance read site.yaml's bulletins_enabled
// (-site): while it is false no Bulletin is released (a release of every
// draft leaves them as drafts and says so on stderr; one named in -files
// is refused) and the allowance is 0.
//
// A release prints one line per Piece, tab-separated: "release" (dry) or
// "released", the content-relative path, the Publication Day, the verified
// day it gets, the title. -bulletin-allowance prints only the number on
// stdout and, when it is 0, the reason on stderr; it never writes a file.
// Exit codes: 0 done; 1 the plan was refused or a file could not be read
// or written (reason on stderr); 2 bad flags.
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"hastcode.com/site/internal/content"
	"hastcode.com/site/internal/release"
)

// india is the offset the clock is read in: the one make lead dates drafts
// in, so -gaps and -bulletin-allowance read today as the same India day a
// skeleton carries. verified and reviewed are written in each Piece's own
// offset regardless.
var india = content.India

func main() {
	content := flag.String("content", "content", "content directory")
	site := flag.String("site", "site.yaml", "site config, for bulletins_enabled")
	files := flag.String("files", "", "drafts to release, space- or comma-separated; empty = every draft")
	dry := flag.Bool("dry", false, "print the plan and write nothing")
	gaps := flag.Bool("gaps", false, "print the Gap Days inside -lookback, one \"day slots\" line each, and exit")
	lookBack := flag.Int("lookback", 3, "days before today to check for Gap Days")
	redate := flag.String("redate", "", "move the draft Explainer in -files to this Publication Day (YYYY-MM-DD) and exit")
	allowance := flag.Bool("bulletin-allowance", false, "print how many Bulletins make daily may draft today (0 or 1), write nothing, and exit")
	nowFlag := flag.String("now", "", "the clock, RFC 3339 (default: now), read in India time")
	flag.Parse()

	now := time.Now().In(india)
	if *nowFlag != "" {
		t, err := time.Parse(time.RFC3339, *nowFlag)
		if err != nil {
			fmt.Fprintf(os.Stderr, "release: -now %q is not RFC 3339\n", *nowFlag)
			os.Exit(2)
		}
		now = t.In(india)
	}
	if *gaps {
		g, err := release.GapDays(*content, now, *lookBack)
		if err != nil {
			fail(err)
		}
		for _, gap := range g {
			fmt.Printf("%s %d\n", gap.Day, gap.Slots)
		}
		return
	}
	if *redate != "" {
		files := strings.Fields(strings.ReplaceAll(*files, ",", " "))
		if len(files) != 1 {
			fmt.Fprintln(os.Stderr, "release: -redate takes exactly one -files path")
			os.Exit(2)
		}
		if err := release.Redate(*content, files[0], *redate); err != nil {
			fail(err)
		}
		return
	}
	bulletins, err := release.ReadSwitch(*site)
	if err != nil {
		fail(err)
	}
	if *allowance {
		n, err := release.BulletinAllowance(*content, now, bulletins)
		if err != nil {
			fail(err)
		}
		fmt.Println(n)
		switch {
		case bulletins == release.BulletinsOff:
			fmt.Fprintf(os.Stderr, "release: no Bulletin today: bulletins_enabled is false in %s\n", *site)
		case n == 0:
			fmt.Fprintf(os.Stderr, "release: no Bulletin today: %s already has one, live or drafted\n", now.Format(time.DateOnly))
		}
		return
	}
	plan, err := release.NewPlan(*content, strings.Fields(strings.ReplaceAll(*files, ",", " ")), now, bulletins)
	if err != nil {
		fail(err)
	}
	if len(plan.Held) > 0 {
		var held []string
		for _, p := range plan.Held {
			held = append(held, p.Path)
		}
		fmt.Fprintf(os.Stderr, "release: left as drafts, because bulletins_enabled is false in %s (ADR-0015): %s\n", *site, strings.Join(held, ", "))
	}
	verb := "released"
	if *dry {
		verb = "release"
	} else if err := plan.Apply(); err != nil {
		fail(err)
	}
	for _, p := range plan.Releases {
		fmt.Printf("%s\t%s\t%s\t%s\t%s\n", verb, p.Path, p.Day(), plan.Verified(p), p.Title)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "release:", err)
	os.Exit(1)
}

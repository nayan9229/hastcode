# 02: Phase 0 minutes log

**What to build:** For 14 days the Author logs how long verification takes, so the Bulletin limit rests on a measured pace (ADR-0015, Phase 0). Every draft in the review queue `make daily` writes carries a "Minutes spent: __" line the Author fills in. A read-only command reads every review queue and prints the minutes per day and the average over the last 14 days, and lists drafts whose line is still blank (never guessed). The runbook explains it in plain steps. Spec: `../spec.md` (stories 48–49, "Phase 0"); research `docs/research/tech-news-section.md` §3.3–§3.4.

**Blocked by:** None (can start immediately)

**Status:** resolved

- [x] Daily review-queue seam test: each drafted Piece (Explainer and Brief) in a fixture run gets one "Minutes spent: __" line, beside its self-edit boxes
- [x] Test: on fixture queues, the command prints minutes per day and the 14-day average; a blank line is reported by file, and a day with blanks says its total is incomplete
- [x] The line never stands in for `verified:` and the queue says so
- [x] Runbook §4 Step 2 says to fill the line, and a short Phase 0 section says how to read the total and when the 14 days end
- [x] README lists the command and the seam
- [x] `make test` passes

## Comments

**2026-11-24, resolved.** Merged as `ebd50d3` ("Merge 02: Phase 0 minutes log"); the work is `38f2652`. Review fix: `d560be9` (the average now divides by the days in the window that had drafts, "minutes a day with drafts", and says "no drafts" when there are none; tests, README, Makefile and runbook match). Checked at `66f6118`: `TestEachDraftGetsOneBlankMinutesLineAfterItsSelfEditBoxes`, `TestOpeningSaysTheMinutesLineNeverStandsInForVerified` and the five `minutes_test.go` tests pass; runbook §4 Step 2 says to fill the line, and "Phase 0: log your minutes for 14 days" says how to read the total and when the 14 days end; README lists `make minutes` and the Daily review-queue seam; `make test` passes. Left over: nothing for an agent. Phase 0 itself, 14 days of filled lines, is the Author's, recorded in ticket 13.

# 10: `make daily` drafts Bulletins

**What to build:** When `bulletins_enabled` is on, `make daily` drafts at most one Bulletin a day: it asks the release command for today's Bulletin allowance (ticket 05) and tells the chooser how many Bulletins it may pick, so while the switch is off it drafts none. The chooser's instructions gain the Bulletin-or-Brief rule (Reader must act → Bulletin; architecture lesson a live Explainer teaches → Brief; one Lead becomes at most one Piece) and the exclusions (deals, layoffs, funding, earnings, gadgets). A Bulletin is drafted and fact-checked with the Bulletin guide, never for a Gap Day, and listed in the review queue like a Brief, with its Source, beat, the 72-hour deadline and the "Minutes spent" line. Spec: `../spec.md` (stories 35–39; "Daily allowance").

**Blocked by:** 02 (Phase 0 minutes log), 05 (Separate daily count and release), 07 (`make lead KIND=bulletin` and the Source Watchlist)

**Status:** resolved

- [x] Daily review-queue seam test: a fixture run with a Bulletin lists it with Source, beat, the 72-hour deadline, the drafter's checks and the "Minutes spent" line
- [x] Release-seam test (or the allowance query's test from 05) covers the value `make daily` reads; a dry run of `make daily` with the switch off prints "Bulletins: 0" and picks none
- [x] The chooser and drafter prompts carry the Bulletin-or-Brief rule and the exclusions; a Bulletin is never assigned to a Gap Day
- [x] `make daily` is never run for real by an agent; any check uses its dry-run mode
- [x] README (daily) and runbook (§4, §5) say when Bulletins are drafted
- [x] `make test` passes

## Comments

**2026-11-24, resolved.** Merged as `817f4da` ("Merge 10: make daily drafts Bulletins"); the work is `f41a61e`. Review fixes: `f924da4` (the Bulletin sits outside `make daily`'s six-draft budget, so it never costs a Gap Day its Explainer; ADR-0015 gained the Consequences line), `3edce18` (the caps, beat list and 72 hours copied in `daily.sh` and `report.py` carry comments pointing at `internal/content/pace.go`). Checked at `66f6118`: `TestBulletinEntryListsSourceBeatDeadlineChecksAndMinutes`, `TestBulletinEntryCarriesTheBriefsShortListWithItsOwnLines`, `TestDryRun_SwitchOffPrintsBulletinsZeroAndPicksNone`, `TestDryRun_SwitchOnPlansOneBulletinAndNeverOnAGapDay`, `TestDryRun_TheChooserSeesEachLeadsBeatAndBulletinWindowAndEveryBulletin` and `TestPiece_ABulletinIsDraftedAndFactCheckedByTheBulletinGuide` pass, with `TestBulletinAllowance` for the value `make daily` reads; `select.md` and `draft.md` carry the Bulletin-or-Brief rule and the exclusions, and `plan.py` never gives a Bulletin a Gap Day; no `make daily` ran on this branch (no `.scratch/daily/` change since it left `main`); README's daily rhythm and runbook §4 and §5 say when Bulletins are drafted; `make test` passes. Left over: nothing.

# 12: Runbook: turning Bulletins on

**What to build:** The Author has one plain, copy-paste place to run Bulletins. The runbook gains a Bulletins section: what a Bulletin is in two lines; the two gates before going live (the lawyer's written answer on IT Rules Part III, covering Briefs and Bulletins; the end of the 14-day Phase 0 log) and where each answer is recorded; how to fill `owner_name` and turn `bulletins_enabled` on; how a Bulletin is drafted, verified and released (and why `make release` may refuse one); and the weekly check (minutes a day from the Phase 0 command, share of Bulletins indexed in Search Console, their Top stories and Discover impressions, ad income per section) with the trigger for asking for two a day (four good weeks after 90 days, research §3.8). ADR-0010 and ADR-0012 get a one-line pointer to ADR-0015. Spec: `../spec.md` (stories 50, 58–59).

**Blocked by:** 05 (Separate daily count and release), 06 (Section, feed and sitemaps), 10 (`make daily` drafts Bulletins), 11 (Owner on About; policy pages)

**Status:** resolved

- [x] Runbook Bulletins section covers every item above in plain words, with exact commands
- [x] The weekly check lists each number, where to read it, and the "good" threshold from research §3.8
- [x] ADR-0010 and ADR-0012 point to ADR-0015
- [x] README links the runbook section from the Bulletins documentation
- [x] Every command named in the runbook exists (checked by running its help or dry-run form)

## Comments

**2026-11-24, resolved.** Merged as `7ab9f72` ("Merge 12: Runbook: turning Bulletins on"); the work is `2a3326e`. Review fixes that changed the runbook: `90c5110` ("Turn them on" step 2 commits `site.yaml` alone, so turning the switch on needs no test edit; steps renumbered 1 to 5), `07c2f47` ("Why `make release` may refuse a Bulletin" gains the expired Lead), `f57c8ee` (the build-error table's Bulletin pace advice), `d560be9` (the Phase 0 average wording), `f924da4` (the Bulletin outside the daily budget). Checked at `66f6118`: runbook §7 covers what a Bulletin is, both gates and where each answer is recorded (ticket 13's Comments), `owner_name` and the switch, a Bulletin day, why `make release` may refuse one, the weekly check (each number, where to read it and its "good when" from research §3.8) and when to ask for two a day; ADR-0010 and ADR-0012 each carry an "Amended 2026-11-24 (ADR-0015)" line; `TestREADME_LinksTheRunbooksBulletinsSection`, `TestRunbook_BulletinsSectionGivesItsCommands` and `TestRunbook_EveryCommandItNamesExists` (`make -n` for each target, `go run ./cmd/… -h` for each flag) pass. Left over: nothing for an agent; the steps themselves are the Author's (ticket 13).

# 07: `make lead KIND=bulletin` and the Source Watchlist

**What to build:** The Author can turn a Lead into a Bulletin by hand. The Source Watchlist accepts a `bulletin` kind, a `beat` per Bulletin Source (one of the five) and a `terms` note (where its terms of use were read and what they allow). The watchlist check refuses discovery-only hosts (Hacker News, Lobsters, Techmeme, Reddit, Google News, AP, Reuters, PTI): they never become Sources (research §2.7–§2.8). `make lead KIND=bulletin ID=…` writes a Bulletin skeleton that builds in a Preview: the three sections with hints, the Lead's `source_url`, its beat tag, the Lead's date, and `published` in India time. Briefs and Explainers pick as before; a picked Lead becomes at most one Piece. Spec: `../spec.md` (stories 19, 38, 41, 45–46; "Intake", "Lead skeleton").

**Blocked by:** 01 (India-day dates), 03 (Tracer: one draft Bulletin, end to end)

**Status:** resolved

- [x] Intake-seam tests: a watchlist with a `bulletin` Source and a known beat loads; an unknown beat, a missing `terms` on a Bulletin Source, or a discovery-only host is refused with a plain message
- [x] Intake-seam test: `make lead KIND=bulletin` on a Lead writes a skeleton with the three sections, `source_url`, beat tag, Lead date and `+05:30` `published`, and that skeleton builds in a Preview (unfilled hints fail a Production build like other skeletons)
- [x] A Lead already picked cannot be picked again as another kind
- [x] README (Intake, `make lead`) and the Makefile usage line mention `KIND=bulletin`
- [x] `make test` passes

## Comments

**2026-11-24, resolved.** Merged as `17c8c00` ("Merge 07: make lead KIND=bulletin and the Source Watchlist"); the work is `acd4719`. Review fix: `3edce18` (Intake's `BulletinMaxAge` reads `content.MaxLeadAge`). Checked at `66f6118`: `TestRun_RejectsAnInvalidWatchlistBeforeAnyRequest` (unknown beat, missing beat, missing or blank `terms`, every discovery-only host, with no request made), `TestRun_LoadsABulletinSourceAndListsItsLeadsWithTheirBeat`, `TestLoadWatchlist_TheCommittedWatchlistPasses`, `TestPick_BulletinSkeletonCarriesTheLeadsLinkBeatAndDate` (three sections with hints, `source_url`, beat first, `lead_published`, `+05:30` `published`), `TestPick_SkeletonOfEveryKindBuildsInPreviewWithOnlyTheTODOWarning`, `TestPick_BulletinSkeletonWithItsHintsLeftFailsProductionOnceNotADraft` and `TestPick_ALeadPickedAsOneKindCannotBePickedAsAnother` pass; README and the Makefile's `lead` usage line name `KIND=bulletin`; `make test` passes. Left over: LWN is not on the discovery-only list (research calls it a pointer only, but this ticket's list did not name it).

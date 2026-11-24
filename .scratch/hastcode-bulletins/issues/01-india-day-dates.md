# 01: India-day dates

**What to build:** A draft written by `make lead` or `make daily` is dated in India time (`+05:30`), so a run just after midnight in India lands on the India Publication Day, not the previous UTC day. Today intake takes its clock in UTC, so the 2026-11-24 run put two drafts on 2026-11-23, a day that already had two Pieces, and `make release` refused them. `make release` keeps each Piece's own offset when it writes `verified` and `reviewed`. Live Pieces keep their timestamps. Spec: `../spec.md` (stories 55–57, "India day"). Decided by the Author on 2026-11-24 (grilling Q5, Q17).

**Blocked by:** None (can start immediately)

**Status:** resolved

- [x] Intake-seam test: with the clock at 2026-11-23T18:54:04Z (00:24 in India on 2026-11-24), a picked Lead's skeleton carries `published` on 2026-11-24 with offset `+05:30`
- [x] Intake-seam test: Gap Day re-dating (the release command's redate) keeps the `+05:30` offset and the clock time
- [x] Release-seam test: `verified` and `reviewed` are written as the India day for a `+05:30` Piece, and as before for an existing UTC Piece
- [x] Build-seam test: a `+05:30` Piece counts against its India day in `publish-pace`
- [x] No live Piece's `published` changes (a test or a check over today's `content/`)
- [x] README (Intake, release) and the runbook say drafts are dated in India time
- [x] `make test` passes

## Comments

**2026-11-24, resolved.** Merged into `integration/bulletins` as `ebe2edc` ("Merge 01: India-day dates"); the work is `c3f390d` and `68df6fd`. Review fix from the code review of 2026-11-24: `5a68fa8` (`cmd/release` reads its clock through `content.India` directly). Every box was checked on the branch at `66f6118`: the four tests (`TestPick_DatesTheSkeletonOnTheIndiaDayInPlus0530`, `TestPick_AGapDayRedateKeepsTheIndiaOffsetAndClockTime`, `TestRelease_WritesVerifiedAndReviewedInEachPiecesOwnOffset`, `TestPublishPace_APlus0530PieceCountsAgainstItsIndiaDay`) pass; no `published:` line under `content/` changed since the branch left `main`; README ("India day") and the runbook (§4 Steps 1 and 3) say drafts are dated in India time; `make test` passes. Left over, for the Author: the two drafts from the 2026-11-24 run, `content/explainers/ai-ml-systems/kv-cache-offloading.md` and `content/explainers/apis-networking/cloudflare-flamingo-dns-probing.md`, still carry `published: "2026-11-23T18:54:04Z"`, so a release dry run refuses 2026-11-23 (4 Explainers and Briefs, over the cap of 2). Re-date them to their India day or delete them; no agent changed them.

# 01: India-day dates

**What to build:** A draft written by `make lead` or `make daily` is dated in India time (`+05:30`), so a run just after midnight in India lands on the India Publication Day, not the previous UTC day. Today intake takes its clock in UTC, so the 2026-11-24 run put two drafts on 2026-11-23, a day that already had two Pieces, and `make release` refused them. `make release` keeps each Piece's own offset when it writes `verified` and `reviewed`. Live Pieces keep their timestamps. Spec: `../spec.md` (stories 55–57, "India day"). Decided by the Author on 2026-11-24 (grilling Q5, Q17).

**Blocked by:** None (can start immediately)

**Status:** ready-for-agent

- [ ] Intake-seam test: with the clock at 2026-11-23T18:54:04Z (00:24 in India on 2026-11-24), a picked Lead's skeleton carries `published` on 2026-11-24 with offset `+05:30`
- [ ] Intake-seam test: Gap Day re-dating (the release command's redate) keeps the `+05:30` offset and the clock time
- [ ] Release-seam test: `verified` and `reviewed` are written as the India day for a `+05:30` Piece, and as before for an existing UTC Piece
- [ ] Build-seam test: a `+05:30` Piece counts against its India day in `publish-pace`
- [ ] No live Piece's `published` changes (a test or a check over today's `content/`)
- [ ] README (Intake, release) and the runbook say drafts are dated in India time
- [ ] `make test` passes

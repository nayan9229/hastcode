# 05: Separate daily count and release

**What to build:** A Publication Day may hold at most two Explainers and Briefs plus at most one Bulletin (ADR-0015, amending ADR-0010). The `publish-pace` rule counts the two buckets separately (error in Production, warning in Preview, as now); a Bulletin never fills an Explainer slot. `make release` mirrors both caps and, when a day is over either, names the files. It refuses to move a Bulletin to another day (Bulletins, like Briefs, are never backfilled to a Gap Day, ADR-0012), and refuses Bulletins while `bulletins_enabled` is off. A new read-only query on the release command prints today's Bulletin allowance for `make daily`: 0 while the switch is off or when today already has a Bulletin, live or drafted; otherwise 1. Spec: `../spec.md` (stories 29–33; "Pace", "Release", "Daily allowance").

**Blocked by:** 03 (Tracer: one draft Bulletin, end to end)

**Status:** resolved

- [x] Build-seam tests: two Explainers/Briefs plus one Bulletin on a day passes; a second Bulletin fails in Production and warns in Preview; three Explainers/Briefs still fail; a Bulletin does not count toward the two
- [x] Release-seam tests: a day over either cap is refused with the files named; Redate of a Bulletin is refused; with the switch off, Bulletins are refused and other drafts still release
- [x] Release-seam tests for the allowance query: switch off → 0; today has a live or drafted Bulletin → 0; otherwise → 1; it never writes anything
- [x] Gap Day arithmetic ignores Bulletins (a day with one Bulletin is still a Gap Day for Explainers)
- [x] README (release, pace) updated; `make test` passes

## Comments

**2026-11-24, resolved.** Merged as `a9969e3` ("Merge 05: Separate daily count and release"); the work is `c0e383d`. Review fixes: `3edce18` (the caps and `CapStart` live once in `internal/content/pace.go`), `c530313` (`release.Piece.Kind`), `3665b63` (`cmd/release` reads `bulletins_enabled` and passes it in; `BulletinAllowance` returns its reason), `5a68fa8` (`cmd/release`'s clock), `07c2f47` (`make release` refuses a Bulletin whose Lead is over 72 hours old at release time, or that has no `lead_published`), `f57c8ee` (the Bulletin pace error never says to move a Bulletin to a later day), `9dde77c` (`publish-pace` picks error or warning in one place). Checked at `66f6118`: all 21 `internal/release` tests pass (among them both caps naming the files, Redate refusing a Bulletin, the switch-off hold and refusal, `TestBulletinAllowance*` including writes-nothing, `TestGapDays_IgnoreBulletins`), and the eleven `TestPublishPace_*` builder tests; `go run ./cmd/release -bulletin-allowance` on the repo prints `0` with "bulletins_enabled is false in site.yaml"; README's "The publish-pace gate" and release paragraphs are updated; `make test` passes. Left over, the Author's call: a Brief carries no Lead date, so `make release` cannot refuse a Brief over 72 hours old; only `make lead` checks it, at the pick. Closing that needs a Brief frontmatter key first (README's `make release` paragraph says so).

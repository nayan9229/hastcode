# Spec: `make release` re-dates held drafts and releases every draft

Status: ready-for-agent (confirmed by the Author 2026-12-21: recommended defaults)

## Problem

`make release` with no `FILES=` holds every draft whose Publication Day is full (ADR-0016). A held Explainer waits for `make daily` to move it, at most 3 days back (ADR-0012). A held Brief or Bulletin is never moved, so the Author deletes it or swaps it in. On 2026-12-21 that held all three drafts and the release failed. The Author wants one command that releases every draft.

## Decisions (Author, 2026-12-21)

1. A held **Explainer** moves to an open Publication Day, searching back to `content.CapStart` (2026-10-30), then is released.
2. A held **Brief** is released on its own day, over the cap.
3. A held **Bulletin** is treated like an Explainer: moved to an open Bulletin day, then released.

## Behaviour (each rule a test)

1. With no `FILES=`, release first re-dates every held Explainer draft to the open day nearest today (India), searching backwards day by day to `CapStart` and skipping its own day. "Open" means that day's Explainer count (live and draft) is under `MaxExplainersAndBriefsPerDay`, counting the moves already planned. Clock time and offset are kept (`Redate`).
2. An Explainer that finds no open day back to `CapStart` stays held and is listed. This is the only way an Explainer is held.
3. Briefs no longer count toward the daily cap, in the release or in the build's `publish-pace` rule. A Brief is never re-dated. The cap becomes "at most 2 Explainers a Publication Day".
4. A held Bulletin moves to the open Bulletin day nearest its own day within `[lead_published day, lead_published + MaxLeadAge]`, never after today. This keeps the build's `bulletin-lead-age` rule true. With no such day it stays held.
5. An expired Bulletin (Lead more than 72 hours before now) is still refused. The `bulletins_enabled` switch still applies.
6. `DRY=1` prints each move ("moves <path> from <day> to <day>") before the release plan, and writes nothing.
7. `FILES=` releases exactly the files named and re-dates nothing; the only change is that Briefs no longer count toward its over-cap refusal.
8. The release commit includes the re-dated files. Its message lists each move.

## Where it goes

- `internal/release`:
  - a `Placement` variant: look-back to `CapStart`, nearest day first, Bulletins with the lead window;
  - `NewPlan` uses it when not `-dry`;
  - `fit` drops Briefs from the Explainer count.
- `cmd/release`: run the placement, then the plan.
- `builder/step_validate_publish_pace.go`: count Explainers only.
- `internal/content/pace.go`: keep the constant name `MaxExplainersAndBriefsPerDay` (`make daily`'s drafting split still counts Briefs); update its doc comment.
- `scripts/daily.sh` and `scripts/daily/candidates.py` keep copies of the cap (per `pace.go`) and must match.
- `scripts/release.sh`: `git add` the re-dated paths too.
- Docs: `docs/author-runbook.md` (its tests check it), the README release section, and `GLOSSARY.md` if "Gap Day" changes.

## Tests

- `TestRelease_MovesAHeldExplainerToTheNearestOpenDay`
- `TestRelease_SearchesBackToCapStart`
- `TestRelease_HoldsAnExplainerOnlyWhenNoDaySinceCapStartIsOpen`
- `TestRelease_ReleasesABriefOverTheCapOnItsOwnDay`
- `TestRelease_MovesAHeldBulletinInsideItsLeadWindow`
- `TestRelease_StillRefusesAnExpiredBulletin`
- `TestRelease_DryRunPrintsMovesAndWritesNothing`
- `TestPublishPace_IgnoresBriefsAndCapsExplainersAtTwo`
- `scripts/daily/runbook_test.go` stays green.

## Out of scope

- `make daily`'s drafting split and its 3-day Gap Day look-back. Its `-place` step stays as it is.
- Scheduling future days. The build has none (ADR-0010).
- Deleting anything.

## ADR impact

A new ADR-0023 amends:
- ADR-0010: Briefs leave the cap, and Explainers keep 2 a day.
- ADR-0012: release-time re-dating back to `CapStart`, with the dating trade-off no longer bounded to 3 days.
- ADR-0015: a Bulletin may be re-dated inside its lead window.
- ADR-0016: release moves held drafts instead of holding them.

## Answered questions (Author took the recommended defaults)

1. Search order: the **nearest** open day before the draft's own day, which gives the smallest date lag (recommended), or the **oldest** open day first, as `make daily` fills Gap Days?
2. Briefs over the cap: **leave the cap entirely** (recommended; the build stops counting them), or raise the combined cap to a bigger number?
3. A held Bulletin with no open day inside its 72-hour window: **hold it** (recommended), or release it over the Bulletin cap of 1?

---
status: accepted
date: 2026-12-21
amends: ADR-0010, ADR-0012, ADR-0015, ADR-0016
---

# `make release` moves held drafts to open days, and Briefs leave the daily cap

On 2026-12-21 every draft on `main` was held. A Brief was dated 2026-12-19, a day that already had two live Explainers. Two Explainers were dated 2026-12-21, which already had two live Explainers. `make release` released nothing. ADR-0016 lets only `make daily` move a held Explainer, and only 3 days back. A held Brief or Bulletin could never move. So the Author had to delete drafts or pick them by hand with `FILES=`, while older days since the cap started had open slots. The Author wants one command that releases every draft. The Author decided:

- **Briefs leave the cap.** The daily cap counts Explainers only: two a Publication Day (ADR-0010), plus one Bulletin (ADR-0015). A Brief goes live on its own day, however many share it, and is still never re-dated. The build's `publish-pace` rule and `make release` both stop counting Briefs. `make daily` still drafts one Brief and one Explainer a day (ADR-0016's split), so `content.MaxExplainersAndBriefsPerDay` keeps its name.
- **A release of every draft moves held drafts first** (`release.Rearrange`). Oldest first, each draft its day has no slot for moves to the open day nearest today:
  - an Explainer searches back day by day to `content.CapStart` (2026-10-30), not just the 3-day look-back;
  - a Bulletin searches only inside its Lead's window, on or after `lead_published` and at most `content.MaxLeadAge` (72 hours) after it, so `bulletin-lead-age` still holds.
  A moved draft keeps its clock time and offset and never lands after the release clock. A day is open while its live Pieces, the drafts that fit it and the moves already planned stay under its cap. The moves are written only once the release plan is accepted. They print as `moved` lines (`move` with `DRY=1`), and the release commit lists them.
- **Only a draft with no open day is held.** It is listed with what to do: delete it, or release it in place of another with `FILES=`. An expired Bulletin is never moved; the release still refuses it (ADR-0015).
- **`FILES=` is unchanged** except that Briefs are not counted: it moves nothing and refuses a day over a cap.

## Considered options

- **Oldest open day first**, as `make daily` fills Gap Days: this moves a draft furthest from when it really goes live. The nearest day keeps the date lag smallest.
- **Raise the combined cap** for Briefs instead of removing them from it: a news-heavy day would still hold Briefs, which cannot move. A Brief held is a Brief lost.
- **Release a Bulletin over its cap** when its window has no open day: this breaks ADR-0015's one-a-day promise. It stays held.

## Consequences

- `make release` releases every draft unless every day back to 2026-10-30 is full of Explainers (or a Bulletin's 72 hours are full).
- A moved Explainer can carry a Publication Day weeks before it went live. ADR-0012 accepted this trade-off for 3 days; it is now bounded only by `CapStart`. Feeds and sitemaps show the earlier date.
- A day may hold any number of Briefs. ADR-0010's scaled-content worry now rests on `make daily`, which still drafts one Brief a day, and on the Author's judgement when drafting by hand.
- `make daily`'s `-place` step uses the same selection, so it strands fewer Explainers now that Briefs take no Explainer slot. Its split and look-back are unchanged.

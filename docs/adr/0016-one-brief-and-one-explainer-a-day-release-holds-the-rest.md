---
status: accepted
date: 2026-11-26
amends: ADR-0010, ADR-0012
---

# One Brief and one Explainer a day; `make release` holds what does not fit

The cap is two Explainers and Briefs per Publication Day (ADR-0010), but `make daily` drafted up to two Briefs and two Explainers for today (ADR-0012), and `make release` kept every draft's `published` and refused the whole release when a day was over the cap. So on any morning the chooser found both kinds, `make release` failed ("2026-11-26 would hold 4 Pieces") and the Author had to pick files by hand. The rules contradicted the cap. The Author decided:

- **The day's split.** A Publication Day's two Explainer-and-Brief slots go one to a Brief and one to an Explainer. A slot one kind cannot fill goes to the other, so a day may hold two Briefs or two Explainers when only one kind is there. Bulletins are unchanged: their own cap of one (ADR-0015).
- **`make release` releases what fits and holds the rest.** With no `FILES=`, per day and after counting the live Pieces, it takes the drafts by the split: the first Brief, the first Explainer, then the remaining Briefs, then the remaining Explainers (within a kind, by `published`, then path). Bulletins take their own cap the same way. The rest stay drafts, untouched, and are listed with what to do: a held Explainer waits for the next `make daily` to move it; a held Brief or Bulletin never moves to another day (ADR-0012, ADR-0015), so the Author deletes it or releases it in place of another with `FILES=`. If nothing at all fits, it fails saying so. With `FILES=` it still refuses a day over a cap: that is an explicit request.
- **`make daily` moves held Explainers to an open day** before drafting. An Explainer draft is held ("stranded") when a release of every draft would hold it; the same selection decides both. Oldest first, each goes to a Gap Day in the look-back, oldest first, then to today if today's Explainer slot is free (today's Brief slot stays free). It keeps its clock time and offset, as a Gap Day draft does. One with no open day waits for a later run. The moves go into the daily commit.
- **`make daily` drafts today by the split.** Today's room is the cap less every Explainer and Brief, live or drafted, already dated today (in India). Today's picks get at most the split's share of each kind, with the same fallback. Extra Explainers fill Gap Days as before; every other pick is refused by name before `make lead`, so its Lead stays open. ADR-0012's "today's picks first (up to two Briefs and two Explainers)" becomes "today's picks first (up to today's two slots)"; the six-drafts-a-run budget and the four-waiting rule stand, so Gap Days may take up to four.

## Considered options

- **Briefs first** (fill both slots with Briefs while there are any): Briefs expire, but a news-heavy week would push out every Explainer, the evergreen pages the site grows on.
- **Explainers first**: Explainers can wait, Briefs cannot; a Brief held for an Explainer is a Brief lost.
- **Keep refusing** and have the Author pick with `FILES=`: honest but a daily chore, and the refusal named four files without saying which to keep.

## Consequences

- A morning with both kinds releases one of each without `FILES=`. Held drafts are listed on stderr by `make release` and `make release DRY=1`.
- A held Brief or Bulletin is never moved: it is deleted or swapped in by the Author. `make daily` now drafts at most one Brief when it also drafts an Explainer, so this happens only when drafts were made by hand or before this ADR.
- A held Explainer may carry a Gap Day or today as its new Publication Day; the trade-off ADR-0012 accepted for Gap Days applies.

# 01: The fifth Bulletin beat becomes "standards and protocols"

**What to build:** Everywhere a Bulletin's beat is named, checked or chosen, the fifth beat is "standards and protocols" and "standards and regulation" no longer exists (ADR-0020). A Bulletin skeleton, the chooser's choice, the Source Watchlist, the build's beat check, the template and the writing guide all agree. One mechanical change, landed together so nothing is left on the old name.

**Blocked by:** None (can start immediately)

**Status:** resolved

- [x] Build seam: a Bulletin tagged with the new beat builds; one tagged with the old beat fails, and the error names the five valid beats
- [x] Skeleton seam: a Lead from a Source on the renamed beat gets the new beat tag
- [x] The beat list has one Go source of truth; each copy (the daily script's schema, the chooser's instructions) carries the new name and still points at it
- [x] Watchlist Sources on the old beat are moved; a Source that only carried regulators' decisions or government policy is removed, and the ticket's comments list which
- [x] Bulletin template, Bulletin writing guide, README and runbook use the new name; no file outside ADR-0015, ADR-0020 and closed tickets still says "standards and regulation"
- [x] `make test` passes

## Comments

**2026-12-14, all but one criterion met; one question for the Author.** The work is `74c4a8e` ("Rename the fifth Bulletin beat to standards and protocols and drop the EU Digital Strategy Source"), on the implementer's branch, for merging into `feat/news-desk`.

Tests that prove each criterion:

- Build seam: `builder/bulletin_gates_test.go` `TestBulletinGate_EachOfTheFiveBeatsPasses` (now with `standards-and-protocols`) and the new `TestBulletinGate_TheRetiredStandardsBeatFailsNamingTheFiveBeats` (the old tag fails `bulletin-beat`, and the message lists the five beats, the new one included).
- Skeleton seam: the new `internal/intake/pick_test.go` `TestPick_ABulletinFromAStandardsAndProtocolsSourceCarriesThatBeat`; `TestPick_BulletinBeatComesFromBEATWhenTheSourceNamesNone` now overrides with the new beat.
- One source of truth: `content.BulletinBeats` (`internal/content/bulletin.go`), whose comment names its two copies. The new daily-script-seam test `scripts/daily/beats_test.go` `TestDryRun_TheChoosersBeatsAreTheBuildsBeats` checks the chooser's JSON schema enum equals `content.BulletinBeats` and that the chooser's instructions name all five and not the old tag. To see the schema, the stand-in Claude in `scripts/daily/daily_test.go` now keeps it too. `scripts/daily.sh` keeps its comment pointing at the Go list; `scripts/daily/select.md` now names `content.BulletinBeats` beside the five tags.
- Watchlist: `internal/intake/watchlist_test.go` `TestLoadWatchlist_TheCommittedWatchlistHasASourceOnEveryBeat` (now on the new beat) and the unknown-beat message case. **Moved:** IETF Last Call, to `standards-and-protocols`. **Removed:** EU Digital Strategy (`https://digital-strategy.ec.europa.eu/en/rss.xml`), whose items are the European Commission's decisions and policy on the DSA, DMA and AI Act; a comment in `sources.yaml` records why.
- `make test`: passed in full on 2026-12-14 (exit 0).

**Criterion 5 left unticked, for the Author.** The Bulletin template, the writing guide, the README and the runbook use the new name. But three dated records outside the exception list still say the old name, and I did not rewrite them, as that would change what they recorded at the time: `docs/research/tech-news-section.md` (lines 68, 706, 716), `docs/research/query-first-news-desk-seo-aeo-gaps.md` (lines 23, 60, 296) and `.scratch/hastcode-bulletins/spec.md` (line 113; its tickets are closed but the spec's own status line still says ready-for-agent). The negative tests above also spell the old tag, on purpose. If the Author treats these records like ADR-0015, tick this box and set the status to resolved; otherwise say how to amend them.

**Left over, outside the repo:** the Author's local `.intake/state.json` still holds Leads recorded with the old beat (IETF Last Call) and from the removed EU Digital Strategy Source. `make daily` is not affected: the chooser's schema allows only the five beats and the plan passes `BEAT=`. A hand-run `make lead ID=… KIND=bulletin` on one of those old IETF Leads is refused as `unknown beat` until `BEAT=standards-and-protocols` is given.

**2026-12-14, resolved (orchestrator).** Criterion 5 ticked: the two research notes and the Bulletins spec are dated records, like ADR-0015 and ADR-0020, and keep the name they had when written. The other remaining uses are the negative tests, on purpose. Merged into `feat/news-desk` as a fast-forward to `910853c`.

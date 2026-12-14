# 06: A security Bulletin carries its House Byline (tracer)

**What to build:** One beat end to end. A security Bulletin skeleton is written with Nadia Okafor as its author. The build fails a security Bulletin with any other author or none. The Bulletin page shows the name, linked to the byline's page, with "(house byline)" beside it; its structured data names the byline as an Organization author and HastCode as publisher. Nadia Okafor has a profile page with the standard disclosure, which lists its Bulletins, and a style guide the drafter reads. Bulletins on the other four beats stay credited to the Publisher until ticket 08, and build as before.

**Blocked by:** None (can start immediately)

**Status:** resolved

- [x] The site configuration maps the security beat to the byline; a mapping to a missing or non-organization Author file fails the build, as the existing byline mapping does
- [x] Skeleton seam: a security Bulletin skeleton carries the byline; a Bulletin on an unmapped beat carries none
- [x] The build refuses any `author` on a Bulletin today: that rule is replaced, with its tests, by the byline rule extended to Bulletins. `vertical` and `kind` stay refused
- [x] Build seam: wrong or missing byline on a security Bulletin fails, naming the rule, the file and the fix
- [x] Build seam: the rendered Bulletin shows the linked name and "(house byline)"; the structured data's author is an Organization with the byline's page as its address; no Person appears for the byline
- [x] Build seam: the byline's page lists its Bulletins (drafts only in a Preview), says it is a house byline and not a real individual, and says named Reviewers verify its Pieces; no photo, biography, employer or credentials (the house-byline rule still passes)
- [x] The style guide follows the nine existing ones (area, lens, voice, how a piece opens, structure, signature moves, what it avoids, how it differs, research basis) and adds the beat's query templates and its artifact from the spec's table
- [x] The style guide says the version table counts toward a Bulletin's 250 words (the build counts table cells), so the table is kept to the release lines that matter
- [x] The drafter's instructions read a Bulletin's byline style guide when the skeleton has an author
- [x] The Bulletin writing guide and template say a Bulletin takes its beat's byline where one is mapped; GLOSSARY "House Byline", "Publisher" and "Bulletin" are updated
- [x] No AI note or drafting wording on the profile (the ai-note rule passes)
- [x] `make test` passes

## Comments

**2026-12-14, resolved.** Branch `news-desk-06-security-byline`, for merging into `feat/news-desk`. Commits: `b606d0d` ("Credit security Bulletins to the Nadia Okafor house byline"), `cf21929` ("Write the beat's House Byline into a Bulletin skeleton"), `658d8a9` ("Add Nadia Okafor's style guide and say security Bulletins carry her byline"), and the merge of `feat/news-desk` (ticket 01's beat rename), `e0b673c`.

Tests that prove each criterion:

- Mapping: `site.yaml` `bylines.bulletins: {security: nadia-okafor}`, read by `Bylines.For(BulletinKind, beat)`. `builder/bylines_test.go` `TestBylines_ASecurityBulletinTakesNadiaOkaforAndAnUnmappedBeatNone`; `builder/byline_area_test.go` `TestBylineArea_ABulletinBeatMappedToNoHouseBylineIsABuildError` (missing file, a person, and a key that is not a beat).
- Skeleton seam: `internal/intake/pick_byline_test.go` `TestPick_ASecurityBulletinSkeletonCarriesItsBeatsByline` and `TestPick_ABulletinSkeletonOnABeatWithNoBylineCarriesNone` (no `author` line at all); `pick_test.go` and `pick_build_test.go` updated for the new key.
- Rule replaced: `author` left `bulletin-keys` (`TestBulletinGate_AVerticalOrKindFails` keeps `vertical` and `kind`); the new step `builder/step_validate_bulletin_byline.go` reports under `byline-area`, with no switch-over day.
- Wrong or missing byline, page, structured data and profile: `builder/bulletin_byline_test.go` (`…AWrongOrMissingBylineOnASecurityBulletinIsABuildError`, `…AnAuthorOnABeatWithNoBylineIsABuildError`, `…ThePageShowsTheLinkedNameWithHouseByline` including the Markdown twin, `…TheNewsArticleNamesTheBylineAsAnOrganizationAndHastCodeAsPublisher`, `…TheBylinesPageListsItsBulletinsAndSaysItIsAHouseName` (draft listed in a Preview, not in Production, live one listed; `house-byline` and `ai-note` clean)); `house_bylines_test.go` now covers the profile too.
- Style guide `docs/editorial/bylines/nadia-okafor.md`: `scripts/daily/docs_test.go` `TestNadiaOkaforsStyleGuideHasTheBylineSectionsQueriesAndTableBudget`.
- Drafter: `scripts/daily/report_test.go` `TestDrafterInstructionsReadABulletinsBylineStyleGuide`.
- Guide, template, GLOSSARY, README, runbook, house voice guide and the hastcode-editorial skill updated; `builder/kind_templates_test.go` builds the template with the byline.
- `make test`: passed in full on 2026-12-14 (exit 0), after the merge.

**For the Author.** Nadia Okafor's profile page is built in Production now (every Author file is) and says named Reviewers verify its Pieces, as the spec asks, before any Reviewer is configured (ticket 11). It lists no Piece until a Bulletin is live, but the sentence is on a live page today; say if it should wait for ticket 11. A Bulletin skeleton now carries `author:`, which the edit hook does not guard, as expected.


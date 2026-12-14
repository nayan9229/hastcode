# 04: `make daily` drafts query-first

**What to build:** Every pick `make daily` makes comes with its aim: the primary query, four to six follow-up queries, what the top results lack, and the one table or diagram that fills it. The drafter compiles the draft into that skeleton: the title and the first 60 to 80 words answer the primary query; each follow-up query gets a section, or a sentence inside a Brief's or Bulletin's fixed sections, that opens with its answer. The review queue lists the aim for each draft, so a Reviewer can judge whether the page answers it. The method is written once, in a query-first guide the chooser, the drafter and the editorial skill all point at. It applies to every kind, and only to new drafts.

**Blocked by:** None (can start immediately)

**Status:** resolved

- [x] The query-first guide states the seven steps in the spec, the one-Piece-per-event rule with Google's wording on fan-out queries and scaled content abuse, and that queries are built from the Source's own fields and checked by web search, never by fetching a search results page by program
- [x] Daily-script seam: the chooser's structured result requires the aim for every pick; a dry run prints it per pick
- [x] Daily-script seam: the drafter's instructions receive the aim and name the guide; the fact-checker's instructions are unchanged in what they check
- [x] Review-queue seam: each draft's entry lists its primary query, follow-up queries, gap and artifact
- [x] The aim is never written into the Piece's own text or frontmatter where a Reader could see it
- [x] The existing limits still hold in a fixture run: a Brief at 250 words, a Bulletin at 250 words with its three sections, the page-size limit for Explainers
- [x] No live Piece is edited by this change
- [x] README (daily) and runbook describe the aim in the review queue; the runbook test passes
- [x] `make daily` is never run for real by an agent; every check uses its dry-run mode
- [x] `make test` passes

## Comments

**2026-12-14, resolved.** Branch `feat/news-desk-04-query-first`, commits `7fc61f9`, `d938a3d`, `2de21d2`, `993e870`, `dbe1b3a`, `a5b4529`, `7c91fca`; `feat/news-desk` had not moved, so the merge was a no-op. Tests, all in `scripts/daily/` (`aim_test.go` unless named):

- Guide: `TestTheQueryFirstGuideStatesTheMethodOnceAndEveryDraftingRunPointsAtIt` (the seven steps in order, Google's fan-out sentence verbatim, one Piece per event, queries from the Source's own fields checked by web search, never a results page fetched by program; `select.md`, `draft.md` and the editorial skill point at `docs/editorial/query-first-guide.md`, and the skill's step 3 no longer lists the method).
- Chooser: `TestDryRun_TheChooserMustGiveEveryPickItsAimAndTheDryRunPrintsIt` (`aim` required in `SELECT_SCHEMA`, four to six follow-ups; the dry run prints it per pick), `TestDryRun_APickWithoutItsAimIsRefusedByName`.
- Drafter and fact-checker, aim kept out of the Piece, limits: `TestPiece_TheDrafterCompilesIntoTheAimAndTheFactCheckerChecksAsBefore` (Brief, Bulletin, Concept: the drafter gets the aim, the guide and the kind's limits; the fact-checker gets the same checks and limits and never the aim; the Piece file is untouched by the step).
- Review queue (`report_test.go`): `TestEachDraftsEntryListsItsAim`, `TestBulletinEntryListsItsAimAndAnOlderPickWithoutOneListsNone`.
- Docs: `TestRunbookAndREADMEDescribeTheAimInTheReviewQueue`; the runbook test passes.
- No file under `content/` changed. `make daily` was never run; every check is a dry run or the `__piece` step with a stand-in. `make test` passes.

Left over: the "aim never reaches a Reader" rule is held by the drafter's instructions and the Reviewer, not by a build rule; a build rule (like `ai-note`) would be a separate ticket if wanted. The guide's beat table says "Standards and protocols" ahead of ticket 01's slug rename. The editorial skill's step 2 still credits a Bulletin to the Publisher (ticket 06).

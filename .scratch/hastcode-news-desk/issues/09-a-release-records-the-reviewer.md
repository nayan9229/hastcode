# 09: A Release records the Reviewer, and the Piece shows them

**What to build:** The site configuration can list Reviewers: each a real person with a name and public profile links. `make release` takes the Reviewer who verified the Pieces it releases and writes that beside `verified:`. A Piece with a recorded Reviewer shows "Verified by <that person> on <date>" and names them as `reviewedBy`, a Person with their profile links, in its structured data. A Piece verified before this has no Reviewer recorded and keeps showing the Owner exactly as today. The build fails a Piece whose Reviewer is not in the configuration. The release commit names the Reviewer. The Author still runs every Release. The list ships empty: tests use fixture Reviewers, and the Author adds the real ones in ticket 11.

**Blocked by:** None (can start immediately)

**Status:** resolved

- [x] Release seam: a Release with a configured Reviewer writes it on every Piece it releases; the dry run prints it
- [x] Release seam: an unknown Reviewer is refused before any file changes; once at least one Reviewer is configured, a Release without one is refused with the usage
- [x] Release seam: with no Reviewers configured, a Release behaves exactly as today
- [x] Build seam: the "Verified by" line and `reviewedBy` use the Piece's Reviewer; a Piece without one uses the Owner; with neither, nothing is shown, as today
- [x] Build seam: an unknown Reviewer on a Piece fails the build; a Reviewer's profile link that is not a full https address fails, as the Owner's links do
- [x] A Reviewer is never rendered as an Author page or a byline, and a House Byline can never be a Reviewer
- [x] The release commit message names the Reviewer
- [x] GLOSSARY "Owner" no longer says "credited on every Piece as the person who verified it" ("Reviewer" and "Author" were defined on 2026-12-14)
- [x] The ticket's comments tell the Author the exact field name the edit hook must also refuse (ticket 11): the hook matches `verified:` at the start of a line, and agents cannot edit hooks
- [x] No agent runs `make release`; every check uses its dry run or the release command's tests
- [x] Runbook and README describe releasing with a Reviewer, including two Reviewers on one day (one Release each, by file); the runbook test passes
- [x] `make test` passes

## Comments

**2026-12-14, resolved** on branch `feat/news-desk-09-reviewer`: `7c75fd9` (the release seam), `8119e33` (the build seam), `52ea790` (docs), `0bfe32c` (merge of `feat/news-desk` at `13d5171`, no conflicts).

- The field is `reviewer: <id>`, written by the release command on the line after `verified:`. `site.yaml` gains `reviewers: []` (each entry `id`, `name`, `same_as`); the release takes `REVIEWER=<id>` (`cmd/release -reviewer`).
- Release seam. `cmd/release/main_test.go` builds the command and runs it over fixture content: `TestReleaseCommand_TheDryRunPrintsTheReviewerOnEveryPiece`, `_WritesTheReviewerOnEveryPieceItReleases`, `_AnUnknownReviewerIsRefusedBeforeAnyFileChanges` (exit 2, files unchanged, with and without Reviewers configured), `_OnceAReviewerIsConfiguredAReleaseWithoutOneIsRefusedWithTheUsage`, `_WithNoReviewersConfiguredAReleaseIsAsBefore` (same output as before, no `reviewer` line). `internal/release/reviewer_test.go`: `TestRelease_AReviewerIsWrittenBesideVerifiedOnEveryPieceItReleases` (Explainer, Brief, Bulletin), `_ADraftAlreadyCarryingAReviewerGetsExactlyTheReleasesOne`, `_WithoutAReviewerWritesNoReviewerLine`, `TestChooseReviewer`. Also checked by hand: the command's dry run on the repo prints "no drafts to release" as before, and `-reviewer kim` is refused with the usage.
- Release commit. The plan's lines end with the Reviewer's name (tested above); the release script reads that sixth field into the commit subject, "Release <day>: <titles>, verified by <name>", and keeps "the Author" when there is none. No test runs the script itself (agents never run it); the Author sees it work on the first Release with a Reviewer.
- Build seam. `builder/reviewer_test.go`: `TestReviewer_AVerifiedPieceNamesItsReviewerLinkingTheirProfile` (page and twin), `_AVerifiedPiecesJSONLDNamesItsReviewerAsReviewedByPerson`, `_APieceWithoutOneStillNamesTheOwner`, `_IsNamedWhileOwnerNameIsBlank`, `_AnUnknownReviewerOnAPieceFailsTheBuild` (rule `reviewer-unknown`), `_AProfileLinkThatIsNotAFullHTTPSAddressFailsTheBuild` (`reviewer-links`), `_NeedsAnIDAndANameAndEachIDOnce` (`reviewers`), `_AHouseBylineCanNeverBeAReviewer` (`reviewer-not-byline`, by id or by name), `_IsNeverRenderedAsAnAuthorPageOrAByline`, `TestReviewers_LoadFromSiteYAML`, `TestReviewers_SiteYAMLShipsNone`. "With neither, nothing is shown" stays covered by `TestVerifiedBy_BlankOwnerNameNamesNoVerifier` and `TestVerifiedBy_APieceWithoutVerifiedNamesNoVerifier`, unchanged and passing.
- GLOSSARY: "Owner" is named as verifier only where no Reviewer is recorded; "Release" records the Reviewer too.
- Docs: runbook section 4 "Releasing with a Reviewer" (two Reviewers on one day: one release each, by `FILES=`), README "Reviewers" under Conventions, the `site.yaml` comment, and the kind templates' `verified:` note. `TestRunbook_EveryCommandItNamesExists` passes with `REVIEWER=`.
- `make test` passes after the merge.

**For the Author (ticket 11):**

- The edit hook must also refuse an agent's edit that adds, changes or removes a frontmatter line starting with `reviewer:` (that exact key at the start of a line, under `content/`), as it does for `verified:`. Agents cannot edit the hooks.
- The validation rule file under `.claude/rules/` and `CLAUDE.md` still name only `draft:` and `verified:` as the release's fields. Add `reviewer:` beside them if you want the rules to say so. Not changed here: they are harness files.
- A Piece with `reviewer:` but no `verified:` shows no verifier and fails no rule. Only a Release writes the two, and it always writes them together.

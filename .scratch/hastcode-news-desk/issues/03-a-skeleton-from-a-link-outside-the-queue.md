# 03: A skeleton can start from a link that is not in the Intake queue

**What to build:** The Author gives `make lead` a link in place of a queue ID, with the kind and the same options as today, and gets the same draft skeleton a Lead from the queue gets: the template for the kind, the byline for the area, the link as the Source, dates in India time, `draft: true`. Today a skeleton can only start from a Lead that Intake found. This is useful by itself, and it is the piece `make write` (ticket 05) needs. The skeleton writer stays the only thing that writes skeletons.

**Blocked by:** None (can start immediately)

**Status:** resolved

- [x] Skeleton seam: a link plus a kind writes a skeleton whose frontmatter matches one from a queued Lead of that kind (byline, dates, Source, `draft: true`, the placeholders the drafter fills)
- [x] Skeleton seam: a Brief still needs the Explainers it links; a Bulletin still needs a beat and the date of its document, and a document more than 72 hours old is refused
- [x] A link that is not an absolute http or https address is refused before anything is written
- [x] A link that is already an open or picked Lead is refused with that Lead's ID, so one document never becomes two Pieces
- [x] The link is recorded as picked, so a later Intake run does not list the same document as a new Lead
- [x] No network call is made to write the skeleton; the link is text until a drafting run fetches it
- [x] The link is untrusted input: it is never evaluated by a shell and never used as a file path; the slug comes from the kind's usual rule or an explicit argument
- [x] README and runbook document the link form of the command; the runbook test passes
- [x] `make test` passes

## Comments

**2026-12-14, implementer (branch `feat/news-desk-03-link-outside-queue`).** Commits: `be9e7bc` Start a draft skeleton from a link outside the Intake queue; `06b3097` Document make lead LINK= and let the runbook test accept values passed through the environment; `73a5087` merge of `feat/news-desk` (ticket 01), clean.

`make lead LINK=<url> KIND=… [TITLE=…] [SLUG=…] [PUBLISHED=<RFC 3339>]` plus the usual options runs `cmd/intake -link`, which calls `Intake.PickLink` (`internal/intake/pick_link.go`). `Pick` and `PickLink` share `writeSkeleton` in `pick.go`, so there is still one skeleton writer. `SLUG=` also works with `ID=`.

Tests, all in `internal/intake/pick_link_test.go`:
- Frontmatter matches a queued Lead's: `TestPickLink_WritesTheSkeletonAQueuedLeadOfTheKindGets`, for a case study, a Brief and a Bulletin. It compares every non-comment frontmatter line, the path and the headings.
- Kind rules: `TestPickLink_KeepsTheRulesOfTheKind` covers no kind, a Brief with no Explainers or a missing one, an Explainer with no Vertical, and a Bulletin with no beat, no `PUBLISHED=`, or a document 73 hours old.
- http or https only: `TestPickLink_RefusesALinkThatIsNotAnAbsoluteHTTPAddress` tries 16 bad links. None writes a file or the state.
- Open or picked Lead: `TestPickLink_RefusesALinkThatIsAlreadyAnOpenOrPickedLead` covers a link open in the queue, picked from the queue, and picked by link, each in another form (http, www., trailing slash, utm).
- Recorded as picked: `TestPickLink_RecordsTheLinkPickedSoALaterRunDoesNotListIt`. `Run` now records any entry whose normalised link is already Picked as `picked`, so this also covers entries from queue picks.
- No network: `TestPickLink_MakesNoNetworkRequest`.
- Untrusted input: `TestPickLink_NamesTheSkeletonFromTheTitleOrTheSlugNeverTheLink` (a link with `../`) and `TestPickLink_RefusesNoTitleAndNoSlugATitleOverLinesOrASlugThatIsNotOne`. In the Makefile, `override X := $(value X)` with `export` passes LINK, TITLE, SLUG and PUBLISHED through the environment. The recipe names only `"$LINK"`. Checked by hand: `make lead LINK='https://example.com/a$(touch /tmp/pwned-x)b'` ran nothing and was refused.
- Docs: README "Intake" and "Picking a link outside the queue", and runbook §6 "Option B with a link". `TestRunbook_EveryCommandItNamesExists` now also accepts a value the recipe gets as `"$VAR"`.
- `make test`: passed after the merge. `make lint`: 0 issues. `make secrets`: clean.

Left for the Author:
- `make vuln` reports GO-2026-7049/7051/7052, which are already on `feat/news-desk` and were not added by this branch. The fix is Go 1.26.12 and x/net 0.64.0, which needs the Author's approval.
- `ID=`, `KIND=`, `VERTICAL=`, `EXPLAINER=` and `BEAT=` are still written into the recipe text, as before. Ticket 05 should pass only validated values in them, or move them to the environment the same way.

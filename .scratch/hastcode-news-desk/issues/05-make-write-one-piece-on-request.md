# 05: `make write`: one Piece from a link, a keyword or a topic

**What to build:** The Author runs `make write` with a link, a keyword or a topic (any one, or several) and gets one draft plus a review packet. A resolving step turns the input into what the daily chooser returns for one pick: the first-party Source, the kind, the beat or Vertical, the slug and the aim (ticket 04). With no link it searches for a first-party Source and stops, writing nothing, when it finds none. The skeleton is started from that link (ticket 03). Drafting and fact-checking are the daily ones, with the same instructions. The draft keeps `draft: true`, has no `verified:`, and is committed with its review packet on the current branch, as `make daily` commits its drafts. The Author can override the kind, the beat or Vertical and, for a Brief, the Explainers it links. A dry run prints the plan and writes nothing.

**Blocked by:** 03 (a skeleton from a link), 04 (`make daily` drafts query-first)

**Status:** resolved

- [x] Daily-script seam (a stand-in for Claude Code, no network): a link alone, a keyword alone and a topic alone each produce a plan naming the Source, kind, beat or Vertical, slug and aim
- [x] No input at all is a usage error; a link that is not an http or https address is refused before any session starts
- [x] A keyword with no first-party Source found stops with the reason and leaves the working tree clean
- [x] The dry run writes no file and makes no commit
- [x] A slug already used by any Piece is refused, as in `make daily`
- [x] The draft counts against the daily caps: the release step holds it like any other draft over the cap
- [x] The Author's inputs reach the script through the environment and are quoted everywhere; nothing from them is evaluated by a shell; the security-audit skill's checklist is run and its result noted in the comments
- [x] Every value `make write` passes on to the skeleton writer (link, kind, Vertical, beat, Explainers, slug) reaches it through the environment or is validated against its closed set first: today the skeleton target writes `ID`, `KIND`, `VERTICAL`, `EXPLAINER` and `BEAT` into its recipe text (ticket 03's comments)
- [x] The review packet lists what the daily review queue lists for a draft, plus the Author's original input
- [x] The command refuses to start with uncommitted tracked changes, as `make daily` does
- [x] The drafting and fact-checking instructions are the daily ones, read from the same files; none is copied
- [x] README and runbook document the command and its arguments; the runbook test passes
- [x] An agent never runs `make write` for real outside a test; every check uses the dry run or the stand-in
- [x] `make test` passes

## Comments

**2026-12-14, resolved.** Branch `feat/news-desk-05-make-write`. Commits: `dc2e607` moves the Claude session helpers and `SELECT_SCHEMA` into `scripts/daily/session.sh`, which `daily.sh` and `write.sh` both source. `3ae9955` adds `scripts/write.sh`, `scripts/daily/resolve.{py,md}` and the "Asked for" lines in `report.py`. `f096d0f` adds the Makefile target and moves the values into the environment. `48162ab` adds the docs. `f1d19a7` merges `feat/news-desk` (tickets 02, 06 and 09). The one conflict was the release recipe, where I kept `DRY="$$DRY"` and ticket 09's `REVIEWER=`.

How it works: `make write` runs `scripts/write.sh`. `resolve.py check` runs first, then one resolving session with read-only tools (`resolve.md`). That session judges by `select.md`, read where it is. Its result is one `SELECT_SCHEMA` pick plus `source_url` and `published`, or `no-source` or `not-viable`. Then `resolve.py plan` applies the overrides and runs the checks. After that, `cmd/intake -link` writes the skeleton. `daily.sh __piece` drafts and fact-checks it. `report.py` appends the entry to `.scratch/daily/<date>/review-queue.md`, and the script commits the draft and that file.

Tests are in `scripts/daily/write_test.go`, with a stand-in for Claude Code and the real `cmd/intake` and `cmd/release` built once:
- Plan for a link, a keyword or a topic: `TestWriteDryRun_ALinkAKeywordAndATopicEachProduceAPlan`. It also checks that the resolving session gets only read-only tools and the required schema.
- Usage and link checks: `TestWrite_NoInputIsAUsageError` and `TestWrite_RefusesALinkThatIsNotAnHTTPAddressBeforeAnySession` (14 bad links). Neither starts a session.
- No Source: `TestWrite_AKeywordWithNoFirstPartySourceStopsAndLeavesTheTreeClean`.
- Dry run: `TestWriteDryRun_WritesNoFileAndMakesNoCommit`.
- Slug: `TestWrite_RefusesASlugAnyPieceAlreadyUses`, for the session's slug and for `SLUG=`.
- Caps: `TestWrite_TheDraftCountsAgainstTheDailyCaps`. Today is full, and `cmd/release -dry` holds the draft.
- Environment, quoting and closed sets: `TestMake_TheAuthorsValuesReachWriteAndLeadUnevaluated` runs the real Makefile with `$(shell …)`, `$(…)` and backtick values for every variable of `write` and `lead`. Nothing is evaluated, and the values arrive exactly as given. Against the old Makefile, `make` ran `$(shell)`. `TestWrite_TheAuthorsOverridesWinAndOutsideTheirClosedSetsAreRefused` checks that overrides outside their set are refused, and the full run below passes a link full of `$`, `;`, `|` and `&` through unchanged.
- Packet, daily instructions, commit and uncommitted changes: `TestWrite_DraftsWithTheDailyStepAndCommitsTheDraftWithItsReviewPacket` (the prompts start with `draft.md` and `check.md`) and `TestWrite_RefusesToStartWithUncommittedTrackedChanges`.
- Docs: README "Writing on request" and runbook §6. `TestRunbook_EveryCommandItNamesExists` passes.
- `make write` and `make daily` were never run for real. Every check used the dry run or the stand-in.
- `make test` passed after the merge. `make lint`: 0 issues. shellcheck and ruff are clean on the changed scripts.

Security audit, by the security-audit checklist:
- `make secrets`: no leaks. `validate-env.sh`: parity OK.
- Shell: every expansion is quoted, and `set -euo pipefail` is on. The only thing sourced is `skeleton.env`, which `resolve.py` wrote with `shlex.quote`.
- The Author's text reaches Python through the environment and prompts through argv. It is never used as a path: the slug and Explainers are regex-checked, and the link is text.
- The resolving session cannot write or run anything. Its output is checked again before the skeleton writer runs.
- No new dependency, no secrets, no harness change.

Left for the Author:
- `make vuln` reports 5 Go standard-library advisories (GO-2026-7052, 7051, 7049, 7039 and 7037). They are already on `feat/news-desk`; this branch adds none.
- The release recipe still writes `REVIEWER="$(REVIEWER)"` and `FILES` into its recipe text (ticket 09). The same `$(value)` and environment treatment would close it.
- The request text is delimited as data in the resolver's prompt. A prompt injection through a fetched page is the same risk `make daily` already has.
- Commit `3ae9955` alone fails `TestMake_…` until `f096d0f` adds the target.

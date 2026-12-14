# 05: `make write`: one Piece from a link, a keyword or a topic

**What to build:** The Author runs `make write` with a link, a keyword or a topic (any one, or several) and gets one draft plus a review packet. A resolving step turns the input into what the daily chooser returns for one pick: the first-party Source, the kind, the beat or Vertical, the slug and the aim (ticket 04). With no link it searches for a first-party Source and stops, writing nothing, when it finds none. The skeleton is started from that link (ticket 03). Drafting and fact-checking are the daily ones, with the same instructions. The draft keeps `draft: true`, has no `verified:`, and is committed with its review packet on the current branch, as `make daily` commits its drafts. The Author can override the kind, the beat or Vertical and, for a Brief, the Explainers it links. A dry run prints the plan and writes nothing.

**Blocked by:** 03 (a skeleton from a link), 04 (`make daily` drafts query-first)

**Status:** ready-for-agent

- [ ] Daily-script seam (a stand-in for Claude Code, no network): a link alone, a keyword alone and a topic alone each produce a plan naming the Source, kind, beat or Vertical, slug and aim
- [ ] No input at all is a usage error; a link that is not an http or https address is refused before any session starts
- [ ] A keyword with no first-party Source found stops with the reason and leaves the working tree clean
- [ ] The dry run writes no file and makes no commit
- [ ] A slug already used by any Piece is refused, as in `make daily`
- [ ] The draft counts against the daily caps: the release step holds it like any other draft over the cap
- [ ] The Author's inputs reach the script through the environment and are quoted everywhere; nothing from them is evaluated by a shell; the security-audit skill's checklist is run and its result noted in the comments
- [ ] Every value `make write` passes on to the skeleton writer (link, kind, Vertical, beat, Explainers, slug) reaches it through the environment or is validated against its closed set first: today the skeleton target writes `ID`, `KIND`, `VERTICAL`, `EXPLAINER` and `BEAT` into its recipe text (ticket 03's comments)
- [ ] The review packet lists what the daily review queue lists for a draft, plus the Author's original input
- [ ] The command refuses to start with uncommitted tracked changes, as `make daily` does
- [ ] The drafting and fact-checking instructions are the daily ones, read from the same files; none is copied
- [ ] README and runbook document the command and its arguments; the runbook test passes
- [ ] An agent never runs `make write` for real outside a test; every check uses the dry run or the stand-in
- [ ] `make test` passes

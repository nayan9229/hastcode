# 07: `make write`: one Piece from a link, a keyword or a topic

**What to build:** The Author runs `make write` with a link, a keyword or a topic (any one, or several) and gets one draft plus a review packet. A resolving step turns the input into what the daily chooser returns for one pick: the first-party Source, the kind, the beat or Vertical, the slug and the aim (ticket 06). With no link it searches for a first-party Source and stops, writing nothing, when it finds none. The skeleton comes from the one skeleton writer, which learns to start from a link that is not in the Intake queue. Drafting and fact-checking are the daily ones, with the same instructions. The draft keeps `draft: true`, has no `verified:`, and is committed with its review packet on the current branch, as `make daily` commits its drafts. The Author can override the kind, the beat or Vertical and, for a Brief, the Explainers it links. A dry run prints the plan and writes nothing.

**Blocked by:** 06 (`make daily` drafts query-first)

**Status:** ready-for-agent

- [ ] Write seam (a stand-in for Claude Code, no network): a link alone, a keyword alone and a topic alone each produce a plan naming the Source, kind, beat or Vertical, slug and aim
- [ ] Write seam: no input at all is a usage error; a link that is not an http or https address is refused before any session starts
- [ ] Write seam: a keyword with no first-party Source found stops with the reason and leaves the working tree clean
- [ ] Write seam: the dry run writes no file and makes no commit
- [ ] Skeleton seam: a skeleton started from a link outside the queue has the same frontmatter as one from a Lead (byline, dates in India time, Source); a Bulletin's document date is required and the 72-hour rule still applies
- [ ] A slug already used by any Piece is refused, as in `make daily`
- [ ] The draft counts against the daily caps: the release step holds it like any other draft over the cap
- [ ] The Author's inputs reach the script through the environment and are quoted everywhere; nothing from them is evaluated by a shell; the security-audit skill's checklist is run and its result noted in the comments
- [ ] The review packet lists what the daily review queue lists for a draft, plus the Author's original input
- [ ] The command refuses to start with uncommitted tracked changes, as `make daily` does
- [ ] README and runbook document the command and its arguments; the runbook test passes
- [ ] An agent never runs `make write` for real outside a test; every check uses the dry run or the stand-in
- [ ] `make test` passes

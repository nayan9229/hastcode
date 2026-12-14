# 04: `make daily` drafts query-first

**What to build:** Every pick `make daily` makes comes with its aim: the primary query, four to six follow-up queries, what the top results lack, and the one table or diagram that fills it. The drafter compiles the draft into that skeleton: the title and the first 60 to 80 words answer the primary query; each follow-up query gets a section, or a sentence inside a Brief's or Bulletin's fixed sections, that opens with its answer. The review queue lists the aim for each draft, so a Reviewer can judge whether the page answers it. The method is written once, in a query-first guide the chooser, the drafter and the editorial skill all point at. It applies to every kind, and only to new drafts.

**Blocked by:** None (can start immediately)

**Status:** ready-for-agent

- [ ] The query-first guide states the seven steps in the spec, the one-Piece-per-event rule with Google's wording on fan-out queries and scaled content abuse, and that queries are built from the Source's own fields and checked by web search, never by fetching a search results page by program
- [ ] Daily-script seam: the chooser's structured result requires the aim for every pick; a dry run prints it per pick
- [ ] Daily-script seam: the drafter's instructions receive the aim and name the guide; the fact-checker's instructions are unchanged in what they check
- [ ] Review-queue seam: each draft's entry lists its primary query, follow-up queries, gap and artifact
- [ ] The aim is never written into the Piece's own text or frontmatter where a Reader could see it
- [ ] The existing limits still hold in a fixture run: a Brief at 250 words, a Bulletin at 250 words with its three sections, the page-size limit for Explainers
- [ ] No live Piece is edited by this change
- [ ] README (daily) and runbook describe the aim in the review queue; the runbook test passes
- [ ] `make daily` is never run for real by an agent; every check uses its dry-run mode
- [ ] `make test` passes

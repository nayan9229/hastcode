# 10: Reviewers on About, in the Editorial Policy and in the review queue

**What to build:** When at least one Reviewer is configured, the About page's "Who writes HastCode" section names each Reviewer with their links, as the people who verify every claim before a Piece is released, above the list of house bylines. The Editorial Policy says Reviewers verify, in place of "one person". With no Reviewer configured, both pages read exactly as today. In the review queue, each draft has a "Reviewer:" line for the person who takes it, beside the "Minutes spent" line, so the Author can see who verified what before releasing.

**Blocked by:** 09 (the Reviewer record)

**Status:** ready-for-agent

- [ ] Build seam: with Reviewers configured, About lists them by name with links; with none, the section is unchanged
- [ ] The Editorial Policy's wording is true in both states and never claims a team, a newsroom or experience nobody has; no AI note or drafting wording (the ai-note rule passes)
- [ ] Build seam: a byline profile that says named Reviewers verify its Pieces (Nadia Okafor's since ticket 06, and the four ticket 08 adds) says so only while a Reviewer is configured; with none, it carries the same accurate sentence the nine existing profiles carry. Ticket 06's profile test is changed to cover both states
- [ ] The nine existing byline profiles say "the one person behind HastCode" today: their wording is changed only if the Author says so in the comments, since they are live pages
- [ ] Review-queue seam: each draft's entry has a blank "Reviewer:" line; the queue's opening paragraph says a Reviewer verifies and the Author releases
- [ ] The minutes report still reads the queue without error
- [ ] `make test` passes

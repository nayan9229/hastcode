# 10: Reviewers on About, in the Editorial Policy and in the review queue

**What to build:** When at least one Reviewer is configured, the About page's "Who writes HastCode" section names each Reviewer with their links, as the people who verify every claim before a Piece is released, above the list of house bylines. The Editorial Policy says Reviewers verify, in place of "one person". With no Reviewer configured, both pages read exactly as today. In the review queue, each draft has a "Reviewer:" line for the person who takes it, beside the "Minutes spent" line, so the Author can see who verified what before releasing.

**Blocked by:** 09 (the Reviewer record)

**Status:** resolved

- [x] Build seam: with Reviewers configured, About lists them by name with links; with none, the section is unchanged
- [x] The Editorial Policy's wording is true in both states and never claims a team, a newsroom or experience nobody has; no AI note or drafting wording (the ai-note rule passes)
- [x] Build seam: a byline profile that says named Reviewers verify its Pieces (Nadia Okafor's since ticket 06, and the four ticket 08 adds) says so only while a Reviewer is configured; with none, it carries the same accurate sentence the nine existing profiles carry. Ticket 06's profile test is changed to cover both states
- [x] The nine existing byline profiles say "the one person behind HastCode" today: their wording is changed only if the Author says so in the comments, since they are live pages
- [x] Review-queue seam: each draft's entry has a blank "Reviewer:" line; the queue's opening paragraph says a Reviewer verifies and the Author releases
- [x] The minutes report still reads the queue without error
- [x] `make test` passes

## Comments

**2026-12-14, resolved** on branch `feat/news-desk-10-reviewers-on-pages`: `ea6afb1` (review queue), `e021895` (About and the Editorial Policy), `350a73c` (byline profiles, README, `site.yaml` comment), `c85d797` (merge of `feat/news-desk` at `b1495f7`, no conflicts).

- How it works: `builder/step_transform_reviewer_wording.go` (transform order 5, before any step that inserts a block). The Markdown in `content/pages/` keeps today's wording; once `reviewers` lists anyone, the step puts Reviewer wording in place of the passages that say one person verifies (About's description and "How we work", the Editorial Policy's "Verification" paragraph). A Bulletin byline's profile is written for the day Reviewers exist; while none is listed the step puts back the nine profiles' sentence. The swap matches text whatever its line wrapping (`markdown.Document.ReplaceProse`). About's "Who writes HastCode" (`views.OwnerSection`) names each Reviewer with their profile links above the house bylines, and with Reviewers the owner sentence becomes "who releases every piece and is accountable". With none, About, the Editorial Policy and every older profile built byte-identical to `f8517f5` (checked by building the repo's content on both).
- Criteria 1 and 2: `builder/reviewers_on_pages_test.go` `TestReviewersOnPages_AboutNamesEachReviewerWithTheirLinksAboveTheBylines`, `_WithNoneAboutNamesNoReviewer`, `_WithReviewersNeitherPageSaysOnePersonVerifies` (also: no team, newsroom, staff or experience claim, no AI or drafting words, no human-only claim), `_WithNoneBothPagesSayWhatTheySayToday`. The ai-note rule passes on both pages (`TestOwner_TheSitesOwnPagesLinkTheSectionAndDescribeBulletins`).
- Criterion 3: `builder/bulletin_byline_test.go` `TestBulletinByline_TheBylinesPageListsItsBulletinsAndSaysItIsAHouseName` now runs each case with no Reviewer and with Reviewers configured; `TestReviewersOnPages_WithNoneNoBylineProfileNamesReviewers` covers every byline in `areaBylines`, so ticket 08's four are covered once added there.
- Criterion 4: the nine profiles are not changed; `TestReviewersOnPages_WithReviewersTheOlderProfilesAreUnchanged`.
- Criteria 5 and 6: `scripts/daily/report_test.go` `TestEachDraftGetsOneBlankReviewerLineBesideItsMinutesLine` and `TestOpeningSaysAReviewerVerifiesAndTheAuthorReleases`; the minutes tests (`scripts/daily/minutes_test.go`, which write queues with report.py and read them back with minutes.py) pass unchanged. The runbook's list of queue lines names the new line.
- Criterion 7: `make test` passed in full after the merge (exit 0); `make lint`: 0 issues.

**For the Author.**

- Once a Reviewer is listed, the nine older profiles still say their Pieces are "researched, verified and edited by the one person behind HastCode". Say here if they should switch to the Reviewer sentence too; the step can take them with a one-line change.
- Ticket 08: the four new profiles must carry Nadia Okafor's exact sentence ("Pieces published under this name are verified by named Reviewers, who check every claim against its Source before release.") for the swap to find it, and be added to `areaBylines` in `builder/house_bylines_test.go`.
- About still says "Every Explainer and Brief is credited to one of HastCode's house bylines" above a list that includes Nadia Okafor, and the Editorial Policy says Bulletins are credited to HastCode itself: ticket 08's wording, not changed here.
- If you edit one of the swapped passages in `content/pages/` or the profile sentence, edit it in the step too; `reviewers_on_pages_test.go` fails until they match.

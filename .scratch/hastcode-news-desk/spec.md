# Spec: A query-first news desk — five bylines on Bulletins, named Reviewers, `make write`

Status: ready-for-agent
Created: 2026-12-14
Glossary: ../../GLOSSARY.md (Bulletin, Brief, Explainer, Piece, Lead, Source, House Byline, Publisher, Owner, Author, Reader, Publication Day, Release)
ADRs: ../../docs/adr/0020-bulletins-cover-technical-changes-and-publish-without-the-two-gates.md (accepted), ../../docs/adr/0021-five-house-bylines-on-bulletins-query-first-drafting-and-named-reviewers.md (accepted; governs), ../../docs/adr/0015-bulletins-one-a-day-credited-to-the-publisher.md, ../../docs/adr/0019-a-house-byline-per-area-and-a-named-verifier-on-every-piece.md, ../../docs/adr/0009-daily-drafting-is-automated-the-author-verifies.md, ../../docs/adr/0012-gap-days-backfilled-by-make-daily-released-by-make-release.md, ../../docs/adr/0014-no-ai-note-is-published.md
Research: ../../docs/research/query-first-news-desk-seo-aeo-gaps.md (site audit, query sample, templates per beat), ../../docs/research/tech-news-section.md (bylines and law §4)
Decided in: the Author's request of 2026-12-14 and the grilling that followed (three rounds; every recommendation accepted).
Open input: the Reviewers' names and profile links (ticket 01).

## Problem Statement

The Author wants organic traffic, on mobile and desktop, and gets almost none: a web search on 2026-12-14 found no hastcode.com page for the site's own titles. Three things hold it back. Pieces are drafted from a Source and shaped for search afterwards, so they answer what the Source says rather than what people ask. The news side of the site is built but switched off, and credits nobody a Reader can follow. And one person verifies every claim, so volume cannot grow. The Author also has no way to say "write about this" for a keyword, a topic or a link: drafting starts only from the Intake queue.

## Solution

Five more House Bylines, one for each Bulletin beat, each a disclosed house name with its own style and its own search questions. Every new draft is compiled query-first: the queries, the gap in today's results and the page's skeleton are settled before any prose. `make daily` does this for each pick, and a new command, `make write`, does it for one keyword, topic or link the Author gives. Real, named Reviewers verify the drafts; `make release` records who verified each Piece and the site shows it. Pieces already live are not touched.

### The five bylines

| Beat | House Byline | Lens | Query templates | What every Piece carries |
|---|---|---|---|---|
| Security | Nadia Okafor | Am I affected, and what do I change today? | `<CVE> am I affected`; `<product> <CVE> fixed version`; `<CVE> <distro>`; `<CVE> how to check if compromised` | Affected-to-fixed version table per release line; dated timeline (report, patch, exploitation, KEV); a "not affected if" list |
| Cloud and developer tools | Tomas Eklund | What changed, and where are its limits? | `<service> <feature> how it works`; `<service> <feature> limits`; `<product> <version> breaking changes` | One limits table with units; a redrawn flow diagram |
| OS, browsers and runtimes | Kenji Hallberg | What breaks when I upgrade? | `<runtime> <version> security fixes`; `<runtime> <version> breaking changes`; `<project> release schedule <year>` | CVE by release-line table; before-and-after behaviour table; release calendar |
| AI platforms | Anjali Subramanian | What changes for a team running this in production? Serving, limits and deprecations, never the launch race | `<engine> <technique> how it works`; `<model> serving requirements`; `<platform> deprecation <date>` | Request-path diagram; table of limits and dates |
| Standards and protocols | Devon Gallagher | What does the specification change, and who must implement it? | `RFC <n> explained`; `<RFC> vs <RFC it updates>`; `<spec> <version> what changed` | Old rule against new rule table; who-must-implement-by-when timeline |

A Bulletin is 250 words at most, so it carries the one artifact that fits (usually the table). The diagram belongs to an Explainer on the same subject.

### The query-first method

Every drafting run settles these, in this order, before any prose:

1. **Source.** One first-party document, read in full; every number, version and timestamp taken with its link.
2. **Primary query.** The exact phrase an engineer types: the entity plus the mechanism or the action.
3. **Follow-up queries.** Four to six that answer engines and "People also ask" expand into: the mechanism, the numbers, the affected versions, the edge case, the action. Built from the byline's templates and the Source's own fields, then checked by web search.
4. **Gap.** What the top results for those queries do not give.
5. **Artifact.** The one table or diagram that fills the gap.
6. **Overlap.** Whether a live Piece already answers it; if so, link it rather than write a second.
7. **Skeleton.** The primary query sets the title and the first 60 to 80 words. Each follow-up query becomes one section, or one sentence of a Brief's or Bulletin's fixed sections, that opens with its answer.

One event becomes one Piece. Queries never become one page each.

## User Stories

### Reading

1. As a Reader, I want a Bulletin to answer my search in its first sentences, so that I get what I came for without scrolling.
2. As a Reader, I want each section to open with its answer, so that I can stop reading at any heading.
3. As a Reader, I want a security Bulletin to carry a table of affected and fixed versions, so that I can find my own version in seconds.
4. As a Reader, I want a named byline on each Bulletin, so that I can follow the voice that covers my area.
5. As a Reader, I want "(house byline)" beside that name, so that I am not misled into thinking it is a real individual.
6. As a Reader, I want each byline's page to say it is a house name and to describe how it covers its beat, so that I know what I am reading.
7. As a Reader, I want each byline's page to list its Bulletins, so that I can read more on the same beat.
8. As a Reader, I want every verified Piece to name the real person who verified it, so that I know who is accountable for its claims.
9. As a Reader, I want the About page to name the Reviewers, so that I can see who checks the site's claims.
10. As a Reader, I want Bulletins to stay technical (no funding, layoffs, earnings, acquisitions, court rulings, government policy or people stories), so that the section stays about systems.
11. As a Reader, I want a Bulletin that needs no action from me to say who can ignore it, so that I do not waste time.
12. As a Reader on a phone, I want the table in a Bulletin to stay readable at narrow widths, so that I can use it without zooming.

### Search engines and answer engines

13. As the Author, I want each new Piece titled on its primary query, so that it can rank for the phrase people type.
14. As the Author, I want each follow-up query answered in its own section, so that answer engines can cite the passage.
15. As the Author, I want one Piece per event, so that the site never trips Google's scaled content abuse policy.
16. As the Author, I want a Bulletin's structured data to name its byline as an Organization and its Reviewer as a Person, so that the markup is true.
17. As the Author, I want no AI note or drafting wording on any page, so that ADR-0014 still holds.

### Drafting each morning

18. As the Author, I want `make daily` to choose each pick together with its primary query, follow-up queries and gap, so that the draft is aimed before it is written.
19. As the Author, I want the drafter to compile the draft into that skeleton, so that the page's structure follows the queries.
20. As the Author, I want the review queue to list each draft's queries, gap and artifact, so that a Reviewer can judge whether the page answers them.
21. As the Author, I want `make daily` to widen its Bulletin choice to technical changes with no action, so that ADR-0020's scope reaches the drafts.
22. As the Author, I want `make daily` to refuse the excluded subjects, so that no draft drifts toward business or policy news.
23. As the Author, I want each Bulletin skeleton to carry its beat's byline, so that I never set it by hand.
24. As the Author, I want the drafter to read the byline's style guide, so that the five beats read differently.
25. As the Author, I want drafts of kinds other than Bulletins to get the same query step, so that Briefs and Explainers gain from it too.
26. As the Author, I want Pieces that are already live left exactly as they are, so that their history and dates do not move.

### Writing on request

27. As the Author, I want `make write` to take a link, so that I can have one document covered today.
28. As the Author, I want `make write` to take a keyword or a topic with no link, so that I can aim at a search I have seen.
29. As the Author, I want a keyword-only run to find a first-party Source and stop when there is none, so that nothing is written from other sites' coverage.
30. As the Author, I want `make write` to choose the kind, the beat or Vertical and the slug, and to let me override each, so that it works with one argument.
31. As the Author, I want `make write` to draft and fact-check with the same instructions as `make daily`, so that there is one set of prompts to keep right.
32. As the Author, I want `make write` to leave a draft and a review packet, never a released Piece, so that verification stays a person's job.
33. As the Author, I want a dry run of `make write`, so that I can see the plan before anything is written.
34. As the Author, I want a draft from `make write` to count against the same daily caps, so that it cannot break the publishing pace.
35. As the Author, I want `make write` to refuse a link that is not an http or https address, so that odd input never reaches a shell or a prompt as a command.

### Review and release

36. As the Author, I want to list the Reviewers in the site's configuration, each with a name and profile links, so that only real, named people can be credited.
37. As a Reviewer, I want a queue entry per draft with its Sources, queries and the drafter's notes, so that I can verify it without asking anyone.
38. As the Author, I want `make release` to take the Reviewer who verified the Pieces it releases, so that the record is written by the Release and by nothing else.
39. As the Author, I want `make release` to refuse a Reviewer who is not configured, so that a typing mistake cannot credit nobody.
40. As the Author, I want Pieces verified before this change to keep showing the Owner, so that old Pieces do not change.
41. As the Author, I want the build to fail a Piece whose recorded Reviewer is not configured, so that the site never shows a name it cannot back.
42. As the Author, I want agents barred from writing the Reviewer field, as they are barred from `verified:`, so that only a person's Release creates the record.
43. As the Author, I want the release commit to name the Reviewer, so that git history shows who verified what.
44. As the Author, I want About and the Editorial Policy to say Reviewers verify, from the day the first one does, so that the pages are true.

### Turning it on

45. As the Author, I want the runbook's "Turning Bulletins on" to drop the two gates and keep the lawyer question as advice, so that it matches ADR-0020.
46. As the Author, I want everything here to work while Bulletins are switched off, on drafts and Previews, so that I can check it before any Reader sees it.

## Decisions

Confirmed by the Author on 2026-12-14.

1. The five names above. Checked by web search on 2026-12-14 against known technology writers; none matched. They are ordinary names that private people share.
2. "(house byline)" shows beside the name on Bulletins only; the nine existing bylines are unchanged (ticket 04).
3. A Reviewer is a real person who verifies a draft; the Author is the person who releases, and is a Reviewer for a Piece they verify themselves (GLOSSARY).
4. Reviewers are named publicly with profile links (tickets 08, 09).
5. The Author runs every Release, naming the Reviewer; a Reviewer never runs one (ticket 08).
6. "My web portal AI agent" means the instructions this repo's drafting runs read, not a separate product (tickets 05, 06, 07).
7. One Bulletin a Publication Day stays until indexing recovers (no ticket; a later ADR).
8. Indexing (ticket 10) comes before turning Bulletins on; tickets 02 and 06 are built meanwhile.
9. A Bulletin with no action says who is affected and who can ignore it in its middle section (ticket 03).

## Implementation Decisions

- **Bylines by beat.** The site configuration's byline mapping gains one entry per Bulletin beat. The skeleton writer puts the beat's byline in a Bulletin's `author`. The existing byline rule in the build extends to Bulletins: a Bulletin without its beat's byline fails. No switch-over day is needed, since no Bulletin is live.
- **Bulletin rendering.** A Bulletin shows its byline, linked to the byline's page, with "(house byline)" beside it. Its structured data names the byline as an Organization author and HastCode as publisher. The byline's page lists its Bulletins.
- **Style guides are the persona.** Each byline gets an Author file (organization kind, the standard disclosure) and a style guide in the shape of the nine existing ones: area, lens, voice, how a piece opens, structure, signature moves, what it avoids, how it differs, plus its query templates and artifact from the table above. The disclosure on the new profiles says named Reviewers verify, not "one person".
- **Query-first lives in one guide.** A single editorial guide holds the method. The chooser, the drafter and the editorial skill point at it; none repeats it.
- **The chooser returns the aim.** Its structured result gains, per pick, the primary query, the follow-up queries, the gap and the artifact. The drafter receives them with the angle. The review-queue report prints them.
- **`make write` reuses the daily pipeline.** One resolving session turns the Author's input into what the chooser would have returned for one pick (Source, kind, beat or Vertical, slug, the aim). The skeleton comes from the one skeleton writer, which learns to start from a link that is not in the Intake queue. Drafting and fact-checking are the daily ones. The Author's inputs are untrusted text: passed through the environment, validated, never evaluated.
- **Reviewer record.** The site configuration lists Reviewers (slug, name, profile links). Release takes one Reviewer for the Pieces it releases and writes it beside `verified:`. The "Verified by" line and `reviewedBy` use the Piece's Reviewer when it has one and the Owner otherwise. A build rule fails an unknown Reviewer.
- **Scope and beat (ADR-0020).** The beat list changes in its Go source of truth and in every copy in one change. The Bulletin-or-Brief rule is restated wherever it is written.
- **Guardrail.** The hook that refuses agent edits to `verified:` must also refuse the Reviewer field. Agents cannot edit hooks, so that part is the Author's.

## Testing Decisions

- A good test here checks what a Reader, the Author or a search engine sees: the rendered page, the structured data, the command's printed plan, the review queue's text. Never the internals of a step.
- **Build seam** (a small site built in a test, pages queried): the byline rule on Bulletins, the "(house byline)" label, Organization author, the Reviewer line and `reviewedBy`, the unknown-Reviewer rule, the Owner fallback on older Pieces. Prior art: the byline-area, house-bylines, owner and bulletin tests in the builder.
- **Release seam** (the release command run over fixture content): the Reviewer is written with `verified:`, an unknown Reviewer is refused before anything changes, a dry run prints it. Prior art: the release command's tests.
- **Daily seam** (the daily script run dry with a stand-in for Claude Code): the chooser's schema carries the aim, the drafter's prompt receives it, the review queue prints it. Prior art: the daily script's dry-run and report tests.
- **Write seam** (the same stand-in): a link, a keyword and a topic each produce a plan; no link and no Source stops; a bad link is refused; nothing is released.
- **Skeleton seam**: a Bulletin skeleton carries its beat's byline; a skeleton can start from a link outside the queue. Prior art: the intake pick tests.
- Docs are tested: the runbook test must pass with the new command and the changed "Turning Bulletins on".
- No test calls the network or a real model.

## Out of Scope

- Rewriting, re-crediting or re-dating any live Piece.
- Turning `bulletins_enabled` on, verifying, releasing or publishing: the Author's.
- Raising the cap of one Bulletin a day.
- A photo, biography or credentials for any byline.
- Reading Search Console, Trends or Bing by program; scraping any search results page.
- The site fixes from the research (HTTPS redirect, Author page descriptions, a related block on Briefs, title suffix, WebSub ping, where an Explainer's TL;DR sits). Each is its own small ticket elsewhere.
- A separate web product that hosts agents.

## Further Notes

- Indexing comes first. The Author's Search Console screenshot of 2026-12-14 lists 28 indexed addresses against 145 in the sitemap: 15 Pieces (14 of them published in October), 10 pages of the retired community, and the home page twice. About 100 Pieces published since October are not indexed, and new Pieces will meet the same wall whatever their bylines. Ticket 10.
- Tickets 02 and 06 can start now. Tickets 08 and 09 wait for the Reviewers' names (ticket 01).
- The legal question on India's IT Rules is open by the Author's decision (ADR-0020). Nothing here answers it.

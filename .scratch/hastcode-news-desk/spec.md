# Spec: A query-first news desk — five bylines on Bulletins, named Reviewers, `make write`

Status: ready-for-agent
Created: 2026-12-14
Glossary: ../../GLOSSARY.md (Bulletin, Brief, Explainer, Piece, Lead, Source, House Byline, Publisher, Owner, Author, Reviewer, Reader, Publication Day, Release)
ADRs: ../../docs/adr/0020-bulletins-cover-technical-changes-and-publish-without-the-two-gates.md (accepted), ../../docs/adr/0021-five-house-bylines-on-bulletins-query-first-drafting-and-named-reviewers.md (accepted; governs), ../../docs/adr/0015-bulletins-one-a-day-credited-to-the-publisher.md, ../../docs/adr/0019-a-house-byline-per-area-and-a-named-verifier-on-every-piece.md, ../../docs/adr/0009-daily-drafting-is-automated-the-author-verifies.md, ../../docs/adr/0012-gap-days-backfilled-by-make-daily-released-by-make-release.md, ../../docs/adr/0014-no-ai-note-is-published.md
Research: ../../docs/research/query-first-news-desk-seo-aeo-gaps.md (site audit, query sample, templates per beat), ../../docs/research/tech-news-section.md (bylines and law §4)
Decided in: the Author's request of 2026-12-14 and the grilling that followed (three rounds; every recommendation accepted).
Open input: the Reviewers' names and profile links (ticket 11).
Tickets: issues/01 to issues/13.

## Problem Statement

The Author wants organic traffic, on mobile and desktop, and gets almost none. On 2026-12-14 Search Console listed 28 indexed addresses against 145 in the sitemap. Fifteen are Pieces, fourteen of them from October; ten are pages of the retired community; 121 addresses of today's site are "Discovered – currently not indexed" and have never been fetched. Google is hardly crawling the site.

Inside the repo, three things hold the site back once it is crawled. Pieces are drafted from a Source and shaped for search afterwards, so they answer what the Source says and not what people ask. The news side of the site is built but switched off, and credits nobody a Reader can follow. And one person verifies every claim, so nothing can grow without that person's hours. The Author also has no way to say "write about this" for a keyword, a topic or a link: drafting starts only from the Intake queue.

## Solution

Five more House Bylines, one for each Bulletin beat, each a disclosed house name with its own style and its own search questions. Every new draft is compiled query-first: the queries, the gap in today's results and the page's skeleton are settled before any prose. `make daily` does this for each pick, and a new command, `make write`, does it for one keyword, topic or link the Author gives. Real, named Reviewers verify the drafts; `make release` records who verified each Piece and the site shows it. Bulletins cover any technical change, on five beats, and stay switched off until the Author turns them on. Pieces already live are not touched.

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
6. **Overlap.** Whether a live Piece already answers it; if so, link it and do not write a second.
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
13. As a Reader, I want the fifth beat to cover specifications and protocols, so that I can follow RFCs and language standards in one place.

### Search engines and answer engines

14. As the Author, I want each new Piece titled on its primary query, so that it can rank for the phrase people type.
15. As the Author, I want each follow-up query answered in its own section, so that answer engines can cite the passage.
16. As the Author, I want one Piece per event, so that the site never trips Google's scaled content abuse policy.
17. As the Author, I want a Bulletin's structured data to name its byline as an Organization and its Reviewer as a Person, so that the markup is true.
18. As the Author, I want no AI note or drafting wording on any page, so that ADR-0014 still holds.
19. As the Author, I want the drafting run never to fetch a search results page by program, so that the site stays inside the search engines' terms.

### Drafting each morning

20. As the Author, I want `make daily` to choose each pick together with its primary query, follow-up queries, gap and artifact, so that the draft is aimed before it is written.
21. As the Author, I want the drafter to compile the draft into that skeleton, so that the page's structure follows the queries.
22. As the Author, I want the review queue to list each draft's queries, gap and artifact, so that a Reviewer can judge whether the page answers them.
23. As the Author, I want `make daily` to choose Bulletins for technical changes that need no action, so that ADR-0020's scope reaches the drafts.
24. As the Author, I want `make daily` to refuse the excluded subjects, so that no draft drifts toward business or policy news.
25. As the Author, I want one rule for choosing between a Brief and a Bulletin, stated the same way everywhere, so that a Lead never becomes both.
26. As the Author, I want each Bulletin skeleton to carry its beat's byline, so that I never set it by hand.
27. As the Author, I want the build to fail a Bulletin without its beat's byline, so that a wrong credit cannot be published.
28. As the Author, I want the drafter to read the byline's style guide, so that the five beats read differently.
29. As the Author, I want drafts of kinds other than Bulletins to get the same query step, so that Briefs and Explainers gain from it too.
30. As the Author, I want Pieces that are already live left exactly as they are, so that their history and dates do not move.

### Writing on request

31. As the Author, I want `make write` to take a link, so that I can have one document covered today.
32. As the Author, I want `make write` to take a keyword or a topic with no link, so that I can aim at a search I have seen.
33. As the Author, I want a keyword-only run to find a first-party Source and stop when there is none, so that nothing is written from other sites' coverage.
34. As the Author, I want `make write` to choose the kind, the beat or Vertical and the slug, and to let me override each, so that it works with one argument.
35. As the Author, I want `make write` to draft and fact-check with the same instructions as `make daily`, so that there is one set of prompts to keep right.
36. As the Author, I want `make write` to leave a draft and a review packet, never a released Piece, so that verification stays a person's job.
37. As the Author, I want a dry run of `make write`, so that I can see the plan before anything is written.
38. As the Author, I want a draft from `make write` to count against the same daily caps, so that it cannot break the publishing pace.
39. As the Author, I want `make write` to refuse a link that is not an http or https address, so that odd input never reaches a shell or a prompt as a command.
40. As the Author, I want `make write` to refuse a slug another Piece uses, so that it never overwrites one.

### Review and release

41. As the Author, I want to list the Reviewers in the site's configuration, each with a name and profile links, so that only real, named people can be credited.
42. As a Reviewer, I want a queue entry per draft with its Sources, queries and the drafter's notes, so that I can verify it without asking anyone.
43. As a Reviewer, I want a line in the queue for my name on each draft I take, so that the Author knows who verified it.
44. As the Author, I want `make release` to take the Reviewer who verified the Pieces it releases, so that the record is written by the Release and by nothing else.
45. As the Author, I want `make release` to refuse a Reviewer who is not configured, so that a typing mistake cannot credit nobody.
46. As the Author, I want to release two Reviewers' drafts on one day, each under the right name, so that the record stays true when the work is shared.
47. As the Author, I want Pieces verified before this change to keep showing the Owner, so that old Pieces do not change.
48. As the Author, I want the build to fail a Piece whose recorded Reviewer is not configured, so that the site never shows a name it cannot back.
49. As the Author, I want agents barred from writing the Reviewer field, as they are barred from `verified:`, so that only a person's Release creates the record.
50. As the Author, I want the release commit to name the Reviewer, so that git history shows who verified what.
51. As the Author, I want About and the Editorial Policy to say Reviewers verify, from the day one is configured, so that the pages are true.
52. As the Author, I want both pages unchanged while no Reviewer is configured, so that they never claim people who are not there. Their byline sentences changed with the five bylines (ticket 08); only the Reviewer wording waits for a Reviewer.

### Turning it on

53. As the Author, I want the runbook's "Turning Bulletins on" to drop the two gates and keep the lawyer question as advice, so that it matches ADR-0020.
54. As the Author, I want everything here to work while Bulletins are switched off, on drafts and Previews, so that I can check it before any Reader sees it.
55. As the Author, I want an indexing checklist with what Search Console showed, so that I know what to do before adding volume.

## Implementation Decisions

Decided with the Author on 2026-12-14:

1. The five names in the table above. Checked by web search against known technology writers; none matched. They are ordinary names that private people share.
2. "(house byline)" shows beside the name on Bulletins only; the nine existing bylines are unchanged.
3. A Reviewer is a real person who verifies a draft; the Author is the person who releases, and is a Reviewer for a Piece they verify themselves.
4. Reviewers are named publicly with profile links.
5. The Author runs every Release, naming the Reviewer; a Reviewer never runs one.
6. "My web portal AI agent" means the instructions this repo's drafting runs read, not a separate product.
7. One Bulletin a Publication Day stays until indexing recovers.
8. Indexing work comes before turning Bulletins on; the build work goes on meanwhile.
9. A Bulletin with no action says who is affected and who can ignore it in its middle section.

How it is built:

- **Bylines by beat.** The site configuration's byline mapping gains one entry per Bulletin beat. The skeleton writer puts the beat's byline in a Bulletin's `author`. Today the build refuses any `author` on a Bulletin; that rule is replaced by the existing byline rule, extended to Bulletins: a Bulletin without its beat's byline fails. No switch-over day is needed, since no Bulletin is live.
- **Bulletin rendering.** A Bulletin shows its byline, linked to the byline's page, with "(house byline)" beside it. Its structured data names the byline as an Organization author and HastCode as publisher. The byline's page lists its Bulletins.
- **Style guides are the persona.** Each byline gets an Author file (organization kind, the standard disclosure) and a style guide in the shape of the nine existing ones: area, lens, voice, how a piece opens, structure, signature moves, what it avoids, how it differs, research basis, plus its query templates and artifact from the table above. The disclosure on the new profiles says named Reviewers verify, not "one person", once a Reviewer is configured; until then it keeps the one-person sentence the older profiles carry (ticket 10).
- **Query-first lives in one guide.** A single editorial guide holds the method. The chooser, the drafter and the editorial skill point at it; none repeats it.
- **The chooser returns the aim.** Its structured result gains, per pick, the primary query, the follow-up queries, the gap and the artifact. The drafter receives them with the angle. The review-queue report prints them. The aim is never written where a Reader could see it.
- **`make write` reuses the daily pipeline.** One resolving session turns the Author's input into what the chooser would have returned for one pick (Source, kind, beat or Vertical, slug, the aim). The skeleton comes from the one skeleton writer, which learns to start from a link that is not in the Intake queue. Drafting and fact-checking are the daily ones. The Author's inputs are untrusted text: passed through the environment, validated, quoted, never evaluated.
- **Reviewer record.** The site configuration lists Reviewers (a short identifier, a name, profile links). The release command takes one Reviewer for the Pieces it releases and writes it beside `verified:`; it is the only writer. The "Verified by" line and `reviewedBy` use the Piece's Reviewer when it has one and the Owner otherwise. A build rule fails an unknown Reviewer.
- **Scope and beat (ADR-0020).** The beat list changes in its Go source of truth and in every copy in one change. The Bulletin-or-Brief rule is restated wherever it is written: a Brief when a live Explainer teaches the event's lesson, otherwise a Bulletin when the Lead is a technical change in scope.
- **Guardrail.** The edit hook refuses changes to a line that starts with `verified:` exactly, so it would not catch a separate Reviewer field. Agents cannot edit hooks; extending it is the Author's.
- **Layers.** New behaviour in the build is a new step file; dependencies keep pointing down (ADR-0018).

## Testing Decisions

A good test here checks what a Reader, the Author or a search engine sees: the rendered page, the structured data, a command's printed plan, the review queue's text. Never the internals of a step. No test calls the network or a real model. Four seams, all of which exist today:

- **Build seam**: a small site built in a test, its pages queried. Covers the byline rule on Bulletins, the "(house byline)" label, the Organization author, the Reviewer line and `reviewedBy`, the unknown-Reviewer rule, the Owner fallback on older Pieces, the renamed beat, About and the Editorial Policy with and without Reviewers. Prior art: the byline-area, house-bylines, owner, static-pages and bulletin tests in the builder.
- **Release seam**: the release command run over fixture content. Covers the Reviewer written with `verified:`, an unknown Reviewer refused before anything changes, the dry run's plan, and no change in behaviour while no Reviewer is configured. Prior art: the release command's own tests, and the daily tests that hand the script a built release binary.
- **Daily-script seam**: the daily script run with a stand-in for Claude Code and a built release binary, in dry-run mode or over a scratch repository. Covers the chooser's schema carrying the aim, the drafter's prompt receiving it, the review queue printing it, the restated Bulletin-or-Brief rule and exclusions in the prompts. `make write` is tested at this same seam with the same stand-in: a link, a keyword and a topic each produce a plan; no Source stops the run; a bad link is refused; nothing is released. Prior art: the daily dry-run tests and the review-queue report tests.
- **Skeleton seam**: the Intake pick over fixture Leads. Covers a Bulletin skeleton carrying its beat's byline, and a skeleton started from a link outside the queue. Prior art: the pick and pick-byline tests.

Docs are tested: the runbook test must pass with the new command and the changed "Turning Bulletins on".

## Out of Scope

- Rewriting, re-crediting or re-dating any live Piece.
- Turning `bulletins_enabled` on, verifying, releasing or publishing: the Author's.
- Raising the cap of one Bulletin a day.
- A photo, biography or credentials for any byline.
- Reading Search Console, Trends or Bing by program; fetching any search results page by program.
- Making Google crawl the site: requesting indexing, links from other sites, the HTTPS redirect and removing the retired community's addresses are the Author's actions (ticket 12), outside the repo.
- The site fixes from the research (Author page descriptions, a related block on Briefs, title suffix, WebSub ping, where an Explainer's TL;DR sits). Each is its own small ticket elsewhere.
- A separate web product that hosts agents.
- The legal question on India's IT Rules, open by the Author's decision (ADR-0020).

## Further Notes

- **Indexing comes first.** Search Console on 2026-12-14: 28 indexed; 490 "Crawled – currently not indexed" and 28 "Google chose different canonical", whose examples are all addresses of the retired community last crawled before the switch; 121 "Discovered – currently not indexed", whose examples are today's pages, never fetched. The home page and indexed Pieces already link to the newer Pieces, so internal links are not the cause. The likely cause, inferred, is the domain's record: about 550 community pages Google mostly declined, and no links from other sites. Ticket 12 holds the numbers and the Author's actions.
- **What this spec can and cannot do for traffic.** Query-first drafting aims new Pieces at searches people make, which is what earns crawling over time. More Pieces alone do not: until "Discovered" falls, each new one joins the same queue.
- **Order of work.** Tickets 01, 03, 04, 06 and 09 can start now, and so can the Author's ticket 12. The Reviewer code (09, 10) is built and tested with fixture Reviewers; the real ones are the Author's to add (ticket 11). A Bulletin's 250-word limit counts table cells, so a version table is kept to the release lines that matter (ticket 06).

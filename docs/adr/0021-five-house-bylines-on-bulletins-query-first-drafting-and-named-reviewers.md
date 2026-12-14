---
status: accepted
date: 2026-12-14
amends: ADR-0009, ADR-0015, ADR-0019
---

# Five House Bylines on Bulletins, query-first drafting, and named Reviewers

Search and answer engines send HastCode almost no Readers: on 2026-12-14 a web search found no hastcode.com page for the site's own titles (`docs/research/query-first-news-desk-seo-aeo-gaps.md`). Pieces are drafted from a Source first and shaped for search afterwards, Bulletins are credited to nobody a Reader can follow, and one person verifies everything, which caps how much can be published. On 2026-12-14 the Author asked for five more named bylines for the latest technology news, for drafts compiled from what people search, for real people to review every draft, for a command that drafts one Piece from a keyword, topic or link, and for all of it to apply to new Pieces only.

In the grilling session that followed, on the same day, the Author decided:

- **Five more House Bylines, one per Bulletin beat.** Nadia Okafor (security), Tomas Eklund (cloud and developer tools), Kenji Hallberg (OS, browsers and runtimes), Anjali Subramanian (AI platforms), Devon Gallagher (standards and protocols; the beat ADR-0020 renamed). A Bulletin carries its beat's byline, written by `make lead` and enforced by the build, in place of the Publisher credit of ADR-0015. No Bulletin is live yet, so none changes hands.
- **Disclosed exactly like the nine.** Each profile says it is a house byline and not a real individual. No photo, biography, employer, credentials or "I"; an Organization in the structured data, never a Person; its own style guide under the shared voice guide. On a Bulletin the words "(house byline)" show beside the name, as ADR-0015 required.
- **Query-first drafting for every new Piece.** Before any prose, the drafting run writes down the primary query, four to six follow-up queries, what the top results lack, and the one table or diagram that fills it. The primary query sets the title and the first 60 to 80 words; each follow-up becomes one section that opens with its answer. One event becomes one Piece: never one page per query, which Google names as scaled content abuse. `make daily` does this for each pick and lists the queries in the review queue. Pieces already live are not rewritten.
- **`make write` drafts one Piece on request.** The Author gives a link, a keyword or a topic, any one of them. With no link the run finds a first-party Source and stops when there is none. It runs the same drafting and fact-checking as `make daily`, leaves a draft and a review packet, and counts against the same daily caps.
- **Named Reviewers verify.** A Reviewer is a real person, named on the site with their own profile links, who checks every claim of a draft against its Sources. `make release` records which Reviewer verified each Piece, the Piece shows "Verified by" that person, and its structured data names them as `reviewedBy`. Pieces verified before this keep the Owner's name. The Author still runs every Release, and no agent sets the Reviewer or `verified:`.
- **The pages say what is true.** About and the Editorial Policy stop saying one person verifies everything on the day the first Reviewer verifies a Piece, and list the Reviewers by name.

- **Indexing before volume.** On 2026-12-14 Search Console listed 28 indexed addresses against 145 in the sitemap, and about 100 Pieces published since October were not among them. The Author works on that before turning Bulletins on, and one Bulletin a Publication Day stays until it recovers.

Unchanged: first-party Sources and a link on every claim; no AI note is published (ADR-0014); the cap of two Explainers and Briefs a day; `bulletins_enabled` stays the Author's switch. Not yet given: who the Reviewers are.

## Considered options

- **Bylines presented as real writers, with photos and biographies**: invented people with implied experience are deception under Google's spam policies and the AdSense rules, and the research found no ranking gain from a name alone.
- **Keep Bulletins credited to the Publisher**: the lowest risk, and ADR-0015's choice. The Author chose named bylines again, for a voice per beat that a Reader can follow.
- **One page per search query**: more pages for the same event, and the pattern Google's AI optimization guide warns against by name.
- **Unnamed Reviewers**: more verification time, but no one a Reader or a search engine can identify, and the site would still say nothing true about who checks its claims.
- **Reviewers run their own Release**: more people who can publish; a Release stays one person's decision (ADR-0012).

## Consequences

- Trust rests on the Reviewers, not on the bylines: five more house names add variety and nothing else.
- The names were checked by web search on 2026-12-14 against known technology writers and none matched. They are ordinary names, so private people share them. "Kenji Takahashi", first proposed, was dropped because an active computer-science researcher has that name.
- ADR-0019's "No Reviewed-by block: nobody but the Author reviews" is reversed once a Reviewer exists. GLOSSARY.md gains "Reviewer", and "Author" becomes the person who releases, who is also a Reviewer for a Piece they verify themselves.
- Verification capacity grows with the Reviewers, but the caps do not: more than one Bulletin a day needs a later ADR.
- No tool gives search demand for an event under 48 hours old, so the queries are built from the Source's own fields (product, version, identifier) and checked by hand. Search Console shows afterwards which earned impressions.
- A Reviewer who leaves stays named on the Pieces they verified.

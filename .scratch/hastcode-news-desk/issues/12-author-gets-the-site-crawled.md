# 12: The Author gets the site crawled before adding volume

**What to build:** Nothing in the repo. The Author takes the actions below in Search Console, Cloudflare and Bing, and notes what changes. Bulletins stay off until "Discovered – currently not indexed" starts to fall (ticket 13).

**Blocked by:** None (can start immediately)

**Status:** resolved

- [x] Search Console, Pages: note the indexed list, and each "Not indexed" reason with its count
- [x] Open "Crawled – currently not indexed", "Discovered – currently not indexed" and "Duplicate, Google chose different canonical than user", and note their example addresses
- [x] Search Console, Settings, Crawl stats: note the crawl requests a day over the last 90 days, and anything listed under Host status (robots.txt, DNS, server connectivity)
- [x] Search Console, Sitemaps: note the status and "Discovered pages" of `sitemap.xml`, and the date Google last read it
- [x] Search Console, Security & Manual actions: note whether any manual action is listed
- [x] Cloudflare, SSL/TLS, Edge Certificates: turn on Always Use HTTPS; `make crawl-check` then shows the redirect
- [x] Search Console, URL Inspection, Request indexing, a few a day, in this order: `/about/`, the six Vertical hubs, then the Pieces most worth finding
- [x] Search Console, Removals: a temporary removal for the `/video/` prefix, so the ten old community pages still indexed leave results now and not whenever Google next crawls them
- [x] Links from outside: share the strongest Explainers where engineers read; note where, and any that were picked up
- [x] Bing Webmaster Tools: import the site from Search Console and note the indexed count
- [x] Each week, note the "Discovered – currently not indexed" and indexed counts in the comments
- [x] Do not press "Validate fix" on any row until something has been fixed

## Comments

**2026-12-14, the indexed list (the Author's screenshot).** 28 addresses, flat at 24 to 28 since 2026-10-18, against 145 in the sitemap.

- 10 are `/video/…` addresses of the retired community (an election, a spa product, a robot vacuum). They answer 404 with `noindex` today, as ADR-0001 decided; Google last crawled them between August and October and has not dropped them.
- 1 is `http://hastcode.com/`, indexed beside `https://hastcode.com/`: plain HTTP still answers 200.
- 2 are the home page and the Briefs index.
- 15 are Pieces: 9 of the 10 Repo Profiles, 5 other Explainers, 1 Brief. Every one of the 14 Explainers was published in October. About 100 Pieces published since are not in the list.

**2026-12-14, "Why pages aren't indexed" (the Author's screenshot).** 697 addresses not indexed. No validation started on any row.

| Reason | Source | Pages |
|---|---|---|
| Crawled – currently not indexed | Google systems | 490 |
| Discovered – currently not indexed | Google systems | 121 |
| Duplicate, Google chose different canonical than user | Google systems | 28 |
| Not found (404) | Website | 27 |
| Excluded by 'noindex' tag | Website | 18 |
| Duplicate without user-selected canonical | Website | 8 |
| Page with redirect | Website | 5 |
| Alternate page with proper canonical tag | Website | 0 |

**2026-12-14, the example addresses (three more screenshots; the first ten rows of each list).**

- "Crawled – currently not indexed" (490): every example is a retired community address, `/video/…` and one `/brand/…`, last crawled between 1 September and 15 October. They answer 404 today. Google has not fetched them since the switch, so it has not yet seen that they are gone.
- "Duplicate, Google chose different canonical than user" (28): every example is a `/video/…` address, last crawled between 9 September and 20 October. Not a fault in the build.
- "Discovered – currently not indexed" (121): today's site. The examples are `/about/`, the AI/ML Systems hub and eight Explainers, each with "Last crawled: N/A". Google has the addresses and has never fetched them.

So nothing found is wrong with the pages. Google is hardly crawling the site. Checked the same day: the home page (crawled 8 December) and two indexed Pieces already link to Pieces published in November and December, so missing internal links are not the cause, and no builder ticket follows from this. The likely reason, inferred and not shown by the report, is the domain's record: about 550 community pages, most of which Google crawled and declined, and no links from other sites.

**2026-12-15, resolved.** The Author reports every action above done.

Verified from the repo, against the live site:

- Always Use HTTPS is on. `http://hastcode.com/` and `http://www.hastcode.com/` answer 301 to https. `make crawl-check` passes all 26 checks, including both redirects, robots.txt for every search and AI crawler, and 200 on `/` and `/sitemap.xml` for each.
- `/video/` addresses answer 404.

Not verifiable from here: the Search Console steps (Crawl stats, Sitemaps, Manual actions, Request indexing, the `/video/` removal), the Bing import, and the outside links. The readings those steps asked to note (crawl requests a day, Host status, the sitemap's status and discovered count, any manual action, Bing's indexed count, where links were shared) are not recorded in this ticket. Add them here if you want a baseline.

The weekly "Discovered – currently not indexed" and indexed counts are an ongoing habit, not a step. Note them in ticket 13's comments from now on. The baseline is 121 and 28, from 2026-12-14.

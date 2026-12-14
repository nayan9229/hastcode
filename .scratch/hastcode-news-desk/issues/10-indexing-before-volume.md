# 10: Get the live Pieces indexed before adding volume

**What to build:** Nothing in the repo yet. The Author reads Search Console and takes the actions below; what they find decides whether any builder ticket follows.

**Blocked by:** None (can start immediately)

**Status:** ready-for-human

What Search Console showed on 2026-12-14 (the Author's screenshot, read as the indexed-pages list; the report's heading was not in the picture): 28 addresses, flat at 24 to 28 since 2026-10-18, against 145 in the sitemap.

- 10 are `/video/…` addresses of the retired community (an election, a spa product, a robot vacuum). They answer 404 with `noindex` today, as ADR-0001 decided; Google last crawled them between August and October and has not dropped them.
- 1 is `http://hastcode.com/`, indexed beside `https://hastcode.com/`: plain HTTP still answers 200.
- 2 are the home page and the Briefs index.
- 15 are Pieces: 9 of the 10 Repo Profiles, 5 other Explainers, 1 Brief. Every one of the 14 Explainers was published in October. About 100 Pieces published since are not in the list.

So Google indexed the first wave and almost nothing after it. More Pieces and more bylines will not change that by themselves.

- [ ] Search Console, Pages, "Not indexed": note each reason with its count under `## Comments` ("Crawled – currently not indexed", "Discovered – currently not indexed", "Not found (404)", and any other)
- [ ] Search Console, Security & Manual actions: note whether any manual action is listed
- [ ] Cloudflare, SSL/TLS, Edge Certificates: turn on Always Use HTTPS; `make crawl-check` then shows the redirect
- [ ] Search Console, Removals: a temporary removal for the `/video/` prefix, so the old community pages leave results now and not whenever Google next crawls them
- [ ] URL Inspection on five Pieces published in November and December: note the coverage state of each, and request indexing
- [ ] Bing Webmaster Tools: import the site from Search Console and note the indexed count
- [ ] With the reasons known, decide in the comments whether a builder ticket follows (internal links to new Pieces from the indexed ones, a related block on Briefs, Author page descriptions: the research's Part A gaps 2 and 4)

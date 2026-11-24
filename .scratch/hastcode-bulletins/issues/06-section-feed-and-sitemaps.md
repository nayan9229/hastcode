# 06: Section, feed and sitemaps

**What to build:** When `bulletins_enabled` is on and at least one Bulletin is live, Readers and crawlers can find Bulletins: a Bulletins index at `/bulletins/` (newest first), a "Bulletins" link in the main menu, a Bulletins feed (and Bulletins in the site feed if Briefs are there), Bulletins in the news sitemap for their first two days, in `sitemap.xml`, in `sitemap.md`, in the IndexNow and WebSub changed-URL artefacts, and in site search. When the switch is off, or no Bulletin is live, none of these exist and no page links to them. The label is "Bulletins"; the word "News" is not used. Spec: `../spec.md` (stories 1, 10–11, 13, 15–17, 54; "Pages").

**Blocked by:** 03 (Tracer: one draft Bulletin, end to end)

**Status:** resolved

- [x] Build-seam test, switch on with live Bulletins: index lists them newest first; menu link present; feed valid with every live Bulletin; news sitemap holds only those under two days old; `sitemap.xml`, `sitemap.md`, IndexNow and WebSub artefacts include them; the search index includes them
- [x] Build-seam test, switch off (or on with only drafts): no index, menu link, feed, or sitemap/IndexNow/WebSub entry; internal-link check passes
- [x] The 52 KB `html-size` gate still passes on every page (the menu link adds bytes to every page: measure and record headroom)
- [x] No page says "News"
- [x] README (Feeds, sitemaps, robots and IndexNow; Search; Routes and caching if a route is added) updated
- [x] `make test` passes; a production build over today's `content/` passes with the switch off

## Comments

**2026-11-24, resolved.** Merged as `521cb20` ("Merge 06: Section, feed and sitemaps"); the work is `b3c1abf` and `f35caf8` (each live test fixture gets a fresh Lead). Review fix: `5a68fa8` (`bulletinsLive()` is now `bulletinsSectionOn()`). Checked at `66f6118`: the 13 tests in `builder/bulletins_section_test.go` pass (index newest first and paged, menu link, breadcrumb, both feeds, news sitemap under two days, `sitemap.xml` and `sitemap.md`, IndexNow and WebSub, search, `llms.txt`, no "News" in feeds or agent files, and the whole section absent with the switch off or only drafts), and `TestBulletins_NoPageSaysNews`; a production build over today's `content/` with the switch off passes, `html-size` included, and writes no `/bulletins/`. Headroom is recorded in README ("The Bulletins section") and in `b3c1abf`: the menu link costs every page 36 bytes; the largest page was 349 bytes under 52 KB with it and 385 without on 2026-11-24; `TestBulletinsMenu_CostsAPageAtMost40Bytes` guards the cost. "Routes and caching" needed no change: no route rule was added. Left over: nothing.

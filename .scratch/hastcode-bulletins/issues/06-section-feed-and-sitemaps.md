# 06: Section, feed and sitemaps

**What to build:** When `bulletins_enabled` is on and at least one Bulletin is live, Readers and crawlers can find Bulletins: a Bulletins index at `/bulletins/` (newest first), a "Bulletins" link in the main menu, a Bulletins feed (and Bulletins in the site feed if Briefs are there), Bulletins in the news sitemap for their first two days, in `sitemap.xml`, in `sitemap.md`, in the IndexNow and WebSub changed-URL artefacts, and in site search. When the switch is off, or no Bulletin is live, none of these exist and no page links to them. The label is "Bulletins"; the word "News" is not used. Spec: `../spec.md` (stories 1, 10–11, 13, 15–17, 54; "Pages").

**Blocked by:** 03 (Tracer: one draft Bulletin, end to end)

**Status:** ready-for-agent

- [ ] Build-seam test, switch on with live Bulletins: index lists them newest first; menu link present; feed valid with every live Bulletin; news sitemap holds only those under two days old; `sitemap.xml`, `sitemap.md`, IndexNow and WebSub artefacts include them; the search index includes them
- [ ] Build-seam test, switch off (or on with only drafts): no index, menu link, feed, or sitemap/IndexNow/WebSub entry; internal-link check passes
- [ ] The 52 KB `html-size` gate still passes on every page (the menu link adds bytes to every page: measure and record headroom)
- [ ] No page says "News"
- [ ] README (Feeds, sitemaps, robots and IndexNow; Search; Routes and caching if a route is added) updated
- [ ] `make test` passes; a production build over today's `content/` passes with the switch off

# Spec: later listing pages stay out of sitemap.xml and IndexNow

**Status:** confirmed by the Author, 2026-12-06 (four defaults accepted).

## Problem

`/sitemap.xml` lists every indexable page the build writes, so page 2 and up of a paginated listing (`/explainers/case-study/page/2/`, `/explainers/concept/page/2/` today) sit beside the Pieces and hubs. Those pages shift on almost every Release, so IndexNow is pinged for them each time too. The sitemap should list Pieces and the first page of each listing only.

## Behaviour

1. A **later listing page** is page n ≥ 2 of any paginated listing (Vertical hub, kind page, Briefs index, Bulletins index): the URL `pageURL(base, n)` gives for n ≥ 2.
2. A later listing page is not in `/sitemap.xml`.
3. A later listing page is never in the IndexNow request: not when its content changes, not when it disappears.
4. Page 1 of every listing (its base URL) stays in `/sitemap.xml`.
5. Later listing pages are still written, indexable (no `noindex`), self-canonical, and linked with rel prev/next and the pagination nav: nothing on the page changes.
6. The page manifest keeps recording later listing pages, so the first build after this change does not report them as gone.

## Where it goes

- `builder/pagination.go`: `isLaterListingPage(canonical string) bool` beside `pageURL`, the one place later-page URLs are made.
- A new step, `builder/step_write_unlist_later_listing_pages.go` (phaseWrite, order 6: after "index written pages" at 5, before the sitemap at 30 and IndexNow at 50), removes later listing pages from `s.index.pages` and `s.index.changed`. It leaves `s.index.manifest` alone, so a later page that disappears is not reported as gone. No working step is edited; the sitemap and IndexNow steps read the index as before.

## Architecture check

- Extension point: a new `step_write_*` file plus one function beside `pageURL`.
- Packages: `builder` only, standard-library imports only; no layer change (ADR-0018).
- Blast radius: two production files (about 40 lines), two test files. Changed output: `sitemap.xml` and the IndexNow artefact, both pinned by the new tests.

## Tests (`builder/sitemaps_test.go`, Build seam)

- `TestSitemap_LeavesOutLaterListingPages`: a site with 21+ Explainers in one Vertical and one kind; `page/2/` of each is written and indexable, absent from `sitemap.xml`; the hub and kind page base URLs are present.
- `TestIndexNow_NeverListsLaterListingPages`: two builds sharing a cache; adding an Explainer shifts `page/2/`; the IndexNow request lists the new Explainer and the base listings, never a `page/N/` URL; removing Explainers so `page/2/` disappears does not list it either.

## Out of scope

- `noindex` on later pages; the news sitemap and `sitemap.md` (they list Pieces only); changing page size or URLs.

## ADR impact

None.

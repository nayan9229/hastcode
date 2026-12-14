# A query-first news desk: SEO and AEO gaps, five news bylines, human reviewers

Research for hastcode.com. The question is the Author's: add five new house bylines for the latest tech news; have them start from what people search and ask AI engines, then compile the Piece; find the SEO and AEO gaps; new Pieces only, nothing already live is rewritten; several real people will review each draft before it is published. The goal is organic traffic on mobile and desktop.

Researched **2026-12-14**. Two research passes ran in parallel and are kept whole below: Part A audits the live site, Part B samples real queries for 20 tech events from the last 14 days. Sections 1–4 are the reading of both, against what the repo already decides.

Labels: **[observed]** fetched or run on 2026-12-14; **[P]** a first-party document; **[STUDY]** a third-party study; **[inferred]** a reading of the evidence; **[opinion]** a recommendation.

**Checked again after the passes (2026-12-14):**

- The Google sentence on fan-out queries and scaled content abuse (Part B §2) was fetched a second time and is on the page as quoted [observed].
- The repo strings behind Part A's gaps 2, 4 and 8 are in the code: the Author page description is built as "About <name>, HastCode Author." (`builder/step_render_authors.go`), the "More in" and "Related" block is the Explainer's `ReadNext` partial only, and every title gets " | HastCode" appended (`builder/head.go`) [observed].
- Part A counts a Brief's words from the rendered page. The build's `brief-length` rule counts differently, so 260–281 there does not mean a Brief broke the 250-word rule.
- Not checked a second time: the 20-event sample, the crawler status codes, the Search Console and Bing feature dates.

Builds on, and does not repeat: [tech-news-section.md](tech-news-section.md) (sources, volume, bylines, the legal question), [aeo-citation-signals.md](aeo-citation-signals.md), [google-news-discover-requirements.md](google-news-discover-requirements.md), [indexing-submission-channels.md](indexing-submission-channels.md), [content-source-intake.md](content-source-intake.md), [ADR-0015](../adr/0015-bulletins-one-a-day-credited-to-the-publisher.md), [ADR-0019](../adr/0019-a-house-byline-per-area-and-a-named-verifier-on-every-piece.md).

---

## TL;DR

1. **Check indexing before anything else.** A web search for `site:hastcode.com`, five exact titles and the site's own tagline returned no hastcode.com page, and two Pieces were not found for their own topics [observed]. This is a rough signal from one search tool, not Search Console. If Search Console agrees, more bylines and more Pieces add nothing until that is fixed (Part A, gap 1).
2. **The news desk already exists in the repo, switched off.** Bulletins ([ADR-0015](../adr/0015-bulletins-one-a-day-credited-to-the-publisher.md)) are short news Pieces in five beats: security; cloud and developer tools; OS, browsers and runtimes; AI platforms; standards and regulation. `bulletins_enabled` is `false` until a lawyer answers on India's IT Rules 2021 Part III and the Author has logged 14 days of verification time. Five news bylines fit those five beats one to one (§2).
3. **Several real, named reviewers is the strongest change in the plan.** The site names nobody today: `owner_name` is blank, and About, Contact and the Editorial Policy say "one person" without a name (Part A, gap 2). Bylines are house names and add no trust. Named people who verify each Piece do, and they also lift the limit that held volume back: one person's verification time (§3).
4. **"Query-first" must mean one Piece per event.** Google's AI optimization guide says creating "separate content for every possible variation of how people might search (for example, by focusing on other queries that people have asked, or fan-out queries)", done mainly to manipulate rankings or AI answers, violates the scaled content abuse policy [P]. So the queries shape the sections of one Piece. They never become one page each (§1, Part B §2).
5. **No tool gives search demand for an event under 48 hours old.** Search Console, the Trends API and Bing's reports only help after a Piece is indexed. People-also-ask and autocomplete cannot be read by a program under Google's robots.txt and Terms. What reacts in time is the event itself: the Hacker News API, GitHub releases and advisories, and the CISA KEV feed (Part B §1).
6. **Where the openings are** (20 events sampled, Part B §4–§5):
   - Best: "am I affected" and "fixed version" for CVEs in developer tools and runtimes. Sources contradicted each other on fixed versions and dates, and none had a reconciled version table or the mechanism.
   - Second: "explained" queries where only the first-party page came back (an RFC, an AWS feature, a PostgreSQL schedule change).
   - Then: upgrade checklists at release-candidate time, and policy or schedule changes with a deadline.
7. **Not worth chasing:** live "is it down" queries, model launches, pricing and "A vs B" model pieces (dozens of pages within 72 hours), and breach news before the vendor states its scope.
8. **On the live site, the plumbing is good and the gaps are few** (Part A): crawlers and AI bots all get through, and sitemaps, feeds, structured data and images meet the bars. The gaps are: nobody named; Explainers open with a hook before the answer; Briefs have one internal link and no Related block; Repo Profiles show a stale date; plain HTTP still answers 200.
9. **Speed was not measured.** The keyless PageSpeed Insights API refused every call (daily quota). Run it with an API key, or read Core Web Vitals in Search Console.

---

## 1. The query-first workflow, as this site can run it [opinion]

The order is: event, then queries, then gap, then one Piece.

1. **Event.** Intake finds it: the 47 Sources in `sources.yaml`, plus the feeds that react inside 48 hours (GitHub global advisories, CISA KEV; Hacker News only as a pointer to the first-party page, never as a Source).
2. **Queries.** Fill the beat's templates (Part B §6) from the first-party document's own fields: the CVE id, the product, the version numbers. Check two or three by hand in a browser. Nothing here is scraped.
3. **Gap.** Read the top results and write down what none of them gives: the version table, the mechanism, the timeline in UTC, the limits, who can ignore it.
4. **One Piece.** The primary query sets the title and the first 60–80 words. Each other query becomes one section that opens with its answer. The gap becomes the table or diagram. Every claim links the first-party Source.
5. **Human review, Release, Publish.** Unchanged, except that the reviewer is one of several named people (§3).
6. **Feedback.** Each week, read Search Console for the new Pieces: which templates earned impressions and which earned none. Drop the dead templates. This is the only real demand data the site will have.

Steps 2–4 are already what `.claude/skills/hastcode-editorial/SKILL.md` asks for. What is missing is step 1's two JSON feeds (intake reads RSS and Atom only), the Bulletin switch, and step 6.

## 2. Five news bylines on the five Bulletin beats [opinion]

Each is a disclosed House Byline exactly like the nine live ones (ADR-0019): the profile says it is a house name and not a real individual, with no photo, no biography, no credentials, no "I", and `Organization` in the structured data, never `Person`. Google's Article documentation says "Use the Person type for people, and the Organization type for organizations" [P], and its spam policies call made-up names with false credentials deception (tech-news-section.md §4).

| Beat (ADR-0015) | Proposed name | Lens | What every Piece carries (from Part B §6) |
|---|---|---|---|
| Security | Nadia Okafor | "Am I affected, and what do I change today?" | Affected-to-fixed version table per release line; dated timeline (report, patch, exploitation, KEV); a "not affected if" list |
| Cloud and developer tools | Tomas Eklund | "What changed, and where are its limits?" | One limits table with units; a redrawn flow diagram |
| OS, browsers and runtimes | Kenji Takahashi | "What breaks when I upgrade?" | CVE by release-line table; before-and-after behaviour table; release calendar |
| AI platforms | Anjali Subramanian | "What changes for a team running this in production?" Serving, limits and deprecations, never the launch race | Request-path diagram; table of limits and dates |
| Standards and regulation | Devon Gallagher | "Who must act, and by when?" | Old rule against new rule table; who-must-act-by-when timeline |

Notes on the table:

- Three names are the Author's own, from the first draft of the editorial skill. Two were changed because they collide with live bylines: "Tomas Lindqvist" shares a surname with Kofi Lindqvist, and "Priya Subramanian" a first name with Priya Castellan.
- **No name has been checked against real tech writers.** Each must be searched before it is used; a house name that matches a working journalist is a problem the disclosure does not fix.
- Outages and postmortems get no sixth byline. They are Briefs and Explainers already, and Part B ranks "mechanism after the first-party root cause" as something the site already does.
- ADR-0015 credits Bulletins to the Publisher and says five bylines "may come later, only by their own ADR and with '(house byline)' visible beside each name". So this needs a new ADR that amends ADR-0015 and ADR-0019, and a decision on that visible label.
- With today's cap of one Bulletin a day, five bylines publish about 1.4 Bulletins a week each. Whether the cap rises is a decision tied to how many reviewers there are and to what Search Console shows.

## 3. Human reviewers [opinion]

Today one real person verifies every Piece, the site shows "Verified by <owner_name>" only when `owner_name` is filled in, and it is blank. With several reviewers:

- Each Piece must name the person who actually verified it. The structured data's `reviewedBy` would be that `Person`, with their real profile links.
- About and the Editorial Policy say "one person" in several places. They must say what is true on the day it changes.
- Reviewers must be real people who agree to be named. A reviewer who is not named adds capacity but no trust signal.
- `verified:` stays a field only the Author's Release writes (ADR-0007, ADR-0012). Who a reviewer is, and how a Release records which one verified, is a design question for the grilling session.
- The measured cost to plan with: a Brief-sized Piece carries a median of 22 claims to check (tech-news-section.md §3.2).

## 4. Decisions for the Author

For `/grill-with-docs`, in this order. The first two are facts only the Author has.

1. **What does Search Console say?** Pages indexed against 145 submitted; "Crawled – currently not indexed" and "Discovered – currently not indexed" counts; any manual action. Google ran a spam update on 8–9 December 2026 (Part B §3).
2. **The two Bulletin gates.** Has a lawyer answered in writing on IT Rules Part III? Are 14 days of verification time logged?
3. **Bylines on Bulletins.** Amend ADR-0015 so a Bulletin takes its beat's byline; the five names after a name check; the visible "(house byline)" label or the profile disclosure alone.
4. **Reviewers.** Who they are, how each is named on the site, how a Piece records its reviewer, and the new wording for About and the Editorial Policy.
5. **Volume.** Keep one Bulletin a day, or tie a higher cap to the number of reviewers and to indexing.
6. **Intake.** Add GitHub global advisories and CISA KEV (JSON, which intake cannot read yet); Hacker News through its official API as a pointer only.
7. **Beat artifacts as build rules.** For example, a security Bulletin fails the build without a version table.
8. **The weekly Search Console read** (§1 step 6): who does it, and where the template list lives.
9. **Site fixes from Part A**, each a small ticket of its own: Always Use HTTPS (Cloudflare dashboard, open since 2026-11-16); a real description on Author pages; a related-Explainers block on Briefs; the title suffix on long headlines; the skipped WebSub ping; whether the TL;DR moves above the hook on Explainers (this would change how live pages look, so it is the Author's call given "new content only").
10. **Confirm one change that was not planned here:** training crawlers (GPTBot, ClaudeBot, CCBot, Google-Extended) are now allowed; on 2026-11-16 they were blocked. It costs no search visibility either way.

---

## Part A: live-site audit


Every [observed] item was fetched with curl from one non-crawler IP on **2026-12-14, 09:12–09:35 UTC**, unless another date is given. Labels: [observed] fetched here; [P] first-party doc or the repo research note quoting it; [inferred] my reading. Research notes are cited by filename under `docs/research/`.

### Not measured (fetch failed)

- **PageSpeed Insights: no data.** Six calls to `https://www.googleapis.com/pagespeedonline/v5/runPagespeed` (home and `/distributed-systems/durable-execution/`, mobile and desktop, then two retries) all returned `429 Quota exceeded ... Queries per day` for the shared keyless project [observed]. No Lighthouse scores, LCP, CLS, TBT, failed audits or CrUX status are reported here. Re-run with an API key. Lighthouse is not installed locally and the repo's Lighthouse CI only audits Previews.
- **Bing index:** scraping `bing.com/search?q=site:hastcode.com` returned decoy results, so it is unusable. Bing Webmaster Tools is the only real answer.
- curl timings were dominated by my connection (connect 0.5–4.5 s), so no TTFB claim.

### Gaps, ranked by traffic impact

#### 1. No sign that any page is indexed
- Evidence: web search for `site:hastcode.com` returned zero hastcode.com URLs. Exact-title searches in quotes for five Pieces (Infire, durable execution, kube-proxy backends, etcd, JEP 544) returned the first-party sources and other outlets, never hastcode.com. A brand query (`hastcode.com "How real systems are built"`) also returned nothing [observed]. **This is a rough signal from one search tool, not Search Console data.**
- The crawl gate is open (see "Already good"), so the cause is more likely not-yet-indexed or "Crawled, currently not indexed" than a block [inferred].
- Bar: "The gate is the same as classic search: be crawlable, indexed" (aeo-citation-signals.md, TL;DR 2) [P]; runbook steps 3–4 in indexing-submission-channels.md.
- Fix: **by hand, not one of the three buckets.** Search Console Pages report and URL Inspection on five Pieces; Bing Webmaster Tools import. Everything below matters less until this reads non-zero.

#### 2. Nothing on the site says who or what stands behind it
- `https://hastcode.com/about/`, `/contact/` and `/editorial-policy/` say "run by one person" but name no person, company or location; the contact address is a byline's (`mira-vance@`) [observed].
- `/authors/callum-rook/` and `/authors/mira-vance/`: JSON-LD is `Organization` with only `name` and `url`; meta description is 34–35 characters ("About Callum Rook, HastCode Author."); `/authors/` is 404 [observed].
- Home `Organization` has `name`, `url`, `logo`, `description`, no `sameAs`; no footer link to any off-site profile [observed].
- Bar: Google News transparency asks for author, publisher, "the company or network behind the content" and contact info (google-news-discover-requirements.md, checklist 3–4) [P]. Off-page authority is the strongest citation correlate (aeo-citation-signals.md, rule 8) [P].
- Fix: **editorial** (name the publisher on About; create real off-site profiles) plus **builder** (`sameAs`, `description`, `parentOrganization` on the nodes; a real description on Author pages). Google says "Use the Person type for people, and the Organization type for organizations" [P, https://developers.google.com/search/docs/appearance/structured-data/article]; a disclosed house byline is not a person, so leave the type alone [inferred].

#### 3. Explainers put a story before the answer
- Words before the first defining sentence (the TL;DR): 78 on `/ai-ml-systems/cloudflare-infire-inference-engine/`, 133 on `/distributed-systems/durable-execution/`, 147 on `/infrastructure-cloud/kube-proxy-iptables-vs-ipvs-vs-nftables/` [observed]. The opening paragraph is a news hook or anecdote each time.
- A one-sentence dek sits under the H1 and partly covers this. It defines the topic on durable-execution; on Infire it is jargon ("64-token FP8 KV pages over RDMA") and never says what Infire is [observed].
- Bar: "Open with a direct answer / summary paragraph (2–4 sentences) under the H1" (aeo-citation-signals.md, rule 1) [P].
- Fix: **editorial rule** (the dek must define the subject in plain words; hook at most ~40 words) or **builder** (render TL;DR above the hook).

#### 4. Briefs are thin, isolated and rare, so the news track record is weak
- `/briefs/github-database-proxy-reconnect-surge/` and `/briefs/jdk-28-aot-code-compilation/`: 281 and 260 body words; one in-body internal link each; no "Related" or "More in" block (Explainers have both); H2s are the labels "What happened" / "Why it matters"; the first has no figure with a unit other than clock times, and one Source domain [observed].
- `/news-sitemap.xml` holds 1 URL. `/feed.xml` (latest 50 items, 21 Nov–13 Dec) has 9 Briefs and about 2 Pieces a day in total [observed].
- Bar: "a consistent history of producing original news-related content" (google-news-discover-requirements.md, TL;DR) [P]; plain descriptive headings (aeo-citation-signals.md, rule 2) [P].
- Fix: **builder** (related-Explainers block on the Brief template) and **editorial** (Brief cadence; statement H2s; at least one figure with a unit).

#### 5. Repo Profiles look frozen
- All 10 Repo Profiles carry sitemap `lastmod` `2026-10-22T09:00:00Z`. `/distributed-systems/etcd/` shows "Last reviewed 22 October 2026" and `dateModified` 2026-10-22, yet its fact card shows "Last commit 6 November 2026", so the page changed after its stated date [observed]. The newest fact on the card is 38 days old, so no Refresh has shipped since about then [inferred].
- Bar: "Update substantively, bump dateModified and the visible 'Last updated' date together"; accurate sitemap `lastmod` (aeo-citation-signals.md, rule 5 and "Indexing plumbing") [P].
- Fix: **editorial** (the Author runs `make refresh`) and **builder** (show a visible "Facts fetched" date; decide whether a Fact Pack change moves `lastmod`) [inferred].

#### 6. Plain HTTP still answers 200
- `http://hastcode.com/` returns `HTTP/1.1 200`, 30,955 bytes, no redirect. No `Strict-Transport-Security` header on `https://hastcode.com/about/` [observed]. `www` does 301 to the apex.
- Bar: indexing-submission-channels.md, runbook step 2, open since 2026-11-16 [P].
- Fix: **Cloudflare dashboard**, SSL/TLS → Edge Certificates → Always Use HTTPS (and HSTS).

#### 7. HTML has no validators
- HTML responses (`/`, `/briefs/`, `/distributed-systems/durable-execution/`) carry no `ETag` and no `Last-Modified`; a conditional GET returns 200. `/sitemap.xml`, `/robots.txt` and hashed assets do carry `ETag` [observed].
- Bar: Google "recommend[s] using ETag" for crawl caching [P, https://developers.google.com/crawling/docs/crawlers-fetchers/overview-google-crawlers].
- Fix: **Cloudflare** (find what strips it from HTML: a Worker in front of Static Assets or an HTML-rewriting feature) [inferred]. Low impact at 145 URLs.

#### 8. Titles run long
- `<title>` is 68–78 characters on all six sampled Pieces, because " | HastCode" is appended to 57–67-character headlines [observed].
- Bar: "long titles may be truncated on some devices" [P, Article doc above]. Google publishes no character limit.
- Fix: **editorial rule** (headline at most ~55 characters) or **builder** (drop the suffix when long).

#### 9. Small items
- `/feed.xml` advertises `rel="hub"` (pubsubhubbub.appspot.com) but the "Ping WebSub hub" step was skipped in publish run 49118379944 on 2026-12-13 [observed]. **Builder/CI**: ping it or remove the link.
- Listing pages (`/ai-ml-systems/`, `/briefs/`, `/explainers/concept/`): titles of 17–24 characters, descriptions of 73–89, only `BreadcrumbList` [observed]. **Builder**, low value.
- `/feed.xml` is 1,344,715 bytes for 50 full-text items [observed]. Fine for crawlers; heavy for readers.

### Per-page measurements [observed]

Every row: 200, self canonical, `max-image-preview:large`, one H1, `cache-control: public, max-age=0, must-revalidate`, `content-encoding: br`, `cf-cache-status: HIT`. "Links" counts internal links inside `<main>`.

| URL | Title / description chars | JSON-LD types | Links | HTML bytes raw / br |
|---|---|---|---|---|
| `/` | 37 / 143 | WebSite, Organization | 22 | 30,955 / 8,484 |
| `/ai-ml-systems/` | 24 / 87 | BreadcrumbList | 22 | 36,364 / 9,285 |
| `/briefs/` | 17 / 89 | BreadcrumbList | 22 | 36,015 / 9,494 |
| `/ai-ml-systems/cloudflare-infire-inference-engine/` (Case Study) | 71 / 128 | Article, BreadcrumbList | 12 | 64,147 / 18,008 |
| `/distributed-systems/durable-execution/` (Concept) | 78 / 143 | Article, BreadcrumbList | 11 | 62,086 / 17,059 |
| `/infrastructure-cloud/kube-proxy-iptables-vs-ipvs-vs-nftables/` (Comparison) | 72 / 145 | Article, BreadcrumbList | 9 | 66,453 / 17,361 |
| `/distributed-systems/etcd/` (Repo Profile) | 72 / 137 | Article, BreadcrumbList, SoftwareSourceCode | 9 | 57,044 / 15,270 |
| `/briefs/github-database-proxy-reconnect-surge/` | 68 / 148 | NewsArticle, BreadcrumbList | 4 | 29,063 / 8,397 |
| `/briefs/jdk-28-aot-code-compilation/` | 76 / 141 | NewsArticle, BreadcrumbList | 4 | 28,917 / 8,521 |
| `/authors/callum-rook/` | 22 / 35 | Organization, BreadcrumbList | 7 | 22,160 / 6,706 |
| `/authors/mira-vance/` | 21 / 34 | Organization, BreadcrumbList | 24 | 26,300 / 7,793 |
| `/about/` | 25 / 156 | BreadcrumbList | 12 | 22,945 / 6,973 |
| `/editorial-policy/` | 27 / 90 | BreadcrumbList | 4 | 24,384 / 7,648 |
| `/newsletter/` | 21 / 140 | BreadcrumbList | 2 | 21,959 / 6,572 |

### Owner decision to confirm (not a gap)

Training crawlers are now let in. GPTBot, ClaudeBot and CCBot get 200 at the edge, and `/robots.txt` (247 bytes) no longer has Cloudflare's managed block, so `Google-Extended` is allowed by `User-agent: *` [observed]. On 2026-11-16 these were blocked (indexing-submission-channels.md). This costs no search visibility [P, same note]; confirm it was intended.

### Already good, leave alone

- **Edge access:** `/`, the Infire Explainer and `/robots.txt` returned 200 with identical byte counts (30,955 / 64,147 / 247) for plain curl, Chrome, Googlebot desktop and smartphone, Bingbot, OAI-SearchBot, ChatGPT-User, GPTBot, PerplexityBot, Perplexity-User, ClaudeBot, Claude-SearchBot, Claude-User, Applebot and CCBot. No 403, no challenge. The PerplexityBot block is fixed [observed]. The full Claude-SearchBot and Claude-User strings are my assumption, built from the published tokens.
- **Sitemap:** `/sitemap.xml` has 145 URLs, 145 `lastmod`, every URL 200; `lastmod` equals JSON-LD `dateModified` on 6 of 6 sampled Pieces [observed].
- **News sitemap, feeds, IndexNow:** `/news-sitemap.xml` valid, its one Brief inside 48 hours; `/feed.xml`, `/briefs/feed.xml` and `/ai-ml-systems/feed.xml` 200, with feed autodiscovery in `<head>`; key file `/465f05c90b9917457c1ad83b8df48051.txt` 200; "Ping IndexNow" succeeded 2026-12-13 [observed].
- **Head, every indexable page:** self canonical, `max-image-preview:large`, one H1, descriptions 128–148 characters on Pieces; 404s return 404 with `noindex`; `/search/` and `.md` twins are `noindex` [observed].
- **Structured data:** `Article` (Explainers) and `NewsArticle` (Briefs) with headline, three 1200-px images (16x9, 4x3, 1x1), timezone dates matching the visible "Published / Last reviewed", author with `url`, publisher with logo; `BreadcrumbList`; `WebSite` + `Organization` on home; no `FAQPage` [observed].
- **Images:** `og:image` 1200x630 JPEG (55,005 bytes) with width, height and alt; hero AVIF 7–20 KB across 480–1472 px, preloaded, `fetchpriority="high"`, width and height set; assets `immutable` for a year; `/apple-touch-icon.png` 192 px is crawlable. This meets image-optimisation-targets.md [observed].
- **Weight:** HTML is 6–18 KB over Brotli; ad slots reserve their height in CSS [observed].
- **Explainer body:** statement H2s, median section 127–150 words (bar: 120–180), 64–83 inline Source links, 20–38 quoted passages, an SVG diagram in all three and a table in two [observed].

---

## Part B: query demand and content gaps


Compiled 2026-12-14. Labels: **[P]** first-party doc (URL, page date), **[observed]** run today, **[STUDY]**, **[opinion]**. No new [STUDY] was collected; those in `docs/research/aeo-citation-signals.md` stand. No search volumes are stated: none could be sourced.

**Method limits [observed].** Sampling used this session's web-search tool (US index), not a Google results page. It shows which URLs are retrievable for a query, not Google rank, AI Overviews or mobile layout. "Lacked" rests on titles and snippets, plus four pages fetched and audited (†). Unreadable: Bing's AI Performance help page (client-rendered) and Search Status incident descriptions.

### 1. Demand signals

| Signal | Gives | Limits | <48 h event? |
|---|---|---|---|
| Search Console Search Analytics API | Own-site queries; `hour` dimension; `dataState: hourly_all`; new `scope: generativeAi` ("Data is available starting May 18, 2026") [P, https://developers.google.com/webmaster-tools/v1/searchanalytics/query, 2026-12-09] | Only queries where hastcode already has impressions; "top ones", not all rows | Only after a Piece is indexed |
| Search Console generative-AI reporting | AI clicks, CTR; "query groups" with impression share [P, https://developers.google.com/search/blog/2026/12/search-generative-ai-insights, 2026-12-01] | "we can't expose individual queries"; share only "for query groups with more than 100 impressions"; "a global subset of properties" | No |
| Google Trends API | "consistently scaled" interest, 5-year window [P, https://developers.google.com/search/apis/trends] | Alpha: "accepting applications for alpha testers"; no real-time statement | No |
| Trends "Trending now" RSS | An official export option [P, https://support.google.com/trends/answer/3076011] | Today's US feed: weather, traffic, celebrities; no tech item [observed] | Rarely |
| Bing Keyword Research | Related and question keywords, six months [P, https://www.bing.com/webmasters/help/keyword-research-628070b6, via snippet] | "Newly discovered" are "not new keywords that searchers have started looking for" | No |
| Bing AI Performance | Citations, grounding queries, Intents, Topics, Citation Share [P, https://blogs.bing.com/search/2026/6/New-AI-Visibility-Insights-in-Bing-Webmaster-Tools-Intents-Topics-Citation-Share-Compare/, 2026-06-16] | Sampled; no API found | No |
| IndexNow | Submission only; no demand data | See `first-traffic-new-domain.md` | No |
| People-also-ask, autocomplete | Nothing by machine: google.com/robots.txt has `Disallow: /search` [observed]; Terms forbid "using automated means to access content from any of our services in violation of the machine-readable instructions" [P, https://policies.google.com/terms] | No official API | By hand only |
| Hacker News API | `/v0/topstories`, `/v0/newstories`, `/v0/beststories`, `/v0/updates` [P, https://github.com/HackerNews/API] | Titles and comments, not queries | **Yes** |
| GitHub releases, global advisories | Filters `cve_id`, `ecosystem`, `severity`, `published`; fields `vulnerable_version_range`, `first_patched_version` [P, https://docs.github.com/en/rest/security-advisories/global-advisories] | Rate-limited; no demand figure | **Yes** |
| CISA KEV JSON | Date added, product; 18 entries since 2026-11-30 [observed] | US federal lens | **Yes** |

**Under 48 hours [opinion]:** only HN, GitHub and KEV react in time, and they give the *event*, not the query. Fill the §6 templates with the advisory's own fields (CVE id, product, versions), confirm two or three by hand in a browser; Search Console shows afterwards which templates earned impressions.

### 2. Query fan-out

- **Google [P, https://developers.google.com/search/docs/fundamentals/ai-optimization-guide, 2026-12-02].** "Query fan-out: A set of concurrent, related queries generated by the model to request more information and fetch additional relevant search results".
- **Source selection [P, https://developers.google.com/search/docs/fundamentals/gen-ai-attribution-factuality, 2026-12-10].** For AI Overviews "the first step is to examine the ranked results returned … snippets from these articles are provided to the model". The model "may also run one or more related searches" for pages "that address different parts of the user's initial search query", then "cites and links to the pages that support the information".
- **Fresh events [P, same page].** Systems are "designed to not show an AI-generated response when it could … lack reliable consensus (for example, … breaking news with limited coverage)". [opinion] In the first hours, classic results matter more than AI answers.
- **The warning [P, AI optimization guide].** "While it might be tempting to create separate content for every possible variation of how people might search (for example, by focusing on other queries that people have asked, or fan-out queries), doing so primarily to manipulate rankings or generative AI responses in Google Search violates Google's scaled content abuse spam policy." [opinion] Query-first must mean one Piece per event that answers the sub-questions, never one page per query.
- **OpenAI [P, https://help.openai.com/en/articles/9237897-chatgpt-search].** ChatGPT search "typically rewrites your query into one or more targeted queries" and may send "additional, more specific queries". In the API, `sources` is "the complete list of URLs the model consulted"; "The number of sources is often greater than the number of citations" [P, https://developers.openai.com/api/docs/guides/tools-web-search]. No selection criteria published.
- **Perplexity [P, https://docs.perplexity.ai/guides/search-quickstart].** The Search API takes "up to five" queries per request; "The order of `results` is the ranking". No decomposition rule or selection criteria published.

### 3. First-party changes since 2026-11-24

Dated entries: https://developers.google.com/search/updates (page dated 2026-12-11) [P].

| Area | Change |
|---|---|
| Spam policies | **No change found.** Still "Last updated 2026-11-23"; headings unchanged [observed]. |
| Ranking updates | "December 2026 spam update", 2026-12-08 00:29 to 2026-12-09 04:45 US/Pacific. A "December 2026 core update" entry began 2026-11-24 07:02, marked Information, no end shown [P, https://status.search.google.com/products/rGHU1u87FJnkP6W2GwMi/history]. |
| "AI features and your website" | 2026-12-02: "Removed the AI features and your website page, which now redirects to the AI optimization guide." |
| New pages | 2026-11-24: "Control how your content is used for generative AI at Google"; "Attribution and factuality in Search generative AI features"; a ranking section. |
| Search Console | 2026-12-01: "clicks and CTR in the generative AI performance reports, AI query groups and impression share in the Insights report". A per-property control exists; inclusion is "the default control for all properties" [P, https://support.google.com/webmasters/answer/16908024]. |
| Traffic identification | 2026-12-01: `googsrc=ai-uk` parameter marks UK clicks from generative AI features. |
| Discover | 2026-12-01: preferred sources and follows unified as "favorites"; 2026-12-04: `data-label` button options. |
| Article structured data, ProfilePage | **No change found** (both 2026-09-08). |
| Creator and byline guidance | **No change found** (helpful-content page 2026-10-05). The attribution page adds "clear sourcing and background about the author or your site". |

### 4. Live sample: 20 events, 2026-11-30 to 2026-12-14 [observed]

Types: V vendor or first-party; N news outlet; D vulnerability database or distro tracker; B small or vendor-marketing blog; A aggregator or programmatic page; F forum or list.

| # | Event (first-party date) | Queries run | Top result types | What the top results lacked | Coverage speed | hastcode |
|---|---|---|---|---|---|---|
| 1 | Vite CVE-2026-140097 (KEV 12-11) | "am I affected"; "affected versions fix" | D, B, A; advisory absent | Agreed fixed-version matrix (sources differ: 7.3.7 or 7.3.8; KEV status contradicted); mechanism; diagram. †Top small blog: version table and commands, no mechanism, no byline | Advisory 11-10; small blog 12-02; KEV 12-11 | No |
| 2 | TeamCity CVE-2026-136858 (KEV 12-10) | "affected versions patch"; "how to check if compromised" | N, D, B | †Affected range, mechanism, diagram, exact log string; KEV date given as 12-03 and 12-10 | Press in 1 day | No |
| 3 | Linux CVE-2026-52910, BPF reuseport (KEV 12-09) | "affected kernel versions mitigation"; "am I affected ubuntu debian rhel" | D only | Per-distro fixed-kernel matrix; plain mechanism; who can ignore | No article 5 days after KEV | No |
| 4 | Dropbear CVE-2026-146431 (HN 12-14) | "am I affected"; "fixed version openwrt" | One A; rest wrong CVEs | Everything | None in 24 h | No |
| 5 | HashiCorp HCSEC-2026-64 (12-07, updated 12-09) | "what to rotate"; "which customers affected" | N, B; bulletin absent | Official rotation list (vendor gave none); two-incident timeline | Press 1 day; rotation guides 2 days | No |
| 6 | GitHub Desktop 4.0 (12-10) | "what's new breaking changes" | Non-English N, A | Behaviour changes for existing repos | 1–3 days | No |
| 7 | AWS NLB QUIC connection ID encryption (12-11) | "how it works limits" | V only | Diagram of key slots and 7-day rotation; one limits table | No third party | No (related) |
| 8 | Kubernetes 1.38 (due 12-16) | "removals breaking changes"; "release date features" | V, B, paywalled B | †Removed-gates table with versions; managed-service availability; who can ignore | Third-party pieces 10 days before release | No (related) |
| 9 | Azure Storage outage (12-13) | "root cause"; "which regions how long" | Standard search: old incidents only. Extended: general N | Status text, regions, UTC timeline, mechanism; flight counts differ (250, 280, 297) | General press in 18 h; no technical piece | No |
| 10 | Meta outage (12-14) | "outage cause" | 2021–2024 articles only | Everything | None within hours | No |
| 11 | GitHub incidents (12-10) | "root cause multiple services" | A (per-day status pages), V | †Root cause, links to GitHub status, impact figures; durations contradict timestamps | Programmatic same day; first-party cause monthly | Oct, Nov reports only |
| 12 | GPT-6.3 Astra (12-11) | "context window pricing limits"; "vs Claude coding" | V first; N, B, benchmark firms | Little | Dozens in 72 h | No |
| 13 | OpenAI and Anthropic cryptography statement (12-05) | "what does it mean is RSA broken" | V, N, many A | What an engineer changes, by when | Same day | No (related) |
| 14 | Cloudflare Infire open-sourced (12-11) | "how prefill decode split works" | V, N, B | Not audited | 0–2 days | **Yes; not returned, even with "hastcode" in the query** |
| 15 | Node.js security releases (12-09) | "CVE list should I upgrade" | V first, B, F, N | CVE × release-line matrix matching the advisory; who can ignore | 0–2 days | No |
| 16 | Python 3.15.3 (12-08) | "changelog security fixes" | Two small A; release page absent | CVE list; stricter checks that break code | 1 day, thin | No |
| 17 | Valkey 9.2.2, Redis 8.12.2 (12-09, 12-08) | "security fix CVE affected versions" | D, one B | CVE to fixed-version matrix across both projects | Thin | No (related) |
| 18 | PostgreSQL bimonthly minor releases (12-11) | "schedule change 2027" | V, mailing list | 2027 calendar against the old one; managed-service lag | No third party | No |
| 19 | Cloudflare 1.1.1.1 leaves Belgium (12-10) | "why withdrawn"; "which resolver still works" | V first, N, B | Resolver-by-resolver status table with dates | Same day | No (related) |
| 20 | RFC 10076 (11-30) | "explained" | V only (RFC, drafts) | Any explainer | No third party | **Yes; site-restricted search: "No links found"** |

### 5. Query classes, ranked [opinion, from §4]

1. **CVE fixed-version and "am I affected" for developer tools and runtimes** (1, 2, 15, 17). Small sites were retrievable beside databases, and sources contradict each other, so a matrix reconciled from the advisory is real information gain. Tail: weeks to months, with a second spike at KEV listing.
2. **"Explained" where only first-party pages appear** (3, 7, 18, 20). No third-party competition seen. Tail: months to years. Demand unknown.
3. **Upgrade checklists at release candidate** (8, 16). Moderate competition, visible gaps. Tail: until the next release.
4. **Policy or schedule changes with operator consequences** (18, 19). Tail runs to the effective date.
5. **Mechanism after the first-party root cause** (9, 11). General press and status aggregators own the spike; the "root cause" tail is open. hastcode already does this.

**Not worth chasing.** Live "is it down" queries (9, 10: hours long, no first-party cause). Model launches, pricing and "A vs B" (12: saturated in 72 hours). Consumer-tool "what's new" (6). Breach news before the vendor states scope (5). Day-one security news where the vendor withholds the mechanism (2).

**Prior problem [observed].** Two existing Pieces were not retrievable for their own topics (14, 20). Check indexing in Search Console before judging any template.

### 6. Templates and missing artifact, per beat [opinion]

| Beat | Query templates | Artifact the results lacked |
|---|---|---|
| Security | `<CVE> am I affected`; `<product> <CVE> fixed version`; `<CVE> <distro>`; `<CVE> how to check if compromised` | Affected-to-fixed version matrix per release line; dated timeline (report, patch, exploitation, KEV); "not affected if" list |
| Cloud and dev tools | `<service> <feature> how it works`; `<service> <feature> limits`; `<product> <version> breaking changes` | Redrawn flow diagram; one limits table with units |
| Outages | `<service> outage <date> root cause`; `<service> postmortem <month>`; `<failure mode> explained` | UTC timeline table; mechanism diagram; impact numbers from the report |
| AI systems (serving, not launches) | `<engine> <technique> how it works`; `<engine> vs <engine> <workload>`; `<model> serving requirements` | Request-path diagram; benchmark table with hardware and versions |
| Languages, runtimes, databases | `<runtime> <version> security fixes`; `<runtime> <version> breaking changes`; `<project> release schedule <year>` | CVE × release-line matrix; before-and-after behaviour table; release calendar |
| Standards and regulation | `RFC <n> explained`; `<RFC> vs <RFC it updates>`; `<ruling> what changes for <operator>` | Old-rule against new-rule table; who-must-act-by-when timeline |

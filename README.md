# hastcode

Static-first Go publication for hastcode.com ("HastCode"). The Go program is a
**build tool**, not a server (ADR-0002): it reads Markdown from `content/`,
renders templ components, and writes a Vercel Build Output API v3 tree to
`.vercel/output/`. Domain terms (Explainer, Brief, Vertical, Author, Review,
Reader) are defined in `GLOSSARY.md`; use them in code and test names.

## Quick start

Day-to-day operation in plain words: `docs/author-runbook.md`.

templ is a Go tool dependency (`go.mod` `tool` directive), so no global install
is needed. Generated `*_templ.go` files are **gitignored**: generate before
compiling, vetting or testing anything. Mermaid diagrams need Node 22+ and the
pinned npm packages (see "Mermaid diagrams" below).

```sh
npm ci          # Node build tools from package.json (Mermaid renderer, Pagefind)
make generate   # go generate ./...  (runs `go tool templ generate`)
make test       # generate + go test -timeout 20m ./...
make vet        # generate + go vet ./...
make build      # generate + go run ./cmd/builder (content/ -> .vercel/output/)
make dev        # build (preview mode) + serve site and subscribe on http://localhost:3000
make lint-workflows  # pinned actionlint over .github/workflows/
```

## Working on the site

**Run the tests.** `npm ci` once, then `make test` (templ generate + `go
test -timeout 20m ./...`, about a minute warm, several cold: the builder
package alone can near Go's default 10-minute limit on a slow machine,
so the Makefile raises it; `go test -short ./...` skips the slow
1,000-entry news-sitemap case). Build-seam tests skip, with the reason,
when Node or the npm packages are missing, so run `npm ci` first or most
of them will not run. The review-queue tests (`scripts/daily/report_test.go`,
`scripts/daily/minutes_test.go`) run `scripts/daily/report.py` and
`scripts/daily/minutes.py` with `python3`, and the dry-run tests
(`scripts/daily/daily_test.go`) run `scripts/daily.sh` with `bash` and
`python3`, which must be on `PATH` (they are on GitHub's runners). `make vet` before committing. CI runs `make test`
on every push (to `main`: that is all it runs) and before every Publish.

**Check pages locally.** `make dev` builds in **preview mode** (drafts
included) and serves `.vercel/output` plus the subscribe function on
http://localhost:3000 (`PORT=3001 make dev` for another port) behind the
built `config.json` routes: `/video/*` 410, `/home` 301, `/x` -> `/x/`
308, missing paths 404 with the 404 page. `DEV_MODE=production make dev`
shows exactly what production will publish. Signups go to whatever
`BUTTONDOWN_API_KEY` says: the shell first, else `.env` (the setup wizard
writes the *test* newsletter's key there), else none (every POST 502s).
To try the form without Buttondown, point it at any fake that answers
`POST /v1/subscribers` with 201:
`BUTTONDOWN_API_KEY=x BUTTONDOWN_BASE_URL=http://127.0.0.1:8089 make dev`.

**Draft and preview flow.** Write the piece with `draft: true` in its
frontmatter on a branch. `make dev` shows it locally; push the branch
(a pull request is optional), and the Preview workflow uploads a preview build
(drafts included) to a Cloudflare preview URL, posts it in the run
summary, then runs Lighthouse CI against it. Production builds never
contain drafts.

**Publish flow.** Verify the draft, then `make release` (ADR-0012: lifts
`draft: true`, sets `verified` and, with `REVIEWER=`, the Reviewer who
verified it (ADR-0021, "Reviewers" under Conventions), keeps `published`,
builds, commits; two Reviewers on one day release separately, each with
its own `FILES=`); merge
to `main` if on a branch (that only runs the tests). Then, on an up-to-date, clean `main`:
`scripts/publish.sh vl` deploys that commit to the QA Target
(https://qa.hastcode.com/); check it; `scripts/publish.sh cf` deploys the
same commit to Production (hastcode.com) and pings IndexNow with the pages
that changed. Feeds, sitemaps and the news sitemap update in the same
build. A build error (failed editorial gate, broken link, oversized page,
a page without JSON-LD, a leftover `TODO(author)`, missing R2
credentials) fails the workflow and nothing deploys. See "Deploying". The shipped
`content/` still has `TODO(author)` placeholders, so production builds
fail until the Author fills them (see "Content layout"); `make dev` and
previews work meanwhile.

**Add a Vertical.** Add one entry to `site.yaml` `verticals` (`slug`,
`name`, `description`, `order`), then put its Explainers in
`content/explainers/<slug>/`. The build gives it a hub at `/<slug>/`, a
header nav link, a home page entry and `/<slug>/feed.xml`. No code change.
The slug is a top-level URL forever: pick it once.

**Environment variables.** Nothing in the build reads secrets. The
subscribe function reads two (see "Subscribe function"):
`BUTTONDOWN_API_KEY` (required, secret) and `BUTTONDOWN_BASE_URL`
(optional, default `https://api.buttondown.com`); the Worker reads the same
names. Which newsletter each key points at: the Worker (Production) gets
the real newsletter's key at the DNS flip and the test newsletter's key
before it; the Vercel project (QA) and `.env` (`make dev`) get the test
newsletter's key.
An `images.store: r2` build reads the R2 credentials (see "Image Store").
`make fetch`, `make refresh`, `make intake`, `make lead`, `make lead-dismiss` and `make prune-images` load `.env` (values already exported in your shell win). The fetch command reads `GITHUB_TOKEN` (see "Repo Profiles: fetching a
Fact Pack").
CI's GitHub secrets and variables are listed under "Deploying". `make build`
itself also reads `MODE`, `FLAGS`, `OUT` from the environment (the QA
publish sets `MODE=production` for `vercel build`).

**Deploy.** See "Deploying" below; first-time setup is
`scripts/setup-deploy.sh`.

The Makefile exports `CGO_ENABLED=0` and `GOFLAGS=-tags=nodynamic`: the AVIF
encoder (gen2brain/avif) then runs as WASM in-process and never loads a
system libavif, so image output is byte-identical everywhere. Use the same settings when calling `go` directly.

Builder flags: `-content` (default `content`), `-config` (default `site.yaml`),
`-out` (default `.vercel/output`), `-mode production|preview`, `-tools` (dir
with `package.json`/`node_modules`, default `.`), `-cache` (build cache, default
`<tools>/node_modules/.cache/hastcode`), `-image-cache` (overrides
`images.cache_dir`), `-skip-search-index` (preview only: no Pagefind run; a
production build with it fails). It prints every
error and warning and exits non-zero if the build failed.

Content layout (spec "Content model"): `content/explainers/<vertical>/<slug>.md`,
`content/authors/<slug>.md` (frontmatter `kind` = `person` (default) or
`organization` for a House Byline, `name`, `same_as` list, optional `photo`
raster beside it + `photo_alt`; body = bio), `content/pages/<slug>.md`
(static pages at `/<slug>/`: `title`, `description`, Markdown body). Briefs come
in `content/briefs/<slug>.md`, Bulletins in `content/bulletins/<slug>.md`
(see "Bulletins" under Conventions). Optional frontmatter `sources` (list of
`title` + `url`) adds to the inline links: an Explainer's are appended to
its `## Sources` list (page and feed), a Brief's are listed after its
`source_url`; a URL already linked there is not repeated
(`step_transform_sources.go`). Lines marked `TODO(author):` in `content/` are facts only the
Author can supply. A **production** build fails while any written page or
feed still contains `TODO(author)` (rule `author-placeholder`, naming the
page and the content file to fix; `step_write_author_placeholders.go`), so
every Publish stays red until the Author page and the About,
Contact and Editorial Policy pages are filled in. Preview builds (`make
dev`, `make build MODE=preview`, the Preview workflow) only warn, so the
drafts can be read in place.

**The verified gate (ADR-0007).** Explainers (every kind), Briefs and Bulletins take
an optional frontmatter `verified: YYYY-MM-DD`: the day the Author checked
every claim against its Source. Only the Author sets it; an agent never
does (CLAUDE.md). A **production** build fails (rule `unverified`, naming
the content file; the page is not written) on any non-draft Piece whose
`published` day is after 2026-10-26 when `verified` is missing, earlier
than the `published` day, or after the build clock's day (both days read
in `published`'s own offset). Preview builds report the same condition as
a warning. Drafts, and Pieces published on or before 2026-10-26 (the ten
Repo Profiles that predate the rule), are outside it. A value that is not
a `YYYY-MM-DD` date fails with rule `frontmatter`
(`step_validate_verified.go`).

**The publish-pace gate (ADR-0010, ADR-0015).** Each Publication Day
(`published`'s calendar day, read in its own offset: a draft dated
`2026-11-24T00:24:04+05:30` counts against 24 November, though it is still
23 November in UTC) has two caps, counted apart: at most two non-draft
Explainers, and at most one non-draft Bulletin on top of them. Briefs are
not counted (ADR-0023). A Bulletin never fills or frees an Explainer's
slot. A production build fails (rule `publish-pace`, one site-wide error
per day and cap, "3 Explainers are published on …" or "2 Bulletins are
published on …", naming the day and every file, and what to do: for
Explainers, keep all but two as drafts and give the rest later days; for
Bulletins, release one and keep the rest as drafts) on any such day from
2026-10-30; a Preview warns. Days before 2026-10-30 are exempt. The
build has no scheduling, so a backlog waits as drafts: the Author verifies
and runs `make release`, which keeps each draft's Publication Day (a Gap
Day `make daily` assigned, ADR-0012) and sets `verified` to the real day
(`step_validate_publish_pace.go`, tests `builder/publish_pace_test.go`).

**The Agent Surface (ADR-0011).** For Agents (GLOSSARY: software reading
the site on a Reader's behalf), not for rankings: research found no AEO
value, so this exists for agent tooling only. Every Piece page gets a
Markdown twin at its URL with `.md` in place of the trailing slash
(`/briefs/x/` -> `/briefs/x.md`): a generated header (title, canonical
URL, kind, dates, author (a Bulletin's is "HastCode"), a Brief's or
Bulletin's source, "© HastCode. Quote with a link
to <canonical>") then the Piece's written Markdown, frontmatter removed,
Mermaid left as code, every inline internal link absolute (located
through the parsed tree, so code is never touched; reference-style links
stay as written). A twin follows its page: written only when the page was
(Previews include drafts, Production never; a page a gate dropped has no
twin), right after the link gate, which lets a page link its own twin
through `<link rel="alternate" type="text/markdown">`
(`step_render_twins.go`). `/llms.txt` orients an Agent (llmstxt.org
shape, never lists Pieces; names the Bulletins section and feed only
while that section is live; `step_write_llms_txt.go`) and `/sitemap.md`
lists every live Piece's twin by Vertical, then Briefs, then live
Bulletins, newest first (`step_write_markdown_sitemap.go`). Both are linked from the footer's
"Agents" row with the feeds. Twins
stay out of search: not in the XML sitemaps or IndexNow (the page index
reads only HTML), and `X-Robots-Tag: noindex` on `/*.md` and `/llms.txt`
in `_headers` (QA already noindexes everything). A Repo Profile's Fact
Pack sections are in its HTML page only. Tests: `builder/agent_surface_test.go`.

Add a Vertical by adding one entry to `site.yaml`.

Heroes: every Piece's hero comes from the build unless it names one.
`hero` (and `hero_alt`) are optional for every kind, for Briefs and for Bulletins, and
one rule holds for all of them: a Piece without `hero` gets a 1600x900
card the build draws (light palette, accent band along the bottom, the
`hastcode` wordmark at the top; Go Mono Bold and Go Regular, the OG
badge's fonts, so no image file and no system font), and a Piece that
names a `hero` keeps that raster and its `hero_alt`, no card drawn. A
named `hero` must exist beside the Markdown, decode, and be at least
1200 px wide (`hero-missing`, `hero-format`, `hero-too-narrow`); it is
never silently swapped for the card.

- **Repo Profile: the hero card**, from its Fact Pack (repository,
  description, language, stars, license, latest release; alt text
  "{repo}: {description}"), so a changed star count or release renames
  every variant (`internal/views/hero_card.go`).
- **Case Study, Concept, Comparison, Brief, Bulletin: the title card**, from the
  frontmatter: an eyebrow in upper case ("CASE STUDY · INFRASTRUCTURE &
  CLOUD"; a Brief's reads "BRIEF", a Bulletin's "BULLETIN"), the title under it in Go Mono Bold
  at the largest size (76 down to 48 px) that wraps it into four lines
  (cut with an ellipsis at 48), and the accent rule under the title; the
  eyebrow, title and rule are centred as one block below the wordmark.
  Alt text is the title. A retitled Piece renames every variant
  (`internal/views/title_card.go`).

Both are drawn in the load phase (draw hero cards 35, after the draft
exclusion, so production never draws a draft's card), written under the
build cache (`hero-cards/<content path>.png`, rewritten only when the
bytes change) and registered as the Piece's hero source, so the same
pipeline encodes them like a sourced file, variants named
`<slug>-card-<w>x<h>.<hash>.<ext>`, and an unchanged Piece draws the same
bytes and hits the image cache (`step_load_hero_cards.go`). Every line
stays inside the middle 900 px and off the top and bottom 30 px, so the
1:1 and 1200x630 crops keep the whole text. The card is an image like any
hero: the same `<picture>`, preload and `fetchpriority="high"`, nothing
fetched before first paint that a sourced hero would not fetch (ADR-0006).
The pipeline writes AVIF and JPEG at 480/800/1000/1200/1472 px wide
(never upscaled past the source; `heroWidths`), plus 1200 px JPEG crops at
16:9, 4:3 and 1:1 (JSON-LD `image`) and 1200x630 (`og:image`,
`twitter:image`), to `/assets/heroes/<name>-<w>x<h>.<hash>.<ext>` (hash of
the file bytes, so immutable). No WebP: AVIF covers nearly every browser
and the JPEG covers the rest. Encoder settings
(`docs/research/image-optimisation-targets.md`): AVIF 4:4:4 chroma, speed
8, quality 60 below 1200 px and 55 at 1200 px and above (`heroQuality`;
the 1200 px file is the mobile LCP image); stdlib JPEG quality 82. When a
hero's 1200 px AVIF is over 150 KB (150,000 bytes, decimal: `heroWeightBudget`) the build warns (rule `hero-weight`,
naming the piece): re-export a lighter hero. Encoded variants are cached in
`images.cache_dir` (default `node_modules/.cache/hastcode/images`, which CI
persists between deploys), keyed on the source bytes, the encoder settings
and `settingsVersion` (`internal/images`; bump it when encoding changes in
a way the settings do not capture, and every cached variant re-encodes
once); an unchanged hero is never re-encoded. `images.fast: true` raises
AVIF speed to 10 and drops JPEG to quality 75 for quicker encodes (tests);
AVIF quality tiers and chroma stay the same.

Hero source rules: drop the file straight from a phone or an export tool;
the build reads its bytes, not its name.

- **PNG or JPEG only.** Anything else, including a WebP (even one renamed
  `.png`), fails with `hero-format`: Go's WebP decoders return the wrong
  colour range, so a WebP source would ship washed out.
- **sRGB.** Profiles are never converted and the outputs are untagged
  (read as sRGB), so a source carrying a non-sRGB ICC profile (Display P3
  from an iPhone, Adobe RGB) would look desaturated. The build warns with
  `hero-colour`, naming the piece and the profile: re-export it as sRGB.
  Untagged, sRGB-tagged and grey sources are fine.
- **At least 1200 px wide** once upright (`hero-too-narrow`).
- **EXIF orientation is honoured**: a sideways-stored phone photo is
  rotated upright before resizing; no need to pre-rotate.

Author photos follow the same format rule: PNG or JPEG, sniffed from the
bytes; a WebP photo fails with `author-photo`.

On the page the hero `<img>` carries `fetchpriority="high"` and no
`loading` attribute (it is the LCP image), and `<head>` keeps one AVIF
preload with the same `imagesrcset`/`imagesizes`.

## Codebase map

| Path | What lives there |
|------|------------------|
| `cmd/builder/` | CLI only: flags, `LoadConfig`, print `Result`, exit code. No logic. |
| `builder/` | The single deep module. Public API: `Config`, `Vertical`, `Mode` (`Production`, `Preview`, `ParseMode`), `ImageConfig` + `ImageStoreMode` (`StoreLocal`, `StoreR2`) + `DefaultImageCacheDir`, `LoadConfig`, `Build(cfg, contentDir, outDir) Result`, `Result`/`Problem`, and `Prune`/`PruneOptions`/`PruneReport` (the prune command). Everything else unexported. |
| `internal/buildflags/` | The flags `cmd/builder` and `cmd/prune` share (`-content`, `-config`, `-tools`, `-cache`, `-image-cache`) and `LoadConfig()`, which applies them. |
| `builder/pipeline.go` | Phases, `registerStep`, the `site` state struct, `fail`/`warn` and `errorInProduction` (an error in Production, a warning in a Preview), the "skip failed files" filter `passed` behind `publishedExplainers()`/`publishedBriefs()`/`publishedBulletins()`/`publishedPages()`. |
| `builder/step_*.go` | One file per pipeline step (load, validate, transform, render, write). |
| `builder/urls.go` | The URL scheme: one func per page type (`explainerURL`, …), every fixed page, feed and sitemap path, the asset directories, and the retired paths (`retiredSections`, `homeAliasURL`). |
| `builder/render.go` | Output helpers: `writePage(urlPath, templComponent)` incl. the 52 KB HTML size gate (rule `html-size`; the spec's 50 KB, raised with ADR-0011), `writeXML`, `isWritten`, rule `markdown`. The output reset is `step_render_reset.go`. |
| `builder/load.go` | `eachMarkdown` and rule `frontmatter`, shared by the `step_load_*.go` steps. |
| `builder/pieces.go` | `pieceView`, what a site-wide rule reads of any Piece (file, slug, URL, title, description, hero, tags, dates, draft, body), and `s.allPieces()`/`s.publishedPieces()`: one loop over Explainers, Briefs and Bulletins for unique slugs, the verified gate, prose warnings, the AI-note rule, heroes and link sources. A rule that needs a kind's own fields ranges over that kind. |
| `builder/*_test.go` | Build-seam tests (package `builder_test`), one file per feature area. |
| `internal/content/` | Parse content files (frontmatter + body) into `Explainer`, `Brief`, `Bulletin` (`bulletin.go`, `ParseBulletin`), `Author`, `Page`, and a Repo Profile's `FactPack` (`fact_pack.go`: the Fact Pack v1 shape with its JSON names, `ParseFactPack`, and `FactPackFile(markdownFile)`, the naming rule: the same name with `.json`, beside the Markdown), `Repo` (`repo.go`: owner/name, `ParseRepo`, the one check the frontmatter `repo` key and the fetch command's `-repo` share), `India` (`india.go`, the +05:30 clock drafts are dated in), and the daily caps and the Lead's age limit (`pace.go`: `MaxExplainersAndBriefsPerDay`, `MaxBulletinsPerDay`, `CapStart`, `MaxLeadAge`), the one place the build, the release and Intake's pick read them; `scripts/daily.sh`, `candidates.py` and `report.py` keep commented copies pointing there. No config or output knowledge. |
| `builder/repo_profile.go`, `step_load_fact_packs.go`, `step_validate_fact_packs.go`, `step_transform_fact_sections.go` | Repo Profiles (ADR-0005): each Profile's Fact Pack is loaded beside its Markdown (rule `fact-pack`: missing or unparsable), checked against its `repo` (`fact-pack-repo`) and the build clock (`fact-pack-stale`, a warning when it has been unchanged upstream for over 30 days: the repository may be dormant), and mapped to the header card (`repoProfileCard` -> `views.RepoProfileCard`, `partial_repo_profile_card.templ`), the Signals and Changelog sections inserted into the body at transform 35 (`repoProfileSignals`, `repoProfileChangelog` -> `views.RepoProfileSignals`, `views.RepoProfileChangelog`; `partial_repo_profile_signals.templ`, `partial_repo_profile_changelog.templ`; rule `fact-sections`) and the `SoftwareSourceCode` JSON-LD (`softwareSourceCode`). Tests: `builder/repo_profile_test.go`, `builder/repo_profile_facts_test.go`. |
| `builder/step_validate_repo_profile_skeleton.go` | The Repo Profile skeleton: the one place the nine written headings are spelled (`repoProfileHeadings`) and where the fact sections are placed (`repoProfileFactSections`: Signals after Architecture, Changelog after Alternatives). Rules `repo-profile-sections` (a missing, extra or reordered H2, naming the heading and its position), `repo-profile-fact-section` (a hand-written Signals or Changelog) and `repo-profile-faq` (five to eight `###` questions). See "Repo Profiles" under Conventions. Tests: `builder/repo_profile_skeleton_test.go`. |
| `internal/factpack/`, `cmd/fetch/` | The fetch command (ADR-0005): `Fetcher{GitHub, CacheDir, Now, Log}` with `Fetch(ctx, repo, markdownFile)` (ten REST calls at most, `assemble.go`; file flags from the trees, `files.go`; the Fact Pack written beside the Markdown in a stable layout, `write.go`) and `Refresh(ctx, contentDir)` (`refresh.go`; what changed, fetched-at aside, `diff.go`), whose `RefreshReport.ExitStatus()` is the command's exit status (`ExitChanged` 3 when a Fact Pack was rewritten, `ExitNothingChanged` 0). `cmd/fetch` is flags and exit codes only. Tests: `internal/factpack/*_test.go` against the in-process GitHub of `fake_test.go`. See "Repo Profiles: fetching a Fact Pack". |
| `internal/github/` | The GitHub REST client two commands share: the fetch command (Fact Packs) and Intake (repository Sources' releases). `NewClient(getenv)` (token from `GITHUB_TOKEN`, refused when unset; `Client.UserAgent` defaults to the fetch command's `UserAgent`, Intake sets its own), `Get(ctx, path, v)` (Bearer token, the client's User-Agent, `Retry-After` and primary rate-limit headers honoured with a bounded backoff, 202 and 5xx retried a bounded number of times, `RateLimitError` when the wait exceeds the bound), `GetIfNoneMatch(ctx, path, etag, v)` (`Get` as a conditional request: a 304 returns `notModified`; Intake's releases request), `LastPage(header)`. |
| `internal/intake/`, `cmd/intake/` | Intake (ADR-0007): `Intake{Watchlist, Verticals, StateDir, ContentDir, Templates, HTTP, GitHubURL, Getenv, Timeout, MaxAge, Now, Log}` with `Run(ctx) (*Report, error)` (`intake.go`), `Dismiss(ctx, id)` (`dismiss.go`) and `Pick(ctx, id, PickOptions)` (`pick.go`); `LoadVerticals` (site.yaml's Verticals in display order, `verticals.go`); `LoadWatchlist` and its validation, the kinds (`Kinds`, `bulletin` among them), `Beats` (`content.BulletinBeats`, the build's list) and the discovery-only hosts, `JSONFormats`, `AdvisoryAPI`, `AdvisoryEcosystems` (`watchlist.go`); a fetcher per Source type registered from its own file's `init` (`fetch.go`: `registerFetcher` and `Entry`, what a Source published before Intake decides it is a Lead; `fetch_feed.go`: RSS 2.0 and Atom; `fetch_github.go`: repository Sources' releases through `internal/github`, the first page conditional on the stored ETag, paged to the age cutoff; `fetch_kev.go`: `json` Sources in `format: cisa-kev`, every KEV entry; `fetch_advisories.go`: `format: github-advisories`, reviewed high/critical advisories in the Source's `ecosystems`, through `internal/github`); the conditional HTTP GET with User-Agent and timeout (`http.go`); per-Source validators and newest item (`source_state.go`); failed and silent Sources (`source_health.go`); `Lead` and its ID (`lead.go`); the age cutoff (`MaxAge`, `DefaultMaxAge`, `ParseMaxAge`) and the Run loop (`intake.go`); the seen-state `state.json`, decisions including `too-old` and `undated` (`state.go`); 7-day expiry (`expire.go`); covered Leads from the content tree's cited links, normalised (`covered.go`); the queue `queue.md` (`queue.go`); the run summary (`summary.go`). Run and Dismiss write only under the state directory; Pick is the only writer under the content tree: one skeleton from the kind's template (`PickOptions{Kind, Vertical, Explainers, Beat}`, `BriefMaxAge`, `BulletinMaxAge`, `DefaultTemplates`; the template filled and written as a new file in `skeleton.go`; `slugify`, the exact-slug check and the Piece a slug names in `slug.go`). `cmd/intake` is flags and exit codes only. Tests: `internal/intake/*_test.go` against `httptest` publishers (helpers: "Tests" under Conventions). See "Intake". |
| `internal/markdown/` | goldmark `Parse` -> `*Document` (AST + source) and `Render(doc)`. Steps inspect/rewrite the AST between the two. `doc.Diagrams()` finds ```` ```mermaid ```` fences (title from a leading `%% title:` line); `doc.ReplaceDiagram(d, html)` swaps one for builder HTML; `doc.InsertHTMLAfterSection(heading, html)` places builder HTML at the end of an H2 section (a Repo Profile's fact sections); `doc.InsertHTMLAfterIntro(html)` after the intro (About's owner section). |
| `internal/mermaid/` | Mermaid -> SVG: one batch Node process (`render.mjs`, embedded) per build, type/syntax checks, post-processing, on-disk cache by source hash, `PrefixIDs`. |
| `internal/views/` | templ components + view-model structs (`models.go`). |
| `internal/images/` | Resize/crop/encode (AVIF, JPEG; per-variant quality) through a worker pool with an on-disk cache. Knows nothing of heroes or URLs. |
| `builder/step_load_hero_cards.go`, `internal/views/card.go`, `internal/views/hero_card.go`, `internal/views/title_card.go` | The generated heroes: a Piece without `hero` gets a 1600x900 PNG drawn by the build, a Repo Profile the hero card from its Fact Pack (`views.HeroCardPNG(views.HeroCard)`; `views.HeroCardText` is the renderer's text seam, see "Tests"), every other kind and a Brief the title card from its title, kind and Vertical (`views.TitleCardPNG(views.TitleCard)`); both share the canvas (`card.go`: `drawCard`, `cardRun`, `centredRule`, the fit, wrap and cut of each line). The card is written under the build cache (`hero-cards/`) and registered as the Piece's hero source before validate heroes (`s.registerHeroCard`), so the hero pipeline encodes it like a sourced file (variants named `<slug>-card-<w>x<h>.<hash>.<ext>`). Tests: `builder/hero_card_test.go`, `builder/title_card_test.go`, `internal/views/hero_card_test.go`. |
| `builder/image_store.go`, `step_render_upload_images.go` | The Image Store seam: `s.imageURL(sitePath)` (the URL pages use), `s.storeImage(sitePath, file, data, type)` (write in local mode, queue in r2 mode), `openImageStore` (config + credentials, checked before any step), and the upload step. See "Image Store". |
| `internal/imagestore/` | The R2 client (aws-sdk-go-v2): env var names, `FromEnv`, `New(creds, bucket)`, `Upload` (HEAD then PUT on a bounded pool), `List(prefix)` (ListObjectsV2 pages), `Delete(keys)` (DeleteObjects, 1,000 keys per request). Shared with the prune command. |
| `builder/prune.go`, `cmd/prune/` | The prune command: `Prune(ctx, cfg, contentDir, PruneOptions{Delete, Log}) (PruneReport, error)` builds the tree locally (Production + Preview) for `ImageKeys`, lists the bucket, reports and optionally deletes the rest; `make prune-images` runs it as a dry run. Tests: `builder/prune_test.go`. See "Image Store". |
| `internal/buildtest/image_store.go` | `NewImageStore(t)`: the fake Image Store (httptest S3: HEAD, PUT, ListObjectsV2, DeleteObjects). |
| `internal/views/brand.go`, `og_badge.go`, `touch_icon.go` | Brand constants (`PublicationName`, `Tagline`, `MarkPath`), the light/dark palettes, the generated SVG mark, the generated 1200x630 PNG OG badge (`OGBadge()`, Go fonts, `/assets/og-badge.<hash>.png`), the crawlable 192x192 PNG icon drawn from the mark's own path data (`TouchIconPath` = `/apple-touch-icon.png`, `TouchIconPNG()`, ADR-0013), `StaticAssets()` (the mark and the icon). Tests: `builder/touch_icon_test.go`. |
| `internal/images/source.go` | Source rules, pure Go: `Inspect(path) Info` sniffs PNG/JPEG from the bytes (`ErrWebP` for WebP), reads the EXIF orientation (upright `Width`/`Height`) and the ICC profile description (`Profile`, `SRGB`); the encoder applies the orientation right after decoding. |
| `internal/buildtest/hero_sources.go` | Hand-built hero source fixtures: `HeroWebP`, `HeroJPEG`, `WithEXIFOrientation`, `ICCProfile` + `WithJPEGICCProfile`/`WithPNGICCProfile`, `Quadrants`, and `DecodePixels` for pixel checks. |
| `internal/views/analytics.go`, `layout_analytics.templ` | Google Analytics 4 (ADR-0008): the inline snippet (`analyticsSnippet`: regional `analytics_storage` consent defaults, the host guard with Google's `ga-disable-<id>` opt-out, the config) and the deferred gtag.js. Validated by `builder/step_validate_analytics_config.go` (rule `analytics-config`). Tests: `builder/ads_analytics_test.go`. |
| `internal/views/site.css`, `stylesheet.go`, `theme.js` | The one stylesheet (inlined in every page's `<head>`, ADR-0006) and the inline theme-toggle script. |
| `builder/step_render_authors.go`, `step_{validate,transform,render}_author_photos.go` | Author pages (`/authors/<slug>/`: h-card, photo, profiles, latest pieces via `s.authorPieces`, top-level `Person` or `Organization` by the Author's `kind`) and the square photo (validate, encode, write). |
| `builder/bulletin.go`, `step_load_bulletins.go`, `step_validate_bulletin_shape.go`, `step_validate_bulletins_switch.go`, `step_render_bulletins.go`, `step_render_bulletins_index.go` | Bulletins (ADR-0015): the labels and section headings the steps share, `s.liveBulletins()`/`s.isLive(b)`/`s.bulletinsSectionOn()` (the switch is on and the Bulletin is no draft; every listing, link, feed, sitemap and search step reads these), loading `content/bulletins/`, the shape (rules `bulletin-length`, `bulletin-sections`, `bulletin-source`, `bulletin-lead-age`, `bulletin-beat`, `bulletin-keys`, `bulletin-explainer-link`; Explainer links through `brief_links.go`'s `s.explainerLinks(body)` and `s.checkExplainerListing`, which the Brief's `brief-explainer-link` shares, as both share `isAbsoluteHTTP` for `source_url`), the switch (rule `bulletins-off`), the page `/bulletins/<slug>/` (`views.BulletinArticle`, `article_bulletin.templ`; the credit `views.PublisherCredit`, `partial_credit.templ`; the NewsArticle author `s.publisherCredit()` in `head.go`) and, while the section is live, the index `/bulletins/` (`views.BulletinsIndex`, `listing_bulletins.templ`). See "Bulletins" and "The Bulletins section" under Conventions. Tests: `builder/bulletin_test.go`, `builder/bulletin_gates_test.go` (the shape), `builder/bulletins_section_test.go`. |
| `builder/step_validate_ai_note.go` | No AI note (ADR-0014): rule `ai-note` fails any Explainer, Brief, Bulletin, static page, Author file or site.yaml Vertical whose Reader-visible text says AI made the Piece (the old note, "drafted with AI", "this piece is AI-generated"); AI as a topic passes. |
| `builder/step_{load_static_pages,validate_static_page_paths,render_static_pages}.go`, `step_render_not_found.go` | Static pages from `content/pages/` (slug may not take a Vertical or reserved path, rule `page-path`) and the noindex `/404.html`. |
| `builder/step_validate_owner_name.go`, `step_transform_owner_section.go`, `internal/views/partial_owner.templ` | Owner on About (ADR-0015, ADR-0019): rule `owner-name` on site.yaml's `owner_name`, and the "Who writes HastCode" section (`views.OwnerSection`, anchor `views.OwnerSectionID`) inserted after About's intro: the owner with `owner_same_as` when named, then site.yaml's Reviewers with their profiles when any is listed, then every organization-kind Author. See "Owner on About" and "Reviewers" under Conventions. Tests: `builder/owner_test.go`, `builder/reviewers_on_pages_test.go`. |
| `builder/step_render_home.go`, `step_render_verticals.go`, `step_render_kinds.go` | Listings: home `/` (6 latest Explainers, 5 latest Briefs, every Vertical with its `description`, kind links), Vertical hubs `/{vertical}/` and kind pages `/explainers/{kind}/` (both paginated, `s.listingPage`). |
| `builder/listing.go`, `builder/related.go` | Shared listing helpers: `newestFirst` (via `newestExplainers`/`newestBriefs`), `s.explainerItems`/`s.briefItems` (-> `views.ListingItem` with the 480 px hero thumbnail), `explainerKinds` (badge and kind-page names); `s.readingLists(e)` ("More in {Vertical}" and "Related" at the end of an Explainer). |
| `builder/step_render_link_gate.go` | The site-wide broken internal link gate (rule `broken-link`), last in the render phase. |
| `builder/step_render_search.go`, `step_write_search_index.go` | The noindex `/search/` page and the Pagefind post-step (rule `search-index`) that indexes the written output into `/pagefind/`. |
| `internal/pagefind/` | Runs the Pagefind CLI (`node node_modules/pagefind/lib/runner/bin.cjs --site …`) and reads the bundle's page count. |
| `internal/views/page_search.templ`, `search.js` | Search page and its inline lazy loader (Pagefind modular UI on first focus). |
| `builder/chrome.go` | `s.page(urlPath, title, description)`: every page's `views.Page` incl. canonical, default Open Graph, header/footer nav, ads flag and Google Analytics 4 config. |
| `builder/head.go` | Head + JSON-LD shared by page types: `s.articlePage(articleHead{Type, URL, Headline, …, Breadcrumbs})` (Article/NewsArticle + BreadcrumbList + og:type article with the 1200x630 hero crop + visible breadcrumb), and the schema builders `s.author(author)` (an article's `articleHead.Author` for an Explainer or a Brief), `s.publisherCredit()` (a Bulletin's: the HastCode Organization with the About page as url), `s.organization()`, `s.breadcrumbs(links)`, `s.absURL(path)`. |
| `internal/schema/` | schema.org JSON-LD node types (`Article` with `TypeArticle`/`TypeNewsArticle`, `Person`, `Organization`, `BreadcrumbList`, `WebSite` + `NewSearchAction`; `SoftwareSourceCode` for Repo Profiles only). Plain data; `views.StructuredData` marshals each `Page.StructuredData` block into `<head>`. |
| `internal/vercel/` | Build Output API writer (`static/` files, `config.json` with `Route`s) and `NewRouter`, the local router that applies a built `config.json`'s routes. |
| `internal/buildtest/` | Test support for the Build seam (fixtures, run build, parse output). |
| `subscribe/` | The subscribe function: `New(Config) http.Handler`, `ConfigFromEnv()`, form contract constants (`Path`, `SubscribedPath`, `HoneypotField`). Buttondown client in `buttondown.go`, per-IP limiter in `ratelimit.go`. Subscribe-seam tests in `subscribe_test.go`. |
| `api/subscribe.go` | Vercel Go function entry (package `handler`, `func Handler`). Wiring only. No other `.go` files here: each becomes a function. |
| `cmd/subscribe/` | Local run of the subscribe function plus the built site, behind the built `config.json` routes. |
| `builder/step_write_vercel_config.go` | The routing table (`routes()`): cache headers, 410s, `/home` 301, trailing-slash 308s, 404 fallback. |
| `internal/release/`, `cmd/release/`, `scripts/release.sh` | The Author's release step and Gap Day arithmetic (ADR-0012, ADR-0015, ADR-0016): `GapDays` (Explainers and Briefs only), `Redate` (Explainers only), `BulletinAllowance` (today's, for `make daily`, with the reason when it is 0), `Today` (today's open slots by the split, for `make daily`), `NewPlacement`/`Apply` (moves the Explainer drafts a release would hold to an open day, for `make daily`), `Bulletins` (the switch, passed in: the package reads no site.yaml and imports no `builder`), `Rearrange` (a release's moves of held Explainers back to `CapStart` and held Bulletins inside their Lead's window, ADR-0023), `NewPlan`/`NewPlanAfterMoves`/`Apply` (two caps, `content.MaxExplainersAndBriefsPerDay` Explainers and `content.MaxBulletinsPerDay`, the build's own; Briefs uncapped; with no files it releases what fits each day and `Plan.OverCap` lists the rest, `Hold` says what to do with each; `Plan.Held` lists the Bulletins left as drafts while the switch is off, `Paths` names Pieces in a message; edits frontmatter lines in place through `content.SplitFrontmatter`). `ChooseReviewer` and `Plan.Reviewer` (the Reviewer a release records, from the configured ones passed in, ADR-0021). `cmd/release` is flags and exit codes (`-gaps`, `-redate`, `-dry`, `-bulletin-allowance`, `-today`, `-place`, `-site`, `-reviewer`), and reads `bulletins_enabled` and `reviewers` from `-site` through `builder.LoadConfig`; its tests (`cmd/release/main_test.go`) build it and run it over fixture content; the script runs it, then the production build, then commits. See "Intake". |
| `builder/step_render_twins.go` | The Agent Surface's Markdown twins (ADR-0011): `twinURL`, the `twin` value per Piece, the header, and `absoluteTwinLinks` (internal links made absolute, located through the parsed tree). See "The Agent Surface". |
| `builder/step_write_llms_txt.go`, `builder/step_write_markdown_sitemap.go` | `/llms.txt` (orientation, never lists Pieces) and `/sitemap.md` (every live Piece's twin by Vertical, then Briefs, then live Bulletins). |
| `builder/step_write_cloudflare_manifest.go`, `internal/cloudflare/` | The Production Target's manifest: `<out>/wrangler.json` (Workers Static Assets config, `main` -> `worker/index.js`) plus `static/_headers` and `static/_redirects`. See "Deploying". |
| `internal/deploy/`, `cmd/adapt/` | The deploy-adapter rule: `Apply(out, target)` (remove the other Target's files in place, write the Target's overlays); `make adapt TARGET=cloudflare\|vercel` runs it. Also the one map of Target spellings: `ParseTarget` reads a name (`cloudflare`), short code (`cf`) or Publish tag (`PUBCF-…`); `Target.Code()`, `Target.TagPrefix()`. |
| `cmd/target/` | `go run ./cmd/target <name\|code\|tag>` prints `target=`, `code=`, `tag_prefix=`: how `scripts/publish.sh` and `scripts/publish-gate.sh` spell a Target. |
| `builder/step_write_page_index.go`, `step_write_page_manifest.go` | Reads every written HTML page back (canonical, noindex, `<time>`s, hash of `<main>`) and diffs it against the previous build's page manifest in the build cache; the last write step saves the new manifest when the build passed. |
| `builder/step_write_feeds.go`, `step_write_sitemap.go`, `step_write_news_sitemap.go`, `step_write_robots.go`, `step_write_unlist_later_listing_pages.go`, `step_validate_indexnow_key.go`, `step_write_indexnow.go`, `step_write_websub.go` | Full-text RSS feeds (with the WebSub `rel="hub"` link), `/sitemap.xml` + `/news-sitemap.xml`, `/robots.txt`, the IndexNow key file and changed-URL artefact, the WebSub changed-feed artefact. See "Feeds, sitemaps, robots and IndexNow". |
| `scripts/websub/ping.sh` | The Production publish job's WebSub hub ping (one form POST per Publish; a failure only warns). Tested in `scripts/websub/ping_test.go` against a local stand-in hub. See "WebSub hub ping". |
| `internal/crawlcheck/`, `cmd/crawlcheck/` | `make crawl-check`: `Checker{Site, HTTP, WWW, Crawlers, Client, Timeout, Out}` with `New(siteURL)` (the three addresses from `site_url`) and `Run(ctx) Report` (`crawlcheck.go`: robots.txt, crawler access, the redirects; `Report.ExitCode()`); the RFC 9309 group reading (`robots.go`); the crawler list with each owner's user-agent string, robots tokens and page (`crawlers.go`). `cmd/crawlcheck` is flags and exit codes only. Tests: `internal/crawlcheck/*_test.go` against local stand-ins. See "Crawl check". |
| `site.yaml` | Site config: `site_url`, `verticals`, `images` (`store`, `base_url`, `bucket`, `cache_dir`; see "Image Store"), `ga_measurement_id` (Google Analytics 4 Measurement ID `G-…`, ADR-0008; Production and QA builds fail with `analytics-config` while blank or malformed; Previews and `make dev` never carry analytics), `ads_enabled`, `adsense_client` (required when ads are on), `adsense_slots` (AdSense ad unit id per slot position `after-tldr`, `after-what-happened`, `after-body`; required for Production and QA builds when ads are on; Previews and `make dev` never carry ads), `ads_txt` (records written verbatim to `/ads.txt`; malformed lines fail with `ads-txt`; empty = no file), `indexnow_key` (public, stable; blank = IndexNow off), `same_as` (home Organization profiles), `bulletins_enabled` (the Bulletins switch, ADR-0015; `false` until the Author turns it on; see "Bulletins" under Conventions), `owner_name` (the AdSense account holder's name, which only the Author enters; the About page names the owner under "Who writes HastCode"; blank warns with `owner-name` and the section names nobody, and fails a Production build while `bulletins_enabled` is true; see "Owner on About" under Conventions), `owner_same_as` (the owner's public profiles, absolute https URLs or the build fails with `owner-links`; the sameAs of the `reviewedBy` of every verified Piece without a Reviewer; only the Author enters them), `reviewers` (the Reviewers, ADR-0021: `id`, `name`, `same_as`; ships empty; see "Reviewers" under Conventions). |
| `package.json` | Pinned Node build tools (`beautiful-mermaid`, `pagefind`). Not a JS app. |

Planned homes for parallel tickets: editorial gates -> `builder/step_validate_*.go`;
hero images -> `builder/step_validate_heroes.go`, `step_transform_heroes.go`, `step_render_hero_assets.go` +
`internal/images/`; Mermaid -> `builder/step_transform_diagrams.go` +
`internal/mermaid/`; design system -> `internal/views/layout_*.templ` + CSS.

## Conventions

**Adding a pipeline step.** Create `builder/step_<phase>_<what>.go` with an
`init()` that calls `registerStep(phase, order, name, fn)`: one step per
file, so a feature spanning phases (heroes: validate, encode, write) is one
file per phase. Do not edit a central list. A step returning an error stops
the build with rule `build-step`. Phases run in order: `phaseLoad` -> `phaseValidate` ->
`phaseTransform` -> `phaseRender` -> `phaseWrite`; within a phase, by `order`
(use gaps: 10, 20, 30…). Existing orders: load authors 10, load explainers 20,
load fact packs 22 (Repo Profiles), load static pages 25, load briefs 25,
load bulletins 26, exclude drafts (production only; Explainers, Briefs
and Bulletins) 30, draw hero cards 35 (every Explainer, Brief and Bulletin without
`hero`: the card is drawn, cached and registered as the hero source); validate ads config 5, analytics config 7, owner name 8 (`owner-name`), owner links 9 (`owner-links`), references 10, Brief references 12,
no AI note 13 (`ai-note`), Fact Packs 15, unique slugs 20, static page paths 25, Explainer skeleton 30, Repo Profile
skeleton 32, Brief skeleton 35, Bulletin shape 36 (`bulletin-*`), section-length warning 40, prose warnings 41
(`sentence-length`, `banned-word`, `question-heading`), Bulletins switch 44 (`bulletins-off`), verified gate 45, Review-overdue warning 50, validate heroes 50
(Explainers, Briefs and Bulletins), author photos 55; transform render diagrams 10,
rewrite Brief Explainer links 20, merge Explainer frontmatter sources 30
(and a Repo Profile's Fact Pack sources), insert Repo Profile fact sections 35,
insert the About owner section 40, encode heroes 50, encode author photos 55;
render reset 0, write site assets 10 (`/mark.svg`, `/apple-touch-icon.png`, and the OG badge), write hero assets 15,
write author photos 16, upload images 17 (r2 mode), render explainers 20, render briefs 30, render bulletins 35, render author pages 40,
render briefs index 40, render bulletins index 41 (only while the section is live), render static pages 45, render vertical hubs 50,
render kind pages 52, render home 54, render subscribed page 60,
render search page 62, render 404 page 65, check internal links 1000
(it reads every written page; only write Markdown twins 1010 comes after
it, because a twin follows its page, ADR-0011); validate IndexNow key 6, validate ads.txt 6; write
phase: index written pages 5 (reads the output back; later write steps use
`s.index`), feeds 20, sitemap 30, llms.txt 32, sitemap.md 33, news sitemap 35, robots.txt 40, ads.txt 41, IndexNow
key + changed URLs 50, WebSub changed feeds 55, author placeholders 60, config.json 100, Cloudflare manifest 105, index search 800 (Pagefind over the
final output), save page manifest 900 (keep it last).

**Internal links.** After every page is written, `checkInternalLinks`
reads each HTML file in the output and resolves every `href` that stays on
the site (root-relative, page-relative, or absolute on `site_url`'s host;
query and fragment ignored). It must name a written file or a directory
index (`/a/` -> `/a/index.html`; `/a` without the slash is broken), or a
path the build does not write itself (`linkTargetsNotWritten`:
`/api/subscribe`, `/feed.xml`, `/{vertical}/feed.xml`,
`/briefs/feed.xml`, `/bulletins/feed.xml` (only while the Bulletins
section is live), `/sitemap.xml`, `/news-sitemap.xml`, `/llms.txt`,
`/sitemap.md`; feeds, sitemaps and the Agent Surface files are written in
the write phase, after the gate, so their entries stay), or the page's own
Markdown twin (written right after the gate). Otherwise it is a `broken-link`
error naming the page and the target, attributed to the page's content
file ("" for home and listings), and the page is removed from the output.
Header and footer links are checked on every page, so the About, Contact,
Editorial Policy and Privacy pages must exist (`buildtest.NewTree()` includes them).
Brief Explainer links and `related` slugs are checked earlier, at the
source, under the same rule.

**Listings.** Every listing shows `views.ListingItem`s through
`@PieceList(class, items, headingLevel)` (`partial_piece_list.templ`):
480 px hero thumbnail (AVIF/JPEG, lazy, size reserved), kind badge
(Explainers), title, description, date, as h-entry. Listings use
`s.publishedExplainers()`/`s.publishedBriefs()`, so drafts never appear in
production; the Bulletins index uses `s.liveBulletins()`, so it never
lists a draft, in a Preview either. Verticals come only from `site.yaml` (`slug`, `name`,
`description`, `order`): a new entry gets a hub, a header nav link and a
home entry.

**Briefs.** `content/briefs/<slug>.md` -> `/briefs/<slug>/` (NewsArticle via
`s.articlePage`). Skeleton (`step_validate_brief_skeleton.go`): ≤ 250 words incl.
headings (`brief-length`), H2s exactly "What happened" then "Why it matters"
(`brief-sections`; an intro is allowed), absolute http(s) `source_url`
(`brief-source`), ≥ 1 body link to an Explainer and `explainers` frontmatter
= the linked slugs (`brief-explainer-link`). Body Explainer links are a bare
slug (`[text](raft-leader-election)`) or `/{vertical}/{slug}` (slash and
`#fragment` optional); an unknown target is `broken-link`, a known one is
rewritten to the canonical trailing-slash URL (`brief_links.go`). The first
ad slot follows "What happened".

**Bulletins** (ADR-0015, ADR-0021, GLOSSARY "Bulletin"). A short, dated
report of one first-party document, credited to its beat's House Byline
(`site.yaml` `bylines.bulletins`, which maps all five: `security:
nadia-okafor`, `cloud-and-developer-tools: tomas-eklund`,
`os-browsers-and-runtimes: kenji-hallberg`, `ai-platforms:
anjali-subramanian`, `standards-and-protocols: devon-gallagher`).
`content/bulletins/<slug>.md` -> `/bulletins/<slug>/`. Frontmatter
(`content.ParseBulletin`): `title`, `description`, `tags` (the first names
its beat, one of `content.BulletinBeats`: `security`,
`cloud-and-developer-tools`, `os-browsers-and-runtimes`, `ai-platforms` or
`standards-and-protocols`), `published` (RFC 3339 with offset, India time
`+05:30` for new ones), `lead_published` (the date of the document it
reports, the Lead's, RFC 3339 with offset; `make lead KIND=bulletin` writes
it; optional to parse, required by `bulletin-lead-age`), `source_url` (the
one first-party document; a list parses, into `SourceURLs`, so
`bulletin-source` can name the count),
optional `explainers`, `draft`, `verified`, optional `hero`/`hero_alt`,
and `author` (the beat's House Byline; rule `byline-area` in
`step_validate_bulletin_byline.go`, validate 37, fails another author or
none, a `bylines.bulletins` key that is not a beat and, once any beat is
mapped, a beat with no entry; a Bulletin on a beat with no byline fails
in every config, as none is credited to the Publisher). `vertical` and `kind` parse
(`ForeignKeys`) only to fail `bulletin-keys`; `reviewed`, `related`, `sources` or any other key fails
with `frontmatter`. The shape (`step_validate_bulletin_shape.go`, validate
36, errors in production and preview, every message ending "see
docs/editorial/bulletin-writing-guide.md"): ≤ 250 words incl. headings
(`bulletin-length`); H2s exactly "What changed", "Who is affected and what
to do", "Why it matters", in that order, with nothing before the first
(`bulletin-sections`); exactly one absolute http(s) `source_url`
(`bulletin-source`; that it is first-party is the Author's check);
`lead_published` present, not after `published` and at most 72 hours
before it, each in its own offset (`bulletin-lead-age`); the first tag a
beat and no second beat (`bulletin-beat`); no `vertical` or `kind`
(`bulletin-keys`); an Explainer link is optional, but each names a
live Explainer by its path `/{vertical}/{slug}/` (an unknown or draft one
is `broken-link`, a bare slug is `bulletin-explainer-link`) and
`explainers` lists exactly the linked slugs (`bulletin-explainer-link`).
The prose warnings run on Bulletins too. The page
(`step_render_bulletins.go`, `article_bulletin.templ`) has the label
"Bulletin", the title, the three H2 sections "What changed", "Who is
affected and what to do", "Why it matters" (spelled in `builder/bulletin.go`;
the first ad slot follows "What changed"), its date and time in India time
(`content.India`, "24 November 2026, 09:30 IST"; the `<time datetime>` and JSON-LD keep the
frontmatter's offset), its byline linking the byline's Author page with
"(house byline)" beside it (`views.HouseByline`, `partial_byline.templ`,
`.byline a.p-author`) or, with no `author`, "By HastCode" linking `/about/`
(`partial_credit.templ`, `.credit a.p-author`), the source's host, a
NewsArticle whose author is the byline as an Organization (`s.author`) or
else the HastCode Organization with the About page as its url
(`s.publisherCredit()`), and whose publisher is `s.organization()`,
the breadcrumb Home > Bulletins > the Bulletin (Home > the Bulletin while
the section is not live: a draft in a Preview), the title card when it
names no `hero` (eyebrow "BULLETIN"), and a Markdown twin. A Bulletin is a
Piece for the site-wide rules: `duplicate-slug`, `broken-link`, `ai-note`
("this bulletin" and "our bulletins" count as the site's own work),
`unverified`, `author-placeholder` and the hero rules, and it has its own
`publish-pace` cap of one a day ("The publish-pace gate") and its own
place in `make release` (refused while the switch is off, refused once
expired, never re-dated to a Gap Day; "The daily rhythm"), and `make daily` drafts at most one a
day, only while the switch is on ("When Bulletins are drafted"). Its
index, menu link, feed, sitemaps and search are "The Bulletins section"
below. Writing one: `make lead ID=…
KIND=bulletin` (README "Intake") writes the skeleton from a Lead, or copy
`docs/editorial/bulletin-template.md`; follow
`bulletin-writing-guide.md`. The template is built by
`builder/kind_templates_test.go`.

**The Bulletins switch.** `site.yaml` `bulletins_enabled`, `false` by
default and in `site.yaml` until the Author turns it on (no gate since
ADR-0020; the runbook keeps the lawyer question as advice). While false, a
**production** build fails on any non-draft Bulletin (rule
`bulletins-off`, naming the file; the page is not written;
`step_validate_bulletins_switch.go`), so a hand edit that lifts `draft`
cannot bypass the switch, and production drops draft Bulletins like any
draft, so nothing links to Bulletins and no menu shows them. Previews
render draft Bulletins either way and only warn (`bulletins-off`) on a
non-draft one. `make release` reads the same switch (`cmd/release`
reads it through `builder.LoadConfig` and passes it to `internal/release`
as a `release.Bulletins`): while false it releases no Bulletin, and
today's Bulletin allowance (`cmd/release -bulletin-allowance`, for `make
daily`) is 0, so `make daily` drafts none. While true, `make daily` drafts
at most one a day and a verified non-draft Bulletin publishes. No
page says "News": the section is "Bulletins" (tested in
`builder/bulletin_test.go`; the template and guide in
`scripts/daily/docs_test.go`; and for the
feeds, `llms.txt` and `sitemap.md` in `builder/bulletins_section_test.go`).
The Author's steps (advice on the lawyer question and the checking
minutes, `owner_name`, turning the switch on, a Bulletin day, why `make release`
may refuse one, and the weekly check with the trigger for two a day) are
in `docs/author-runbook.md`, section "7. Bulletins: turning them on and
running them".

**The Bulletins section.** A Bulletin is *live* when the switch is on and
it is not a draft (`s.isLive(b)`; `s.liveBulletins()` are the live ones
that passed every gate). The section exists only while at least one is
live (`s.bulletinsSectionOn()`), in Production and Previews alike; then the
build writes the index `/bulletins/` (newest first, 20 a page,
`/bulletins/page/{n}/`, breadcrumb Home > Bulletins,
`step_render_bulletins_index.go`), a "Bulletins" link between Briefs and
Search in every page's header (`views.Chrome.Bulletins`, zero = no link),
the Home > Bulletins > Bulletin breadcrumb, a "Bulletins" browse link on
`/search/`, `/bulletins/feed.xml` (advertised in the index's head), and
it lists live Bulletins in `/feed.xml`, `/news-sitemap.xml`,
`/sitemap.xml`, `/sitemap.md`, `/llms.txt`, the IndexNow and WebSub
artefacts and the search index (see "Feeds, sitemaps, robots and
IndexNow" and "Search"). Otherwise none of these exist and no page links
`/bulletins/`. A draft a Preview renders for review is never listed: it
is left out of the page index (so of `sitemap.xml` and IndexNow,
`s.unlistedPages()`) and its article carries no `data-pagefind-body`.
The footer's feed row does not list the Bulletins feed: the header link
already costs every page 36 bytes against the 52 KB size gate (largest
page 2026-11-24: 349 bytes under with the link, 385 without;
`TestBulletinsMenu_CostsAPageAtMost40Bytes`). On a phone narrower than
about 380 px the header's links and toggle wrap onto two rows
(`.site-nav` wraps once `.brand` is down to the unbroken wordmark; with
the switch off the header looks as before from 320 px up). Tests:
`builder/bulletins_section_test.go`.

**Owner on About: Who writes HastCode** (ADR-0015, ADR-0019).
`site.yaml` `owner_name` is the owner's name, the AdSense account holder,
and only the Author enters it. HastCode is run by one person, the Author,
who is also the owner; every Piece's byline is a House Byline, a disclosed
house name. The build inserts a "Who writes HastCode" section right after
the About page's intro (`step_transform_owner_section.go`,
`views.OwnerSection` in `partial_owner.templ`, `<h2
id="who-is-behind-hastcode">`, the anchor kept from the first version of
the section). With a name it says "HastCode is run by one person, <name>,
who researches, verifies and edits every piece …" and lists
`owner_same_as` as their profiles. It then lists every House Byline, read
from the organization-kind Author files (so a new byline file appears
without editing About), each linking its profile, and says "These bylines
are house names, not real individuals." It never says the Pieces are made
by people alone (ADR-0014's honesty guard). No page says "editorial team":
About, the Editorial Policy ("One person, the Author, verifies every
piece"), Contact and Mira Vance's page describe one person. Mira Vance's
page and the Editorial Policy link `/about/#who-is-behind-hastcode`; the
Editorial Policy also has a "Bulletins" section (one first-party document,
credited to the house byline for its beat). While `owner_name` is blank, every build warns
(rule `owner-name`, `step_validate_owner_name.go`) and the section lists
the bylines but names nobody; a daily release is never blocked; once
`bulletins_enabled` is true, a blank name fails a Production build (a
Preview still only warns). Tests: `builder/owner_test.go`, which also
builds the repository's own `content/pages/` and `content/authors/`
(the byline list, links, the Bulletins section, `ai-note`, no "News", no
"editorial team", no human-only claim). `buildtest.Config()` carries
`buildtest.OwnerName`, so fixture builds with Bulletins on pass; tests of
a blank name clear it.

**The verifier** (ADR-0019). With `owner_name` set, every Explainer, Brief
and Bulletin with a `verified` date shows "Verified by <owner_name> on
<date>" in its header (`views.VerifiedBy`, `partial_verified_by.templ`),
the name linking `/about/#who-is-behind-hastcode`; its Markdown twin
carries the same line, and its Article or NewsArticle gains `reviewedBy`, a
Person with `owner_same_as` as `sameAs` (`builder/verifier.go`). The
`author` stays the House Byline. Blank
`owner_name` or no `verified` date: no line, no `reviewedBy`. Rule
`owner-links` (`step_validate_owner_links.go`) fails any `owner_same_as`
entry that is not an absolute https URL. Tests:
`builder/verified_by_test.go`.

**Reviewers** (ADR-0021). `site.yaml`'s `reviewers` lists the real people
who verify drafts (`builder.Reviewer`: `id`, `name`, `same_as`); it ships
empty and only the Author fills it. The release names one with
`REVIEWER=<id>` (`cmd/release -reviewer`): it writes `reviewer: <id>`
under `verified:` on every Piece it releases, the plan's lines end with
the Reviewer's name, and the commit reads "Release <day>: <titles>,
verified by <name>". With no Reviewers configured the release takes none
and behaves as before; once one is, a release without `REVIEWER=`, or
with an id not listed, is refused with the usage (exit 2) before any file
changes. Two Reviewers on one day are two releases, each with its own
`FILES=`. A Piece with a `reviewer` shows "Verified by <their name> on
<date>", linking their first profile, in its header and twin, and its
`reviewedBy` is that Person with their `same_as`; a Piece without one
keeps the owner (above). Rules: `reviewer-unknown`
(`step_validate_reviewer_known.go`, a Piece's id not in the list),
`reviewers` (an entry without an id or a name, or an id twice),
`reviewer-links` (a profile that is not an absolute https URL) and
`reviewer-not-byline` (an id or name that is an Author file's: a Reviewer
is never a House Byline and never gets an Author page), the last three in
`step_validate_reviewers.go`. Agents never write `reviewer:`, as they
never write `verified:`. Tests: `builder/reviewer_test.go`,
`internal/release/reviewer_test.go`, `cmd/release/main_test.go`.

The pages say who verifies (`step_transform_reviewer_wording.go`). While
no Reviewer is listed, About and the Editorial Policy read exactly as
written in `content/pages/`: the Author verifies every piece. From the
day one is listed, About's "Who writes HastCode" names each Reviewer with
their profile links above the house bylines, and the step puts Reviewer
wording in place of the passages that say one person verifies (About's
description and "How we work", the Editorial Policy's "Verification").
A Bulletin byline's profile says named Reviewers verify its Pieces; while
none is listed the build shows the sentence the nine older profiles carry
instead, and those nine keep their wording in both states. Changing one
of those passages in `content/` means changing it in the step too;
`builder/reviewers_on_pages_test.go` fails until both match. Each draft
in the review queue has a `Reviewer: __` line for the person who takes it.

**No AI note** (ADR-0014). No Reader sees an AI-assistance note, or
wording that says AI made a Piece, anywhere on the site: pages, Markdown
twins, `llms.txt`, feeds, sitemaps and structured data. The error rule
`ai-note` (`step_validate_ai_note.go`, production and preview) fails
every Explainer, Brief, Bulletin, static page and Author file, and every site.yaml
Vertical name and description, whose Reader-visible text holds:

- the note's own wording anywhere: "drafted with/by/using" an AI term
  (AI, Claude, ChatGPT, GPT, Gemini, Copilot, an LLM, a language model),
  or an "AI-assistance note";
- a sentence that opens with how it was made ("Generated with Claude.",
  "Written using an LLM, ..."), or is only an "AI-generated" label;
- a sentence about this Piece or the site's own work ("this piece",
  "our pieces", HastCode, the editorial team, Mira Vance, "Drafts ...")
  that says AI made it ("written with the help of AI", "AI-generated",
  "with AI assistance").

Any case, across line breaks, blockquote markers and emphasis, with any
Unicode space or dash between the words. It reads the title,
description, tags, `hero_alt`, `who_for` and the whole body source (HTML
comments and code included, since the twin carries them), and an
Author's name, photo alt and bio; never frontmatter YAML comments, and
never Source titles (other publishers' titles). AI as a topic passes:
"AI-assisted development", "Copilot's AI assistance in code review",
"Was pgrust written by AI?". The repository itself is not a Reader
surface (ADR-0014). Tests: `builder/ai_note_test.go`.

**Editorial warnings.** These point at prose and never fail a build;
production and preview builds both print them, so `make release`, `make
dev` and `make daily`'s page check show them. `section-length`
(`step_validate_section_length.go`, Explainers only): an H2 section over
250 words of prose, code excluded. The prose warnings
(`step_validate_prose.go`, every Explainer kind, every Brief and every
Bulletin) turn
voice rule 5 in `docs/editorial/house-byline-voice.md` into numbers:
`sentence-length` is a sentence over 40 words (the message names its H2,
or "the opening" before the first one, its first six words and its word
count; words inside quotation marks count, and an inline code span counts
as one word; a full stop ends a sentence except after "e.g.", "i.e.",
"vs.", "cf.", "approx.", "Fig.", an initial, or "No." before a number;
known limits: a sentence ending on one capital letter ("Plan B.") is read
as an initial, and one opening with an all lower-case word ("npm",
"etcd") is not split off, so either can join two sentences into one
warning); `banned-word` is a word or phrase on rule 5's banned list (the list
lives in rule 5; the code's copy is `banned`, with `fillerJust` for the
instruction verbs after "just" and `technicalMagic` for "magic number"
and "magic bytes", which never warn; "just" after a form of "be", as in
"is just run once", never warns either), skipped inside quotation marks
(straight or curly double quotes, or curly single quotes: a Source's
words) and inline code; `question-heading`
is an H2 ending in "?" (H3s are never read, so a Repo Profile's FAQ
questions never warn). They read paragraphs and list items only: never
frontmatter, headings (but `question-heading`'s H2s), fenced code
(Mermaid included), inline code, tables, blockquotes, images, raw HTML or link URLs (a link's text is read). Signals and
Changelog render after validation, so they are never seen, and a block
still holding a `TODO(author)` hint is left to `author-placeholder`.
Static pages are not Pieces and are not checked. Today's `content/` gives
about 900 `sentence-length` warnings; the runbook says how to list only
the errors.

**Repo Profiles.** A `kind: repo-profile` Explainer keeps every Explainer
rule (TL;DR first, Sources last with a link, a Mermaid fence) and adds the
Repo Profile skeleton (`step_validate_repo_profile_skeleton.go`): the
body's H2s are exactly TL;DR, In 60 seconds, Architecture, Use it if,
Don't use it if, Alternatives, FAQ, Verdict, Sources, in that order
(`repo-profile-sections`; the message names the heading and its position,
or the first heading out of place); no hand-written Signals or Changelog,
which the build renders from the Fact Pack after Architecture and
Alternatives (`repo-profile-fact-section`); and five to eight `###`
questions under FAQ (`repo-profile-faq`; an H2 under FAQ is an extra
section). Heading text matches exactly (a straight apostrophe in "Don't").
The constants in that file are the only spelling of the headings; the
fact-section placement reuses them, and the editorial template
(`docs/editorial/repo-profile-template.md`) is built against them by
`builder/repo_profile_template_test.go`.

The fact sections (`step_transform_fact_sections.go`, transform 35) are
builder HTML placed into the body at the end of the written section each
follows (`doc.InsertHTMLAfterSection`, the way a rendered diagram replaces
its fence), so the page, the full-text feeds and the search index all carry
them. Signals (`partial_repo_profile_signals.templ`: `section.signals`, one
`div[data-signal=…]` row per fact: last commit, releases in the twelve
months before the fetch ("10 or more" when the ten listed all fall in it),
latest release, contributors, the top contributor's share of the listed
(top ten) contributions, open issues, security policy, license, stars,
forks, watchers, documentation files and directories) and Changelog
(`partial_repo_profile_changelog.templ`: `section.changelog`, the Fact
Pack's releases newest first, each tag linking its release page, a
pre-release marked in text and by `data-prerelease`). A fact the Fact Pack
lacks reads "not found" (`views.FactNotFound`); nothing is scored, graded
or invented. The Fact Pack's `sources` join the Sources section after the
frontmatter sources, once per URL (`step_transform_sources.go`). The
page's JSON-LD adds `SoftwareSourceCode` (full name, repository URL, and
the language, license URL and description the Fact Pack carries) beside
the Article graph (`repo_profile.go`: `softwareSourceCode`). The FAQ is
visible prose only: no `FAQPage` (dropped 2026-10-22, Google retired FAQ
results). Rule `fact-sections` fails a published
Profile lacking the section a fact section follows: a safety net the
skeleton rule makes unreachable. Both components paint with the brand
tokens only, so the dark theme applies (`repo_profile_facts_test.go`
greps their rules for colour literals).

**Paginated listings.** `paginate(items, listingPageSize, baseURL)` in
`builder/pagination.go` returns `[]listingPage[T]{Items, URL, Pagination}`
(items already in display order; page 1 at `baseURL`, page n at
`baseURL + "page/n/"`; always ≥ 1 page, never an empty later page). Pass
`lp.Pagination` to the view and render `@PaginationNav(p)`
(`partial_pagination.templ`: `<a rel="prev">`/`<a rel="next">`, nothing on
a single page). Example: `step_render_briefs_index.go`.
Date rules use `s.cfg.Now` (the build clock; `Config.Now`, zero = wall clock),
never `time.Now()`. Gates inspect the body via `markdown.Document.Sections()`
(intro + H2 sections), `Words`, `Text`, and `markdown.Find` with `IsLink`/`IsTable`.
`fn(s *site) error` returns an error only for fatal I/O (aborts the build).
Content problems go through `s.fail(file, rule, fmt, args…)` (error; marks that
file failed so its page is not written) or `s.warn(...)` (never fails). `file`
is content-relative with `/` separators (`e.File`); `rule` is a short kebab-case
constant declared next to the step. Render/write steps iterate
`s.publishedExplainers()`, never `s.explainers`, so failed pages are skipped.

**Adding a templ component.** File name = component family prefix:
`layout*.templ` (shell, head, header, footer), `article*.templ` (Explainer,
Brief pages), `listing*.templ`, `page*.templ`, and **one file per partial**
`partial_<name>.templ`. Components take view-model structs from
`internal/views/models.go`, never `content.*` types; the builder maps content to
view models (e.g. `explainerPage` in `step_render_explainers.go`). Article markup
uses microformats2 h-entry classes (`h-entry`, `p-name`, `p-category`,
`p-author`, `dt-published`, `dt-updated`, `e-content`); tests select on them, so
keep them. Run `make generate` after editing `.templ` files.

**Adding a page type.** Add a URL func in `builder/urls.go`, a view model in
`models.go`, a templ file, and a `step_render_<type>.go` that calls
`s.writePage(url, component)`. Build the page's `views.Page` with
`s.page(url, title, description)` (never a bare `views.Page{}`) so the
canonical, header and footer nav are filled, and wrap the component in
`@Layout(page)`. Article pages (Explainer, Brief, Bulletin) use
`s.articlePage(articleHead{...})` instead, which calls `s.page` and adds
the hero preload, Open Graph article tags, the breadcrumb trail and the
Article/NewsArticle + BreadcrumbList JSON-LD. Other pages set
`page.Breadcrumbs` (Home first, the page last; rendered above the content
by `Layout`) and append `s.breadcrumbs(page.Breadcrumbs)` plus any
top-level block (`Person`/`Organization` with `Context: schema.Context`)
to `page.StructuredData`.

**Head and structured data.** Every page's `<head>` carries `lang="en"`,
robots `max-image-preview:large` (or `noindex` when `Page.NoIndex`; only
`/subscribed/`, `/404.html` and `/search/` are noindex in production; the 404 has no
canonical), an absolute trailing-slash
canonical, Open Graph + Twitter card and both theme-colors. Every page's
favicon is the SVG mark embedded as a `data:` URI (ADR-0006); the home page
alone also links the crawlable icon, `<link rel="apple-touch-icon"
href="/apple-touch-icon.png">` (ADR-0013: Google reads the favicon from the
home page's head and needs a file it can crawl; desktop browsers do not
fetch that rel, so it costs no request before first paint). Every page has
an `og:image` ≥ 1200 px (repeated as `twitter:image`) and `twitter:card`
`summary_large_image`: an article its 1200x630 hero crop, every other page
the 1200x630 OG badge (`s.page` sets
it; drawn at build time from the wordmark, tagline and light palette). JSON-LD URLs
are absolute (`s.absURL`), dates are RFC 3339 with the frontmatter's
offset (the same instants as the visible `<time datetime>`), and an
Explainer's `dateModified` is its `reviewed` date, never the build time.
Author `url` is `/authors/<slug>/`; `sameAs` comes from the Author file's
`same_as` list. `s.author` emits `@type` `Person`, or `Organization` when the
Author's `kind` is `organization` (unknown kinds fail with `author-kind`;
organizations get no `author-photo` warning). Article bylines use `@Byline(views.Link{Name, URL: authorURL(slug)})`
(`partial_byline.templ`), which links the Author page. No `HowTo`, `Speakable`, `TechArticle` or `FAQPage`
anywhere; `SoftwareSourceCode` only on a Repo Profile (see
"Repo Profiles"), never on another kind (`TestExplainerJSONLD_NoUnsupportedTypes`).
`writePage` fails an indexable page with no `application/ld+json` block
(rule `jsonld-missing`; the page is not written), so a new page type needs
at least its BreadcrumbList.

**Design system.** One stylesheet, `internal/views/site.css`, inlined once
as the single `<style>` in every page's `<head>` (ADR-0006, superseding
ADR-0003: it saves the render-blocking round trip that held mobile LCP
above 1.5 s); no other `<style>`, no webfonts, no framework, no `url()`. Colours exist only as tokens generated from
`brand.go`: `--bg`, `--fg`, `--accent` (spec values), `--link` (AA-safe link
ink), `--muted`, `--border`, `--surface`; dark values apply under
`prefers-color-scheme: dark` and under `<html data-theme="dark">` (the
toggle's override; `data-theme="light"` forces light). Use the tokens, never
hex values, in CSS and in generated SVG (Mermaid: `currentColor` resolves to
`--fg` inside `figure`). Layout: `.wrap` is the page column (16 px gutter on
phones, 72rem max); `main > article` gets the reading measure (68ch). Element
styles already cover `figure`/`figcaption`, `img`/`svg` (never wider than the
column), `table` (scrolls inside itself), `pre`/`code`, `blockquote`, forms
and `button`. Generic hooks for partials: `.box` (bordered surface panel,
e.g. TL;DR, newsletter), `.muted`, `.inline-list` (breadcrumbs, tags,
links), `.visually-hidden`. Add component-specific rules to `site.css` under
a comment naming the partial, one declaration block per line. The inline
scripts are the theme toggle (≤ 1 KB, in `<head>`), the newsletter form's
enhancement (≤ 1 KB, inside `.newsletter`) and the search page's loader
(≤ 1.5 KB, `search.js`; Pagefind itself loads only on interaction, so it is
not part of any page's initial JS); the Google Analytics 4 snippet and
gtag.js (Production builds only) and Pagefind are the
only other scripts allowed (`TestThemeToggle_IsTheOnlyScriptAndUnder1KB`,
`TestNewsletter_EnhancementScriptIsSmall`), plus the AdSense library and its
per-unit push only when `ads_enabled`. First-party client JS per page
stays ≤ 60 KB **uncompressed**: the authority is the Build-seam test
`TestJSBudget_EveryPageStaysWithin60KB`, which sums every first-party
script a page loads initially (inline code and same-origin files).
Third-party scripts are outside the budget only as named exemptions in
that test, gtag.js and the AdSense library (ADR-0008: gtag.js alone is
~449 KB); any other third-party script fails it. Lighthouse CI's script
check is only a secondary guard (it measures compressed transfer and
blocks Google's analytics and ad hosts on previews).

**Weight, ads, analytics.** Every page written through `s.writePage` is
checked against the 52 KB uncompressed HTML gate (the spec's 50 KB, raised
with ADR-0011 when site chrome grew), not counting the shared
inline stylesheet (ADR-0006; tests measure with `buildtest.ContentSize`); an oversized page is a site-wide `html-size`
error naming the URL and is not written. Ads come from one component,
`@AdSlot(page.Ads, views.AdAfterTLDR|views.AdAfterWhatHappened|views.AdAfterBody)`
(`partial_ad_slot.templ`), controlled by `ads_enabled`. With ads off it
renders **nothing and reserves no space** (v1 pages carry no blank boxes;
turning ads on later is a deliberate layout change, reviewed on a
preview). With ads on it is an AdSense unit in an `aside.ad-slot` whose
height is fixed by `--ad-slot-height`, so the unit filling in causes no
layout shift; it carries `data-pagefind-ignore="all"`. Article layouts
render the body in two halves (`Document.SplitAfterSection` +
`markdown.RenderBlocks`: after "TL;DR" for an Explainer, after "What
happened" for a Brief) with the first slot between them and the second
after `.e-content`. Google Analytics 4 comes from `layout_analytics.templ`
(snippet in `internal/views/analytics.go`) at the end of every `<head>`, in
production builds only (ADR-0008): an inline snippet that sets consent
`analytics_storage` defaults (denied in the EEA, UK and Switzerland until
the AdSense GDPR message grants it, granted elsewhere; ad consent is left to
AdSense) and configures `ga_measurement_id`,
then `gtag.js` with `defer`. The snippet reports only on `site_url`'s host;
on any other host (the QA Target) it sets Google's `ga-disable-<id>` opt-out
instead. Preview builds (Previews, `make dev`) carry no analytics, so their
visits are never counted and Lighthouse CI measures the page's own code
(ADR-0006). The site sets cookies (Google Analytics, AdSense); `/privacy/`
says so and is linked from every page's footer.
Everything must work without JS.

**Tests.** These seams are tested, and only these (spec "Testing
Decisions", plus the Release seam of ADR-0012: `internal/release`'s
`GapDays`, `Redate`, `BulletinAllowance`, `NewPlan` and
`Apply` on a temp content tree, with the Bulletins switch passed in, package `release_test`, helpers `piece`
(Explainer, Brief or Bulletin by path), `clock` and `snapshot` (every file
with its contents and modification time, to show a query wrote nothing), and the Crawl-check
seam: `internal/crawlcheck`'s `Checker.Run` against local stand-ins of
the three addresses, package `crawlcheck_test`, helpers `newStandIn`,
`run`, `requireFailed` in `helpers_test.go` and `recordingTransport` in
`network_test.go`, and the WebSub ping seam: `scripts/websub/ping.sh`
run with bash against a local stand-in hub, plus `publish.yml`'s step
order and the wizard's `WEBSUB_ENABLED`, package `websub`, helpers
`standInHub`, `runPing`, `notice`, `readWorkflow` in `ping_test.go`,
and the Daily review-queue seam: `scripts/daily/report.py` run with
python3 on the fixture run directories `scripts/daily/testdata/sample-run`
and `scripts/daily/testdata/bulletin-run` (a Bulletin beside a Brief)
from a scratch repo root, asserting on the review queue it writes (the
self-edit boxes, never ticked, one blank `Minutes spent: __` line per
draft, each draft's aim, and a Bulletin's Source, beat and 72-hour deadline) and on `draft.md`
naming the checklist; `scripts/daily.sh` itself run with bash from a
scratch repo root (`daily_test.go`: `scratchRoot`, `runDaily`, `prompt`,
`dryRun`, `releaseCommand`), with Claude Code (`CLAUDE=`, a stand-in that
keeps each prompt and schema and gives a canned answer) and `make -s intake` stood
in for and the real `cmd/release` built once and passed as `RELEASE=`,
asserting on what `DRY=1` prints (the Bulletin allowance, the plan, each
pick's aim, a pick without one refused, a Bulletin never on a Gap Day), on
the chooser's inputs, prompt and schema, and on the prompts `__piece` gives
each kind's drafting and fact-checking sessions (the aim and the
query-first guide to the drafter only, the kind's limits to both; `aim_test.go`,
which also checks the guide, the prompts and the editorial skill point at
it; no Claude session, no network); then `scripts/daily/minutes.py`
(`make minutes`) run with python3 and a fixed `--today` from the same root
over queues report.py wrote for several days and the test filled in as the
Author would, asserting on what it prints (minutes per day, the 14-day
average, Phase 0's end, lines not filled in by file); then the
runbook's commands (`runbook_test.go`: every `make` target, `go run
./cmd/…` flag and `scripts/` file `docs/author-runbook.md` names exists as
written, checked with `make -n`, which prints a recipe and runs nothing,
the command's `-h` and the file on disk; its Bulletins section gives its
commands, and README links that section), and the Bulletins docs
(`docs_test.go`: the Bulletin guide and README list every `bulletin-*`
rule, the template and guide never say "News", site.yaml carries the
`bulletins_enabled` key, whatever its value, and asks for the AdSense
account holder's name above `owner_name`; tests that read docs rather
than build output live here, not in the Build seam),
package `daily`, helpers `writeQueue`, `writeQueueIn` (several days' queues
in one root), `writeRunQueue` (any fixture run), `writeBulletinQueue` and
`entry` in `report_test.go`, `fillMinutes`, `runMinutes`
and `line` in `minutes_test.go`, `runbookCommands` and `section` in
`runbook_test.go`): the Build seam, the Subscribe HTTP seam, the Fetch seam
(`internal/factpack` against an in-process GitHub), the Intake seam
(`internal/intake`'s `Run`/`Dismiss`/`Pick` against `httptest` publishers,
a temp state directory and a fixed clock, asserting on the queue file,
the state, the run summary and the picked skeleton, which
`pick_build_test.go` also builds through `internal/buildtest` in preview
and production; helpers sit beside the tests that need
them, package `intake_test`: `helpers_test.go` has the feed server
(`newFeedServer`), `exampleWatchlist`/`writeWatchlist`, `newIntake`,
`mustRun`, `readQueue`, `withoutID`, `titles`; `fakegithub_test.go` the
fake GitHub (`newFakeGitHub`, paginated releases, `serveAdvisories` and
`setAdvisories` for `GET /advisories`, served whatever the query so the
tests see Intake's own filter), `newIntakeWithGitHub`,
`tokenEnv`; `json_test.go` `offline` (a transport that lets requests
reach only the in-process stand-ins and fails the test on any other),
`serveJSON` (`testdata/json/`), `bulletinLeads`, `kevSource` and
`advisorySource` (fixtures `testdata/json/kev.json` and
`testdata/github/advisories.json`, shaped like the documented JSON); `run_test.go` `readQueueAfterRun`, `filesUnder`;
`expire_test.go` `at` (moves the clock), `readState`; `polite_test.go`
`conditionalFeed`, `statusRecorder`; `github_test.go` `roundTripFunc`;
`watchlist_test.go` `validSource`, `bulletinSource` (a bulletin Source
on `testdata/feeds/advisories.xml`: one dated advisory, one undated, never listed);
`pick_test.go` `newPickIntake` (the example Watchlist plus
`bulletinSource`, empty temp content tree, the real
templates, one run done), `leadID`, `mustPick`, `readSkeleton` (a parsed
`skeleton`, whose `.section` returns one H2's text), `withExplainer`,
`requireRefused`, `toStrings`, `afterMidnightInIndia` (the 2026-11-24
run's clock, 00:24 in India; the India-day tests also re-date the pick
with `release.Redate`, as `make daily` does); `pick_build_test.go` `pickedTree`) and the hero card's
text seam (`views.HeroCardText`, below). Build-seam tests live in `builder/` as package
`builder_test`, import only `builder` and `internal/buildtest`, and assert on
parsed output. Helpers in `internal/buildtest`:

- Fixtures: `ValidTree()`, `NewTree()` (default Author + `TransparencyPages()`, which the footer links), `Tree.WithExplainer(e)`, `Tree.Without(path)`, `Tree.WithPage(p)`,
  `Tree.WithAuthor(a)`, `Tree.With(path, bytes)`; `ValidExplainer()` (meets the
  full editorial skeleton: TL;DR, Mermaid fence, Sources, 1600x900 PNG hero),
  `ValidComparison()` (adds a `## Trade-offs` table), `ValidRepoProfile()` +
  `ValidFactPack()` + `Tree.WithRepoProfile(e)` (a Repo Profile of apache/iggy
  with the spec's headings, `repo`, `who_for` and its Fact Pack written
  beside it, and no `hero`, so the build draws its card; `FactPack.JSON()` spells the keys by hand, independently of
  the parser, and `e.FactPack = nil` leaves the JSON out), `ValidBrief()` +
  `Tree.WithBrief(b)` (meets the Brief skeleton; links `ValidExplainer()` by
  slug, so use it with `ValidTree()`), `ValidBulletin()` +
  `Tree.WithBulletin(b)` (a draft Bulletin that meets the Bulletin shape:
  the three sections, the beat tag first, one `source_url`, `published` in
  India time with `lead_published` 11 hours before it, and no `hero`; set `Draft = false`,
  `Verified`, a pinned `cfg.Now` and `cfg.BulletinsEnabled` for a live
  one), `RoundupProfiles()` +
  `RoundupBrief()` (the Friday roundup: five Profiles with Fact Packs and
  the Brief linking them), `DefaultAuthor()`,
  `HeroPNG(w, h)`, `HeroPNGFilled(w, h, colour)`, `Config()` (launch Verticals,
  production; set `cfg.Now` to pin the clock; fast hero encoding into the
  shared `SharedImageCacheDir()` so each fixture hero is encoded once; set
  `cfg.Images.CacheDir = t.TempDir()` to test caching itself).
  Mutate a copy of `ValidExplainer()` to make an invalid fixture. The
  fixtures publish before 2026-10-26, so the verified gate leaves them
  alone; set `Verified` on an Explainer or Brief fixture (tests only, never
  real content) together with a later `Published` and a pinned `cfg.Now`
  to test it (`builder/verified_test.go`).
- Run: `Build(t, cfg, tree) (outDir, Result)`, `MustBuild(t, cfg, tree) outDir`.
  `Config()` points `ToolsDir` at the repo root; `Build` gives each build a
  fresh temp `CacheDir` unless the test sets one, and **skips** the test (with
  the reason) when the tree has a Mermaid fence but `node` or
  `node_modules/beautiful-mermaid` is missing. `ValidExplainer()` has a fence,
  so most build tests need `npm ci` to run rather than skip.
- Deploy adapter: `Adapt(t, outDir, target)` runs the real `cmd/adapt` (what
  `make adapt` runs) and fails on a non-zero exit; `RunAdapt(t, outDir,
  target) (exitCode, output)` for refusals; `OutputFiles(t, outDir)` lists
  every output file (output-relative, sorted).
- Serve: `Serve(t, outDir)` runs the output through the local router (the
  built `config.json` routes, `static/`, a stub subscribe function counting
  `FunctionCalls`); `srv.Get(t, path)` / `srv.Do(t, method, path, body)`
  never follow redirects. `URLPaths(t, outDir)` lists every output URL.
- Assert: `Page(t, outDir, "/vertical/slug/")` (goquery document),
  `Exists(outDir, urlPath)`, `StaticPath(outDir, urlPath)`, `JSONLD(t, doc)`,
  `JSONLDOfType(t, doc, "Article")`, `VercelConfig(t, outDir)`,
  `DecodeImage(t, outDir, urlPath)` / `Images(t, outDir)` (decode output images
  and measure them), `Srcset(t, attr)`, `HeroCardFile(cacheDir, contentFile)`
  (where the build cache holds a Piece's drawn card),
  `RequireError(t, res, file, substring)`, `RequireWarning(...)`,
  `RequireErrorRule(t, res, file, rule, substring)`, `RequireWarningRule(...)`,
  `RequireNoProblemRule(t, res, file, rule)`, `FilesContaining(t, outDir, s)`
  (prove a piece appears in no output file).
- Image Store: `store := NewImageStore(t)` starts the fake (one bucket,
  path-style, in memory); `store.Configure(cfg)` switches a config to r2
  against it (`ConfigureEnv(cfg, env)` with a variable deleted from
  `store.Env()` tests missing credentials); `store.Seed(key, StoredObject{…})`
  pre-loads an object; `store.Fail(method, key, status)` makes that request
  fail; inspect with `store.Requests(method)` / `RequestKeys(method)`
  (each `StoreRequest` has `Op`, `Key`, `Header`, `Body`), `store.Object(key)`,
  `store.Keys()`, and `ResetRequests()` between builds.

Subscribe-seam tests live in `subscribe/subscribe_test.go` (package
`subscribe_test`): they build the handler with `subscribe.New(Config{APIKey,
BaseURL: fake.URL})`, send form posts through `ServeHTTP`, and assert status,
`Location`/JSON body and what the `httptest` fake Buttondown received.

The hero card's text seam is `internal/views/hero_card_test.go` (package
`views_test`): which words the card draws (wordmark, repository,
description wrapped and cut with an ellipsis, the facts line without
absent facts or runes the font lacks) cannot be read back from pixels at
the Build seam, so `views.HeroCardText(views.HeroCard)` returns the lines
the renderer lays out, the same layout `HeroCardPNG` draws. Everything
else about the card (pipeline, alt text, 1600x900, crop-safe layout read
from the card the build writes under its cache, same bytes for the same
Fact Pack) is asserted at the Build seam in `builder/hero_card_test.go`.
The title card has no text seam: `builder/title_card_test.go` asserts it
at the Build seam only (each kind without `hero` gets the pipeline's
variants, crops, preload and title alt text; the ink stays crop-safe and
out of the band for short, wrapped, cut and unbreakable titles; a changed
title, kind or Vertical draws a different card; a rebuild draws the same
bytes and hits the image cache; a named `hero` is used unchanged, and a
named but missing one still fails).

Fetch-seam tests live in `internal/factpack/*_test.go` (package
`factpack_test`): `newHarness(t)` starts the fake GitHub (`fake_test.go`),
a `Fetcher` against it with a fixed clock and the log captured, and a
temporary content tree and cache directory; `h.gh.serveRepo("apache-iggy")`
loads `testdata/github/apache-iggy/*.json` (one recorded answer per
endpoint; a missing file is a 404, a `.headers` file adds headers);
`h.gh.answer(path, …)` / `answerSequence` override one endpoint (403s,
202s); `h.gh.requestsTo(prefix)` and `h.gh.sleptFor()` show what the
client did. The golden Fact Pack is `testdata/apache-iggy.json`. The Refresh tests also assert the exit status a Refresh maps to (3 when anything changed, 0 when nothing did) through `RefreshReport.ExitStatus()`; `cmd/fetch` only returns it.

## Repo Profiles: writing one

Start from `docs/editorial/repo-profile-template.md` (frontmatter, the
nine headings in order, five FAQ questions; no AI note, ADR-0014) and
follow `docs/editorial/repo-profile-writing-guide.md`: copy, fetch the
Fact Pack, draft against the Fact Pack, README and release pages, check
the Preview, have the Author verify every claim, then `make release`,
push and tag. Nothing publishes without the Author. Which repositories qualify:
`docs/editorial/repo-profile-selection.md`. On each Profile's day 28, fill
in `docs/editorial/checkpoint-note-template.md` (the ADR-0005 metrics and
pass rule). The Friday roundup is an ordinary Brief linking the week's
Profiles (`builder/roundup_brief_test.go` proves the Brief gates take it).

The other kinds have the same pair: `docs/editorial/<kind>-template.md`
and `docs/editorial/<kind>-writing-guide.md` for `case-study`, `concept`,
`comparison` and `brief`. Each template's H2s are the skeleton `make lead`
writes; `builder/kind_templates_test.go` fills all four and builds them
under every gate.

## Repo Profiles: fetching a Fact Pack

A Repo Profile (ADR-0005) renders its fact sections from a Fact Pack: the
JSON beside its Markdown, named after it (`apache-iggy.md` ->
`apache-iggy.json`). The fetch command writes it; nothing writes it by
hand, and a Refresh rewrites it.

```sh
export GITHUB_TOKEN=github_pat_…   # one token; the command refuses without it
make fetch REPO=apache/iggy MD=content/explainers/distributed-systems/apache-iggy.md
make refresh                       # every Profile; the command exits 3 when anything changed (make: "Error 3")
# same as: go run ./cmd/fetch -repo apache/iggy -markdown content/explainers/distributed-systems/apache-iggy.md
#          go run ./cmd/fetch -refresh -content content   (go run turns exit 3 into 1)
```

- **Token.** `GITHUB_TOKEN`: the variable GitHub Actions provides to every
  job (1,000 requests an hour per repository). Locally, a fine-grained
  personal access token with read access to public repositories and no
  other permission. Unset, the command refuses with a message naming the
  variable (exit 2): unauthenticated GitHub allows 60 requests an hour.
  One token only; GitHub's terms forbid pooling tokens or accounts, and
  the command never scrapes github.com.
- **What it writes.** The Fact Pack beside the Markdown (`-markdown`;
  the file need not exist yet, and when it does it must be a Repo Profile
  of that repository), with keys in a fixed order, two-space indentation
  and every list present, so a Refresh diff shows values and never shape.
  The README text goes to `<cache>/readmes/<owner>/<name>/<README file>`
  for drafting (`-cache`, default `node_modules/.cache/hastcode`, the
  builder's build cache), never into the content tree: the Fact Pack
  carries only the README's URL and blob SHA. It prints each file written
  and every note (a `NOASSERTION` license, a fallback).
- **Calls.** At most ten GET requests per repository, serially: the
  repository; `languages`;
  `releases?per_page=10` (`latest_release` is the newest non-prerelease
  among them, drafts skipped); `contributors?per_page=10` (the top ten)
  and `contributors?per_page=1`, whose `Link` header's last page is the
  total (contributors with a GitHub account); `git/trees/<default
  branch>` (root files) and, when the root has `.github`,
  `contents/.github?ref=<branch>` (its URL is stable, a tree SHA is not);
  `readme` (page URL, blob SHA and the text, base64 in the same answer);
  `stargazers/count`. A `readme` 404 means no README; a
  `stargazers/count` 404, or an answer without a `count`, falls back to
  the repository's `stargazers_count` with a note.
- **Sources.** Each call that answered cites, in the Fact Pack's
  `sources`, the github.com page a Reader can open to check it, never the
  API endpoint, each page once and in call order: the repository page
  (repository, `languages`, the tree, `stargazers/count`), the releases
  page, the contributors graph page (`/graphs/contributors`), the
  `.github` tree page (`/tree/<branch>/.github`) and the README's blob
  page. The builder lists them in Sources after the frontmatter sources,
  once per URL, so an Author citing the same page in frontmatter or in
  the body's Sources section is not repeated. `watchers` is GitHub's `subscribers_count`
  (`watchers_count` is stars). A license URL is its spdx.org page;
  `NOASSERTION` (GitHub could not classify it) sets `needs_review: true`
  and prints a note telling the Author to read the LICENSE file by hand;
  it is never an error. File flags come from the root and `.github`
  listings (`internal/factpack/files.go` holds the CI and manifest names).
- **Rate limits.** Every request carries `User-Agent: hastcode-fetch/1
  (+https://hastcode.com; Repo Profile Fact Packs)`. A 403 or 429 with
  `Retry-After` waits that long; with `X-RateLimit-Remaining: 0` it waits
  until `X-RateLimit-Reset`; a secondary limit without either waits a
  minute. Any wait over two minutes, or a fourth retry, stops the command
  with `GitHub rate limit reached: GET … ; stopping instead of waiting.`
  (exit 1): run it again after the reset. A 202 (GitHub still computing
  the answer) is retried three times after 2, 4 and 8 seconds, a 5xx
  three times; both then fail with exit 1.
- **Refresh.** `-refresh` walks `content/explainers/` for every
  `kind: repo-profile`, re-fetches each Fact Pack and rewrites only those
  whose facts changed, `fetched_at` aside: an unchanged file keeps its
  bytes and its `fetched_at` (so a dormant repository's `fact-pack-stale`
  warning means "nothing has changed in 30 days"). A Profile without a
  Fact Pack gets one. It prints one line per changed repository saying
  what changed, `apache/iggy: stars 2468 -> 2600, latest release
  server-0.5.0 -> server-0.6.0 (explainers/distributed-systems/apache-iggy.json)`,
  then `refresh: N Repo Profiles checked, M changed`. Prose is never
  touched. A fetch that fails stops the Refresh (exit 1); the Fact Packs
  rewritten before it stand.
- **Exit codes.** 0 done (refresh: nothing changed); 1 a fetch or write
  failed (rate limit reached, network, I/O); 2 usage (bad flags,
  `GITHUB_TOKEN` unset); 3 refresh rewrote at least one Fact Pack.
  `make refresh` builds the binary first because `go run` reports every
  non-zero status as 1.

### Refresh

A Refresh is manual (Author decision, 2026-10-22; it replaced a scheduled
GitHub Actions workflow). From the repository root, with a `GITHUB_TOKEN`
in the environment (`gh auth token` works):

```sh
GITHUB_TOKEN=$(gh auth token) make refresh
```

It re-fetches every Repo Profile's Fact Pack under `content/`, rewrites
only the changed ones (an unchanged Fact Pack keeps its `fetched_at`) and
prints one line per changed repository plus any `note:` lines for the
Author (a `NOASSERTION` license, for instance). The fetch binary exits 3
when anything changed and 0 when nothing did; make reports 3 as `Error 3`,
which is the "something changed" signal, not a failure. Then review the
diff (facts only: a Refresh never touches prose; re-read the Profile's
prose against the new facts when a release or license changed), run
`make check`, commit and push. Readers see the new facts after the next
Publish tag (`scripts/publish.sh vl`, then `cf`; ADR-0004). GitHub Actions
only tests, builds Previews and publishes to the Targets; nothing in CI
fetches from GitHub.

Rate limit: a personal token allows 5,000 requests an hour and a Refresh
makes about 9 per Profile, so hundreds of Profiles fit in one run. Cadence:
weekly, Monday, so the Changelog stays fresh; the 90-day Review re-reads
the prose.

## Intake

Intake (ADR-0007) checks the Source Watchlist and lists the new Leads; it
never writes a Piece. It runs locally when the Author runs it, never in
GitHub Actions.

```sh
make intake                   # list new Leads in .intake/queue.md (MAX_AGE=30d: a wider one-off run)
make lead-dismiss ID=opu7b35z # hide a Lead for good
make lead ID=opu7b35z         # start a draft skeleton (KIND=… VERTICAL=… override the Source's)
make lead ID=kp36dgi3 KIND=brief EXPLAINER=metastable-failures  # a Brief names the Explainer(s) it links
make lead ID=q4wz7c2m KIND=bulletin   # a Bulletin takes its Source's beat (BEAT=security etc. supplies or overrides it)
make lead LINK='https://example.com/blog/post' KIND=concept VERTICAL=distributed-systems TITLE='…'  # a link outside the queue
make write KEYWORD='…'        # one Piece, drafted and fact-checked, from a link, keyword or topic ("Writing on request")
# same as: go run ./cmd/intake [-max-age 30d | -dismiss ID | -pick ID [-kind K] [-vertical V] [-explainer S[,S]] [-beat B] [-slug S]]
#          go run ./cmd/intake -link URL -kind K [-title T] [-slug S] [-published RFC3339] [-vertical V] [-explainer S[,S]] [-beat B]
#          -watchlist sources.yaml -config site.yaml -content content -state .intake [-templates docs/editorial]
```

**The Watchlist** is `sources.yaml` at the repository root, committed and
reviewed like code. Each Source is one entry:

```yaml
sources:
  - name: Kubernetes blog            # unique; part of every Lead ID, so renaming re-lists its items
    site: https://kubernetes.io/blog/
    feed: https://kubernetes.io/feed.xml   # RSS 2.0 or Atom; or instead:
    # repository: kubernetes/kubernetes    # a GitHub repository (owner/name): its releases
    # json: https://…  format: cisa-kev    # a JSON API in a declared format ("JSON Sources" below)
    vertical: infrastructure-cloud   # a slug from site.yaml
    kind: concept                    # case-study, concept, comparison, brief or bulletin
    reason: Release and feature explainers from the maintainers.
```

A **Bulletin Source** (ADR-0015) has `kind: bulletin`, a `beat` and a
`terms` note, and may leave out `vertical` (a Bulletin has none; its Leads
are listed under "Bulletins" in the queue):

```yaml
  - name: Example Runtime advisories
    site: https://security.example.com/
    feed: https://security.example.com/advisories.xml
    kind: bulletin
    beat: security    # security, cloud-and-developer-tools, os-browsers-and-runtimes, ai-platforms or standards-and-protocols
    terms: "Read 2026-11-24 at https://security.example.com/terms: advisories may be linked and reported with credit."
    reason: The vendor's own security advisories, each one a patch a Reader must apply.
```

Any other Source may name a `beat` too (a runtime release feed that
feeds Briefs and, picked with `KIND=bulletin`, Bulletins); it is copied
onto its Leads like the kind and Vertical. Adding a Source is one entry
with a reason, in its own commit. Every run
validates the whole file first and stops before any request on an unknown
Vertical, kind or beat, more or fewer than one of `feed`, `repository` and
`json`, a `json` without a known `format` (or a `format` without `json`),
a `github-advisories` Source whose `json` is not
`https://api.github.com/advisories` or that lists no or unknown
`ecosystems` (or `ecosystems` on any other Source), a duplicate
name, a missing name, site or reason, a missing Vertical (any Source but
a bulletin one), a bulletin Source with no beat or no `terms`, a
discovery-only site, or an unknown key, listing every
problem by Source name. **Discovery-only sites** never become Sources
(`site`, `feed` or `json` on their host or a subdomain; research
`docs/research/tech-news-section.md` §2.7–§2.8, `discoveryOnly` in
`internal/intake/watchlist.go`): Hacker News (`news.ycombinator.com`,
`hacker-news.firebaseio.com`, `hn.algolia.com`), Lobsters (`lobste.rs`),
Techmeme (`techmeme.com`), Reddit (`reddit.com`, `redd.it`), Google News
(`news.google.com`) and the wires AP (`apnews.com`, `ap.org`), Reuters
(`reuters.com`) and PTI (`ptinews.com`): their terms or robots.txt forbid
automated or AI use, their headlines are other publishers' reporting, or
their terms forbid rewriting. Use one to find a document; add the
first-party publisher as the Source. `make test` checks the committed
`sources.yaml` (`TestLoadWatchlist_TheCommittedWatchlistPasses`).

**The starting Bulletin Sources** (ticket 09, spec stories 40–41 and 46)
are at the end of `sources.yaml`, each with a `terms` note read on its own
terms or licence page on 2026-11-24:

| Beat | Sources |
|---|---|
| `security` | CISA Known Exploited Vulnerabilities (JSON), GitHub Advisory Database (JSON; `ecosystems: [go, npm, pip, maven, rust]`, the languages the site covers, which the Author may change), Chrome Releases |
| `cloud-and-developer-tools` | GitHub Changelog |
| `os-browsers-and-runtimes` | Go blog, Rust blog, Python Insider, Node.js releases, Kubernetes releases: the runtime release feeds already watched, still `kind: brief` with their Vertical, so they feed Briefs as before; they name the beat (and a `terms` note) for a `KIND=bulletin` pick |
| `ai-platforms` | Google DeepMind blog, the one AI-platform changelog, chosen from research §2.2 (why is in the comment above its entry) |
| `standards-and-protocols` | IETF Last Call (EU Digital Strategy was removed with the rename, ADR-0020: it carried only the Commission's decisions and policy) |

AWS Security Bulletins, approved with them, was left out: the AWS Site
Terms grant only "a limited license to access and make personal use" and
exclude commercial use and "any use of data mining, robots, or similar
data gathering and extraction tools". The GitHub Advisory Database, Node.js releases and Kubernetes
releases need `GITHUB_TOKEN`. The first run records KEV's whole catalogue
(about 1,800 entries) as `too-old`, as a feed's back catalogue is. `make
test` checks that every beat has a Source
(`TestLoadWatchlist_TheCommittedWatchlistHasASourceOnEveryBeat`).

**A run** fetches each feed Source in Watchlist order, reads RSS 2.0 or
Atom (told apart by the root element, never the `Content-Type`), and
records each item not seen before as an open Lead whose kind, Vertical and beat
are copied from its Source, never guessed. A second run lists nothing new.
**Age cutoff**: a run lists only entries published within 14 days of its
clock (`Intake.MaxAge`, `DefaultMaxAge`), so the first run does not list
every Source's back catalogue. An older entry is recorded in the seen-state
as `too-old` (seen, never listed); `make intake MAX_AGE=30d` (`-max-age
30d`, or a Go duration such as `720h`) widens the cutoff for one run, which
lists the `too-old` entries it now reaches as new, once. An entry with no
date is listed once, on the run that first sees it, except from a
bulletin Source: **an undated item is never a Bulletin Lead** (spec story
44; the 72-hour rule needs the document's own date). It is recorded in
the seen-state as `undated`, never listed, and the run that first sees it
prints `undated <Source>: "<title>" (<link>) not listed: a Bulletin Lead
needs its document's date` once; if the publisher later dates it, the
next run lists it then. (A Lead from any other Source picked with
`KIND=bulletin` is refused at the pick when undated; see Picking.)
A Lead's ID is eight characters derived from the Source's name and the
item's RSS `guid` (else its link), Atom `id`, release id, KEV `cveID` or
GHSA ID, the same on every run.

**Polite fetching** (research §5.2): requests go one at a time, each with
`User-Agent: HastCode-Intake/1 (+https://hastcode.com/contact/;
mira-vance@hastcode.com)` and a 30-second timeout (`Intake.Timeout`). Each
Source's `ETag` and `Last-Modified` are stored verbatim and sent back as
`If-None-Match` and `If-Modified-Since`; a 304 lists nothing and costs no
body. A Source that sends neither is fetched in full every run. A Source
that fails (network, timeout, any status but 200/304, not RSS or Atom,
malformed JSON or not its declared format) is
printed as `failed <Source>: <why>` and keeps its state; every other Source
still runs, and the command still exits 0. Only an invalid Watchlist, the
state file or I/O exits 1. A Source whose newest dated item is more than
90 days old is printed as `silent <Source>: newest item <date> (N days
ago)`: a candidate to retire from the Watchlist.

**Repository Sources** (`repository: owner/name`) are read through the
GitHub REST API with the Fact Pack fetcher's client (`internal/github`):
`GET /repos/{owner}/{name}/releases?per_page=10`, then the next page
(`&page=2`, …) while the last one was full and its newest non-draft
release, prereleases included, is within the age cutoff, at most 5 pages
(so a release-candidate stream cannot push a full release off the first
page; a quiet repository costs one request),
with the same `GITHUB_TOKEN` and rate-limit handling as `make fetch`, but
Intake's own User-Agent (above), and `Intake.Timeout` per request; never a github.com page,
`releases.atom` included (research §5.3). The token is needed only when the
Watchlist has a repository Source; without it each one is printed as
`failed <Source>: GITHUB_TOKEN is not set …` and the feeds still run. The first
page's request is conditional: the ETag of its last answer goes back as
`If-None-Match`, and an unchanged list answers 304, which GitHub does not
count against the rate limit when authenticated. A release is a Lead titled
by its name (else its tag), linked to its release page, dated by
`published_at`, keyed on its release id. **Prerelease rule:** prereleases
and drafts are never Leads (release candidates are not news a Reader can
act on, and alpha/beta/rc streams would bury the full releases); a skipped
prerelease is not marked seen, so if the maintainers promote that same
release to a full one, the next run lists it.

**JSON Sources** (ticket 08; research `docs/research/tech-news-section.md`
§2.4, §2.10) give `json:` (the API's URL) and a `format:` naming its
documented shape, instead of `feed` or `repository`; Intake reads only the
formats it has code for (`JSONFormats` in `internal/intake/watchlist.go`).
Their filters are fixed rules in code, never AI classification
(ADR-0007). Each is usually a Bulletin Source (`kind: bulletin`, a `beat`,
`terms`), so its undated items are never listed (above).

```yaml
  - name: CISA Known Exploited Vulnerabilities
    site: https://www.cisa.gov/known-exploited-vulnerabilities-catalog
    json: https://www.cisa.gov/sites/default/files/feeds/known_exploited_vulnerabilities.json
    format: cisa-kev
    kind: bulletin
    beat: security
    terms: "Read 2026-11-24 at https://www.cisa.gov/sites/default/files/licenses/kev/license.txt: CC0 1.0; not the CISA logo or DHS seal."
    reason: Vulnerabilities exploited now, each with a required action.
  - name: GitHub Advisory Database
    site: https://github.com/advisories
    json: https://api.github.com/advisories   # the only json a github-advisories Source may give
    format: github-advisories
    ecosystems: [go, npm, pip, maven, rust]   # rubygems, npm, pip, maven, nuget, composer, go, rust, erlang, actions, pub, other or swift
    kind: bulletin
    beat: security
    terms: "Read 2026-11-24 at https://github.com/github/advisory-database: CC-BY 4.0, with credit."
    reason: Reviewed advisories for the packages our Readers install.
```

(Shortened: the real entries in `sources.yaml` carry the full terms notes;
see "The starting Bulletin Sources" above.)

- **`format: cisa-kev`** (`fetch_kev.go`): one conditional GET of the
  catalogue file, as for a feed (`ETag` and `Last-Modified` sent back; a
  304 lists nothing). **Every entry** is an entry (no vendor or product
  filter; the age cutoff alone decides what is listed), keyed on its
  `cveID`, titled `<vulnerabilityName> (<cveID>)`, linked to its CVE
  record `https://www.cve.org/CVERecord?id=<cveID>` (the catalogue has no
  page per entry; its own page links each entry there; cve.org's Terms of
  Use allow it, and quoting a record carries MITRE's copyright
  designation: the Source's `terms` note), dated by
  `dateAdded` read as 00:00 UTC (a date with no time; never later than
  CISA's US day, so the 72-hour rule can only err towards refusing). A
  body that is not JSON or has no `vulnerabilities` array fails the Source.
- **`format: github-advisories`** (`fetch_advisories.go`): one request
  per run through the GitHub REST API with the repository Sources' client
  (`GITHUB_TOKEN`, Intake's User-Agent, rate-limit handling; without the
  token the Source fails alone and the rest run), `GET
  /advisories?type=reviewed&sort=published&direction=desc&per_page=100`,
  conditional on the stored `ETag`: the 100 newest reviewed advisories,
  about a week, so no paging (an older one is past the 72-hour rule
  anyway). **Filter**, applied in code whatever the API returned: `type`
  reviewed (by GitHub's curators), `severity` high or critical, not
  withdrawn (`withdrawn_at` empty), and at least one affected package in
  an ecosystem the Source lists. An advisory is titled by its `summary`,
  linked to its `html_url` (`https://github.com/advisories/GHSA-…`), dated
  by `published_at`, keyed on its GHSA ID.

**The two APIs' rate limits and terms** (read 2026-11-24):

- **CISA KEV.** The catalogue page
  (https://www.cisa.gov/known-exploited-vulnerabilities-catalog) offers
  the JSON, CSV and a JSON schema
  (`known_exploited_vulnerabilities_schema.json`, "updated 09-02-2026")
  and states **no rate limit and no update schedule**; the file is static
  and sends `ETag` and `Last-Modified` (research §2.4), so a daily
  conditional GET is one small request. Licence
  (https://www.cisa.gov/sites/default/files/licenses/kev/license.txt):
  CC0 1.0 Universal, "may be used in any legal manner"; use of the
  information "does not authorize you to use the CISA Logo or DHS Seal"
  and implies no endorsement; links inside the data are governed by their
  own sites' terms.
- **GitHub Advisory Database.** REST endpoint
  (https://docs.github.com/en/rest/security-advisories/global-advisories):
  `type` defaults to `reviewed`; "By default, all responses will exclude
  advisories for malware"; `per_page` at most 100. Rate limits
  (https://docs.github.com/en/rest/using-the-rest-api/rate-limits-for-the-rest-api):
  60 requests an hour unauthenticated, 5,000 an hour with a personal
  access token, 1,000 an hour per repository for `GITHUB_TOKEN` in
  Actions; secondary limits of no more than 100 concurrent requests and
  900 points a minute; on a limit, wait for `retry-after` or
  `x-ratelimit-reset` (the client does, `internal/github`). Best
  practices
  (https://docs.github.com/en/rest/using-the-rest-api/best-practices-for-using-the-rest-api):
  make requests serially, and a conditional request answered 304 "does
  not count against your primary rate limit" when "made while correctly
  authorized". Terms (GitHub Terms of Service §H, API Terms): excessive
  or abusive use may suspend API access, and "You may not share API
  tokens to exceed GitHub's rate limitations". Data licence
  (https://github.com/github/advisory-database): "licensed under the terms
  of the CC-BY 4.0 open source license", so a Bulletin credits GitHub.

**Where state lives**: `.intake/` at the repository root (gitignored;
`-state` moves it, but never inside the content tree, which Intake refuses).
`.intake/queue.md` is the queue the Author reads: every open Lead grouped
by Vertical (site.yaml order; a bulletin Source's Leads with no Vertical
last, under "Bulletins"), newest first, one line each (ID, title
linked, Source, kind, date and age, `new` on the run that first listed
it, `covered` when a Piece, Bulletins included, already cites its link), rewritten from the state on every run.
A date after the run clock (a publisher's clock or time zone) shows as
`2026-10-30 (date in future)` and sorts as if published at the run clock. `.intake/state.json` is the
seen-state: every entry ever seen, keyed by Lead ID, with its Source's
kind, Vertical and `beat` (when it names one), its decision
(`open`, `picked`, `dismissed`, `expired`, or `too-old` and `undated`: seen, never listed) and first-seen time, plus
per-Source state (`etag`, `last_modified`, `newest`). Deleting `.intake/` makes the next run list everything within the cutoff
again.

**Deciding** keeps the queue to open decisions only. `make lead-dismiss
ID=…` marks an open Lead `dismissed` in the seen-state for good: no later
queue shows it and no run lists it again (the current `queue.md` is
rewritten by the next run). An unknown ID, or a Lead already picked,
dismissed or expired, is refused. **Expiry**: a run marks every Lead still
open 7 days (168 hours) or more after it was first seen `expired`; a Lead
first seen 6 days 23 hours earlier stays. Only the first-seen time counts,
not the publication date, so an old item first listed today gets its full
week.

**Picking** (`make lead ID=…`, `Intake.Pick`) turns an open Lead into a
draft skeleton, the only write Intake makes under the content tree. The
skeleton is the kind's template (`docs/editorial/<kind>-template.md`,
`-templates`) with the Lead filled in and no prose written: the title from
the Lead, `kind` and `vertical` (the Source's, or `KIND=`/`VERTICAL=`), a
`published` (and `reviewed` for an Explainer) at the pick time in India
time (`+05:30`, `content.India`; spec "India day", 2026-11-24), which
`make daily` may move to a Gap Day and `make release` keeps, `author`
set to the area's House Byline (`site.yaml` `bylines`, ADR-0019; a Bulletin's beat's, ADR-0021; a pick on an area or beat with none is refused),
`draft: true`, no `verified` and no `hero` (the build draws the title card),
every template heading in order, the template's `TODO(author)` hints left
for the Author, and the Lead's link as the one line in `## Sources`. An
Explainer lands at `content/explainers/<vertical>/<slug>.md`, a Brief at
`content/briefs/<slug>.md`, the slug made from the Lead's title (rename the
file to retitle it). A Brief has the Lead's link in `source_url`, and needs
`EXPLAINER=slug[,slug]`: each must be the exact slug of an existing
Explainer (no wildcards or paths), written to
`explainers` and linked in "Why it matters". **A Bulletin**
(`KIND=bulletin`, or a bulletin Source's Lead) lands at
`content/bulletins/<slug>.md` from `docs/editorial/bulletin-template.md`:
no `author`, `kind`, `vertical` or `reviewed`; the Lead's link in
`source_url`; its beat (the Source's, or `BEAT=`) as the first of `tags`,
then a `TODO(author)` for the free tags; `lead_published`, the Lead's
publication date in India time (`+05:30`); `published` at the pick time
in India time; and the three sections with their `TODO(author)` hints.
A Bulletin is never moved to a Gap Day. The Lead becomes `picked`, so
no later queue shows it and no second pick, of any kind, takes it: one
Lead becomes at most one Piece (ADR-0015). Refused, writing nothing: an unknown or non-open
Lead; an unknown kind, Vertical or beat; a slug any Piece already uses (slugs are
site-wide, `content/bulletins/` included); a Brief without `EXPLAINER=`, naming something that is not a
slug or an Explainer that does not exist, or from a Lead more than 3 days (72 hours) old by its date
(published, else first seen) at the pick clock, which can still be picked
as an Explainer; a Bulletin from an undated Lead (the 72-hour rule needs
the document's own date), from one more than 72 hours old at the pick
clock, with no beat (the Source names none and no `BEAT=`), or with
`VERTICAL=` or `EXPLAINER=` (a Bulletin's Explainer link is optional and
added by hand); `BEAT=` on any other kind; an Explainer from a Lead with
no Vertical (a bulletin Source's) without `VERTICAL=`. The skeleton builds in preview (`make dev`) with one
`author-placeholder` warning per file; a production build leaves it out
while it is a draft and fails on any `TODO(author)` once it is not (for
a Bulletin, once `bulletins_enabled` is on; while it is off,
`bulletins-off` fails first). `SLUG=` names the file in place of the
slug made from the title.

**Picking a link outside the queue** (`make lead LINK=… KIND=…`,
`Intake.PickLink`; spec "A query-first news desk", ticket 03) writes the
same skeleton through the same writer: the link is the Lead's link and its
host the Source's name, `TITLE=` the title (without it, `SLUG=` is
required and the title stays a `TODO(author)` for the drafter), and
`PUBLISHED=` (RFC 3339) the document's date. `KIND=` is required, as no
Source suggests one, and every rule above holds: a Brief names its
Explainers, a Bulletin needs a beat and `PUBLISHED=` at most 72 hours
before the pick. No request is made; the link is text until a drafting
run reads it. It is untrusted input: refused unless it is an absolute
`http` or `https` address with a host, no user information, and none of
whitespace, quotes, backticks, `<>`, `()` or `[]` (so it sits in YAML and
Markdown as given), never part of a file path, and passed by `make lead`
through the environment, never through make's or the shell's expansion.
A link that is already an open or picked Lead, in any form
`normaliseLink` treats as the same page, is refused with that Lead's ID.
The link is recorded in the seen-state as a `picked` Lead, and a later
run records any entry for the same page as `picked` too, never as new,
so one document becomes at most one Piece.

**India day** (spec "India day", 2026-11-24): drafts are dated in India
time. `make lead`, and so `make daily`, write `published` with a `+05:30`
offset, so a run at 00:24 in India on 24 November dates its drafts 24
November, not 23 November (still the UTC day). Intake's clock is read in
`content.India` (a fixed `+05:30`; India has no daylight saving, so no
time-zone database is needed) only for the skeleton; Lead ages and
first-seen times are instants and are unchanged. `cmd/release` reads its
clock (`-now` included) in India time too, so `-gaps` counts back from
today in India, and `make daily` names its review queue and commit after
the India day. Every day rule reads a Piece's day in its own offset (the
verified and publish-pace gates, `GapDays`, `make release`), so live
Pieces keep their UTC timestamps and nothing already published moves.

**Writing on request** (`make write`, ADR-0021; `scripts/write.sh`):
one Piece from a link, a keyword or a topic, any one or several.

```sh
make write LINK='https://…' | KEYWORD='…' | TOPIC='…' [KIND=…] [VERTICAL=…] [BEAT=…] [EXPLAINER=slug[,slug]] [SLUG=…] [DRY=1]
```

The values are untrusted text: the Makefile passes them through the
environment (`override X := $(value X)`, exported, named in recipes only
as `"$$X"`, which also now holds for `make lead`'s `ID`, `KIND`,
`VERTICAL`, `BEAT` and `EXPLAINER`), and `scripts/daily/resolve.py check`
refuses, before any session, no input at all, a link that is not an
absolute `http` or `https` address (cmd/intake's own rule, copied), a
control character, and any override outside its closed set (the
chooser's kinds and beats, site.yaml's Verticals, a slug's shape, live
Explainers, a slug no Piece uses). One resolving session
(`scripts/daily/resolve.md`, read-only tools; it judges by
`scripts/daily/select.md`, read in place, never copied) returns one pick
of `SELECT_SCHEMA` (now in `scripts/daily/session.sh`, shared by both
scripts) plus the Source's address and date, or `no-source` (no link and
no first-party document found: the run stops, writing nothing) or
`not-viable`. `resolve.py plan` puts the overrides over its choices,
refuses what `make daily`'s plan and the skeleton writer refuse, and
prints the plan: what was asked, Source, kind, beat or Vertical, slug,
angle, aim and today's caps. `DRY=1` stops there. Otherwise
`cmd/intake -link` writes the skeleton (dated now in India, so it counts
against the day's caps and `make release` holds it like any draft over
them), `scripts/daily.sh __piece` drafts and fact-checks it with
`draft.md` and `check.md`, and `report.py` appends its entry, with
"Asked for", to `.scratch/daily/<date>/review-queue.md`; the draft and
that file are committed on the current branch. It refuses to start with
uncommitted tracked changes. Logs: `.intake/write/<run>/`. Tests:
`scripts/daily/write_test.go`, with Claude Code stood in for.

**The daily rhythm** (ADR-0009): run `make daily` each morning. It runs
Intake, then a headless Claude Code session (`claude -p`, on the Author's
login) chooses up to `BRIEFS` (default 2) fresh Leads that can carry a Brief with
a live Explainer teaching its lesson, up to today's Bulletin allowance (see
**When Bulletins are drafted**, below) and up to `EXPLAINERS` (default 2, or 0
while `BACKLOG`, default 4, Explainer drafts wait) Leads that can carry a
Case Study, Concept or Comparison, explaining each rejection. Every pick
comes with its aim (query-first drafting, ADR-0021; the method is written
once, in [docs/editorial/query-first-guide.md](docs/editorial/query-first-guide.md)):
the primary query, four to six follow-up queries, the gap in today's
results and the one table or diagram that fills it, a required field of
the chooser's structured result (`SELECT_SCHEMA`). The drafter is handed
the aim and compiles the draft into it; the fact-checker is not, and
checks what it checked before. The review queue lists each draft's aim so
the Reviewer can judge whether the page answers it; the aim is never
written into the Piece. The plan
(`scripts/daily/plan.py`) then refuses, by name, a pick without its whole aim ("no aim"), a Brief that does not link
only live Explainers and any Bulletin past the allowance, whatever the
session chose, and gives today's open slots (`cmd/release -today`) by the
split (ADR-0016): one to a Brief and one to an Explainer, a slot one kind
cannot fill to the other; the Explainers today has no slot for fill Gap
Days, and every other pick is refused by name ("over today's two slots")
before `make lead`. Before all that, `make daily` moves each held
Explainer draft (one `make release` would hold for its day's cap) to a
Gap Day, else to today while today's Explainer slot is free
(`cmd/release -place`, `internal/release.NewPlacement`; `DRY=1` only
prints the moves), and commits the moves with the day's drafts. Each pick goes through `make lead` one at a time and is
renamed to its chosen slug, unless a Piece of any kind (an Explainer, Brief
or Bulletin) already uses it;
then `PARALLEL` (default 4) pairs of sessions draft each Piece by its kind's
writing guide, self-edit it with the
[self-edit checklist](docs/editorial/self-edit-checklist.md), and fact-check
it against its Sources (prompts in
`scripts/daily/`; `scripts/daily/check-page.sh` is the one command they may
run: a preview build plus the page's size). A draft its Source cannot carry
is removed. The drafts and the Author's check list
(`.scratch/daily/<date>/review-queue.md`, written by
`scripts/daily/report.py`) are committed on the current
branch; nothing is pushed or tagged, and every draft keeps `draft: true` and
no `verified:`. The check list now carries self-edit boxes for each drafted
Piece, beside "Drafter asks you to check" and "Fact-checker could not
confirm": the [self-edit checklist](docs/editorial/self-edit-checklist.md)'s
lines, unticked, with a Brief getting only the lines that fit a Brief and a
Bulletin the same short list with its own two lines ("Nothing comes before
"What changed"", the 250-word Bulletin)
(none for a Lead that was not drafted). The Author ticks them while reading
the draft, before verifying it against its Sources; they check the writing,
not the facts, never replace verification, and no agent ticks them
(`scripts/daily/report_test.go`, run by `make test` on a fixture run, checks
the queue). **Phase 0 (ADR-0015):** right after its self-edit boxes each
drafted Piece gets one `Minutes spent: __` line, and the queue's opening
says it only logs the Author's time and never stands in for `verified:`.
The Author replaces `__` with the whole minutes spent on that draft and
commits it with the draft fixes before `make release`. **`make minutes`**
(`scripts/daily/minutes.py`, read-only; `--today yyyy-mm-dd`, default today
in India, and `--queues dir`, default `.scratch/daily`) reads every
`.scratch/daily/<date>/review-queue.md` and prints the minutes per day, the
average over the last 14 days (every minute in the window divided by the
days in it that had drafts, "minutes a day with drafts", with the total
beside it; a day without drafts is left out, not counted as 0; "no drafts"
when the window has none; "Average over the N days so far" while Phase 0
is younger), and Phase 0's
day and end date: it starts on the first queue that has the line, so older
queues are left out, and ends 13 days later. A line still `__`, or not a
plain whole number, is listed by queue file and draft path, and its day and
the average say "incomplete"; nothing is guessed
(`scripts/daily/minutes_test.go`). `make daily DRY=1` chooses only: it runs
Intake and the choosing session and prints the plan (each pick's `make lead`
arguments, the Gap Day it fills, its aim, and every pick refused), and picks, drafts
and commits nothing; `BRIEFS=all` takes every
qualifying Brief. Run logs, each session's JSON and the run's Claude cost are
under `.intake/daily/<run>/`. **When Bulletins are drafted (ADR-0015, spec
"Daily allowance"):** only while `bulletins_enabled` is true, at most one a
day, and never for a Gap Day. Before choosing, `make daily` asks
`cmd/release -bulletin-allowance` (below) and prints it in its first line
(`Bulletins: 0`, or `Bulletins: up to 1`); while the switch is off, or once
today has a Bulletin, live or drafted, it is 0, the session is told to pick
none, and the plan refuses any it picks anyway. The session is told the
Bulletin-or-Brief rule (ADR-0020: a Brief when a live Explainer teaches
the event's lesson, otherwise a Bulletin when the Lead is a technical
change in scope, action or not; one Lead becomes at most one Piece) and
that funding, layoffs, earnings, acquisitions, court rulings, government
policy, people stories, deals and gadgets are neither;
it sees each Lead's `beat` and `bulletin_ok` (dated by the document itself
and at most 72 hours old) in `leads.json`, and every Bulletin's slug in
`explainers.json`. A Bulletin pick runs `make lead ID=… KIND=bulletin
BEAT=…`, is drafted and fact-checked by
[the Bulletin guide](docs/editorial/bulletin-writing-guide.md) and its
template, and is listed in the check list like a Brief: its Source, its
beat, the time 72 hours after the Lead's date (India time) by which it is
published or deleted, the drafter's checks and the `Minutes spent: __`
line. Today's Bulletin is outside `TOTAL` (ADR-0015): it never displaces an Explainer draft. **Gap Days (ADR-0012):** a Publication Day in
the last `LOOKBACK` (3) days with fewer than two Explainers and Briefs,
live or drafted (Bulletins are not counted: a day with one is still a Gap
Day), is filled with Explainers (never Briefs or Bulletins), oldest day first, two a day,
within `TOTAL` (6) drafts a run, after today's picks (at most today's two
slots, ADR-0016; today's Bulletin, if any, comes on top); such a draft's `published` is that day at
the pick's clock time (`cmd/release -gaps`, `internal/release.GapDays`;
`cmd/release -redate` refuses a Brief or a Bulletin)
and the check list says which day it fills. **Today's Bulletin
allowance** (spec "Daily allowance", read-only, for `make daily`):
`go run ./cmd/release -content content -site site.yaml -bulletin-allowance`
(optional `-now` RFC 3339, read in India time) prints one line, `0` or
`1`: 0 while `bulletins_enabled` is false or when today (the India day)
already has a Bulletin, live or drafted, else 1
(`internal/release.BulletinAllowance`); when 0 it says why on stderr. It
never writes. The Author then verifies and
runs **`make release`** (`scripts/release.sh`, `cmd/release`,
`internal/release`): every draft, or `FILES="…"`; with no `FILES=` it
first moves each draft its Publication Day has no slot for
(`release.Rearrange`, ADR-0023): an Explainer to the open day nearest
today, back to 2026-10-30, and a Bulletin to the open day nearest today
inside its Lead's 72 hours (never before `lead_published`), each keeping
its clock time and offset and never landing after the release clock,
printing a `moved` line per move, which the commit body lists. It then
releases, per Publication Day and after counting live Pieces, what fits
(two Explainers, one Bulletin; Briefs are not capped) and leaves the rest
as drafts, each listed on stderr with what to do (delete it or release it
in place of another with `FILES=`), failing when nothing fits; with
`FILES=` nothing moves, and it refuses, naming the files, when a
Publication Day would exceed two Explainers, or one Bulletin, live plus
released (ADR-0010, ADR-0015, ADR-0023); it refuses a
Bulletin that has expired, naming it: its `lead_published` more than
`content.MaxLeadAge` (72 hours) before the release clock (India time), or
missing, whatever its `published` says (the build's `bulletin-lead-age`
counts the same 72 hours to `published`, which a draft keeps however long
it waits; a Brief carries no Lead date, so its 72 hours are checked only
when `make lead` picks it); while
`bulletins_enabled` is false it releases no Bulletin (a release of every
draft leaves them as drafts and says so; one named in `FILES=` is
refused); else per Piece
removes `draft: true`, sets `verified` to today in the Piece's own offset,
sets `reviewed` to now in that offset on an Explainer (so a `+05:30`
draft gets the India day and a `+05:30` `reviewed`, an older `Z` one the
UTC day as before), keeps `published`, runs the
production build and commits "Release <day>: …, verified by the Author"
(`<day>` is today in India).
`DRY=1` prints the plan. Then `git push origin main` and
`scripts/publish.sh cf`. An agent never runs `make release` (CLAUDE.md). A
production build fails (rule `publish-pace`) on any day from 2026-10-30
with more than two non-draft Explainers, or more than one
non-draft Bulletin (ADR-0010, ADR-0015, ADR-0023). By hand, the same steps are `make intake`,
`make lead` and `make lead-dismiss`; what is left open expires after 7 days. **The
planned pace** is 5 Explainers a week (2 Case Studies, 2 Concepts, 1
Comparison) and 5 Briefs a week, with every Vertical getting a new
Explainer in the first two weeks, which reaches the launch gate in about
four weeks. The run summary's per-Vertical and per-kind counts show which
Vertical or kind is starving.

**Covered Leads**: a run reads (never writes) the content tree's Pieces,
`content/explainers/` and `content/briefs/`, drafts included, and collects
every link they cite: each URL in a Piece's Markdown (frontmatter `sources`
and body) and each of the `sources` of the Fact Pack beside it (parsed as
the build does; one that does not parse is logged and skipped, and no other
JSON file is read). A Lead whose link matches one is marked `· covered` at
the end of its queue line, so the same source page is not written up twice.
Links match after normalising: `http` and `https` alike, host lower-case
without `www.` or a default port, no `#fragment`, no tracking parameters
(`utm_*`, `fbclid`, `gclid`, `mc_cid`, `mc_eid`, `ref`, and `source=rss`,
which Medium-hosted feeds append; any other `source` value is kept, as it
may select the page), the rest of the query sorted, no trailing slash. Pages
(`content/pages/`) are not Pieces and cover nothing.

**The run summary** prints the new and open counts and the queue's path,
then the new Leads per Vertical (site.yaml order) and per suggested kind,
zeros included so a starving Vertical shows, how many Leads expired, the
`undated` items of bulletin Sources not listed (once each), then
the `failed` and `silent` Sources (above):

```text
4 new Leads, 9 open: .intake/queue.md
new by Vertical: Distributed Systems 2, Databases & Storage 2, Languages & Runtimes 0
new by kind: case-study 2, concept 2, comparison 0, brief 0, bulletin 0
expired 3 Leads left open 7 days
undated Example Runtime advisories: "Example Runtime 4.0 reaches end of support" (https://security.example.com/advisories/ex-2026-0040) not listed: a Bulletin Lead needs its document's date
```

## Subscribe function

The newsletter form (`internal/views/partial_newsletter.templ`, at the end of
every Explainer) is a plain `POST /api/subscribe` with `email`, `source` (the
page path, sent to Buttondown as a tag) and a honeypot `website`. Without JS
the function answers `303 /subscribed/` (a static noindex page the builder
writes); the form's inline script (< 1 KB) sends `Accept: application/json`
and shows `{"ok", "message"}` in place. Errors: 400 invalid email, 429 per-IP
rate limit (5 per 10 min per warm instance, best-effort), 502 when Buttondown
fails or the key is missing, 405 for any method but POST. A honeypot hit or
an already-subscribed email gets the normal success answer and (honeypot) no
upstream call.

Two implementations serve this one contract (ADR-0004):

| Target | Code | Verified by |
|--------|------|-------------|
| QA (Vercel) and `make dev` | Go handler in `subscribe/`, deployed as `api/subscribe.go` | `make test` (`subscribe/subscribe_test.go`) |
| Production (Cloudflare) | Worker module `worker/index.js` | `scripts/check-worker.sh` (by hand; tests stay Go-only) |

A change to one is a change to both: the check script curls the same cases
the Go tests assert.

### Go function (QA Target)

Environment (Vercel project settings, environment `Production`: every QA
deploy is `vercel deploy --prod`, and Vercel serves nothing but QA):

| Variable | Required | Notes |
|----------|----------|-------|
| `BUTTONDOWN_API_KEY` | yes, secret | Buttondown API key: the test newsletter's (the setup wizard sets it). Never sent to the browser. |
| `BUTTONDOWN_BASE_URL` | no | Default `https://api.buttondown.com`. Point at a fake for local runs. |

The Buttondown plan must include tags (otherwise Buttondown answers 403
`feature_disabled` and every signup is a 502).

Local run (no Vercel CLI needed): `make dev` (see "Working on the site"),
or by hand `make build` then `BUTTONDOWN_API_KEY=... go run ./cmd/subscribe`
(`-out` picks the Build Output dir; `-out ""` for the function only).
`vercel dev` is not used: `cmd/subscribe` runs the same handler behind the
same routes without a Vercel login.

Deploying: Vercel's zero-config detection turns `api/subscribe.go` into the
function `api/subscribe` (Go runtime, built from the root `go.mod`).
`vercel build` runs our build command first (`make build`, which writes
`.vercel/output`), keeps that tree, then `@vercel/go` adds
`functions/api/subscribe.func` and appends its routes to `config.json`
after ours. Checked with a local `vercel build` (CLI 65.0.0, a hand-written
`.vercel/project.json`, no login): the merged `config.json` keeps every
builder route in order and adds `{"src":"^/api(/.*)?$","status":404}`
after `{"handle":"filesystem"}` plus `error`/`miss` phases. That check
found one trap: `@vercel/go` renames the root module to `handler` while
compiling, so `api/subscribe.go` cannot import anything under
`internal/` ("use of internal package not allowed"); the function's
package therefore lives at `subscribe/`. The builder's routes keep `/api/*`
out of the trailing-slash redirects (a pass-through route before them) and
put the 404 catch-all after `{"handle":"filesystem"}`, so a POST is never
redirected to `/api/subscribe/` or answered by the 404. A POST on a real
The setup wizard no longer sets Vercel up (its Vercel stages were removed 2026-10-25 at the Author's request); configure the QA deployment by hand if the QA Target is kept.

### Worker (Production Target)

`worker/index.js` exports `fetch`: `/api/subscribe` runs the same contract as
the Go handler; every other request goes to the static assets binding
(`env.ASSETS`). The builder's Workers config sets `main` to this file and
`run_worker_first` to the signup path only, so pages and assets are served
without running any code. Client IP for the rate limit and Buttondown's
`ip_address` is `CF-Connecting-IP` (set by Cloudflare's edge). The rate
limit counters live in the isolate's memory: each Cloudflare location and
each isolate keeps its own, and an eviction resets them, so the limit is
best-effort abuse damping, as on Vercel. Email syntax matches the Go check
for everything a Reader types (it rejects quoted local parts, which Go's
`net/mail` accepts).

Worker secret and variable (same names as the Go function):

| Name | Kind | Notes |
|------|------|-------|
| `BUTTONDOWN_API_KEY` | secret, required | `wrangler secret put BUTTONDOWN_API_KEY` (or the dashboard). Sent upstream only; never in a response or a log line. Missing: every signup is a 502. |
| `BUTTONDOWN_BASE_URL` | var, optional | Default `https://api.buttondown.com`. The check script points it at a stub. |

Check it locally (no Cloudflare login, no network):

```sh
npm ci                         # pinned wrangler (package.json)
scripts/check-worker.sh        # assets from .vercel/output/static; builds if missing
scripts/check-worker.sh DIR    # or any built static tree
```

The script starts a stub Buttondown (logs each request's email,
`Authorization: Token` header and tags), runs the Worker under `wrangler dev`
with a throwaway Workers config (same assets settings as the builder's), and
prints PASS/FAIL for: form 303 to `/subscribed/` with the upstream request
checked; JSON 200 `{"ok":true}`; invalid emails 400 (JSON and form, link back
to the source page); honeypot success with no upstream call; rate limit after
5 from one IP, another IP unaffected; upstream 5xx and unreachable upstream
502 without the key or upstream body; already-subscribed success;
Buttondown-rejected email 400; GET 405 with `Allow: POST`; missing key 502
with no upstream call; non-signup paths served from assets (200, trailing-slash
307, 404 page); the key absent from every response. Exit status is the number
of failed cases. `STUB_PORT`/`WORKER_PORT` (default 18790/18791, plus 18792
for the missing-key instance) move the ports.

## Image Store

Every encoded image (hero variants and crops, Author photos, the OG badge)
goes through one seam (`builder/image_store.go`, ADR-0004). The one
exception is `/apple-touch-icon.png` (ADR-0013): its URL must stay the same
on the site's own host (iPhones request that path; Google needs a stable
URL), so every build writes it into the static tree, `r2` mode included,
and it never gets a content hash or the immutable header. `site.yaml`:

```yaml
images:
  store: local          # local (default) | r2
  base_url: https://images.hastcode.com/   # public URL of the bucket (r2)
  bucket: hastcode-images                  # R2 bucket (r2)
  cache_dir: node_modules/.cache/hastcode/images
```

`images.store` in `site.yaml` is the one switch for every build, local and
CI; the workflows pass no flag. **It is `local` today** (ADR-0004 as amended
2026-10-25: R2 needs a payment method on the Cloudflare account, and local
images fit the free plan's 20,000-file cap for roughly 1,300 pieces at about
15 files each). To move to R2: enable R2, run the wizard's stages 4, 6 and
19, add the two R2 secrets, set `store: r2`, Publish.

- **`local`** (current; `make dev`, tests, CI): images are written under
  `/assets/` in the output, ship inside each deploy, and pages use site
  paths. Needs no credentials.
- **`r2`** (`store: r2`, or `-image-store r2` / `make build
  FLAGS=-image-store=r2` for a one-off): nothing image-shaped is written to the
  output; every image URL in HTML, JSON-LD, Open Graph and feeds is
  absolute on `base_url` (`s.absURL` passes absolute URLs through, so
  nothing is double-prefixed). For each key the build sends `HEAD` and,
  only on 404, `PUT` with `Content-Type` (`image/avif`, `image/jpeg`,
  `image/png`) and `Cache-Control: public, max-age=31536000, immutable`, on
  8 workers. A non-2xx answer fails the build naming the key.
- **Credentials come from the environment only**: `CLOUDFLARE_ACCOUNT_ID`,
  `R2_ACCESS_KEY_ID` (the R2 API token's id), `R2_SECRET_ACCESS_KEY`
  (SHA-256 of the token value); token permission Object Read & Write on the
  bucket. Optional `R2_ENDPOINT` overrides
  `https://<account id>.r2.cloudflarestorage.com` (a jurisdiction endpoint,
  or a test fake). An r2 build missing any of them, or `base_url`/`bucket`,
  fails before loading or encoding anything (rule `image-store`, naming the
  variable).
- **Client** (`internal/imagestore`): aws-sdk-go-v2 built from explicit
  options (nothing read from `~/.aws` or `AWS_*`), region `auto`,
  `BaseEndpoint`, path-style requests, request checksum calculation and
  response checksum validation `WhenRequired` (R2 does not document the
  SDK's default CRC32 on single PUTs; research §1.3).
- **Key layout**: the v1 asset path without `/assets/`:
  `heroes/<source name>-<w>x<h>.<hash10>.{avif,jpg}`,
  `authors/<photo name>-400x400.<hash10>.jpg`, `og-badge.<hash12>.png`. The
  hash is of the encoded bytes, so an existing key never needs re-uploading
  and changing `base_url` means a full rebuild and republish.
- **Keys a build references**: `Result.ImageKeys` (sorted, unique; the same
  in both modes), which the prune command diffs against the bucket.

### Pruning orphans

Builds only ever add objects: a re-exported hero, a removed piece or a
retuned encoder leaves the old keys in the bucket. The prune command
lists them. **It is manual and a dry run by default**; nothing runs it
automatically.

```sh
make prune-images                          # dry run: list orphans, delete nothing
make prune-images PRUNE_FLAGS=--delete     # delete the listed orphans
# same as: go run ./cmd/prune -content content -config site.yaml [--delete]
```

- It reads the same `site.yaml` (`images.bucket`, `images.base_url`) and the
  same environment as an r2 build (`CLOUDFLARE_ACCOUNT_ID`,
  `R2_ACCESS_KEY_ID`, `R2_SECRET_ACCESS_KEY`, optional `R2_ENDPOINT`),
  whatever `images.store` says. A missing variable fails with the
  builder's message (rule `image-store`) before anything is built or
  requested.
- It builds the content tree twice with the local store into a temporary
  directory, Production and Preview, and keeps the union of their
  `ImageKeys` (nothing is uploaded, no search index is built). It then
  lists the whole bucket (`ListObjectsV2`, 1,000 keys a page) and prints
  every other object with its size, then the count and total bytes.
- If the Production build fails (beyond the skipped search index) it
  refuses and prints the errors: a failed piece drops its images from the
  key set and they would look orphaned. Fix the content first.
- `--delete` removes exactly the listed orphans with `DeleteObjects`, at
  most 1,000 keys per request.
- **Preview images may be pruned.** A draft's images are kept only while
  the draft is in the content tree you prune from (normally `main`). Images
  a Preview uploaded for a draft that lives only on another branch, or for
  an earlier version of a hero, are orphans and `--delete` removes them; the
  next Preview of that branch uploads them again.
- Pages already published elsewhere (an old deployment, a cached feed or
  link preview) may still point at an orphan; deleting it breaks that
  image. Prune after the new Production deploy is live, not before.
- Not yet verified live: whether R2 accepts the checksum header the SDK
  sends on `DeleteObjects` (a checksum-required operation, research
  §1.3). Run the first `--delete` by hand and check the result: the setup
  wizard's stage 16 does it against a dummy object (`prune-check.txt`).
- Credentials for a local run: `set -a; . ./.env; set +a; make
  prune-images` (the wizard saves `CLOUDFLARE_ACCOUNT_ID`,
  `R2_ACCESS_KEY_ID` and `R2_SECRET_ACCESS_KEY` there).

## Feeds, sitemaps, robots and IndexNow

All written in the write phase, after the link gate, from what the build
actually wrote (a page the gate removed is in no feed or sitemap).

- **Feeds** (RSS 2.0, full text in `content:encoded`, root-relative links
  made absolute): `/feed.xml` (Explainers, Briefs and live Bulletins),
  `/{vertical}/feed.xml`, `/briefs/feed.xml` and, only while the
  Bulletins section is live (see "The Bulletins section" under
  Conventions), `/bulletins/feed.xml`, titled "HastCode: Bulletins", its
  items credited `dc:creator` HastCode in category "Bulletins"; newest 50
  each, channel description = tagline.
  Feed readers load no site CSS, so diagrams in feeds have their CSS
  variables resolved to the light palette (`views.FeedSafeDiagrams`);
  pages keep the themable variables. Each feed's channel carries
  `<atom:link rel="self">` (its own Production URL, which is also its
  WebSub topic) and, next to it, `<atom:link rel="hub"
  href="https://pubsubhubbub.appspot.com/">` (see "WebSub hub ping" below).
- **Feed links in `<head>`** (autodiscovery, so a feed reader, browser or
  feed-intake service given any page URL finds the feed): every page
  carries `<link rel="alternate" type="application/rss+xml" title="HastCode"
  href="/feed.xml">`. Each page of a Vertical hub (`/{vertical}/`,
  `/{vertical}/page/{n}/`) also carries that Vertical's feed, titled
  "HastCode: <Vertical name>", and each page of the Briefs listing
  (`/briefs/`, `/briefs/page/{n}/`) carries `/briefs/feed.xml`, titled
  "HastCode: Briefs", and each page of the Bulletins index carries
  `/bulletins/feed.xml`, titled "HastCode: Bulletins"; on those pages the
  site feed comes first. The title is the feed's own channel title. The
  footer feed links stay (all and Briefs; not Bulletins, to spare every
  page the bytes). A browser does not fetch these links while loading the
  page; they count toward the 52 KB HTML size gate like the rest of the
  head.
- **`/sitemap.xml`**: the canonical URL of every written page that is not
  noindex, once, except a Bulletin that is not live (a draft a Preview
  renders) and page 2 and up of a paginated listing (`…/page/N/`: still
  written, indexable and linked by rel prev/next, but its Pieces are listed
  on their own and its contents shift on almost every Release;
  `step_write_unlist_later_listing_pages.go`). `lastmod`: an Explainer's Review date (or publication, if
  later), a Brief's or Bulletin's publication, else the newest `<time
  datetime>` on the page (listings, Author pages), else when the page's
  `<main>` last changed between builds (static pages).
- **`/news-sitemap.xml`**: Briefs and live Bulletins published in the 48 h
  up to the build clock (`Config.Now`), newest first, at most 1,000, with
  `news:name` "HastCode", `news:language` `en`, `news:publication_date`
  (RFC 3339) and `news:title` (Google's news sitemap doc, last updated
  2025-12-10). Explainers never appear. The file only changes when a
  Production Publish rebuilds the site, so a Brief or Bulletin drops out
  at the first Publish after it is 48 h old, not on the dot.
- **`/robots.txt`**: allow all, explicit allow groups for `Googlebot`,
  `Bingbot`, `OAI-SearchBot`, `PerplexityBot`, both sitemap lines. Training
  crawlers (`GPTBot`, `Google-Extended`) fall under `*` (allowed). That is
  Production's file; on the QA Target (Vercel) the deploy adapter
  overlays `User-agent: *` / `Disallow: /` (see "Deploying"). Live, the
  file is not what the build emits: Cloudflare's managed robots.txt
  prepends a `Content-Signal` line and `Disallow` groups for ~31 crawlers
  (`GPTBot`, `ClaudeBot`, `CCBot`, `Google-Extended`, `Baiduspider`, ...),
  and the edge also 403s some bots regardless of robots.txt (PerplexityBot
  as of 2026-11-16). See `docs/research/indexing-submission-channels.md`;
  `make crawl-check` checks the live file and the edge ("Crawl check").
- **IndexNow**: `indexnow_key` in `site.yaml` (public by design; keep it
  stable) is served as `/<key>.txt`. The build diffs every indexable page's
  (the sitemap's pages: a Bulletin and `/bulletins/` only while live, never a `…/page/N/`, changed or gone)
  `<main>` hash against the previous successful build's manifest
  (`<cache>/pages/<mode>.json`, default `node_modules/.cache/hastcode/`,
  which CI persists; never in `static/`) and, when anything is new,
  changed or gone, writes `.vercel/output/indexnow.json`: a ready IndexNow
  POST body `{host, key, keyLocation, urlList}` (≤ 10,000 URLs). It sits
  beside `static/`, so it is not served. No artefact means nothing to ping.
  The build itself makes no network call. A failed build does not update the
  manifest, so its changes are listed again next time; a build that passes
  but is never deployed (or whose ping fails) does, so those changes are
  not re-listed.

Post-deploy ping: only a Production Publish (`PUBCF-*`) pings. The
Cloudflare publish job moves the artefact out of `.vercel/output` before
`wrangler deploy` and, once the deploy is live and the repository variable
`INDEXNOW_ENABLED` is `true`, runs the equivalent of

```sh
curl -fsS -X POST https://api.indexnow.org/indexnow \
  -H 'Content-Type: application/json; charset=utf-8' --data-binary @indexnow.json
```

200/202 are success; 403 means the key file is not live yet; 422 means a
URL is not on `host`. Only Production Publishes ping, so
`INDEXNOW_ENABLED` stays `false` until hastcode.com is served by Cloudflare
(the setup wizard flips it at cutover and deletes the `hastcode-indexnow-*`
Actions caches, which hold only the page manifest, so the first Publish
after cutover lists every page while encoded images and diagrams stay
cached). The manifest the artefact is diffed against is Production's own
(only the Cloudflare job restores and saves it), so a QA Publish never hides a change from the next Production
ping. A failed ping fails the job before the build cache is saved, so the
next Production Publish lists those URLs again.

### WebSub hub ping

Optional, and off until you turn it on. Google says "If you use Atom or
RSS, you can use WebSub to broadcast your changes to search engines,
including Google" ([Build a
sitemap](https://developers.google.com/search/docs/crawling-indexing/sitemaps/build-sitemap)).
IndexNow does not reach Google, so this is the feed-side push.

**The hub: `https://pubsubhubbub.appspot.com/`**, Google's public hub.
Chosen on 2026-11-17 from its own page,
<https://pubsubhubbub.appspot.com/>, which says the hub "is run by Google
as a service" (page footer ©2022), that it "conforms to the
Pubsubhubbub 0.4 specification", and tells publishers to add an
`atom:link` with `rel="hub"` and that `href` under `rss/channel`, then,
"Whenever new content is added to a feed, notify the hub": a POST with
`Content-Type: application/x-www-form-urlencoded`, `hub.mode=publish`
and `hub.url=<feed>` ("may be repeated to indicate multiple feeds").
The answer code comes from the PubSubHubbub 0.3 spec that page links,
section 7.1: "the hub MUST return a 204 No Content response", even with
no subscribers, and a 4xx or 5xx on error. The W3C WebSub Recommendation
leaves the publish request unspecified, so it is used only for discovery
(`rel="hub"` beside `rel="self"`). Whether the hub is still maintained is
not stated anywhere (the page is dated 2022).

**Live check: not done yet.** Ticket
`.scratch/hastcode-indexing/issues/05-websub-hub.md` asks for one live
publish request for `/feed.xml` before the hub counts as chosen. No agent
sends one (it notifies a third party), so it is the Author's step, done
once, before turning the switch on:

```sh
curl -sS -o /dev/null -w '%{http_code}\n' -d hub.mode=publish -d hub.url=https://hastcode.com/feed.xml https://pubsubhubbub.appspot.com/
```

`204` means the hub is up and took the notice: write the code and the
date here, in place of "not done yet", then turn the ping on. Anything
else (a 4xx or 5xx, or no answer): leave `WEBSUB_ENABLED` false and set
the ticket back to `needs-info` with what came back. The feeds' `rel="hub"`
link is harmless either way: a reader that finds no working hub just
polls the feed.

**What the build does.** The page manifest that the IndexNow diff uses
also records a SHA-256 of every feed's bytes (`feeds` in
`<cache>/pages/<mode>.json`). When a feed is new or its bytes changed
since the last successful build of the same mode, the build writes
`.vercel/output/websub.json`, beside `indexnow.json` and not served:
`{"hub": "https://pubsubhubbub.appspot.com/", "topics": [<feed URLs>]}`.
No feed changed means no file. A feed's bytes change only when one of its
own newest 50 Pieces does (`lastBuildDate` is the newest item's date, not
the build clock), so: a new or changed Brief lists `/feed.xml` and
`/briefs/feed.xml`; a new live Bulletin lists `/feed.xml` and
`/bulletins/feed.xml`; a new or changed Explainer lists `/feed.xml` and its
Vertical's feed; an Explainer older than every feed's newest 50 lists
nothing. The first Production build with this change lists every feed
once, because the previous manifest records no feed hashes yet. The build makes no
network call (`builder/step_write_websub.go`).

**What the Publish does.** The Cloudflare (Production) job sets
`websub.json` aside with `indexnow.json`, and right after "Ping IndexNow"
its step "Ping WebSub hub" runs `scripts/websub/ping.sh` when the
repository variable `WEBSUB_ENABLED` is `true`. That is one form POST
to the hub: `hub.mode=publish` and one `hub.url` per changed feed. A
failed ping is only a warning: the Publish is already live, the job goes
on and saves the cache, and those feeds are not re-sent (the hub hears
about them at the next Publish that changes them). So a WebSub problem
never makes the next build re-list unchanged URLs for IndexNow. QA
Publishes and Previews delete the artefact and never ping. QA serves the
same feed bytes (ADR-0004), whose `rel="self"` is the Production URL.

**Turn it on** (once, from the repository root, only after the live
check above answered `204`):

```sh
gh variable set WEBSUB_ENABLED --body true
```

`gh variable set WEBSUB_ENABLED --body false` turns it off again. The
setup wizard sets it `false` and never turns it on.

**Read the result.** After the next `scripts/publish.sh cf`, open the run
("Publish PUBCF-…", not the one ending ": gate") and look at its summary,
or print the ping's lines from the latest Production deploy run:

```sh
gh run view "$(gh run list --workflow publish.yml --limit 20 --json databaseId,displayTitle --jq '[.[] | select(.displayTitle | test("^Publish PUBCF-[0-9]+-[0-9]+$"))][0].databaseId')" --log | grep -E 'changed feed: |answered|no artefact: no feed'
```

- `https://pubsubhubbub.appspot.com/ answered 204 for 2 feed(s)`: the hub
  took the notice. The run summary says the same, starting "WebSub:".
- `no artefact: no feed changed, nothing to ping`: nothing to send.
- `answered 4xx`/`5xx`/`no answer`: a yellow "WebSub ping failed"
  warning in the run summary. The site is live and fine; check the hub's
  page, and turn the variable off if the hub is gone.
- No "Ping WebSub hub" lines at all: the step was skipped because
  `WEBSUB_ENABLED` is not `true`.

### Crawl check

`make crawl-check` is the Author's weekly read-only check that search
and answer crawlers can still reach live Production. Two things outside
the build can shut one out without anyone noticing: Cloudflare's managed
robots.txt block (prepended to our file) and an edge rule that answers a
crawler's user agent with 403 (`docs/research/indexing-submission-channels.md`
§0).

```sh
make crawl-check   # same as: go run ./cmd/crawlcheck -config site.yaml [-site URL] [-http URL] [-www URL] [-timeout 10s]
```

It reads the site from `site.yaml` `site_url` and derives the `http://`
and `www.` addresses from its host (`-site`, `-http`, `-www` override
each one; with make, `CRAWL_FLAGS='-www …'`). It prints one `PASS` or
`FAIL` line per check, then a one-line summary, and exits 0 when all pass
and 1 on any failure, a network error or a timeout (10 s per request)
included. The checks:

- **robots.txt**: our allow groups (`Googlebot`, `Bingbot`,
  `OAI-SearchBot`, `PerplexityBot`) and both `Sitemap:` lines are still
  there, and no group, Cloudflare's included, disallows `/` for a crawler
  below. Groups are read the RFC 9309 way: a crawler named in a group
  follows only the groups naming it, all `User-agent: *` groups combine
  for everyone else, and the longest matching rule wins with Allow winning
  a tie. Applebot, unnamed, follows Googlebot's group (Apple's page); a
  crawler's robots tokens are in `internal/crawlcheck/crawlers.go`.
- **Crawler access**: a GET of `/` and `/sitemap.xml` with each search or
  answer crawler's published user-agent string: Googlebot, Bingbot,
  OAI-SearchBot, PerplexityBot, Claude-SearchBot, Applebot, DuckDuckBot,
  YandexBot, Amzn-SearchBot. Each must get 200. A 403 is reported as
  "Cloudflare is blocking <crawler>" with the note's runbook step 1; any
  other code is named. The strings, each with its owner's page, are one
  list in `internal/crawlcheck/crawlers.go`; update a version there when
  the owner's page changes. Training crawlers (GPTBot, ClaudeBot, CCBot,
  Amazonbot) are not checked: blocking them is the Author's choice.
- **Redirects** (never followed): `http://hastcode.com/` must answer 301
  or 308 to `https://hastcode.com/` (else "turn on Always Use HTTPS",
  runbook step 2), and `https://www.hastcode.com/` 301 or 308 to the apex.

Limits. It sends crawler user agents from the Author's own IP address,
so it shows what Cloudflare does with a user agent, not what a verified
crawler sees from its own addresses. It only sends GETs, to those three
addresses and nothing else: never IndexNow, a WebSub hub, Search Console
or Bing. Its other requests (robots.txt, the redirects) name themselves
as `HastCode-CrawlCheck/1`. It runs locally only, like `make intake`, and
no workflow runs it: a check from CI's IP addresses would test a
different path through Cloudflare's edge, and pushes and tags need no
live-site check (ADR-0004: Actions tests, builds Previews and publishes).
Tests: `internal/crawlcheck/*_test.go` against local stand-ins of the
three addresses (`newStandIn` in `helpers_test.go`), so `make test` never
touches the network.

## Routes and caching

This section is the Vercel (QA Target) routing; the Production Target's
equivalent is the Cloudflare manifest (`wrangler.json`, `_headers`,
`_redirects`; see "Deploying").

`builder/step_write_vercel_config.go` writes every route into
`.vercel/output/config.json` (Build Output API v3 `routes`; patterns stay
RE2-compatible, no lookaround, so the local router can apply the same file).
In order:

0. `X-Robots-Tag: noindex` on every response, whatever its status
   (`continue`): Vercel is only ever the QA Target (ADR-0004), so nothing
   it serves may be indexed. `make dev` sends it too. Canonical, Open Graph
   and JSON-LD URLs still point at `site_url` (`https://hastcode.com`).
1. Cache headers (`continue`): HTML (paths ending in `/` or `.html`) gets
   `Cache-Control: public, max-age=0, must-revalidate` for browsers and
   `Vercel-CDN-Cache-Control: s-maxage=31536000, stale-while-revalidate=86400`
   for Vercel's CDN (stripped before the browser; the CDN cache is scoped to
   the deployment, so a new deploy is never served stale). `/assets/*` is
   `public, max-age=31536000, immutable`: put only content-hashed files
   there. Everything else (feeds, `/mark.svg`, `/apple-touch-icon.png`,
   `/pagefind/*`, whose names are stable) keeps Vercel's default
   `public, max-age=0, must-revalidate`.
2. `/video/*`, `/community/*`, `/group/*` -> 410 with the 404 page as body
   (ADR-0001); `/home` -> 301 `/`.
3. `/api/*` and `/.well-known/*` pass through untouched.
4. One URL per page: `/x` -> 308 `/x/`, `/x/index.html` -> 308 `/x/`,
   `/file.ext/` -> 308 `/file.ext` (paths whose last segment has a dot are
   files and keep no slash).
5. `{"handle":"filesystem"}` (static files, the subscribe function), then
   any miss -> `/404.html` with status 404.

Check locally: `make dev` (or `make build`, `go run ./cmd/subscribe`), then

```sh
for p in /video/abc /home /about /about/ /about/index.html /mark.svg/ /nope/; do
  curl -s -o /dev/null -w "%{http_code} $p %{redirect_url}\n" "http://localhost:3000$p"
done   # 410, 301 /, 308 /about/, 200, 308 /about/, 308 /mark.svg, 404
```

The local router (`vercel.NewRouter`) refuses a `config.json` using route
features it does not implement (other `handle` phases, `has`/`missing`, a
non-RE2 regex), so the check cannot silently diverge from the file. It is not
Vercel itself: QA sits behind Vercel Authentication, so it is checked in a
signed-in browser by hand (the wizard's Vercel stages were removed
2026-10-25); the Production equivalents are curled automatically against
the first Preview, the workers.dev URL and hastcode.com (stages 12, 13, 15). Note that `vercel build`'s merged `config.json` (with
`@vercel/go`'s `error`/`miss` phases) is not servable by this router: run
`make dev`, which serves the builder's own output.

## Search

`/search/` (noindex) searches Explainers, Briefs and live Bulletins in the browser with
[Pagefind](https://pagefind.app) `1.5.2` (pinned exactly in `package.json`;
`npm ci` installs the platform binary as an optional dependency). There is
no backend.

- **Index (post-step inside the builder).** The last pipeline step
  (`step_write_search_index.go`, write phase 800, after the link gate has
  removed broken pages; before the page manifest is saved) runs `node node_modules/pagefind/lib/runner/bin.cjs
  --site <out>/static --output-subdir pagefind --quiet` in `-tools`, then
  reads `static/pagefind/pagefind-entry.json`. A missing or empty index is a
  `search-index` error, so the build fails. `-skip-search-index` (Config
  `SkipSearchIndex`) skips the run: an error in production, a warning in
  preview. A build that already failed is not indexed.
- **What is indexed.** Explainer and Brief templates put
  `data-pagefind-body` on `<article class="h-entry">`, and so does the
  Bulletin template for a live Bulletin only (`BulletinPage.Searchable`;
  a draft a Preview renders stays out); once any page has it,
  pages without it (listings, static pages, `/search/`, 404) are not
  indexed. Inside the article, ad slots, the newsletter box and the reading
  lists carry `data-pagefind-ignore="all"`; diagram figures, the Explainer's
  Sources section (`div.sources`) and the Brief's and Bulletin's source
  lines carry `data-pagefind-ignore`. Header, footer and breadcrumbs are
  outside the article. (A tree with no published Explainer or Brief has no
  `data-pagefind-body` at all, so Pagefind falls back to indexing every
  page's `<body>`; this ends with the first Explainer.)
- **Search page.** Plain HTML first: a `role=search` form with a labelled
  `input type=search`, a `<noscript>` note that search needs JavaScript,
  and links to every Vertical hub and the Briefs (and the Bulletins while
  that section is live). The inline loader fetches
  `/pagefind/pagefind-modular-ui.js` on the first focus of the input, a
  submit, or a `?q=` in the URL; the modular UI then loads `pagefind.js` and
  the index chunks on demand. Results are styled in `site.css` with the
  colour tokens (light, dark, toggle); Pagefind's CSS is never loaded.
- **Caching.** `/pagefind/*` keeps the host's default revalidating cache
  (Workers and Vercel alike): its entry files have stable names (see
  "Routes and caching" and "Deploying").
- **Tests** (`builder/search_test.go`) read the index through
  `buildtest.SearchIndex(t, out)` (URL -> indexed text, decoded from the
  gzipped fragments). `buildtest.Build` skips a test when `node` or
  `node_modules/pagefind` is missing, unless the config skips indexing.

**Build command.** `npm ci && make build`: CI runs `npm ci` itself, then
`make build` (Production Publishes and Previews) or `vercel build`, which
runs `make build` (QA Publishes; vercel.json; see "Deploying"). No
separate `npx pagefind` step: the builder runs Pagefind and fails the build
if the index is missing. Previews build with `MODE=preview`,
which still indexes; `FLAGS=-skip-search-index` (preview mode only) is for
quick local builds.

## Mermaid diagrams

A ```` ```mermaid ```` fence in an Explainer becomes `<figure class="diagram">`
with inline SVG and a `<figcaption>` from the fence's first line
`%% title: <caption>` (no title line, no caption). Step:
`builder/step_transform_diagrams.go`; renderer: `internal/mermaid`.

- **Renderer:** [`beautiful-mermaid`](https://github.com/lukilabs/beautiful-mermaid)
  `1.1.3` (pure JS + elkjs, no browser), pinned exactly in `package.json` /
  `package-lock.json`. The builder runs `node --input-type=module --eval
  <render.mjs>` once per build in `-tools` with every uncached fence on stdin.
  Chosen over `mmdc` (needs Chrome + `nss` on Vercel, hex-only theming) and
  Rust renderers (need glibc 2.35; Vercel's AL2023 has 2.34).
- **Supported types:** `flowchart`/`graph`, `sequenceDiagram`,
  `stateDiagram(-v2)`, `classDiagram`, `erDiagram`. Anything else (`gantt`,
  `pie`, `xychart-beta`, …), an empty fence, a flowchart line with unbalanced
  brackets or an edge with no target, or SVG with no nodes is a build error
  (`diagram-render` rule) attributed to the Explainer and naming its URL; that page
  is not written. The renderer itself is lenient, so these checks run in Go.
- **Output:** colours are `currentColor` and CSS variables only; the renderer's
  `<style>` (Google Fonts `@import`, page-global rules) is stripped and its
  rules live once in `internal/views/site.css` (the `.diagram` block), in the
  inline site stylesheet (ADR-0006). Each SVG maps its `--bg`/`--fg`/`--accent` to
  `--diagram-bg`/`currentColor`/`--diagram-accent`, which `.diagram` sets from
  the palette tokens, so light, dark and the theme toggle all apply. Feeds
  carry a copy with those variables resolved to light-palette colours,
  computed from the same `.diagram` rules (`internal/views/feed_diagrams.go`). Element ids are prefixed per diagram (`d1-`, `d2-`…). Labels stay
  `<text>`. `width`/`height`/`viewBox` are kept (no layout shift).
- **Cache:** rendered SVG is stored at `<cache>/mermaid/<sha256>.svg`, keyed on
  the fence source, the installed renderer version and a post-processing
  version (`cacheVersion` in `internal/mermaid`; bump it when changing render
  options or post-processing). The default cache dir is
  `node_modules/.cache/hastcode/`, which CI persists between deploys with
  `actions/cache`, per Target (restored after `npm ci`, which deletes
  `node_modules/`; see "Deploying").
  Fully cached builds never start Node.
- **CI build:** `npm ci` runs before `make build` from the repo root, with
  Node 24 (Node 22+ works).

## Deploying

### One build, two Targets (ADR-0004)

One `make build` writes one output directory (`$(OUT)`, default
`.vercel/output`) that holds the static tree and a manifest per Target:

| File (relative to `$(OUT)`) | Target | What it is |
|---|---|---|
| `static/**` (except the two below) | both | The site. |
| `config.json` | Vercel (QA) | Build Output API routes ("Routes and caching"), incl. `X-Robots-Tag: noindex` on everything. |
| `static/robots.txt` | both, overlaid for Vercel | Production's real file; `make adapt TARGET=vercel` overwrites it with `User-agent: *` / `Disallow: /`. |
| `wrangler.json` | Cloudflare (Production) | Workers Static Assets config. |
| `static/_headers` | Cloudflare | Cache policy, plus `X-Robots-Tag: noindex` on `/*.md` and `/llms.txt`; parsed by Workers, never served. |
| `static/**/*.md`, `static/llms.txt`, `static/sitemap.md` | both | The Agent Surface (ADR-0011): Markdown twins of every live Piece, orientation and index for Agents. |
| `static/_redirects` | Cloudflare | `/home` and `/home/` -> `/` 301; parsed, never served. |

**The Cloudflare manifest.** `wrangler.json` is plain JSON (Wrangler reads
`wrangler.json`, `.jsonc` or `.toml`; the builder marshals JSON). Wrangler
only discovers a config in the working directory and its parents and
resolves relative paths against the config file, so deploy from the repo
root with `wrangler deploy --config .vercel/output/wrangler.json`
(`wrangler dev` and `wrangler versions upload` take the same flag). Keys:
`name: "hastcode"`; `main` is `worker/index.js` written relative to the
output (`../../worker/index.js` for the default `OUT`; the builder anchors
it on `-tools`, the project root); `compatibility_date` (a constant in the
step file; never later than the pinned Wrangler's runtime);
`workers_dev: true` and `preview_urls: true` (smoke-test and Preview URLs);
`observability` (Workers Logs, Traces and Issues, the block the dashboard
asks to keep in sync: `logs` and `traces` enabled with `head_sampling_rate:
1` and `persist: true`, `logs.invocation_logs: true`, `issues.enabled:
true`; the dashboard spells Issues `issue_detection`, Wrangler `issues`,
and Wrangler warns about then drops the dashboard spelling; only the signup
path invokes the Worker, so the volume is signups, not page views); no
`routes`, so a deploy never attaches hastcode.com by itself (the DNS flip
is a wizard step); and `assets`:

- `directory: "static"`, `binding: "ASSETS"` (the Worker's `env.ASSETS`).
- `html_handling: "force-trailing-slash"`: `/x` and `/x/index.html` -> 307
  `/x/` (Vercel answers 308; both are fine for GET).
- `not_found_handling: "404-page"`: every unknown path gets `/404.html` with
  status 404, including the retired `/video/…`, `/community/…`, `/group/…`,
  which have no rule anywhere (ADR-0001 as amended: 404, not 410, on
  Production).
- `run_worker_first: ["/api/subscribe"]`: the signup Worker is the only code
  that runs; every other request is a free static-asset hit.

`_headers`: `/assets/*` `public, max-age=31536000, immutable`; `/`, `/*/`
and `/*.html` `public, max-age=0, must-revalidate` (Workers joins a header
two rules set, so the patterns never overlap); every other file keeps
Workers' default (the same revalidate value), feeds, `/mark.svg` and
`/apple-touch-icon.png` included (`builder/touch_icon_test.go` checks the
icon gets the mark's headers on both Targets); `*.workers.dev` hostnames
(the `workers_dev` URL and Previews) get `X-Robots-Tag: noindex`. Headers
and redirects never apply to the Worker's own responses.

Check it locally against real Wrangler (no Cloudflare login needed):
`make build MODE=preview FLAGS=-skip-search-index`, then
`npx wrangler deploy --dry-run --config .vercel/output/wrangler.json`
(validates the config and bundles the Worker), or `npx wrangler dev
--config .vercel/output/wrangler.json` and curl: `/home` 301 `/`,
`/video/x` 404 page, `/about` 307 `/about/`, `/assets/*.css` immutable,
`/_headers` 404. `scripts/check-worker.sh` covers the signup path.

**The deploy-adapter rule** (`internal/deploy`): each Target's file set is
every file in the output except those only the other Target reads (table
above), with the Target's overlays written in place (today one: Vercel's
disallow-all `robots.txt`). Neither host may serve the other's configuration. Every deploy step
runs the adapter once, after the build and before the upload; the output
then belongs to that Target:

```sh
make build                      # or `vercel build` (runs make build)
make adapt TARGET=cloudflare    # removes config.json
npx wrangler deploy --config .vercel/output/wrangler.json

make adapt TARGET=vercel        # removes wrangler.json, static/_headers, static/_redirects;
                                # overlays a disallow-all static/robots.txt
vercel deploy --prebuilt
```

Tag prefix to Target: `PUBCF-*` -> `cloudflare`, `PUBVL-*` -> `vercel`. A
new per-Target file or overlay (like the QA `robots.txt`) goes in
`internal/deploy`, never in a workflow.

### Publishing: a tag per Target

Pushing `main` runs the tests and nothing else. Going live is a tag on a
`main` commit, created and pushed by one command:

```sh
git switch main && git pull     # clean tree, HEAD on origin/main
scripts/publish.sh vl           # QA Target: tag PUBVL-<yyyymmdd>-<HHMMSS> (UTC)
# check https://qa.hastcode.com/ (Vercel Authentication), then the same commit:
scripts/publish.sh cf           # Production Target: tag PUBCF-<yyyymmdd>-<HHMMSS>
scripts/publish.sh vl --dry-run # every check, then `git push --dry-run`; no tag kept
```

`publish.sh` refuses with uncommitted changes or untracked files, on any
branch but `main`, and when `HEAD` is not on `origin/main` (push first).
It creates a lightweight tag on `HEAD`, pushes it, prints the workflow
link, and after `vl` prints the QA URL and the reminder to run `cf` while
`HEAD` is still the same commit. Never type a tag by hand: the workflow
only accepts the exact `PUB(CF|VL)-<8 digits>-<6 digits>` shape.

`.github/workflows/publish.yml` (tags `PUBCF-*`, `PUBVL-*`) runs in two
hops:

1. **Gate** (the tag-push run): `scripts/publish-gate.sh` reads the Target
   from the prefix (`PUBCF` -> `cloudflare`, `PUBVL` -> `vercel`, through
   `go run ./cmd/target`: the spellings live in `internal/deploy`), peels
   the tag to its commit and fails, with the reason in the run's
   annotations, unless that commit is `origin/main` or an ancestor of it
   (`git merge-base --is-ancestor`, checkout with `fetch-depth: 0`). It
   then starts the same workflow on `main` with the tag as input
   (`gh workflow run publish.yml --ref main -f tag=…`).
2. **Deploy** (the "Publish PUB…" run on `main`): waits its turn (below),
   runs the gate again, and stops there, green, with "Skipped <tag>:
   superseded by <newer tag>" in the run summary when a newer tag for the
   same Target is on `main`. Otherwise the
   Target's job checks out the gated commit and runs `make test`, one
   production-mode build (images per `images.store`), the Target's adapter
   and the upload:
   - **Cloudflare** (`production` environment): `make build MODE=production`
     -> set `indexnow.json` and `websub.json` aside -> `make adapt
     TARGET=cloudflare` -> `cloudflare/wrangler-action@v4` running `wrangler
     deploy --config .vercel/output/wrangler.json --message <tag>` (Wrangler
     4.149.0, as in `package.json`) -> IndexNow ping when
     `INDEXNOW_ENABLED` is `true` -> WebSub hub ping when `WEBSUB_ENABLED`
     is `true` (a failure only warns) -> save the cache.
   - **Vercel** (`qa` environment): `vercel pull --environment=production`
     -> `vercel build --prod` (runs `make build` with `MODE=production`;
     `@vercel/go` adds the subscribe function) ->
     delete `indexnow.json` and `websub.json` -> `make adapt TARGET=vercel` (QA's disallow-all
     `robots.txt`) -> `vercel deploy --prebuilt --prod` -> save the cache.
     QA never pings IndexNow or the WebSub hub.

Why two hops: the build cache (`node_modules/.cache/hastcode`: encoded
images, rendered diagrams, the IndexNow page manifest) must carry from one
Publish to the next, and GitHub scopes caches by ref ("Workflow runs also
cannot restore caches created for different tag names"). A run on `main`
saves into `main`'s scope, which every later Publish and every branch can
restore. Build-cache keys are per Target (`hastcode-cloudflare-*`,
`hastcode-vercel-*`; path list `images/` + `mermaid/` under
`node_modules/.cache/hastcode`, identical in `preview.yml`, since the path
list is part of a cache's version), and Production's IndexNow page manifest
(`pages/`) is a cache of its own (`hastcode-indexnow-*`, Cloudflare job
only), so Production's IndexNow diff is always against the previous
Production build and can be reset without re-encoding every image. Running "Publish" by hand from the Actions tab
(ref `main`, input `tag`) re-deploys an existing tag through the same gate,
if it is still its Target's newest.

**Newest tag wins.** Deploy runs have one concurrency group per Target
(`publish-cloudflare`, `publish-vercel`), never cancelled, so Production
deploys run one at a time and QA never waits on Production or the reverse.
The group has `queue: max`: every waiting run stays queued (GitHub's
default keeps one and silently cancels the others). Gates finish in any
order, so runs can queue out of tag order; that is why each deploy run,
once it starts, checks for a newer tag (tag names embed the UTC time
`publish.sh` created them) whose commit is on `main`, and skips itself
with the note above if there is one. So an older Publish never deploys
over a newer one, the newest always deploys, and every skipped tag says
so in its own run. A later Publish of an older commit is still a newer
Publish: to roll back, put the old commit on `main` (revert) and publish
again, or tag it with `publish.sh` from a `main` checkout at that commit.
`make lint-workflows` ignores actionlint's one complaint here (1.7.12
predates `queue`). A failed build or test deploys nothing to either
Target.

### Previews and Lighthouse

`.github/workflows/preview.yml` (push to any branch but `main`): `make
test`, and in parallel a preview-mode build (drafts included, images to
R2, cache restored from the branch's own or else the last Production
Publish's) -> `make adapt TARGET=cloudflare` -> `wrangler versions upload
--config .vercel/output/wrangler.json`. A version upload is not a deploy:
hastcode.com keeps serving the last `wrangler deploy`, and the upload gets
its own Version Preview URL (`<version prefix>-hastcode.<subdomain>.workers.dev`;
`preview_urls: true` in `wrangler.json`; `*.workers.dev` hosts send
`X-Robots-Tag: noindex`), posted in the run summary. Branch pushes never
reach Vercel: it is only the QA Target, deployed by Publish tags.

Then **Lighthouse CI** (`lighthouserc.json`) runs against that URL: home,
`/search/`, `/briefs/`, a Vertical hub, an Explainer and a Brief
(`scripts/lighthouse-urls.sh` picks them from the build's sitemap).
Budgets, mobile emulation with simulated throttling: LCP ≤ 1500 ms
(median of 3 runs), CLS 0 (worst run), first-party script transfer
(compressed) ≤ 60 KB as a secondary guard; the spec's total-JS budget
(first-party, uncompressed, ADR-0008) is enforced by `make test`. A miss
fails the check; reports are the `lighthouse-reports` artefact (never
public storage: previews hold drafts). Preview builds carry no analytics
(ADR-0006); Lighthouse also blocks Google's analytics and ad hosts as a backstop.
Found on the first Preview (ADR-0006): Lighthouse's simulation makes LCP
wait for every request that starts before it, including a deferred
analytics script and the favicon, so neither may be requested during first
paint. The home page's `rel="apple-touch-icon"` link (ADR-0013) is not
fetched by Chrome while loading, so it adds no such request.

`.github/workflows/tests.yml` (push to `main`): `make test` and `make
lint-workflows` (pinned actionlint, plus shellcheck on `run:` scripts),
nothing else. Run `make lint-workflows` after editing a workflow.

### Secrets, variables and settings

GitHub repository secrets (workflows reference names only):

| Secret | Used by | Value |
|---|---|---|
| `CLOUDFLARE_API_TOKEN` | publish (Cloudflare), preview | Account API token from the "Edit Cloudflare Workers" template, scoped to this account (and zone). |
| `CLOUDFLARE_ACCOUNT_ID` | publish (both), preview | Cloudflare account id; also the R2 endpoint's account. |
| `R2_ACCESS_KEY_ID` | publish (both), preview; only when `images.store` is `r2` | R2 API token's access key id (Object Read & Write on `hastcode-images`). |
| `R2_SECRET_ACCESS_KEY` | publish (both), preview; only when `images.store` is `r2` | That token's secret access key. |
| `VERCEL_TOKEN` | publish (Vercel) | Vercel account token. |
| `VERCEL_ORG_ID` | publish (Vercel) | From `.vercel/project.json` after `vercel link`. |
| `VERCEL_PROJECT_ID` | publish (Vercel) | Same file. |

Repository variable `INDEXNOW_ENABLED`: `false` until hastcode.com is
served by Cloudflare, then `true`. Repository variable `WEBSUB_ENABLED`:
`true` turns on the WebSub hub ping in Production Publishes; the setup
wizard sets it `false` and you turn it on by hand (`gh variable set
WEBSUB_ENABLED --body true`, see "WebSub hub ping"). GitHub environments `production` and
`qa` are created on first use (protection rules optional). The publish
workflow's hand-off job needs `actions: write`, which it requests itself.

Outside GitHub: the Cloudflare Worker `hastcode` (first `wrangler deploy`
creates it; version uploads need it to exist), its workers.dev subdomain
and Preview URLs on, its secret `BUTTONDOWN_API_KEY` (no dashboard vars:
`wrangler deploy` deletes them), hastcode.com and www.hastcode.com
attached as its custom domains at cutover plus a `www` -> apex Redirect
Rule; the R2 bucket `hastcode-images` with `images.hastcode.com`
connected; the Vercel project (Hobby, Vercel Authentication with scope
All Deployments, `qa.hastcode.com` assigned to its `Production`
environment, env `BUTTONDOWN_API_KEY` with the test newsletter's key). `vercel.json` keeps Vercel's Git deployments off:
`framework: null`, `installCommand: ""` (CI installs), `buildCommand:
"make build"`; `api/subscribe.go` is picked up by zero-config detection.

Why CI and not the hosts' own builds: the build needs Go on `PATH` (Vercel
gives Go only to `@vercel/go`), the IndexNow artefact exists only on the
build machine and is POSTed after the deploy is live, and the build cache
persists in `actions/cache` under our control. Shared setup:
`.github/actions/setup` (Go from `go.mod`, Node 24, `npm ci`, optionally
`vercel@65.0.0`).

### First-time setup and first run

`scripts/setup-deploy.sh` walks you through every account step in order,
writes each value where it belongs, and runs the first-run checklists. It
opens each dashboard page, says what to click and copy, asks before
anything irreversible (a push, a deploy, a Publish, the DNS flip, a
prune), and ends with everything still to do. Re-running is safe: values
are kept in `.env` (gitignored, mode 0600). To resume, pass the stage
number: values from earlier stages then come from `.env`.

```sh
scripts/setup-deploy.sh             # all 19 stages
scripts/setup-deploy.sh --from 13   # e.g. once the content threshold is met
```

| # | Stage | Writes |
|---|---|---|
| 1 | Tools and logins: git, gh, go, node, make, curl, jq, `npm ci` (pinned Wrangler), `vercel@65.0.0`; `gh`, `vercel` and `wrangler` logins | |
| 2 | GitHub repo (private, remote `origin`); Actions must allow `cloudflare/wrangler-action`; offers to delete a leftover v1 Lighthouse secret | `.env` `GITHUB_REPO` |
| 3 | Cloudflare account that holds the hastcode.com zone; workers.dev subdomain | `.env` `CLOUDFLARE_ACCOUNT_ID` |
| 4 | R2 bucket `hastcode-images` with custom domain `images.hastcode.com` (r2.dev off, no CORS). Skipped while `images.store` is `local` | |
| 5 | API token from the "Edit Cloudflare Workers" template (account + hastcode.com zone) | `.env` `CF_WORKERS_API_TOKEN` (not `CLOUDFLARE_API_TOKEN`, which would override your `wrangler login`) |
| 6 | R2 API token: Object Read & Write on `hastcode-images` only. Skipped while `images.store` is `local` | `.env` `R2_ACCESS_KEY_ID`, `R2_SECRET_ACCESS_KEY` |
| 7 | Buttondown: the real newsletter's key and a test newsletter's key | `.env` `BUTTONDOWN_PROD_API_KEY`, `BUTTONDOWN_TEST_API_KEY`, `BUTTONDOWN_API_KEY` (= test, for `make dev`) |
| 8 | First `wrangler deploy` of a local preview-mode build, so the Worker `hastcode` exists before any Preview; Worker secret `BUTTONDOWN_API_KEY` = test key | `.env` `WORKER_URL` |
| 9 | What survives a `wrangler deploy` (no routes, no vars in the config): a dashboard custom domain on a throwaway `deploy-check.hastcode.com`, a dashboard variable, the secret | |
| 10 | Vercel token; every GitHub secret in the table above; `INDEXNOW_ENABLED=false`; `WEBSUB_ENABLED=false` (you turn it on by hand, "WebSub hub ping") | `.env` `VERCEL_TOKEN`; GitHub secrets and variables |
| 11 | Push `main` (tests only) | |
| 12 | First branch Preview (`deploy-check`, empty commit) and its checklist; `scripts/check-worker.sh` | `.env` `PREVIEW_URL` |
| 13 | ADR-0001 content gate (≥ 30 published Explainers across all six Verticals, ≥ 20 Briefs, no `TODO(author)`), then the Google Analytics 4 Measurement ID in `site.yaml` (stops if missing, ADR-0008), then the first `scripts/publish.sh cf`, while hastcode.com still points at the old host | |
| 14 | Production DNS flip: Worker secret to the real newsletter's key; delete the old @ and `www` records; attach hastcode.com and www.hastcode.com to the Worker as custom domains; Redirect Rule `www` -> apex | |
| 15 | Go live: `INDEXNOW_ENABLED=true`, delete the `hastcode-indexnow-*` caches (the page manifest only), `scripts/publish.sh cf`, the live checklist; Google Analytics 4 property, AdSense consent mode for analytics and AdSense link, Search Console and Bing sitemaps | GitHub variable |
| 16 | First `make prune-images PRUNE_FLAGS=--delete` by hand (against a dummy `prune-check.txt`) and the R2 billing checks. Skipped while `images.store` is `local` | |

What only a live run can verify, and the stage that checks it (each line
in the script names its user story or research question):

- R2 accepts single PUTs with checksums set to "when required" (research
  Q1): stage 13, the first Publish build.
- Custom-domain responses carry the object's `Cache-Control` and are
  cached at the edge (`cf-cache-status: HIT`) (research Q4): stages 13, 15.
- A HEAD miss then a PUT costs one Class A operation; `DeleteObjects` is
  free like `DeleteObject` (research Q2, Q3): stage 16, from R2 metrics.
- R2 accepts the SDK's checksum header on `DeleteObjects`: stage 16.
- The lightweight Publish tag resolves to the tagged commit (research Q7):
  stages 13, 15.
- Workers Preview URLs are reachable by Lighthouse CI: stage 12.
- A dashboard custom domain survives `wrangler deploy` without `routes`
  (stage 9 on a throwaway host, stage 15 on hastcode.com); if it does not,
  add `routes` with `custom_domain: true` to the builder's `wrangler.json`
  before the flip. Dashboard variables do not survive a deploy (Wrangler
  deletes them without `--keep-vars`), so the Worker has none; its secret
  does.
- The Worker's 13 signup cases (`scripts/check-worker.sh`, locally) and
  the safe subset against the live Preview: stage 12.

Local equivalent of a CI build, for debugging: `npm ci`, `make build`,
`make adapt TARGET=cloudflare`, `npx wrangler deploy --dry-run --config
.vercel/output/wrangler.json` (or `vercel pull` + `vercel build` with the
project linked). For page checks use `make dev`.

# templ output (*_templ.go) is gitignored: every target that compiles Go
# runs `generate` first.
#
# The AVIF encoder (gen2brain/avif) runs as WASM in-process: CGO_ENABLED=0
# plus -tags nodynamic stops it loading a system libavif, so output is
# byte-identical on laptops, CI and Vercel.
export CGO_ENABLED := 0
export GOFLAGS := -tags=nodynamic

CONTENT ?= content
CONFIG  ?= site.yaml
OUT     ?= .vercel/output
MODE    ?= production
# Extra builder flags, e.g. FLAGS=-skip-search-index with MODE=preview.
FLAGS   ?=

.PHONY: generate build test vet check dev adapt prune-images lint-workflows lint lint-scripts vuln secrets hooks-install fetch refresh intake lead lead-dismiss daily write release crawl-check minutes

# `make dev`: build (preview mode by default, so drafts show) and serve the
# output plus the subscribe function behind the built config.json routes
# (410s, /home 301, trailing-slash 308s, 404) on http://localhost:$(PORT).
# BUTTONDOWN_API_KEY / BUTTONDOWN_BASE_URL come from the shell, else from
# .env (scripts/setup-deploy.sh writes the test newsletter's key there),
# else stay unset (every subscribe POST then answers 502).
# MODE and FLAGS are also read from the environment: the QA Publish sets
# MODE=production FLAGS=-image-store=r2 for `vercel build`, which runs `make build` (vercel.json).
DEV_MODE ?= preview
PORT     ?= 3000

generate:
	go generate ./...

build: generate
	go run ./cmd/builder -content $(CONTENT) -config $(CONFIG) -out $(OUT) -mode $(MODE) $(FLAGS)

# -timeout 20m: go test stops a package's tests after 10 minutes by
# default, and the builder package (hundreds of full site builds, Pagefind
# and Mermaid through Node, the AVIF encoder in WASM) has come close to
# that on a busy laptop or CI runner, failing as a timeout panic rather
# than a test failure. The limit is per package, so it only bounds a hang.
test: generate
	go test -timeout 20m ./...

vet: generate
	go vet ./...

check: vet test

# `make lint-workflows`: actionlint over .github/workflows/ (tests.yml runs
# it on every push to main). Pinned; `go run` fetches it into the module
# cache, so there is nothing to install. It also runs shellcheck over the
# `run:` scripts when shellcheck is on PATH. The one ignored message is
# GitHub's `concurrency.queue` (publish.yml), which 1.7.12 predates.
ACTIONLINT := github.com/rhysd/actionlint/cmd/actionlint@v1.7.12
lint-workflows:
	go run $(ACTIONLINT) -ignore 'unexpected key "queue" for "concurrency" section'

# The harness checks (ADR-0017), pinned and fetched by `go run` like
# actionlint, so there is nothing to install. lefthook, the Claude Code
# hooks and ci-harness.yml all call these targets.
#
# `make lint`: golangci-lint (.golangci.yml: depguard layers, gosec,
# complexity, unused code, gofmt). Only issues new since LINT_BASE are
# reported (default: the merge base with origin/main, so your unpushed
# commits plus the working tree). LINT_BASE= (empty) lists the whole
# backlog. CI on main passes LINT_BASE=<the push's before-commit>.
GOLANGCI    := github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0
GITLEAKS    := github.com/zricethezav/gitleaks/v8@v8.30.1
GOVULNCHECK := golang.org/x/vuln/cmd/govulncheck@v1.10.0
LEFTHOOK    := github.com/evilmartians/lefthook/v2@v2.3.1
LINT_BASE   ?= $(shell git merge-base origin/main HEAD 2>/dev/null)
lint: generate
	go run $(GOLANGCI) run $(if $(LINT_BASE),--new-from-rev=$(LINT_BASE)) ./...

# `make lint-scripts`: shellcheck and ruff over the shell and Python files
# changed since LINT_BASE (LINT_BASE= checks every one). Needs shellcheck
# on PATH and uvx (uv) for the pinned ruff (correctness rules only: F, E9,
# B; style is not gated). CI passes RUFF="pipx run
# ruff==0.17.6".
RUFF ?= uvx ruff@0.17.6
lint-scripts:
	@sh_files=$$(git ls-files $(if $(LINT_BASE),--modified --others --exclude-standard) '*.sh'; [ -z "$(LINT_BASE)" ] || git diff --name-only --diff-filter=d $(LINT_BASE) -- '*.sh'); \
	 py_files=$$(git ls-files $(if $(LINT_BASE),--modified --others --exclude-standard) '*.py'; [ -z "$(LINT_BASE)" ] || git diff --name-only --diff-filter=d $(LINT_BASE) -- '*.py'); \
	 sh_files=$$(printf '%s\n' $$sh_files | sort -u); py_files=$$(printf '%s\n' $$py_files | sort -u); \
	 status=0; \
	 if [ -n "$$sh_files" ]; then shellcheck -S warning $$sh_files || status=1; fi; \
	 if [ -n "$$py_files" ]; then $(RUFF) check --select F,E9,B $$py_files || status=1; fi; \
	 exit $$status

# `make vuln`: govulncheck, known vulnerabilities in code paths we call.
vuln: generate
	go run $(GOVULNCHECK) ./...

# `make secrets`: gitleaks over the commits since LINT_BASE (LINT_BASE=
# scans all history), then the staged and the unstaged changes (gitleaks
# --pre-commit alone reads only the unstaged ones). .gitleaks.toml allows
# only the IndexNow keys (the public one and the test fixture).
secrets:
	go run $(GITLEAKS) git --redact --no-banner $(if $(LINT_BASE),--log-opts="$(LINT_BASE)..HEAD") .
	go run $(GITLEAKS) git --redact --no-banner --pre-commit --staged .
	go run $(GITLEAKS) git --redact --no-banner --pre-commit .

# `make hooks-install`: install the lefthook Git hooks (lefthook.yml) into
# .git/hooks. Once per clone.
hooks-install:
	go run $(LEFTHOOK) install

# `make adapt TARGET=cloudflare|vercel`: the deploy-adapter rule
# (internal/deploy). Removes the other Target's manifest files from $(OUT)
# in place, once, after the build and before the upload. Cloudflare then
# deploys with `wrangler deploy --config $(OUT)/wrangler.json`; Vercel with
# `vercel deploy --prebuilt`.
TARGET ?=
adapt:
	go run ./cmd/adapt -target "$(TARGET)" -out $(OUT)

# `make prune-images`: list the R2 objects the current $(CONTENT) would not
# produce (sizes and a total). Dry run: deletes nothing. Needs the r2
# build's environment (CLOUDFLARE_ACCOUNT_ID, R2_ACCESS_KEY_ID,
# R2_SECRET_ACCESS_KEY). To delete the listed orphans:
# `make prune-images PRUNE_FLAGS=--delete`. See README "Image Store".
PRUNE_FLAGS ?=
prune-images: generate
	$(LOAD_ENV) go run ./cmd/prune -content $(CONTENT) -config $(CONFIG) $(PRUNE_FLAGS)

# `make fetch REPO=owner/name MD=content/explainers/<vertical>/<slug>.md`:
# write the Repo Profile's Fact Pack beside its Markdown and the README
# text under the build cache (node_modules/.cache/hastcode/readmes/).
# `make refresh`: re-fetch every Fact Pack under $(CONTENT), rewrite the
# changed ones and print one line per changed repository; the command
# exits 3 when anything changed, 0 when nothing did (make then prints
# "Error 3" and itself exits 2: the "changed" signal, not a failure). Both
# read GITHUB_TOKEN and refuse without it. The binary is built first
# because `go run` would turn exit 3 into 1. A Refresh is manual: review
# the diff, commit, push (README "Refresh"). See README "Repo
# Profiles: fetching a Fact Pack".
FETCH_BIN := node_modules/.cache/hastcode/bin/fetch
REPO ?=
MD   ?=
fetch:
	mkdir -p $(dir $(FETCH_BIN)) && go build -o $(FETCH_BIN) ./cmd/fetch
	$(LOAD_ENV) $(FETCH_BIN) -repo "$(REPO)" -markdown "$(MD)"
refresh:
	mkdir -p $(dir $(FETCH_BIN)) && go build -o $(FETCH_BIN) ./cmd/fetch
	$(LOAD_ENV) $(FETCH_BIN) -refresh -content $(CONTENT)

# `make intake`: check every Source on the Source Watchlist (sources.yaml)
# and list the new Leads in $(INTAKE_STATE)/queue.md (ADR-0007). Local
# only, like a Refresh; never in GitHub Actions. The queue and the
# seen-state live in $(INTAKE_STATE), gitignored; intake and lead-dismiss
# write nothing else. `make lead-dismiss ID=…` hides a Lead for good; `make lead
# ID=… [KIND=…] [VERTICAL=…] [EXPLAINER=slug[,slug]] [BEAT=…]` starts a draft
# skeleton from one (a Brief names the Explainers it links; KIND=bulletin
# takes the Source's beat, or BEAT=), the only write under
# $(CONTENT). `make lead LINK=<url> KIND=… [TITLE=…] [SLUG=…]
# [PUBLISHED=…]` starts the same skeleton from a link outside the queue.
# Repository Sources need GITHUB_TOKEN (the
# REST API, as for `make fetch`). See README "Intake".
INTAKE_STATE ?= .intake
WATCHLIST    ?= sources.yaml
INTAKE_FLAGS  = -watchlist $(WATCHLIST) -config $(CONFIG) -content $(CONTENT) -state $(INTAKE_STATE)
# The Author's values are untrusted text (a link, a title, a keyword
# pasted from the web, a file list or a Reviewer id typed by hand). They
# reach cmd/intake, scripts/write.sh and scripts/release.sh through the
# environment, as given: $(value) stops make expanding a $ in them (a
# variable set on make's command line is exported, and expanded, by
# default), and the recipes name them only as "$$LINK", never in their
# own text, so no shell evaluates them either.
override ID        := $(value ID)
override KIND      := $(value KIND)
override VERTICAL  := $(value VERTICAL)
override BEAT      := $(value BEAT)
override EXPLAINER := $(value EXPLAINER)
override LINK      := $(value LINK)
override TITLE     := $(value TITLE)
override SLUG      := $(value SLUG)
override PUBLISHED := $(value PUBLISHED)
override KEYWORD   := $(value KEYWORD)
override TOPIC     := $(value TOPIC)
override DRY       := $(value DRY)
override FILES     := $(value FILES)
override REVIEWER  := $(value REVIEWER)
export ID KIND VERTICAL BEAT EXPLAINER LINK TITLE SLUG PUBLISHED KEYWORD TOPIC DRY FILES REVIEWER
# MAX_AGE=30d widens the age cutoff for one run (default 14 days: older
# entries are recorded as seen, never listed).
MAX_AGE  ?=
# LOAD_ENV: read .env (written by scripts/setup-deploy.sh, gitignored) for
# the targets that need secrets such as GITHUB_TOKEN or the R2 keys. Values
# already exported in your shell win over .env.
LOAD_ENV = saved="$$(export -p)"; set -a; [ ! -f .env ] || . ./.env; set +a; eval "$$saved";

intake: generate
	$(LOAD_ENV) go run ./cmd/intake $(INTAKE_FLAGS) $(if $(MAX_AGE),-max-age "$(MAX_AGE)")
# Both refuse to start without ID= (the command refuses an empty ID too),
# so a forgotten ID is a usage error, never a full run.
lead-dismiss: generate
	@test -n "$$ID" || { echo "usage: make lead-dismiss ID=<id> (IDs are in $(INTAKE_STATE)/queue.md)" >&2; exit 2; }
	$(LOAD_ENV) go run ./cmd/intake $(INTAKE_FLAGS) -dismiss "$$ID"
# `make daily` (ADR-0009): Intake, then Claude Code (claude -p) chooses,
# picks, drafts and fact-checks today's Pieces and commits them as drafts
# with the Author's check list. Never verifies, pushes or tags.
# DRY=1 chooses only; BRIEFS=all|N (default 2), EXPLAINERS=N (default 2, or
# 0 while BACKLOG=4 Explainer drafts wait; forcing it skips Gap Days),
# PARALLEL=N (4), LOOKBACK=N (3) days checked for Gap Days, TOTAL=N (6)
# drafts a run (ADR-0012). Drafting keeps pace with the two-a-day Publish
# cap (ADR-0010): today gets one Brief and one Explainer, a slot one kind
# cannot fill to the other, and held Explainer drafts are first moved to an
# open day (ADR-0016); plus at most one Bulletin, outside TOTAL, only while
# site.yaml's bulletins_enabled is true and today has none yet (ADR-0015).
daily: generate
	BRIEFS="$(BRIEFS)" EXPLAINERS="$(EXPLAINERS)" BACKLOG="$(BACKLOG)" PARALLEL="$(PARALLEL)" DRY="$$DRY" LOOKBACK="$(LOOKBACK)" TOTAL="$(TOTAL)" scripts/daily.sh

# `make write` (ADR-0021): one Piece from a link, a keyword or a topic,
# any one or several: LINK='https://…' (the document is the Source),
# KEYWORD='…' or TOPIC='…' (a first-party Source is searched for; none
# stops the run, writing nothing). One resolving session gives the kind,
# beat or Vertical, slug and aim; KIND=, VERTICAL=, BEAT=, EXPLAINER= (a
# Brief's Explainers) and SLUG= override them. The skeleton comes from
# cmd/intake -link and make daily's own step drafts and fact-checks it;
# the draft (draft: true, no verified:) and its review packet, in
# .scratch/daily/<date>/review-queue.md, are committed on the current
# branch. It counts against its day's caps like any draft. DRY=1 prints
# the plan and writes nothing. Every value reaches scripts/write.sh
# through the environment (above). Never pushes or tags.
write: generate
	LINK="$$LINK" KEYWORD="$$KEYWORD" TOPIC="$$TOPIC" KIND="$$KIND" VERTICAL="$$VERTICAL" BEAT="$$BEAT" EXPLAINER="$$EXPLAINER" SLUG="$$SLUG" DRY="$$DRY" scripts/write.sh

# `make release` (ADR-0012): the Author's release step after verifying the
# review queue. Every draft that fits its day (ADR-0016: one Brief and one
# Explainer a day, a slot one kind cannot fill to the other; the rest stay
# drafts and are listed), or FILES="…": removes draft: true, sets
# verified to today and reviewed to now (Explainers), keeps published,
# with FILES refuses a Publication Day over two Explainers and Briefs or one Bulletin,
# and a Bulletin whose Lead is over 72 hours old at release (ADR-0015),
# leaves Bulletins as drafts while bulletins_enabled is false, runs the
# production build, commits. DRY=1 prints the plan. REVIEWER=<id> names the
# Reviewer who verified the drafts (site.yaml reviewers:, ADR-0021): written
# beside verified: and in the commit; required once a Reviewer is listed.
# Then git push origin main and scripts/publish.sh cf. An agent never runs it.
# FILES and REVIEWER reach scripts/release.sh through the environment (above).
release: generate
	FILES="$$FILES" DRY="$$DRY" REVIEWER="$$REVIEWER" scripts/release.sh

# `make minutes` (ADR-0015, Phase 0): read every review queue's "Minutes
# spent:" lines (the Author fills one per draft) and print the minutes per
# day, the average a day with drafts over the last 14 days (and the total)
# and where Phase 0 stands. A line
# left blank or not a whole number is listed by file and its day marked
# incomplete; nothing is guessed. Read-only: changes no file.
minutes:
	python3 scripts/daily/minutes.py

# `make crawl-check`: the weekly read-only check that search and answer
# crawlers can still reach live Production (site.yaml site_url). It reads
# /robots.txt (our allow groups, both Sitemap: lines, no group, Cloudflare's
# prepended managed block included, disallowing / for a crawler we want),
# GETs / and /sitemap.xml with each crawler's published user agent (a 403
# means Cloudflare is blocking it), and checks that http:// and www.
# redirect to the site. One line per check, a summary, exit 0 when all
# pass, 1 on any failure (a network error or timeout included). GET
# only; never IndexNow, a WebSub hub or a search engine API. Local only,
# like `make intake`, never in GitHub Actions: CI's IP addresses would
# take a different path through Cloudflare. CRAWL_FLAGS overrides an
# address, e.g. CRAWL_FLAGS='-www https://www.example.com'.
# See README "Feeds, sitemaps, robots and IndexNow".
CRAWL_FLAGS ?=
crawl-check: generate
	go run ./cmd/crawlcheck -config $(CONFIG) $(CRAWL_FLAGS)

lead: generate
	@test -n "$$ID$$LINK" || { echo "usage: make lead ID=<id> [KIND=case-study|concept|comparison|brief|bulletin] [VERTICAL=…] [EXPLAINER=slug[,slug]] [BEAT=…] [SLUG=…] (IDs are in $(INTAKE_STATE)/queue.md; a Brief needs EXPLAINER=; KIND=bulletin needs a beat, the Source's or BEAT=), or make lead LINK=<url> KIND=… [TITLE=…] [SLUG=…] [PUBLISHED=<RFC 3339>] and the same options (a link outside the queue; KIND=bulletin needs PUBLISHED=)" >&2; exit 2; }
	$(LOAD_ENV) go run ./cmd/intake $(INTAKE_FLAGS) $(if $(ID),-pick "$$ID") $(if $(LINK),-link "$$LINK" -title "$$TITLE" -published "$$PUBLISHED") -slug "$$SLUG" -kind "$$KIND" -vertical "$$VERTICAL" -explainer "$$EXPLAINER" -beat "$$BEAT"

dev:
	$(MAKE) build MODE=$(DEV_MODE)
	key="$${BUTTONDOWN_API_KEY-}"; base="$${BUTTONDOWN_BASE_URL-}"; \
	  set -a; [ ! -f .env ] || . ./.env; set +a; \
	  BUTTONDOWN_API_KEY="$${key:-$${BUTTONDOWN_API_KEY-}}" \
	  BUTTONDOWN_BASE_URL="$${base:-$${BUTTONDOWN_BASE_URL-}}" \
	  go run ./cmd/subscribe -addr localhost:$(PORT) -out $(OUT)

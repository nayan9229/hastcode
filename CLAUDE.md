# go-articles

Content site: tech news + architecture explainers, SEO/AEO-optimised, ad-monetised. Greenfield.

## Commands

```sh
make build            # production build into .vercel/output (MODE=preview shows drafts)
make dev              # preview build + local server on :3000
make test             # every test; minutes (builder runs hundreds of builds)
make lint             # golangci-lint: layers, gosec, complexity; new issues since origin/main only
make lint-scripts     # shellcheck + ruff on changed scripts
make vuln             # govulncheck
make secrets          # gitleaks
make lint-workflows   # actionlint
make hooks-install    # lefthook Git hooks, once per clone
```

When you call `go` directly, set `CGO_ENABLED=0 GOFLAGS=-tags=nodynamic` (the Makefile does). If `*_templ.go` is missing, run `make generate` first. One package: `go test ./internal/content/`.

## Architecture

The builder is a static-site pipeline. `builder/step_{load,transform,validate,render}_*.go` steps register themselves from `init()`, so new behaviour is a new step file. Dependencies point down: `cmd/*` → `builder` → `internal/*` → leaf packages. depguard enforces this (ADR-0018, `.claude/rules/architecture.md`). `*_templ.go` is generated: edit the `.templ`.

## Branches and the harness

- Code changes go on a branch (`feat/…`, `fix/…`, `chore/…`), never on `main`. The Author reviews and merges.
- Commit messages are short imperative sentences in the repo's style, with no conventional-commit prefix.
- `make daily` and `make release` commit on `main` by design; that is the Author's flow, not yours.
- Hooks in `.claude/settings.json` refuse:
  - secret files;
  - harness and CI edits;
  - scratch files;
  - credentials in text;
  - `draft:` and `verified:` edits;
  - `rm -rf`;
  - force or `main` pushes, commits on `main`, tags;
  - `make release`, `scripts/publish.sh`;
  - package installs.
  Their message says what to do instead. The Stop hook tests the packages you changed. ADR-0017 explains all of this.
- Rules, path-scoped: `.claude/rules/` (architecture, testing, security, validation, readability-and-hygiene).
- Skills for code work: `spec-review` → `arch-check` → `surgical-implement` → `security-audit` (when relevant) → `pr-audit`.

## Agent skills

### Issue tracker

Local markdown: issues live as files under `.scratch/<feature>/`. See `docs/agents/issue-tracker.md`.

### Triage labels

Default five-role vocabulary (`needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`). See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: `GLOSSARY.md` + `docs/adr/` at repo root. See `docs/agents/domain.md`.

## Repo Profiles

A Fact Pack is fetched, never hand-written: `make fetch REPO=owner/name MD=content/explainers/<vertical>/<slug>.md` writes it beside the Markdown (needs `GITHUB_TOKEN`; README "Repo Profiles: fetching a Fact Pack"). `make refresh` re-fetches every one; the fetch binary exits 3 when any changed (make reports it as `Error 3`). A Refresh is manual: the Author runs it locally, reviews the diff, commits and pushes; GitHub Actions never fetches from GitHub (it tests, builds Previews and publishes by tag). Nothing publishes without the Author's approval: an agent never removes `draft: true` from a Profile, merges a Profile pull request, or tags. An agent never sets `verified:` or `reviewer:` on any Piece either: it records that the Author checked every claim against its Source (ADR-0007). The Author does that after verifying every claim; Publish stays a tag (ADR-0004, ADR-0005).

## Releasing

`make release` is the Author's command (ADR-0012): it lifts `draft: true`, sets `verified:` (and `reviewer:`), keeps each draft's Publication Day (a Gap Day `make daily` assigned stays), builds and commits. An agent never runs `make release` and never edits those fields by hand. The morning is `make daily`, verify, `make release`, `git push origin main`, `scripts/publish.sh cf` (`docs/author-runbook.md`).

Writing one: start from `docs/editorial/repo-profile-template.md`, follow `docs/editorial/repo-profile-writing-guide.md` (sections, grounding in the Fact Pack / README / release pages, quickstart verbatim, title patterns), choose with `docs/editorial/repo-profile-selection.md`, voice in `docs/editorial/house-byline-voice.md`. Day-28 numbers go in a copy of `docs/editorial/checkpoint-note-template.md`.

## Writing a Case Study, Concept, Comparison or Brief

Start from the kind's template, `docs/editorial/{case-study,concept,comparison,brief}-template.md` (the skeleton `make lead` writes), and follow its writing guide, `docs/editorial/<kind>-writing-guide.md` (first-party Sources, every claim linked, short credited quotes, diagrams redrawn in Mermaid, code only under its licence, sections, titles, what the build checks); voice in `docs/editorial/house-byline-voice.md`. A Brief also needs a Lead at most 3 days old, 250 words at most, and a "Why it matters" that is our own analysis.

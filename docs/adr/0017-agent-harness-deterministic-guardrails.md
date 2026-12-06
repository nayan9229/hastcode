---
status: accepted
date: 2026-12-06
---

# Agent guardrails are enforced by hooks and CI, not by instructions alone

Agents write most of this repository: `make daily` drafts in headless Claude Code sessions (ADR-0009), and code changes come from agent sessions too. The rules that matter were written only in `CLAUDE.md`:

- the Author alone releases;
- an agent never sets `verified:`;
- an agent never tags or pushes `main`.

Nothing checked them, and the repository had no linter, no secret scan and no dependency audit. The Author decided to move every rule that allows no exceptions into checks that run on their own, and to keep only preferences in prose:

- **Claude Code** (`.claude/settings.json`, `.claude/hooks/`):
  - `permissions.deny` keeps agents out of `.env` and key files, and out of the harness and CI files.
  - The edit hook refuses harness edits, scratch files, credentials in text, and removing `draft: true` or setting `verified:` under `content/`.
  - The Bash hook refuses `rm -rf`, `git reset --hard`, `--no-verify`, force pushes, pushing `main` or tags, commits on `main`, `git tag`, `make release`, `scripts/publish.sh`, `curl | sh`, naming secret files, and package installs.
  - After each edit, a hook runs gofmt or templ fmt and go vet on the package, or shellcheck.
  - The Stop hook builds, vets, lints and tests the packages a session changed. It skips at once when only content changed, so `make daily` pays nothing.
- **Git hooks** (`lefthook.yml`, `make hooks-install`): gofmt, lint, scripts and secrets on commit; tests, lint, vuln and secrets on push. Each runs only when its kind of file changed, so the morning `git push origin main` of content is not slowed.
- **CI** (`.github/workflows/ci-harness.yml`, every pull request and push to `main`) is the authority:
  - `make lint`;
  - `make lint-scripts`;
  - `make vuln`;
  - `make secrets`;
  - on pull requests, a diff budget of 400 lines outside content, tests and lock files (label `diff-budget-override` to waive).
- **Tools are pinned and fetched by `go run pkg@version`**, like actionlint already was, so nothing is installed by hand:
  - golangci-lint v2.15.0;
  - gitleaks v8.30.1;
  - govulncheck v1.10.0;
  - lefthook v2.3.1;
  - ruff 0.17.6 through uvx or pipx.
- **Only new issues fail.** Lint, scripts and secrets report what is new since the merge base (or the previous `main` commit in CI). On 2026-12-06 the backlog was:
  - golangci-lint: 51 issues (19 gosec, 10 errcheck, 10 gocognit, 5 staticcheck, 4 unparam, 2 misspell, 1 unused);
  - ruff: 1 (F541);
  - shellcheck: 0, after four false positives were annotated or removed.
  `make lint LINT_BASE=` lists the backlog.
- **gosec G104, G115, G301, G304 and G306 are off.** A static-site builder reads and writes paths it computed itself, with ordinary file modes. With them on, gosec reported 88 findings; without them, 19 and would breed `//nolint` comments, not fixes. Every remaining suppression needs a reason (`nolintlint`).
- **misspell has no locale**, so British spelling, the house style, passes.
- **ruff gates correctness only** (F, E9, B). Style isn't gated.

## Considered options

- **Instructions only** (`CLAUDE.md`, skills): the status quo. They are advisory, and a long session or a headless run can lose them.
- **Fail on the whole backlog**: every pull request would be red until 51 unrelated issues were fixed, which invites a mass suppression.
- **pre-commit (Python) or Husky (Node)** instead of lefthook: either adds a runtime for hooks alone. lefthook is one Go binary, run like the other tools.
- **semgrep and CodeQL**: gosec, govulncheck and gitleaks cover this Go-only, database-free code; more scanners would add noise without new findings. Reconsider if server code grows beyond the subscribe function.
- **Require pull requests on `main`** (branch protection): it would block the Author's own `git push origin main` after `make release` (ADR-0012). The Bash hook stops agents instead.

## Consequences

- Agents can't edit `.claude/settings.json`, `.claude/hooks/`, `.github/workflows/`, `CODEOWNERS`, `.golangci.yml`, `.gitleaks.toml` or `lefthook.yml`; the Author makes those changes by hand. The rules and skills in `.claude/` stay editable, since they are advice.
- `.claude/` is still gitignored except for the harness. The installed skills (`skills-lock.json`) and `settings.local.json` stay local.
- Hooks are guardrails against mistakes, not a sandbox: a determined command can get around a pattern. CI is the gate that counts.
- `make vuln` failed on the day it was added: 19 advisories on called paths, in `golang.org/x/net` v0.59.0 (fixed in v0.62.0) and the Go 1.26.4 standard library (`net/http`, `crypto/tls`, `crypto/x509`, `encoding/asn1`, `encoding/xml`, `net/url`, `net/textproto`; all fixed by 1.26.11). The next change raised `go.mod` to Go 1.26.11 and x/net v0.62.0.
- Each clone runs `make hooks-install` once (`docs/author-runbook.md`).

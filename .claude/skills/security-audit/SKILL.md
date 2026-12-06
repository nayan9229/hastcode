---
name: security-audit
description: Threat-model and check a change that touches the subscribe function, secrets or environment variables, fetched data (Fact Packs, Intake, GitHub API), HTML output, shell scripts or CI workflows. Use before review of any such change.
---

# Security audit

Run the scanners, then work through the checklist for each surface the change touches. Report each finding as: file:line, risk, fix.

```sh
make secrets                                               # gitleaks: commits since the merge base, plus uncommitted changes
make vuln                                                  # govulncheck: known vulnerabilities on called code paths
make lint                                                  # includes gosec
.claude/skills/security-audit/scripts/validate-env.sh      # .env.example parity, names only
```

## Checklist (OWASP-style, for this site)

**Subscribe function** (`subscribe/`, `api/`):
- request body size bounded;
- method checked;
- email validated before forwarding;
- the Buttondown key never reaches the client, a log or an error message;
- redirects only to our own paths;
- the upstream call has a timeout;
- an upstream error does not echo upstream text to the reader.

**Secrets:**
- read only from the environment;
- none in fixtures, test output, `$GITHUB_STEP_SUMMARY` or logs;
- every new name is in `.env.example`;
- CI secrets passed through `env:`, never interpolated into `run:`.

**Untrusted input** (Fact Packs, READMEs, feeds, Lead titles, GitHub responses):
- escaped by templ on output; no `templ.Raw` on it;
- never used as a path without `filepath.Clean` and a check that it stays under its root;
- never passed to a shell;
- HTTP responses size-limited and given a timeout.

**HTML and headers:**
- no inline script from data;
- `_headers` CSP and security headers unchanged unless the change is about them, with a test.

**Shell:**
- every expansion quoted;
- `set -euo pipefail`;
- `eval` only on values we quoted ourselves;
- no `curl | sh`.

**Workflows:**
- least `permissions:`, per job;
- no `pull_request_target` with a checkout of the PR head;
- third-party actions pinned;
- deploy jobs still gated by `scripts/publish-gate.sh`.

**Dependencies:** any new module or package was approved by the Author and passes `make vuln`.

Stop and ask the Author before changing anything in the harness (`.claude/settings.json`, `.claude/hooks/`, `.github/workflows/`, `.golangci.yml`, `.gitleaks.toml`, `lefthook.yml`). The hooks refuse agent edits there.

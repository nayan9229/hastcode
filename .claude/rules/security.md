---
paths:
  - "**/*.go"
  - "**/*.templ"
  - "scripts/**"
  - "api/**"
  - "subscribe/**"
  - ".github/**"
---

# Security

The hooks block the worst cases. They refuse secret files, credentials in text, `rm -rf`, `curl | sh`, package installs and harness edits. These rules cover the rest.

- **Secrets** come from the environment only: `.env` loaded by the Makefile's `LOAD_ENV`, or CI secrets. Never log, print, echo into a step summary, or write a secret to a file or test fixture. A new variable gets its name added to `.env.example`, and `security-audit/scripts/validate-env.sh` checks parity.
- **The only server code** is the subscribe function (`subscribe/`, `api/subscribe.go`). It takes untrusted form input:
  - bound the body size;
  - validate the address before forwarding;
  - never reflect input into HTML or a redirect target;
  - keep the Buttondown key server-side.
- **HTML output goes through templ**, which escapes by default. `templ.Raw`, `template.HTML` or any unescaped string needs a comment saying why the value is trusted: it is our own rendered Markdown, never Lead or Fact Pack text.
- **Fetched data is untrusted.** Fact Packs, READMEs, Intake feeds and GitHub API responses must never be executed, never `eval`'d into a shell, and never used as file paths without cleaning.
- **Shell**: quote every expansion. `eval` only on output we produced ourselves, the way `scripts/daily.sh` evals `shlex.quote`d values.
- **Workflows**: `permissions: contents: read` unless a job needs more, scoped to that job. Pass `${{ }}` values through `env:`, never inline in `run:`. Pin third-party actions to a major tag.
- **Dependencies**: no new module or npm package without the Author's approval. `make vuln` must stay clean for code paths we call.
- **Publishing** belongs to the Author. That covers tags, `make release`, `scripts/publish.sh` and pushing `main` (ADR-0004, ADR-0012).

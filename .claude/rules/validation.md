---
paths:
  - "**/*.go"
  - "**/*.yaml"
  - "content/**"
  - ".env.example"
---

# Validation and contracts

This site has no database and no public API. Its contracts are the content files, the YAML config and the build output.

- **Front matter is a contract.** Fields are checked by the builder's `step_validate_*` steps (`internal/content` parses them). A new field gets parsing, a validation step that fails with a named rule, the kind's template under `docs/editorial/` and a test. Don't loosen a check to make content pass; fix the content or record the decision in an ADR.
- **`draft:`, `verified:` and `reviewer:`** belong to the Author's release step (ADR-0007, ADR-0012). The edit hook refuses an agent removing `draft: true` or writing `verified:`.
- **`site.yaml`, `sources.yaml` and front matter** are decoded strictly (`KnownFields(true)` in `builder/config.go`, `internal/intake/watchlist.go`, `internal/content/frontmatter.go`): an unknown key is an error. A new key needs its struct field and a comment in the YAML file.
- **Build output is a contract** with Cloudflare and Vercel: routes, `_headers`, `_redirects`, `config.json`, `wrangler.json`, sitemaps and feeds. `internal/deploy` and the route tests pin it; change it only with a test showing the new output.
- **Input at the edges** is validated where it enters: CLI flags in `cmd/*` (a usage error exits 2), the subscribe form in `subscribe/`, and HTTP responses in `internal/github` and `internal/intake`. Inner code trusts validated values and does not re-check.
- **Environment parity:** every variable the code reads is named in `.env.example` (`security-audit/scripts/validate-env.sh`). A missing required variable fails at start with its name, not halfway through.
- **Schema changes to JSON-LD** (`internal/schema`) keep Google's required properties. The tests check them.

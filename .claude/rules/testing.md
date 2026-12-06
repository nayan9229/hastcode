---
paths:
  - "**/*.go"
  - "**/*.templ"
  - "scripts/**"
---

# Testing

- **Test first.** Write the failing test, watch it fail for the right reason, then make it pass (the `tdd` skill has the loop). A bug fix starts with a test that reproduces it.
- **Where tests go:**
  - Build rules and rendered output: `builder/*_test.go`, building a small site with `internal/buildtest` (fixtures, `buildtest.Page` to query HTML).
  - Pure logic: beside the package (`internal/<pkg>/*_test.go`).
  - Scripts: Go tests under `scripts/daily/` and `scripts/websub/`.
- **Name tests after the rule**, in the glossary's words: `TestRelease_HoldsTheSecondBriefOfADay`, not `TestRelease2`.
- **Docs are tested.** `scripts/daily/runbook_test.go` checks that every `make` target, `go run` flag and `scripts/` file named in `docs/author-runbook.md` exists. Rename a target and you update the runbook in the same change.
- **Commands:**
  - `make test` runs everything. It takes minutes; the builder package runs hundreds of full builds under `-timeout 20m`.
  - `go test ./internal/<pkg>/` runs one package. The Stop hook runs only the changed packages.
  - Set `CGO_ENABLED=0 GOFLAGS=-tags=nodynamic` when you call `go` directly; the Makefile sets them. Run `make generate` first if `*_templ.go` is missing.
- **No network in tests.** Fake HTTP with `httptest`. Fact Packs and Leads come from fixtures, never from GitHub.
- **No coverage gate.** Instead, every new rule, branch or bug fix has a test that fails without it.

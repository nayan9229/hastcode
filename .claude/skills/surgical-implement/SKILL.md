---
name: surgical-implement
description: Implement an agreed spec in this repo on its own branch, test-first, with the smallest diff that does the job. Use after spec-review and arch-check, for any Go, templ, script or config change.
---

# Surgical implement

The loop is the `tdd` skill's red → green. This skill adds the repo's guardrails around it.

1. **Branch.** Never work on `main`; the Bash hook refuses commits there.
   ```sh
   git switch -c <type>/<short-name>   # feat/, fix/, chore/, docs/
   ```
   If the tree is dirty with someone else's work, stop and ask.
2. **Red.** Write the failing test first, where `.claude/rules/testing.md` says it goes. Run only its package:
   ```sh
   CGO_ENABLED=0 GOFLAGS=-tags=nodynamic go test ./builder/ -run TestName
   ```
   It must fail for the reason the spec gives.
3. **Green.** Write the least code that passes, at the extension point `arch-check` named. Don't refactor neighbours, rename things or reformat untouched code in the same change.
4. **Repeat** for each behaviour in the spec. Then tidy what you wrote only: names, early returns, the *why* comments (`.claude/rules/readability-and-hygiene.md`).
5. **Docs in the same change.**
   - A new or renamed `make` target or flag also changes `docs/author-runbook.md`, which `scripts/daily/runbook_test.go` checks.
   - A new rule or decision gets an ADR: copy `docs/adr/0000-template.md`.
   - A new environment variable goes in `.env.example`.
6. **Verify.**
   ```sh
   make lint
   make test
   ```
   The Stop hook already runs lint and the tests of the changed packages. `make test` is the full run.
7. **Commit** on the branch, in the repo's style: a short imperative sentence, no prefix, for example "Hold the second Brief of a day". Don't push `main`, tag, merge or run `make release`; the hooks refuse those. Hand over with `pr-audit`.

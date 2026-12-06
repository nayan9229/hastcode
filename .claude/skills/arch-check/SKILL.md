---
name: arch-check
description: Check a planned or finished code change against this repo's layers, extension points and diff budget. Use after a spec is agreed and before implementing, and again before asking for review.
---

# Architecture check

## Before implementing

1. Name the extension point the change uses (`.claude/rules/architecture.md`):
   - a new `step_*` file;
   - a new templ view;
   - a new `internal/<pkg>` function;
   - a new `cmd` flag.
   If the plan edits a working step or package instead, write one sentence saying why an extension can't do it.
2. List the packages that will change and the imports each gains. Check them against the layers in ADR-0018:
   - leaf packages import nothing internal;
   - `content`, `views`, `release`, `deploy`, `factpack` and `subscribe` never import `builder`;
   - nothing imports `cmd/`.
   A new exception needs an ADR first.
3. Estimate the blast radius: files touched, tests affected, and output that changes (routes, feeds, sitemaps, `_headers`). Changed output needs a test that pins the new output.

## After implementing

```sh
.claude/skills/arch-check/scripts/diff-budget.sh   # lines changed since the merge base, by area
make lint                                          # depguard layers, complexity, new issues only
```

- The diff budget is 400 counted lines. Content, tests and lock files are not counted. CI fails a pull request over budget unless it has the `diff-budget-override` label. If you are over, split the change; if it can't be split, the pull request says why.
- A `make lint` depguard error means an import crosses a layer. Move code down; never add a `//nolint:depguard`.

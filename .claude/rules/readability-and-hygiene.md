---
paths:
  - "**/*.go"
  - "**/*.templ"
  - "scripts/**"
---

# Readability and hygiene

Targets for new and changed code. Existing files are not rewritten to meet them; leave what you touch cleaner than you found it.

- **Functions** do one thing, about 40 lines at most. Nest at most 3 levels; return early instead of nesting `else`. gocognit fails above 30.
- **Files** hold one cohesive concern, about 300 lines at most. The builder's one-file-per-step layout is the model.
- **Names** use `GLOSSARY.md`'s domain words: Piece, Lead, Explainer, Fact Pack, Publication Day, Gap Day. No cryptic abbreviations. No `utils`, `helpers` or `common` packages or files: name the thing by what it does.
- **Comments** say *why*: the constraint, the ADR, the trap. They never narrate what the next line does. Doc comments on exported identifiers start with the name.
- **Errors** wrap with context (`fmt.Errorf("load %s: %w", path, err)`). Build-rule failures name the rule, the file and the fix.
- **Zero leftovers:** no dead code, unused parameters, commented-out blocks, debug prints, `TODO` without an owner, or stray files. `unused`, `unparam` and the edit hook (scratch files) enforce part of this.
- **Lint suppressions** need a reason: `//nolint:gosec // path comes from the content walk, not user input`. `nolintlint` rejects a bare `//nolint`. For shell, use `# shellcheck disable=SCxxxx # reason`.
- **Formatting is automatic:** gofmt and templ fmt run after every edit, and lefthook and CI check them.

---
name: pr-audit
description: Final self-review of a branch in this repo before asking the Author to open or merge a pull request. Use when implementation is done and checks pass. Complements the code-review skill; does not replace the Author's review.
---

# PR audit

Review the whole branch against its base, as a reviewer would. Fix what fails, then report.

```sh
git diff --stat $(git merge-base origin/main HEAD)
.claude/skills/arch-check/scripts/diff-budget.sh
make lint
make lint-scripts
make secrets
make test
```

## Checklist

**Spec**
- Every behaviour in `.scratch/<feature>/spec.md` has a test.
- Nothing outside the spec slipped in.

**ADRs**
- No ADR is contradicted.
- An amended or new decision has an ADR (`docs/adr/0000-template.md`), linked from the code comment that depends on it.

**Minimal diff**
- Within the diff budget, or the reason it can't be is written down.
- No drive-by renames or reformatting.

**Readability** (`.claude/rules/readability-and-hygiene.md`)
- Glossary names.
- Short functions, early returns.
- *Why* comments only.
- No dead code, debug prints, or bare `//nolint`.

**Security** (`security-audit`): run it if the diff touches subscribe, secrets, fetched data, HTML output, scripts or workflows.

**Validation** (`.claude/rules/validation.md`)
- Front matter, YAML and build-output contracts are kept or tested.
- `.env.example` is in parity.

**Docs**
- The runbook covers new or renamed commands.
- The README covers new behaviour.
- `GLOSSARY.md` covers new terms.

**Author-only**
- No `draft: true` removed.
- No `verified:` set.
- No tag.
- No push to `main`.

## Hand-over

Tell the Author:
1. the branch name and the last commit;
2. the check results, pass or fail, with the output of any failure;
3. a pull request body following `.github/pull_request_template.md`.

Then ask them to review, open the pull request and merge. Never merge it yourself.

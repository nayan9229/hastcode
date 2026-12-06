---
name: spec-review
description: Turn a code or build change request in this repo into a short, confirmed implementation spec before any code is written. Use at the start of any feature, rule, or refactor touching Go, templ, scripts, or CI. Not for writing Pieces (use the editorial templates and guides).
---

# Spec review

Goal: a spec the Author has confirmed, written before code. This skill adds this repo's checks to the general `to-spec` / `grill-with-docs` flow.

1. **Read first:**
   - `GLOSSARY.md`;
   - every ADR in `docs/adr/` whose title touches the area;
   - the README section for the feature;
   - existing tickets under `.scratch/<feature>/`.
2. **Check against the ADRs.** If the request contradicts one, say so by number and ask whether to amend it. Never silently override. Common ones:
   - ADR-0004 publish by tag;
   - ADR-0007 the Author verifies;
   - ADR-0010 and ADR-0016 the daily cap;
   - ADR-0014 no AI note.
3. **Ask, don't guess.** List every assumption you are less than sure of as a numbered question, each with your recommended default. Wait for the answers.
4. **Write the spec** to `.scratch/<feature>/spec.md` (`docs/agents/issue-tracker.md`). Keep it under one screen:
   - Problem, in glossary words.
   - Behaviour: the rules, each one a testable sentence.
   - Where it goes: which step file, package or script, following `.claude/rules/architecture.md`. Name the extension point; prefer a new `step_*` file over editing a working one.
   - Tests that will prove it: test names.
   - Out of scope.
   - ADR impact: none, amends ADR-NNNN, or new ADR needed.
5. Hand over to `arch-check` and then `surgical-implement`.

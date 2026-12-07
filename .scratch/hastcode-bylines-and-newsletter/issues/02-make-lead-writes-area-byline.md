# 02: `make lead` writes the area's byline

**What to build:** Every skeleton `make lead` (and so `make daily`) writes carries its area's House Byline in `author`, so the Author never picks one by hand. The area → byline mapping is one piece of configuration that both the builder and Intake read: Vertical slug → byline slug for the six Verticals, one byline for Briefs, and one for Repo Profiles. A Repo Profile takes the Repo Profiles byline whatever its Vertical. Bulletins are not mapped; they stay credited to the Publisher (ADR-0015). The kind templates keep a placeholder in `author` that the skeleton writer replaces, rather than `mira-vance`. Where the mapping lives (`site.yaml` or a small shared internal package) is the implementer's call, within the layer rules (ADR-0018, depguard).

Spec: `.scratch/hastcode-bylines-and-newsletter/spec.md` (user stories 20, 21, 26, 27; Implementation Decisions "Area → byline mapping", "`make lead`").

**Blocked by:** 01 (the byline Author files must exist for a skeleton to build).

**Status:** resolved

- [x] The mapping covers all six Verticals, Briefs and Repo Profiles, and is defined once
- [x] A Concept, Case Study or Comparison picked in each Vertical gets that Vertical's byline in its skeleton (Intake seam pick tests)
- [x] A Brief's skeleton gets the Briefs byline
- [x] A Repo Profile's skeleton gets the Repo Profiles byline, whatever its Vertical
- [x] The kind templates carry a placeholder, not `mira-vance`, and the skeleton writer replaces it
- [x] A skeleton `make lead` writes still builds as a draft (pick build test)
- [x] The Intake User-Agent is unchanged (out of scope)
- [x] `make test` and `make lint` pass

## Comments

- 2026-12-07: merged into `feat/bylines-and-newsletter` at a710298; code-review fixes merged at a341cd3. `make test`, `make lint` and `make build` pass.

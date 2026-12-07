# 05: About's "Who writes HastCode", and "editorial team" removed

**What to build:** About says plainly, in one place, who writes HastCode. The existing owner section becomes "Who writes HastCode". It names the Author, with their links, as the one person who writes, verifies and edits. It then lists every House Byline (Mira Vance and the eight) linked to its profile, with one sentence saying they are house names, not real individuals. While `owner_name` is blank, the section shows only the byline list and the disclosure, and makes no claim about a named person. No page says "editorial team" any more: About ("Editorial team and independence"), the Editorial Policy, Contact and Mira Vance's profile are reworded to describe one person accurately. The README's author and owner sections describe the new arrangement.

Spec: `.scratch/hastcode-bylines-and-newsletter/spec.md` (user stories 5, 6, 7; Implementation Decisions "About"). Contact is included because it uses the same phrase.

**Blocked by:** 01 (the nine bylines to list), 04 (the owner links shown beside the name).

**Status:** resolved

- [x] With `owner_name` set, About's "Who writes HastCode" names the Author with their configured links and lists all nine House Bylines, each linked to its profile, with the disclosure sentence (Build seam)
- [x] With `owner_name` blank, the section lists the nine bylines and the disclosure and names no person
- [x] No built page contains "editorial team" (case-insensitive)
- [x] The Editorial Policy describes one person verifying every Piece
- [x] README's author and owner sections match
- [x] `make build` on real content passes; `make test` and `make lint` pass

## Comments

- 2026-12-07: merged into `feat/bylines-and-newsletter` at cf88c12; code-review fixes merged at a341cd3. `make test`, `make lint` and `make build` pass.

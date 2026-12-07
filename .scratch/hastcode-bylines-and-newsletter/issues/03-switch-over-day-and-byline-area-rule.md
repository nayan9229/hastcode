# 03: Switch-over day, the `byline-area` rule, and moving waiting drafts

**What to build:** From one stated switch-over day, every Explainer and Brief carries its area's House Byline, and the build holds that line. One dated setting states the day. A new validation rule, `byline-area`, fails an Explainer or Brief whose Publication Day is on or after it and whose `author` is not its area's byline (from ticket 02's mapping), naming the file, the byline it carries and the byline it should carry. Pieces before the day are not checked, so live Pieces keep Mira Vance. Mira Vance's profile gains one line saying it covers Pieces published before that day, reading the date from the same setting. Drafts waiting at merge time are moved to their area's byline in the same change, editing `author:` only; `draft:`, `verified:` and Publication Days are never touched.

Spec: `.scratch/hastcode-bylines-and-newsletter/spec.md` (user stories 8, 22, 23, 24, 25; Implementation Decisions "Switch-over day", "Drafts waiting").

**Blocked by:** 02 (the mapping).

**Merge last:** drafts on `main` change every morning (`make daily`), so rebase onto the current tip and redo the draft moves just before review.

**Status:** resolved

- [x] The switch-over day is stated once and read by both the rule and Mira Vance's profile line
- [x] A Piece on or after the day with the wrong byline fails `byline-area`, and the message names the file, its byline and the expected byline (Build seam)
- [x] A Piece before the day with any valid byline passes
- [x] A Repo Profile on or after the day must carry the Repo Profiles byline; a Bulletin is never checked
- [x] Mira Vance's profile shows the switch-over line with the configured date
- [x] Every waiting draft is moved to its area's byline; the diff of those files touches `author:` only
- [x] `make build` on real content passes after the moves; `make test` and `make lint` pass

## Comments

- 2026-12-07: merged into `feat/bylines-and-newsletter` at 5c47dfa; code-review fixes merged at a341cd3. `make test`, `make lint` and `make build` pass.

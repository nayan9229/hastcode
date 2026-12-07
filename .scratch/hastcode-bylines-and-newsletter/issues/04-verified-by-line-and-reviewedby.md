# 04: "Verified by" line and `reviewedBy`

**What to build:** A Reader sees which real person checked a Piece, and a search engine connects the Piece to them. `site.yaml` gains the Author's public profile links beside `owner_name`: absolute https URLs, strictly decoded, explained in a comment, left empty. When `owner_name` is set, every Explainer, Brief and Bulletin with `verified:` shows "Verified by <owner_name> on <verified date>" near its dates, with the name linking to About's owner section. Its JSON-LD gains `reviewedBy`: a Person with `name` and `sameAs` set to the configured links. The Markdown twin carries the same line. With `owner_name` blank, or without `verified:`, there is no line and no `reviewedBy`. House Bylines stay Organizations, and Bulletins stay credited to the Publisher. The runbook's owner section says where the name and links go and what they switch on.

Spec: `.scratch/hastcode-bylines-and-newsletter/spec.md` (user stories 1, 2, 10, 16, 18, 19, 29, 31; Implementation Decisions "Verifier"). Only the Author fills in `owner_name` and the links; never set them in a commit.

**Blocked by:** None (can start immediately).

**Status:** resolved

- [x] `site.yaml` accepts the owner links; a non-https or relative URL, or an unknown key, fails the build
- [x] With `owner_name` and `verified:` both set, an Explainer, a Brief and a Bulletin each show "Verified by <name> on <date>", linking to About's owner section (Build seam)
- [x] Their JSON-LD has `reviewedBy` as a Person with the name and the configured `sameAs` links
- [x] With `owner_name` blank, no page shows the line or `reviewedBy`
- [x] A Piece without `verified:` shows neither, even with `owner_name` set
- [x] The Markdown twin of a verified Piece carries the same line
- [x] The runbook's owner section explains the name and links in plain, copy-paste steps
- [x] `site.yaml` in the commit still has `owner_name: ""` and empty links; `make test` and `make lint` pass

## Comments

- 2026-12-07: merged into `feat/bylines-and-newsletter` at 6f1326a; code-review fixes merged at a341cd3. `make test`, `make lint` and `make build` pass.

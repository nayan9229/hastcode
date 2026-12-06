---
status: accepted
date: 2026-12-06
---

# Package layers: dependencies point down, and depguard enforces it

The import graph on 2026-12-06 already had a clear direction, but nothing kept it: an agent adding an import could make `content` depend on `builder` and nobody would notice until a cycle. The Author decided to record the layers as they are and enforce them with depguard in `make lint` (`.golangci.yml`, ADR-0017):

- **Entry points**: `cmd/*` and `api/`. Thin `main` packages that parse flags and call down. Nothing imports `cmd/` (rule `no-cmd`).
- **Pipeline**: `builder`, the static-site build. Its steps are one `step_*.go` file each and register themselves from `init()`, so new behaviour is a new file.
- **Domain and adapters**:
  - `internal/content` (Pieces, front matter);
  - `internal/views` (templ);
  - `internal/release`, `internal/factpack`, `internal/deploy`;
  - `subscribe`, the newsletter function.
  They never import `builder` (rule `no-builder`).
- **Leaf packages**: `internal/cloudflare`, `crawlcheck`, `github`, `images`, `imagestore`, `markdown`, `mermaid`, `pagefind`, `schema` and `vercel`. They import nothing from this module (rule `leaf`). Test files are exempt, so they can use `internal/buildtest`.
- **Known exceptions, kept as they are:** `internal/intake` imports `builder` for `LoadConfig` and the `Vertical` type (site.yaml), and `internal/buildflags` and `internal/buildtest` import `builder` because they exist to configure and drive it. A new exception needs its own ADR.

## Considered options

- **Move `intake`, `buildflags` and `buildtest` out of `internal/`, or `builder` into it**: tidier, but a large move with no behaviour change. It isn't worth the diff now.
- **A custom import test** instead of depguard: one more thing to maintain; depguard reports the rule name and the fix in the lint output agents already read.

## Consequences

- `make lint` fails, with the layer's reason, on any import that crosses a rule; no `//nolint:depguard` is accepted.
- A new package must be placed in a layer: add it to the right rule in `.golangci.yml` (the Author edits that file, ADR-0017) and to this list.

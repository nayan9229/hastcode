# 01: Eight House Byline profiles, and a house name can't look like a person

**What to build:** The eight House Bylines from ADR-0019 exist as disclosed profiles: Idris Calloway (Distributed Systems), Noor Halvorsen (Databases & Storage), Callum Rook (APIs & Networking), Kofi Lindqvist (Infrastructure & Cloud), Priya Castellan (AI/ML Systems), Lennart Ise (Languages & Runtimes), Selin Ardent (Briefs), Elio Brandt (Repo Profiles). Each is an organization-kind Author whose profile names its area and carries the same "About this byline" disclosure as Mira Vance's, linking the Editorial Policy and About. A Reader opening any of them learns it is a house name, not a real individual. The build refuses any organization-kind Author that has a photo or `same_as` links, so a house name can never be made to look like a person. The house-byline voice guide gains one line saying it applies to every House Byline and that bylines differ only by area.

Spec: `.scratch/hastcode-bylines-and-newsletter/spec.md` (user stories 3, 9, 15, 17, 28, 30). Decisions: ADR-0019, GLOSSARY.md (House Byline).

**Blocked by:** None (can start immediately).

**Status:** resolved

- [x] Each of the eight byline profile pages is built, says it is a house byline and not a real individual, and links the Editorial Policy and About
- [x] Each profile's JSON-LD names it as an Organization; no Person appears
- [x] Each profile has no photo, no credentials or job history, and no personal links
- [x] Each profile is in `sitemap.xml`
- [x] A profile with no Pieces credited to it yet still builds (no empty-listing failure), and lists its Pieces once it has some
- [x] A new build rule fails an organization-kind Author file with a photo or with `same_as` entries, naming the file; tested at the Build seam
- [x] The voice guide carries the one line about applying to every House Byline
- [x] `make build` on real content passes; `make test` and `make lint` pass

## Comments

- 2026-12-07: merged into `feat/bylines-and-newsletter` at 24a3265; code-review fixes merged at a341cd3. `make test`, `make lint` and `make build` pass.

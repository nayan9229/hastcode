# 03: Tracer: one draft Bulletin, end to end

**What to build:** The first slice of the new kind (GLOSSARY "Bulletin", ADR-0015). A Bulletin in its own content folder builds and renders in a Preview as a full page: title, the three sections (What changed / Who is affected and what to do / Why it matters), its date and time shown in India time, credit to HastCode as the Publisher (no byline), NewsArticle structured data whose author and publisher are the HastCode Organization with the About page as the author URL, breadcrumbs, a hero card when it has no hero (like a Brief), and a Markdown twin. Frontmatter: `title`, `description`, `tags` (one names its beat), `published`, `source_url`, optional `explainers`, `draft`, `verified`, optional `hero`/`hero_alt`; no `author`, `vertical`, `kind` or `reviewed`. A new `site.yaml` setting, `bulletins_enabled`, defaults to false: while false, a Production build fails on any non-draft Bulletin (rule named in the README), and nothing links to Bulletins from the menu. A Preview renders draft Bulletins either way. A Bulletin template and writing guide join the editorial docs. Spec: `../spec.md` (stories 1–8, 14, 17, 19–20, 28, 34; "Content model", "Credit", "The switch", "Pages").

**Blocked by:** None (can start immediately)

**Status:** resolved

- [x] Build-seam test: a draft Bulletin renders in a Preview with the three sections, the India-time date and time, "HastCode" as credit, NewsArticle JSON-LD with the HastCode Organization as author and publisher, breadcrumbs, a hero card and a Markdown twin
- [x] Build-seam test: with `bulletins_enabled` false, a Production build fails on a non-draft Bulletin and passes with a draft one; no page links to a Bulletin
- [x] Build-seam test: with `bulletins_enabled` true, a verified non-draft Bulletin renders in Production
- [x] A Bulletin is a Piece for site-wide rules: unique slugs, internal links, the verified gate and the AI-note rule apply (one test each, or one combined)
- [x] Bulletin template and writing guide in the editorial docs (sections, one first-party document, "Reader must act" vs a Brief's architecture lesson, beats, exclusions: deals, layoffs, funding, earnings, gadgets); the filled template builds clean
- [x] No page says "News"; the template and guide do not either
- [x] README: the kind, its frontmatter, the switch and the new steps; a production build over today's `content/` passes with the switch off
- [x] `make test` passes

## Comments

**2026-11-24, resolved.** Merged as `e7e927b` ("Merge 03: Tracer: one draft Bulletin, end to end"); the work is `013921d` and `57d0bf1` (the India-time display through `content.India`). Review fixes: `9dde77c` (`bulletins-off` picks error or warning through `s.errorInProduction()`), `aa7d671` (unique slugs, the verified gate, the AI-note rule and link sources loop once over every Piece, Bulletins included), `90c5110` (the no-"News" template and guide check and the site.yaml switch check moved to `scripts/daily/docs_test.go`; the switch check no longer asserts the committed value). Checked at `66f6118`: the `TestBulletin_*`, `TestBulletinsSwitch*`, `TestBulletinJSONLD_*`, `TestBulletins_NoPageSaysNews` and `TestKindTemplates_*` builder tests pass, and `TestBulletinTemplateAndGuideNeverSayNews`; a production build over today's `content/` with the switch off passes (warnings only, `owner-name` among them) and writes nothing under `/bulletins/`. On "no page says News": no label, heading, menu, feed or Bulletin page says it. In that production build the word appears only in five live Explainers' own prose or Source titles ("The good news is", "EPFL News", "PostgreSQL news") and inside three link URLs; this ticket did not touch those Pieces. Left over, the Author's call: CLAUDE.md's "Writing a Case Study, Concept, Comparison or Brief" section does not name the Bulletin template and guide (agents do not edit CLAUDE.md).

# 03: Tracer: one draft Bulletin, end to end

**What to build:** The first slice of the new kind (GLOSSARY "Bulletin", ADR-0015). A Bulletin in its own content folder builds and renders in a Preview as a full page: title, the three sections (What changed / Who is affected and what to do / Why it matters), its date and time shown in India time, credit to HastCode as the Publisher (no byline), NewsArticle structured data whose author and publisher are the HastCode Organization with the About page as the author URL, breadcrumbs, a hero card when it has no hero (like a Brief), and a Markdown twin. Frontmatter: `title`, `description`, `tags` (one names its beat), `published`, `source_url`, optional `explainers`, `draft`, `verified`, optional `hero`/`hero_alt`; no `author`, `vertical`, `kind` or `reviewed`. A new `site.yaml` setting, `bulletins_enabled`, defaults to false: while false, a Production build fails on any non-draft Bulletin (rule named in the README), and nothing links to Bulletins from the menu. A Preview renders draft Bulletins either way. A Bulletin template and writing guide join the editorial docs. Spec: `../spec.md` (stories 1–8, 14, 17, 19–20, 28, 34; "Content model", "Credit", "The switch", "Pages").

**Blocked by:** None (can start immediately)

**Status:** ready-for-agent

- [ ] Build-seam test: a draft Bulletin renders in a Preview with the three sections, the India-time date and time, "HastCode" as credit, NewsArticle JSON-LD with the HastCode Organization as author and publisher, breadcrumbs, a hero card and a Markdown twin
- [ ] Build-seam test: with `bulletins_enabled` false, a Production build fails on a non-draft Bulletin and passes with a draft one; no page links to a Bulletin
- [ ] Build-seam test: with `bulletins_enabled` true, a verified non-draft Bulletin renders in Production
- [ ] A Bulletin is a Piece for site-wide rules: unique slugs, internal links, the verified gate and the AI-note rule apply (one test each, or one combined)
- [ ] Bulletin template and writing guide in the editorial docs (sections, one first-party document, "Reader must act" vs a Brief's architecture lesson, beats, exclusions: deals, layoffs, funding, earnings, gadgets); the filled template builds clean
- [ ] No page says "News"; the template and guide do not either
- [ ] README: the kind, its frontmatter, the switch and the new steps; a production build over today's `content/` passes with the switch off
- [ ] `make test` passes

# 11: Owner on About; policy pages

**What to build:** Readers can see who is behind HastCode (ADR-0015; settles writing-craft ticket 06(b)). A new `site.yaml` value, `owner_name`, holds the owner's name: the AdSense account holder, which the Author supplies. The About page gains a short "Who is behind HastCode" section that names the owner and says one editor verifies every claim against its Source before release. Mira Vance's author page and the Editorial Policy link to that section. The Editorial Policy gains a Bulletins paragraph: what a Bulletin is, that it rests on one first-party document, and that it is credited to HastCode. A Production build fails when `owner_name` is blank **only while `bulletins_enabled` is on**; while the switch is off a blank name only warns and the section is omitted, so daily releases are never blocked. No page claims the work is human-only or says "News" (ADR-0014's honesty guard). Spec: `../spec.md` (stories 9, 51–54; "Owner on About").

**Blocked by:** 03 (Tracer: one draft Bulletin, end to end)

**Status:** ready-for-agent

- [ ] Build-seam tests: with a name set, About shows the section with the name and the verification sentence, and Mira's page and the Editorial Policy link to it; blank name + switch off → warning and no section; blank name + switch on → Production build fails with a plain rule
- [ ] The Editorial Policy's Bulletins paragraph is present; the AI-note rule passes on every changed page; no page says "News"
- [ ] `site.yaml` carries `owner_name` blank with a comment telling the Author what to put there
- [ ] Writing-craft ticket 06 gets a Comments note pointing here for part (b)
- [ ] README (`site.yaml` row) and the runbook mention `owner_name`
- [ ] `make test` passes

# 04: Bulletin build checks

**What to build:** The build enforces the Bulletin's shape as errors, in the style of the Brief rules, so a Bulletin that breaks it never ships: at most 250 words of prose; exactly three H2 sections in order (What changed / Who is affected and what to do / Why it matters); exactly one first-party `source_url`; the Lead's date (carried in frontmatter) at most 72 hours before `published`; exactly one beat tag from the fixed list (security; cloud and developer tools; OS, browsers and runtimes; AI platforms; standards and regulation); no `author`, `vertical` or `kind`; Explainer links, when present, resolve to live Explainers. The prose warnings run on Bulletins. Spec: `../spec.md` (stories 21–27; "Beats", "Build gates").

**Blocked by:** 03 (Tracer: one draft Bulletin, end to end)

**Status:** ready-for-agent

- [ ] Build-seam tests, each rule both ways: 250 vs 251 words; missing, extra or out-of-order sections; zero or two `source_url`s; Lead date 72 h vs 73 h before `published`; missing, unknown or two beat tags; `author`/`vertical`/`kind` present; a broken and a working Explainer link
- [ ] Each rule's name and message is plain and points at the Bulletin guide
- [ ] The prose warnings (`sentence-length`, `banned-word`, `question-heading`) run on Bulletins and stay warnings
- [ ] The filled Bulletin template still builds clean
- [ ] README rule list and the Bulletin guide's "What the build checks" list every new rule
- [ ] `make test` passes

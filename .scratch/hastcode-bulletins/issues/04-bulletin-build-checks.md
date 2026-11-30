# 04: Bulletin build checks

**What to build:** The build enforces the Bulletin's shape as errors, in the style of the Brief rules, so a Bulletin that breaks it never ships: at most 250 words of prose; exactly three H2 sections in order (What changed / Who is affected and what to do / Why it matters); exactly one first-party `source_url`; the Lead's date (carried in frontmatter) at most 72 hours before `published`; exactly one beat tag from the fixed list (security; cloud and developer tools; OS, browsers and runtimes; AI platforms; standards and regulation); no `author`, `vertical` or `kind`; Explainer links, when present, resolve to live Explainers. The prose warnings run on Bulletins. Spec: `../spec.md` (stories 21–27; "Beats", "Build gates").

**Blocked by:** 03 (Tracer: one draft Bulletin, end to end)

**Status:** resolved

- [x] Build-seam tests, each rule both ways: 250 vs 251 words; missing, extra or out-of-order sections; zero or two `source_url`s; Lead date 72 h vs 73 h before `published`; missing, unknown or two beat tags; `author`/`vertical`/`kind` present; a broken and a working Explainer link
- [x] Each rule's name and message is plain and points at the Bulletin guide
- [x] The prose warnings (`sentence-length`, `banned-word`, `question-heading`) run on Bulletins and stay warnings
- [x] The filled Bulletin template still builds clean
- [x] README rule list and the Bulletin guide's "What the build checks" list every new rule
- [x] `make test` passes

## Comments

**2026-11-24, resolved.** Merged as `b55ed1e` ("Merge 04: Bulletin build checks"); the work is `9c4c2cc` and `0eba900` (one beat list, `content.BulletinBeats`; the filled skeleton passes the shape rules). Review fixes: `3edce18` (the 72 hours are `content.MaxLeadAge`), `66f6118` (`bulletin-explainer-link` and `bulletin-source` share `s.checkExplainerListing` and `isAbsoluteHTTP` with the Brief rules), `aa7d671` (the prose warnings loop over every Piece), `90c5110` (the check that the guide and README list every rule moved to `scripts/daily/docs_test.go`), `07c2f47` (a guide line on the release-time expiry). Checked at `66f6118`: all 20 `TestBulletinGate_*` tests pass, each failing case asserting its rule, its message and the pointer to `docs/editorial/bulletin-writing-guide.md`; `TestProseWarnings_RunOnABulletinAndOnlyWarn` and `TestProseWarnings_QuestionH2WarnsInABulletin` pass; the filled template builds clean (`TestKindTemplates_FilledWithProseBuildCleanUnderEveryGate`); `TestBulletinGuideAndREADMEListEveryBulletinRule` passes; `make test` passes. Left over: that `source_url` is the first-party document stays the Author's check, not the build's (the guide says so).

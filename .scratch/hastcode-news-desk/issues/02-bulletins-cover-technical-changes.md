# 02: A Bulletin covers any technical change, and the two gates leave the runbook

**What to build:** A Bulletin can report what changed in a product, platform or specification even when the Reader has nothing to do (ADR-0020). The chooser picks such Leads, the drafter writes them, and both refuse the excluded subjects: funding, layoffs, earnings, acquisitions, court rulings, government policy, people stories, deals and gadgets. The rule for choosing between the two short kinds is restated everywhere it is written: a Brief when a live Explainer teaches the event's lesson, otherwise a Bulletin when the Lead is a technical change in scope. When the Reader has no action, the middle section says who is affected and who can ignore it. The runbook's "Turning Bulletins on" no longer makes a lawyer's answer or the 14 days of logged minutes a condition; the lawyer question stays there as advice, with the wording it already drafts.

**Blocked by:** 01 (the fifth beat)

**Status:** resolved

- [x] GLOSSARY "Bulletin" matches ADR-0020: the Reader need not act; "Chosen over a Brief when the Reader must act" is gone; still one first-party document, never original reporting
- [x] Bulletin writing guide and template state the scope, the exclusions and the no-action form of the middle section
- [x] Daily-script seam: the chooser's and the drafter's instructions carry the restated rule and the full exclusion list; the dry-run tests that pin the old "Reader must act" wording are updated, none deleted without a replacement
- [x] Build seam: a Bulletin whose middle section tells the Reader nothing to do still builds (if a rule required an action, it is changed with a test)
- [x] Build seam: a table in a Bulletin stays inside the page at a phone's width, the way an Explainer's table does
- [x] Runbook "Turning Bulletins on": no gate; the lawyer question kept as advice; the runbook test passes
- [x] The site configuration's comment on the Bulletins switch no longer names the two gates
- [x] The "turn Bulletins on" ticket of the Bulletins feature gets a comment pointing at ADR-0020 and at ticket 13 here; its checklist is not ticked by an agent
- [x] `make test` passes

## Comments

**2026-12-14, all criteria met (implementer).** Branch `feat/news-desk-02-technical-changes`, commits `2dfb570` (build-seam tests), `8f5ef98` (daily prompts), `f7557be` (glossary, guide, template, runbook, README, site.yaml, editorial skill, code comments), `19f0723` (the Bulletins feature's ticket 13 note), then merge `5b7eabc` with `feat/news-desk` (tickets 03 and 04; one conflict in `scripts/daily/select.md`, resolved by keeping ticket 04's `aim` and this ticket's Bulletin angle). Two more merges followed as the branch moved: `8539025` (ticket 06: the glossary, guide, template, editorial skill and `internal/content/bulletin.go` keep ticket 06's byline crediting with this ticket's scope) and `b6ddd44` (ticket 09: the runbook keeps its Reviewer entry, the template its `reviewer:` note, beside this ticket's wording).

Tests that prove each criterion:

- GLOSSARY: `scripts/daily/bulletin_scope_test.go` `TestGlossary_ABulletinNeedsNoActionAndReportsOneFirstPartyDocument`.
- Guide and template: `TestBulletinGuide_StatesTheScopeTheExclusionsAndTheNoActionForm`, `TestBulletinTemplate_StatesTheScopeTheExclusionsAndTheNoActionForm` (same file).
- Daily-script seam: `scripts/daily/daily_test.go` `TestDryRun_SwitchOffPrintsBulletinsZeroAndPicksNone` (chooser) and `TestPiece_ABulletinIsDraftedAndFactCheckedByTheBulletinGuide` (drafter, plus "who can ignore it"). Their old "Reader must act" and five-subject assertions are replaced by `requireBulletinScope`, which checks the restated rule, all nine exclusions and that "must act" is gone. None deleted.
- No action still builds: `builder/bulletin_scope_test.go` `TestBulletin_WithNothingForTheReaderToDoStillBuilds` (Production, switch on). No build rule required an action, so no rule changed.
- Table at a phone's width: `TestBulletin_ATableStaysInsideThePageAtAPhonesWidthLikeAnExplainers` (same file). It checks the table renders in the article body under the shared stylesheet's `table { display: block; max-width: 100%; overflow-x: auto }`, for an Explainer and a Bulletin. It fails when `overflow-x` is removed (checked by hand). No browser runs in tests: a look on a phone at a Preview is the Author's.
- Runbook: `TestRunbook_TurningBulletinsOnHasNoGateAndKeepsTheLawyerQuestion`, with `TestRunbook_EveryCommandItNamesExists` and `TestRunbook_BulletinsSectionGivesItsCommands`. The two "Gate" sections became "Advice: ask a lawyer about India's IT Rules" (question wording unchanged) and "Advice: look at your checking time" (`make minutes`, no longer a condition).
- site.yaml: `TestSiteYAML_TheBulletinsSwitchCommentNamesNoGate`.
- Ticket 13 of the Bulletins feature: comment added, pointing at ADR-0020 and news-desk ticket 13. Its checklist is untouched.
- `make test`: passed in full on 2026-12-14 after the last merge, `b6ddd44` (exit 0; every package ok).

Also changed, to keep one rule everywhere: README (the switch paragraph and the daily section), the runbook's section 4 and glossary lines on Phase 0, the editorial skill's Bulletin line, the daily script's header comment, and comments in `internal/content/bulletin.go`, `builder/builder.go`, `builder/step_validate_bulletins_switch.go` and `scripts/daily/docs_test.go`. The document examples dropped "filing or regulator's decision" (government policy is now excluded) for "deprecation notice, root-cause report or specification".

**Left for the Author:** the "Phase 0" heading and `make minutes` remain as a record. ADR-0020 leaves whether to keep them to the decision on Reviewers. Dated records (ADR-0015, research notes, closed tickets) keep the old wording.

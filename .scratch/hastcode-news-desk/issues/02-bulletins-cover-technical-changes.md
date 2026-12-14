# 02: A Bulletin covers any technical change, and the two gates leave the runbook

**What to build:** A Bulletin can report what changed in a product, platform or specification even when the Reader has nothing to do (ADR-0020). The chooser picks such Leads, the drafter writes them, and both refuse the excluded subjects: funding, layoffs, earnings, acquisitions, court rulings, government policy, people stories, deals and gadgets. The rule for choosing between the two short kinds is restated everywhere it is written: a Brief when a live Explainer teaches the event's lesson, otherwise a Bulletin when the Lead is a technical change in scope. When the Reader has no action, the middle section says who is affected and who can ignore it. The runbook's "Turning Bulletins on" no longer makes a lawyer's answer or the 14 days of logged minutes a condition; the lawyer question stays there as advice, with the wording it already drafts.

**Blocked by:** 01 (the fifth beat)

**Status:** ready-for-agent

- [ ] GLOSSARY "Bulletin" matches ADR-0020: the Reader need not act; "Chosen over a Brief when the Reader must act" is gone; still one first-party document, never original reporting
- [ ] Bulletin writing guide and template state the scope, the exclusions and the no-action form of the middle section
- [ ] Daily-script seam: the chooser's and the drafter's instructions carry the restated rule and the full exclusion list; the dry-run tests that pin the old "Reader must act" wording are updated, none deleted without a replacement
- [ ] Build seam: a Bulletin whose middle section tells the Reader nothing to do still builds (if a rule required an action, it is changed with a test)
- [ ] Build seam: a table in a Bulletin stays inside the page at a phone's width, the way an Explainer's table does
- [ ] Runbook "Turning Bulletins on": no gate; the lawyer question kept as advice; the runbook test passes
- [ ] The site configuration's comment on the Bulletins switch no longer names the two gates
- [ ] The "turn Bulletins on" ticket of the Bulletins feature gets a comment pointing at ADR-0020 and at ticket 13 here; its checklist is not ticked by an agent
- [ ] `make test` passes

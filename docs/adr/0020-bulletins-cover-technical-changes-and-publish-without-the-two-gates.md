---
status: accepted
date: 2026-12-14
amends: ADR-0015
---

# Bulletins cover technical changes, and publish without the two gates

ADR-0015 made the Bulletin a report of one first-party document the Reader must act on, and held every Bulletin back behind two gates: a lawyer's written answer on whether India's IT Rules 2021, Part III, apply, and 14 days of the Author's logged verification time (Phase 0). On 2026-12-14 everything for Bulletins was built and switched off (`bulletins_enabled: false`), no lawyer's answer was recorded, and `make minutes` showed the 14 days ended that day with no minutes filled in. The Author asked for the latest technology news on the site, to grow search traffic, without a legal gate in the way. In a grilling session on 2026-12-14 the Author decided:

- **A Bulletin reports what changed in a product, platform or specification**, from its first-party document. That takes in releases, launches, deprecations, root-cause reports, benchmarks and RFCs, as well as the advisories and deadlines ADR-0015 already covered. The Reader no longer has to have something to do.
- **Technical subjects only.** Never a Bulletin: funding, layoffs, earnings, acquisitions, court rulings, government policy and stories about people. ADR-0015's exclusions (deals, gadgets) stay. These are the subjects closest to the IT Rules' words "primarily of socio-political, economic or cultural nature" (Rule 2(1)(m)).
- **The fifth beat becomes "standards and protocols"** (RFCs, IETF and W3C work, language specifications), replacing "standards and regulation". The other four beats are unchanged.
- **The lawyer gate is lifted.** The Author publishes Bulletins with the IT Rules question open and accepts that risk. Asking a lawyer is still advised and stays in the runbook, with the question it already drafts, which also covers the Briefs that are live today. It no longer blocks turning Bulletins on.
- **The Phase 0 gate is dropped.** The Author plans several human reviewers instead of one verifier; who they are and how a Piece records its reviewer is a later decision.

Unchanged from ADR-0015: one first-party document per Bulletin, never another site's coverage; the document at most 72 hours old at publication; at most one Bulletin a Publication Day, outside the cap of two; one Lead becomes at most one Piece; the section is called "Bulletins" and the word "News" is not used on the site; Bulletins are credited to the Publisher until a later ADR gives them House Bylines; only the Author turns `bulletins_enabled` on, and a blank `owner_name` still fails a Production build while it is on.

This is not legal advice. Keeping Bulletins technical lowers the chance that Part III applies; it does not settle it. The Rules define "news and current affairs content" by what the content is, not by its label, the Author is in India and the site is ad-funded (`docs/research/tech-news-section.md` §4.7). If Part III applies, its duties include a Grievance Officer based in India named on the site, informing the Ministry within 30 days of starting, membership of a self-regulating body and a monthly compliance report.

## Considered options

- **Keep both gates and build behind the switch**: the safest, and what ADR-0015 chose. Rejected by the Author: it leaves the news desk off for as long as the lawyer's answer takes.
- **Move news into Briefs or a new kind to avoid the gate**: the legal question follows the content, not the kind's name, so it avoids nothing. A Brief must also link a live Explainer that teaches its lesson, which most releases and advisories do not have.
- **Lift the gate and keep "standards and regulation"**: regulators' decisions and government policy are the subjects nearest the Rules' definition.
- **Comply with Part III in advance**: a Grievance Officer, a self-regulating body and monthly reports for one person's site, before anyone has said the Rules apply.

## Consequences

- Nothing in the code, the guides or the runbook changes with this ADR; until the tickets below land they still describe ADR-0015, and the switch stays off.
- The beat list changes in `content.BulletinBeats` (`internal/content/bulletin.go`), its copy in `scripts/daily.sh`, `sources.yaml`, `scripts/daily/select.md`, the Bulletin template and writing guide, the README and their tests, in one change.
- The Bulletin-or-Brief rule has to be restated in GLOSSARY.md, the Bulletin writing guide and the `make daily` prompts: a Brief when a live Explainer teaches the event's lesson, otherwise a Bulletin when the Lead is a technical change within the scope above. The glossary's "Chosen over a Brief when the Reader must act" goes.
- Not decided here: what a Bulletin's middle section ("Who is affected and what to do") says when the Reader has nothing to do.
- `docs/author-runbook.md` ("Turning Bulletins on") and ticket 13 (`.scratch/hastcode-bulletins/issues/13-turn-bulletins-on.md`) lose both gates as conditions; the lawyer question stays as advice. `scripts/daily/runbook_test.go` checks the runbook, so they change together.
- `make minutes` and the "Minutes spent" lines in the review queue no longer gate anything. Whether they stay as a record is decided with the reviewers.
- A wider scope means more Leads qualify each day, against the same cap of one. The cap rises only by a later ADR.
- The risk accepted: if Part III is later found to apply, its duties apply to Bulletins and Briefs already published, and the Author meets them then.

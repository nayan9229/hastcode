---
status: accepted
date: 2026-11-24
amends: ADR-0010, ADR-0012
---

# Bulletins: a third kind, one a day beyond the cap, credited to the Publisher

The Author asked for a technology-news section published by five new users. The research (`docs/research/tech-news-section.md`) found that supply is plentiful but the Author's verification time is the limit, that Google and AdSense treat invented creator profiles as deception, and that a "news" section may bring HastCode under India's IT Rules 2021, Part III. In a grilling session on 2026-11-24 the Author decided:

- **A new kind, the Bulletin**: a short report of one first-party document (release, advisory, changelog, filing, regulator's decision) with what changed, who is affected and what to do. Linking an Explainer is optional. Briefs stay exactly as they are.
- **Credited to the Publisher.** Bulletins carry HastCode as their author, not a byline. Five disclosed House Bylines may come later, only by their own ADR and with "(house byline)" visible beside each name. Invented people presented as real are ruled out.
- **One Bulletin a day beyond the cap.** At most two Explainers and Briefs plus at most one Bulletin per Publication Day. A Bulletin is never drafted for a Gap Day. Before the first Bulletin is released, the Author logs verification time for 14 days (Phase 0). Two Bulletins a day only after 90 days of good numbers, by a later ADR.
- **No Bulletin goes live before a lawyer's written answer** on whether IT Rules Part III applies. Until then Bulletins stay drafts and the section is not on the live site.
- **Bulletin or Brief:** a Bulletin when the Reader must act (patch, upgrade, migrate, a deadline); a Brief when the value is an architecture lesson a live Explainer teaches. One Lead becomes at most one Piece.
- **Scope:** five beats for the same Reader (security; cloud and developer tools; OS, browsers and runtimes; AI platforms; standards and regulation). No Vertical. Deals, layoffs, funding, earnings and gadget news are out: they rarely have a first-party document a Reader must act on.
- **What Readers see:** a section called "Bulletins". The word "News" is not used on the site.
- **Who is behind it:** the About page names the owner and says one editor verifies every claim before release; Mira Vance's page and the Editorial Policy link there (settles writing-craft ticket 06(b)).

## Considered options

- **Widen Brief** (let a Brief skip its Explainer link): one kind, but it weakens the Brief's defence against "mainly summarizing" and blurs Brief's rule that it feeds an Explainer.
- **"News" as a label over today's Briefs**: no new coverage, and the label strengthens the case that HastCode is a news publisher.
- **Bulletins inside the cap of two**: every Bulletin would displace an evergreen Explainer. **Raising the cap for every kind**: the burst ADR-0012 rejected, with nothing reserving slots for Bulletins.
- **Five bylines now**: they add no expertise and no verification time, and with no AI note (ADR-0014) human-sounding names drift toward Google's example of fabricated authors.

## Consequences

- The `publish-pace` rule and `make release` count Bulletins separately from Explainers and Briefs. ADR-0012's "never a Brief" for Gap Days extends to Bulletins.
- Bulletins need the Lead freshness of a Brief: they expire, so they cannot wait in a backlog.
- A Bulletin draft is outside `make daily`'s six-drafts-a-run budget (ADR-0012), so it never displaces an Explainer draft.

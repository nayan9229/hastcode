# Spec: Bulletins — a third kind of Piece, one a day, credited to the Publisher

Status: ready-for-agent
Created: 2026-11-24
Glossary: ../../GLOSSARY.md (Bulletin, Publisher, Piece, Brief, Publication Day, Gap Day, Lead, Source, Source Watchlist, Intake, Release, House Byline, Reader)
ADRs: ../../docs/adr/0015-bulletins-one-a-day-credited-to-the-publisher.md (governs; amends 0010 and 0012), ../../docs/adr/0010-two-pieces-a-day-enforced-by-the-build.md, ../../docs/adr/0012-gap-days-backfilled-by-make-daily-released-by-make-release.md, ../../docs/adr/0007-content-intake-produces-leads-not-pieces.md (fixed rules, no AI classification), ../../docs/adr/0009-daily-drafting-is-automated-the-author-verifies.md, ../../docs/adr/0014-no-ai-note-is-published.md
Research: ../../docs/research/tech-news-section.md (sources §2, volume §3, bylines and law §4), ../../docs/research/content-source-intake.md, ../../docs/research/google-news-discover-requirements.md
Decided in: a grilling session with the Author on 2026-11-24 (17 decisions, all recommendations accepted)
Open input: the owner's name for the About page (decision Q12; the Author has not given it yet)

## Problem Statement

The Author wants a technology-news section beside the Explainers and Briefs, published under several bylines. Briefs cannot carry it: a Brief must link a live Explainer, so most "you need to act on this" stories (an exploited vulnerability, a deprecation deadline, a breaking runtime release) are rejected at intake today. Simply widening output is risky: the Author is the only verifier and already uses 68% of the two-a-day cap, Google treats scaled AI-drafted pages and invented author profiles as spam or deception, and a section labelled "news" may bring HastCode under India's IT Rules 2021, Part III. Separately, `make daily` dates drafts in UTC, so a run just after midnight in India lands drafts on the previous Publication Day and `make release` refuses them.

## Solution

Add the **Bulletin**: a short, dated report of one first-party document (a release, security advisory, changelog, filing or regulator's decision) that says what changed, who is affected and what to do. Bulletins are credited to the **Publisher** (HastCode), live in their own "Bulletins" section, and are limited to one per Publication Day on top of the existing two Explainers and Briefs. Everything is built now but stays switched off: no Bulletin goes live until a lawyer has answered in writing whether IT Rules Part III applies, and until the Author has logged 14 days of verification time (Phase 0). New intake Sources (two JSON APIs among them) feed Bulletin Leads under fixed rules. The About page names the owner and says one editor verifies every claim. Drafts are dated in India time from now on.

## User Stories

### Reading Bulletins

1. As a Reader, I want a Bulletins section listing the latest Bulletins newest first, so that I can see in one place what I may need to act on.
2. As a Reader, I want each Bulletin to state what changed in its first section, so that I can tell in seconds whether it concerns me.
3. As a Reader, I want a "Who is affected and what to do" section, so that I know whether to patch, upgrade or migrate and how.
4. As a Reader, I want a short "Why it matters" paragraph, linking an Explainer when one fits, so that I can learn the idea behind the change if I want to.
5. As a Reader, I want every claim in a Bulletin to link the first-party document it comes from, so that I can check it myself.
6. As a Reader, I want each Bulletin to show its date and time in India time, so that I know how fresh it is.
7. As a Reader, I want Bulletins to be at most 250 words, so that they respect my time.
8. As a Reader, I want Bulletins credited to HastCode, so that I am not misled about who stands behind them.
9. As a Reader, I want an About page that names the owner and says one editor verifies every claim before release, so that I know who is accountable.
10. As a Reader, I want a Bulletins feed, so that I can follow them in my feed reader.
11. As a Reader, I want Bulletins in site search, so that I can find an older one.
12. As a Reader, I want Bulletins never to cover deals, layoffs, funding, earnings or gadgets, so that the section stays about what engineers act on.
13. As a Reader, I want the main menu to link the Bulletins section only once it has live Bulletins, so that I never land on an empty page.

### Search engines and Agents

14. As the Author, I want Bulletins marked up as news articles with HastCode as author and publisher, so that Google can show them in news surfaces without false author markup.
15. As the Author, I want Bulletins in the news sitemap for their first two days, so that Google News finds them quickly.
16. As the Author, I want Bulletins in the main sitemap, IndexNow pings and the WebSub feed changes like every other Piece, so that they are discovered on Publish.
17. As the Author, I want each live Bulletin to get a Markdown twin and a place in sitemap.md, like every Piece, so that the Agent Surface stays complete.
18. As the Author, I want the AI-note rule to apply to Bulletins and the new About wording, so that no AI note is published anywhere (ADR-0014).

### Writing and checking

19. As the Author, I want `make lead KIND=bulletin` to write a Bulletin skeleton from a Lead, with the three sections and frontmatter, so that I can start one by hand.
20. As the Author, I want a Bulletin template and writing guide in the editorial docs, so that drafter and Author follow the same rules.
21. As the Author, I want the build to fail when a Bulletin is over 250 words, so that length never drifts.
22. As the Author, I want the build to fail when a Bulletin lacks exactly the three sections in order, so that every Bulletin has the same shape.
23. As the Author, I want the build to fail when a Bulletin has no single first-party `source_url`, so that every Bulletin rests on one document.
24. As the Author, I want the build to fail when a Bulletin's Lead was more than 72 hours old at its Publication Day, so that Bulletins are never stale.
25. As the Author, I want the build to fail when a Bulletin carries a Vertical or a byline, so that it stays credited to the Publisher and outside the Verticals.
26. As the Author, I want an Explainer link in a Bulletin to be optional but checked when present, so that links never break.
27. As the Author, I want the prose warnings and the AI-note rule to run on Bulletins, so that they meet the same voice rules.
28. As the Author, I want Bulletins to get a hero card like Briefs when they have no hero, so that they share well.

### Volume and release

29. As the Author, I want the build to fail when a Publication Day holds more than one Bulletin, separately from the two-a-day count, so that ADR-0015 holds.
30. As the Author, I want Bulletins never to count toward the two Explainers and Briefs, so that a Bulletin never displaces an Explainer.
31. As the Author, I want `make release` to refuse a day with more than one Bulletin and name the files, so that I can choose which to release.
32. As the Author, I want `make release` to refuse to move a Bulletin to a Gap Day, so that Bulletins are never backfilled.
33. As the Author, I want `make release` to refuse every Bulletin while the Bulletins switch is off, so that nothing goes live before the legal answer.
34. As the Author, I want a Production build to fail when a non-draft Bulletin exists while the switch is off, so that a hand edit cannot bypass the gate.

### Drafting

35. As the Author, I want `make daily` to draft no Bulletins while the switch is off, so that I don't spend verification time on drafts that would expire.
36. As the Author, I want `make daily` to draft at most one Bulletin a day when the switch is on, choosing the freshest Lead the Reader must act on, so that drafting matches the cap.
37. As the Author, I want `make daily` never to draft a Bulletin for a Gap Day, so that Gap Days stay Explainer-only.
38. As the Author, I want the daily chooser told the Bulletin-or-Brief rule (Reader must act → Bulletin; architecture lesson → Brief; one Lead, one Piece), so that the same Lead is never drafted twice.
39. As the Author, I want each Bulletin draft listed in the review queue with its Source, beat and claims to check, like a Brief, so that verification works the same way.

### Intake and Sources

40. As the Author, I want the starting Bulletin Sources in the Source Watchlist, one or two per beat (CISA KEV, GitHub Advisory Database reviewed, Chrome Releases, AWS Security Bulletins, GitHub Changelog, the existing runtime release feeds, one AI-platform changelog, IETF Last Call, EU Digital Strategy), so that intake lists Bulletin Leads.
41. As the Author, I want each new Source's terms of use recorded beside it in the Source Watchlist, so that I know it may be used.
42. As the Author, I want intake to read the CISA KEV and GitHub Advisory Database JSON APIs, so that the two best security Sources work.
43. As the Author, I want fixed filters on those APIs (KEV: every entry; GitHub Advisories: reviewed, high or critical, in ecosystems we cover), so that intake never floods and never uses AI classification (ADR-0007).
44. As the Author, I want an undated item never offered as a Bulletin Lead, so that the 72-hour rule can always be checked.
45. As the Author, I want discovery-only sites (Hacker News, Techmeme, Reddit, Google News, wire services) refused by the Source Watchlist check, so that they never enter intake.
46. As the Author, I want each Source to say which beat its Bulletin Leads belong to, so that Bulletins are tagged by beat.
47. As the Author, I want intake to be polite to the JSON APIs (conditional requests, a User-Agent that names the site), so that we keep access.

### Phase 0 and the weekly check

48. As the Author, I want each draft in the review queue to carry a "minutes spent" line I fill in, so that I can log my verification time.
49. As the Author, I want a command that totals my logged minutes per day and averages them over the last 14 days, so that I know my real pace before turning Bulletins on.
50. As the Author, I want a weekly-check section in the runbook (minutes a day, share of Bulletins indexed, Top stories and Discover impressions, ad income per section), so that I know when two Bulletins a day would be justified.

### Owner and policy pages

51. As the Author, I want the About page to name the owner (the AdSense account holder) and say one editor verifies every claim, so that Google News transparency is met and ticket 06(b) is closed.
52. As the Author, I want Mira Vance's author page and the Editorial Policy to link that About section, so that Readers can find who is accountable from any byline.
53. As the Author, I want the Editorial Policy to describe Bulletins (what they are, one first-party document, credited to HastCode), so that the policy matches the site.
54. As the Author, I want the word "News" not used on the site, so that the label does not prejudge the legal question.

### India-day fix

55. As the Author, I want `make daily` and `make lead` to write `published` with a `+05:30` offset, so that a run after midnight in India lands on the India day.
56. As the Author, I want `make release` to keep that offset when it sets `verified` and `reviewed`, so that the days agree.
57. As the Author, I want live Pieces left with their existing timestamps, so that nothing already published changes date.

### Runbook and docs

58. As the Author, I want the runbook to explain the Bulletins switch, Phase 0, the lawyer gate, how to release a Bulletin, and the weekly check in plain copy-paste steps, so that I can operate it.
59. As the Author, I want the README to document the new kind, rules, steps, Sources and seams, so that agents can work on it.

## Implementation Decisions

- **Content model.** A Bulletin is a new kind of Piece with its own content folder and frontmatter: `title`, `description`, `tags` (one of which names its beat), `published` (date and time with offset), `source_url` (one first-party document), an optional `explainers` list, `draft`, `verified`, optional `hero`/`hero_alt`. It has no `author`, no `vertical`, no `kind`, no `reviewed`. It is a Piece for every site-wide rule (unique slugs, internal links, AI-note rule, prose warnings, verified gate, hero cards, twins).
- **Beats.** Five fixed beats: security; cloud and developer tools; OS, browsers and runtimes; AI platforms; standards and regulation. A beat is a tag value from a fixed list, not a Vertical; the build fails on a Bulletin with no beat tag or an unknown one.
- **Credit.** The Bulletin's structured-data author and publisher are the HastCode Organization (the Publisher), with the About page as the author URL. No House Byline appears on a Bulletin.
- **Build gates (errors), new rules in the same style as the Brief rules.** Length at most 250 words of prose; exactly three H2 sections in order (What changed / Who is affected and what to do / Why it matters); exactly one `source_url`; Lead age: the Lead's date (carried in frontmatter from the skeleton) is at most 72 hours before `published`; no Vertical, byline or `kind`; beat tag present and known; Explainer links, when present, resolve to live Explainers.
- **Pace.** The `publish-pace` rule counts two buckets per Publication Day: Explainers and Briefs (cap 2, unchanged) and Bulletins (cap 1). Error in production, warning in preview, as now. `make release` mirrors both caps and names the files over either.
- **The switch.** A `site.yaml` setting, `bulletins_enabled`, default false. While false: a Production build fails on any non-draft Bulletin; no Bulletins section, menu link, feed or sitemap entry is written; `make release` refuses Bulletins; `make daily` drafts none. Previews still render draft Bulletins so they can be reviewed. While true: everything is on.
- **Pages.** A Bulletin page (date and time shown in India time), a Bulletins index (newest first), a Bulletins feed, NewsArticle structured data, breadcrumbs, the hero card, Markdown twin. The section and menu link appear only when the switch is on and at least one Bulletin is live. Bulletins join the news sitemap (two-day window), sitemap.xml, sitemap.md, IndexNow and WebSub artefacts, and search.
- **Release.** `make release` counts Bulletins in their own bucket, refuses Redate on a Bulletin (as on a Brief), refuses Bulletins while the switch is off, and keeps each Piece's offset when writing `verified`/`reviewed`.
- **Daily allowance.** The release command gains a read-only query that prints today's Bulletin allowance (0 while the switch is off or today already has a Bulletin, live or drafted; else 1). `make daily` uses it to tell the chooser how many Bulletins it may pick, adds the Bulletin-or-Brief rule to the chooser's instructions, drafts Bulletins with the Bulletin guide, and lists them in the review queue like Briefs.
- **Intake.** The Source Watchlist accepts a `bulletin` kind and a `beat` per Source, and a `terms` note. A new JSON reader handles CISA KEV and the GitHub Advisory Database with fixed, code-level filters (KEV: all entries; GHSA: reviewed, severity high or critical, ecosystems listed in config). Items without a date are never offered as Bulletin Leads. The watchlist check refuses known discovery-only hosts. Conditional requests and the site's User-Agent as for feeds.
- **Lead skeleton.** `make lead KIND=bulletin` writes a Bulletin skeleton with the three sections, the Lead's `source_url`, its beat tag, the Lead's date, and `published` in India time.
- **India day.** Intake's clock and the skeleton write `published` in `+05:30` (Asia/Kolkata). Release keeps each Piece's own offset. Live Pieces are untouched. The `publish-pace` and release day arithmetic already work in each Piece's own offset.
- **Phase 0.** The review queue writer adds a "Minutes spent: __" line per draft. A small read-only command reads every review queue and prints minutes per day and the 14-day average; blanks are reported, never guessed.
- **Owner on About.** The About page gains a short "Who is behind HastCode" section naming the owner (the AdSense account holder; name to be supplied by the Author) and stating that one editor verifies every claim before release. Mira Vance's page and the Editorial Policy link to it. The Editorial Policy gets a Bulletins paragraph. No page says "News".
- **Docs.** A Bulletin template and writing guide in the editorial docs; README sections for the kind, its rules and pipeline steps, the switch, the new Sources and JSON intake; runbook sections for Phase 0, the lawyer gate, the switch, releasing a Bulletin and the weekly check. ADR-0010 and ADR-0012 get a pointer to ADR-0015.

## Testing Decisions

- **Good tests** exercise external behaviour through an existing seam: build a small content tree and assert on the written site and the reported rules; run intake against in-process stand-ins; run release planning on a temporary content tree. They never assert on internal function names or step order.
- **Build seam** (builder tests with the build-test helpers): every Bulletin gate passes and fails both ways; the two pace buckets (two Explainers/Briefs plus one Bulletin passes; a second Bulletin fails in production and warns in preview; a Bulletin never fills an Explainer slot); the switch (off: non-draft Bulletin fails production, no section, no menu link, no feed, no sitemap entry; draft Bulletins render in preview; on: everything written); NewsArticle JSON-LD with the HastCode Organization as author; news sitemap window; feed; twin; search entry; India-time display; About and Editorial Policy wording, including that no page says "News" and the AI-note rule passes. Prior art: the Brief gate, briefs index, publish-pace, news sitemap, feeds and ai-note tests.
- **Release seam** (release package tests): two buckets per day; refusal names the files; Redate refuses a Bulletin; switch off refuses Bulletins; offsets kept; the daily allowance query (0 when off, 0 when today has one, 1 otherwise). Prior art: the existing release and Gap Day tests.
- **Intake seam** (intake tests with in-process stand-ins): KEV and GHSA JSON parsed with the fixed filters; undated items not offered; discovery-only hosts refused by the watchlist check; conditional requests honoured; `make lead KIND=bulletin` skeleton contents; skeleton `published` in `+05:30` even when the clock is just after midnight India time. Prior art: the feed, GitHub, watchlist, pick and max-age tests.
- **Daily review-queue seam** (report tests on fixture runs): Bulletins listed with Source and beat; the "Minutes spent" line on every draft; the Phase 0 total and 14-day average, with blanks reported. Prior art: the existing review-queue report tests.
- `make test` passes and a production build over today's content passes with the switch off.

## Out of Scope

- Making any Bulletin live: that waits for the lawyer's written answer and the end of Phase 0, then the Author turns the switch on.
- Five disclosed House Bylines for Bulletins (a later ADR, if the Author still wants them). Invented people presented as real are ruled out permanently.
- Two Bulletins a day (a later ADR after 90 days and four good weekly checks).
- High-volume feeds (AWS What's New, NVD, Microsoft's security feed and similar), Hacker News, Techmeme, Reddit, Google News, and any wire service.
- AI classification of Leads (ADR-0007).
- Changing the timestamps of live Pieces.
- The legal work itself (booking the lawyer, any Ministry filing, a Grievance Officer page): the Author's, after the answer.
- Changing Briefs, except the chooser's Bulletin-or-Brief rule.

## Further Notes

- The owner's name for the About page is still to come from the Author; the ticket that writes it stays ready-for-human until then, or writes a clearly marked placeholder that a production build refuses.
- The research note's Phase 1 trigger metrics (§3.8) define "good numbers" for the weekly check.
- Bulletins add a second kind that expires (with Briefs): any backlog logic must treat both as perishable.
- A one-page fact brief for the lawyer was offered to the Author and not yet requested.

# Writing a Bulletin

A Bulletin (`GLOSSARY.md`) is a short, dated report of one first-party document: a release, a security advisory, a changelog, a deprecation notice, a root-cause report or a specification. It says what changed in a product, platform or specification, who is affected and, when there is anything to do, what to do: the Reader need not act (ADR-0020). It carries its beat's House Byline (ADR-0021); it is never original reporting: every fact comes from the one document it reports. Readers see the section as "Bulletins", and no other label (ADR-0015 says why). Start from [the template](bulletin-template.md), follow the voice rules in [the house byline voice](house-byline-voice.md), write in the style guide of the byline in its `author` (`bylines/<slug>.md`), and hold every sentence to the [Editorial Policy](../../content/pages/editorial-policy.md).

## Not live yet: the switch

No Bulletin goes live until the Author turns the switch on. ADR-0020 lifted ADR-0015's two gates: a lawyer's answer on India's IT Rules 2021, Part III, is still advised, and neither it nor the 14 days of logged verification time (Phase 0) is a condition. The switch is `bulletins_enabled` in `site.yaml`, and it is `false`:

- Every Bulletin stays `draft: true`. A production build fails on a Bulletin that is not a draft (`bulletins-off`), so a hand edit cannot bypass the switch.
- A Preview (`make dev`, or a pushed branch) renders draft Bulletins, so they can be read and checked in place.
- No page links to a Bulletin, and no menu shows them.

Only the Author turns the switch on. From the first live Bulletin on (switch on, `draft` lifted), the build writes the Bulletins section: the index at `/bulletins/`, newest first, a "Bulletins" link in every page's menu, a Bulletins feed, and each live Bulletin in the site feed, the sitemaps, search and the ping lists. A draft is never listed there, in a Preview either.

## Bulletin or Brief

One Lead becomes at most one Piece, never both. The rule (ADR-0020): a Brief when a live Explainer teaches the event's lesson, otherwise a Bulletin when the Lead is a technical change in scope ("What a Bulletin covers").

- **A Brief** when a live Explainer teaches the event's lesson ([the Brief writing guide](brief-writing-guide.md)). A Brief must link an Explainer; a Bulletin may.
- **A Bulletin** for any other technical change in scope, whether or not the Reader has anything to do.

## What a Bulletin covers

What changed in a product, platform or specification, from its first-party document: a release, a launch, a deprecation, a security advisory, a deadline, a root-cause report, a benchmark or an RFC (ADR-0020). The Reader need not have anything to do.

Five beats, all for the same Reader. Each is one tag value; a Bulletin's `tags` hold exactly one of them, first, then one to three free tags. A beat is not a Vertical: a Bulletin has no Vertical.

| Beat | Tag |
|---|---|
| Security | `security` |
| Cloud and developer tools | `cloud-and-developer-tools` |
| OS, browsers and runtimes | `os-browsers-and-runtimes` |
| AI platforms | `ai-platforms` |
| Standards and protocols | `standards-and-protocols` |

**Bylines by beat.** `site.yaml`'s `bylines.bulletins` maps each beat to its House Byline: `security` to Nadia Okafor ([style guide](bylines/nadia-okafor.md)), `cloud-and-developer-tools` to Tomas Eklund ([style guide](bylines/tomas-eklund.md)), `os-browsers-and-runtimes` to Kenji Hallberg ([style guide](bylines/kenji-hallberg.md)), `ai-platforms` to Anjali Subramanian ([style guide](bylines/anjali-subramanian.md)) and `standards-and-protocols` to Devon Gallagher ([style guide](bylines/devon-gallagher.md)). A Bulletin takes its beat's byline, and `make lead` writes it into the skeleton; the build fails a Bulletin with any other author or none (`byline-area`).

**Out of scope**, for a Bulletin and for a Brief: funding, layoffs, earnings, acquisitions, court rulings, government policy, people stories, deals and gadgets. None is a technical change, and funding through people stories are the subjects closest to the IT Rules' words "primarily of socio-political, economic or cultural nature" (ADR-0020).

## The rules a Bulletin adds

- **One first-party document**, in `source_url`: the vendor's release notes, its advisory, its changelog, its deprecation notice, its root-cause report, the specification. Never another site's coverage of it, and never a discovery-only site (link aggregators such as Techmeme or Reddit, forums, wire services): use one to find the document, then cite the document. Every other page the Bulletin cites is linked inline.
- **A fresh Lead.** The document is at most 3 days (72 hours) old when the Bulletin is published, counted from the document's own date, which `lead_published` carries (RFC 3339 with its offset, e.g. `2026-11-23T17:00:00Z`). A Bulletin is never backfilled to a Gap Day: it expires instead.
- **At most 250 words**, the headings included.
- **Exactly three sections**, in this order: `## What changed`, `## Who is affected and what to do`, `## Why it matters`. Nothing comes before `## What changed`.
- **"Why it matters" is HastCode's own analysis**, never the document restated: what the change means for a Reader's systems. It may link an Explainer that teaches the idea; then list that Explainer's slug in `explainers`, and link it by its path (`[the idea](/distributed-systems/raft-leader-election/)`).
- **Its beat's byline.** On a mapped beat, `author` is that byline's slug (`make lead` writes it) and the page shows the name, linked to its page, with "(house byline)" beside it. On any other beat there is no `author`: the page says "By HastCode" and links the About page. No `kind`, `vertical` or `reviewed` either (the build rejects them).
- **India time.** `published` carries the `+05:30` offset (`2026-11-24T09:30:00+05:30`); the page shows the date and time in India time.

## The flow

1. **Pick a Lead** that is a technical change in scope (see "Bulletin or Brief"). `make lead ID=<id> KIND=bulletin` writes the skeleton at `content/bulletins/<slug>.md`: the Lead's link in `source_url`, its Source's beat as the first tag (`BEAT=` supplies one when the Source names none, or replaces it), the Lead's date in `lead_published`, the beat's House Byline in `author` (none on a beat `site.yaml` maps to none), and `published` at the pick time in India time. It refuses an undated Lead and one more than 3 days old, and a Lead already picked as any kind. To start by hand, copy [the template](bulletin-template.md) there on a branch. The slug names the product and the change (`go-net-http-request-smuggling`); rename the file to change it. Keep `draft: true`. While `bulletins_enabled` is on, `make daily` does steps 1 to 3 for at most one Lead a day, never for a Gap Day, drafts it by this guide and lists it in the review queue with its Source, beat and 72-hour deadline.
2. **Draft** into the template, in the style guide of the byline in `author` when it has one. AI assistance is fine; it is a draft, not a source.
3. **Self-edit** with [the self-edit checklist](self-edit-checklist.md), as for a Brief: no hook, nut graf, TL;DR, diagram or worked example, and the 250-word cap replaces the per-H2 line.
4. **Write the check list.** In the ticket or pull request, list every version, identifier, date and action for the Author to check against the document.
5. **Preview.** `make dev`, then push the branch for a Preview. Check the generated title card reads right.
6. **The Author verifies** every claim against the document, rewrites what is wrong, and sets `verified:`, inside the 3-day window. Nothing publishes until the Author has done this.
7. **Publish** only once the Author has turned `bulletins_enabled` on. Until then the Bulletin stays a draft: `make release` leaves it as one and refuses it when named in `FILES=`. Once on, `make release` releases at most one Bulletin a Publication Day, on top of the two Explainers and Briefs, and never moves a Bulletin to another day. It refuses a Bulletin that has expired: one whose `lead_published` is more than 72 hours before the moment of release (the build checks the same 72 hours against `published`); delete it instead.

## Ground every claim

- **The document is the Source.** Every version number, identifier (a CVE ID, an advisory ID), date and action comes from it, linked inline where it is made.
- **Say "we infer"** in the sentence that reads more into the document than it states.
- **Quote short and credited.** One short quote at most, only where the exact words matter (a deadline, a severity rating), in quotation marks and linked. State the facts in our own words; never reproduce the document's summary paragraph.
- **No images or code from the document.** Link them. A diagram, rarely needed here, is redrawn in Mermaid from the facts.

## Notes, hero and `verified`

- **TODO(author) lines.** A note for the Author is a `TODO(author): …` line, placed as the first line under `## What changed`. A production build fails while any `TODO(author)` is left.
- **Hero.** Leave `hero` and `hero_alt` out. The build draws the title card from the title and the label "Bulletin", with the title as alt text; check it on the Preview. An image HastCode has the right to use (never the document's), beside the Markdown and named in `hero` with `hero_alt`, replaces the card.
- **`verified:`** records that the Author checked every claim against its Source (ADR-0007). Only the Author sets it, after doing that check; an agent never writes it (CLAUDE.md). A production build fails on a non-draft Piece published after 2026-10-26 without it (`unverified`).

## The skeleton

These are the template's H2s, in order. All three are literal; every H2 is a statement.

```text
## What changed
## Who is affected and what to do
## Why it matters
```

Frontmatter: `title`, `description`, `tags` (the beat tag first), `published` (India time), `lead_published` (the Lead's date: when the document was published), `author` (the beat's House Byline), `source_url`, `draft: true`; `explainers`, `hero` and `hero_alt` optional and commented out. No `kind`, `vertical`, `reviewed`, `related` or `sources` (a Bulletin rejects them), and no `verified`.

## Section by section

- **Opening.** None: the body starts with `## What changed`. No AI note: nothing on the page says how it was drafted (ADR-0014; the build's `ai-note` rule fails wording anywhere a Reader sees it that says AI made the Piece).
- **What changed.** The facts of the document in our own words, linked: the product, the versions or identifiers, the date with its time zone. Two to four sentences.
- **Who is affected and what to do.** Who runs the affected versions, platforms or settings, and the action the document gives: the version to patch or upgrade to, what to migrate and by when, any workaround it names. When the document gives the Reader nothing to do, say who is affected and who can ignore it, and say plainly that nothing needs doing. A Reader who reads only this section knows whether to act.
- **Why it matters.** Two or three sentences of our own analysis: what the change means for a Reader's systems, and the Explainer link when one fits. Close on what a Reader can do differently.

## Titles and descriptions

Title: `{product} {version or change}: {what changed}`, e.g. "Go 1.27.3 fixes request smuggling in net/http". It names the product and the change, under about 70 characters. The description is one sentence of 150 characters or fewer: what changed and what the Reader should do, or that nothing needs doing.

## What the build checks

The Bulletin's shape, each an error in a Preview and in production, each message pointing back here:

- `bulletin-length`: over 250 words, the headings included.
- `bulletin-sections`: not exactly `## What changed`, `## Who is affected and what to do`, `## Why it matters`, in that order, or text before `## What changed`.
- `bulletin-source`: no `source_url`, more than one (a list), or one that is not an absolute http(s) URL. That it is the first-party document is your check, not the build's.
- `bulletin-lead-age`: no `lead_published`, a `lead_published` after `published`, or one more than 72 hours before it (each read in its own offset).
- `bulletin-beat`: no tags, a first tag that is not one of the five beats (a misspelt beat is unknown too), or a second beat.
- `bulletin-keys`: a `vertical` (it has a beat instead) or a `kind`.
- `bulletin-explainer-link`: an Explainer linked by its bare slug instead of its path, or `explainers` not listing exactly the Explainers the body links. A link to an Explainer that does not exist, or is still a draft, is `broken-link`.

The site-wide rules: `byline-area` (an `author` that is not the beat's House Byline, or none; a beat with no entry in `bylines.bulletins`; an entry that names no organization-kind Author file or no beat), `bulletins-off` (a Bulletin that is not a draft while `bulletins_enabled` is false: an error in production, a warning in a Preview), `frontmatter` (unknown keys such as `reviewed`, `related` or `sources`, bad dates), `duplicate-slug` (a slug another Piece uses), `broken-link` (a link to a page that does not exist), `ai-note` (wording that says AI made this Piece or our Pieces, in anything a Reader sees; AI as a topic passes, ADR-0014), `author-placeholder` (a `TODO(author)` left in a production build), `unverified` (no valid `verified:` on a non-draft Piece published after 2026-10-26; a warning in a Preview), `publish-pace` (more than one non-draft Bulletin on one Publication Day: an error in production, a warning in a Preview; a Bulletin never counts toward the two Explainers and Briefs), and the hero rules when a `hero` is named (`hero-missing`, `hero-format`, `hero-too-narrow`).

Warnings, which never fail a build: `sentence-length` (a sentence over 30 words: split it), `banned-word` (a word on voice rule 5's banned list, outside quotation marks: cut it) and `question-heading` (an H2 ending in "?"; with the three literal headings it cannot fire alone, because `bulletin-sections` fails any other H2).

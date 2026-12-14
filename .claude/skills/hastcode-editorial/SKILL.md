---
name: hastcode-editorial
description: Turn one first-party Source URL (a postmortem, release, engineering post) into a search-, answer-engine- and Discover-ready HastCode draft on a branch, then stop for the Author's review.
disable-model-invocation: true
---

# HastCode editorial: one Source → one draft

The URL in the arguments is the Lead's **Source**. The result is one Piece on a branch with `draft: true`, built and checked, plus a **review packet** for the Author. Everything after that (verifying claims, `verified:`, removing `draft: true`, `make release`, merging, pushing, publishing) is the Author's (CLAUDE.md "Releasing", ADR-0007, ADR-0012); the hooks refuse it anyway.

**Research first, then compile.** The queries, the gaps and the skeleton are settled before any prose (steps 1–4); the draft is compiled into that skeleton (step 5).

The repo owns the rules. Each step names the file that owns them; read it at that step. Where this skill and a guide disagree, the guide wins, and the build enforces it.

## 1. Lock the Source

Fetch the URL and read it fully. It must be **first-party**: the company's or project's own engineering blog, postmortem, status page, RFC, release notes, PR or issue. A placeholder, a news rewrite of someone else's report, or a page you can't read ends the run here: say why and ask for the first-party link.

Extract every number with its unit, every limit, version and timestamp (UTC), each with the link that states it. Note the Source's first-post date (an incident page updated in place counts from its first post).

Done when you hold the Source's facts, each with a link, and its date.

## 2. Choose the kind and the byline

Read `GLOSSARY.md` (Brief, Bulletin, Explainer, Lead), then pick:

- **Bulletin**: a technical change in a product, platform or specification that no live Explainer teaches as a Brief; the Reader need not act (ADR-0020). Never funding, layoffs, earnings, acquisitions, court rulings, government policy, people stories, deals or gadgets. Credited to HastCode, the Publisher, never a byline (ADR-0015). Guide: `docs/editorial/bulletin-writing-guide.md`.
- **Brief**: fresh news (Source at most 3 days old at publication) whose value is an architecture lesson an existing Explainer teaches. Guide: `docs/editorial/brief-writing-guide.md`.
- **Case Study**: the Source documents one real system's design or failure deeply enough to explain it. Guide: `docs/editorial/case-study-writing-guide.md`. Concept and Comparison have guides beside it, for when the Source is one of several.

The byline comes from `site.yaml` `bylines:` (the build's `byline-area` rule fails any other): Briefs → Selin Ardent, Comparisons → Mira Vance, Repo Profiles → Elio Brandt, every other Explainer → its Vertical's byline. Read that byline's style guide, `docs/editorial/bylines/<slug>.md`, and `docs/editorial/house-byline-voice.md`. Never add an Author file: the nine bylines are the roster (ADR-0019).

Done when you can name the kind, the Vertical, the byline slug, and (for a Brief) the Explainer it links.

## 3. Reverse-engineer the queries

Write a short research note; it goes into the review packet.

1. **Primary query**: the exact phrase an engineer searches (entity + mechanism, e.g. "kafka consumer rebalance storm").
2. **Fan-out queries**: four to six follow-ups that answer engines and People Also Ask expand into: the mechanism, the numbers or cost, a comparison, the failure or edge case, the action to take. Use WebSearch to see what is actually asked and ranked.
3. **Citation gap**: read the top three to five results. List what they miss that we can add with sourced facts: exact units, the diagram, the failure mechanism, a comparison table, a when-to-adopt rule.
4. **Information gain**: the one artifact this Piece adds, by area, in the byline's own style:

   | Area (byline) | Artifact |
   | --- | --- |
   | AI/ML Systems (Priya Castellan) | Latency and memory budget table, plus a request-routing diagram |
   | Distributed Systems (Idris Calloway) | Failure-chain timeline (sequence diagram) and what each guarantee did |
   | Databases & Storage (Noor Halvorsen) | Read or write path down to disk, plus a workload trade-off table |
   | Infrastructure & Cloud (Kofi Lindqvist) | Control plane vs data plane map with unit costs and blast radius |
   | Languages & Runtimes (Lennart Ise) | Before/after trace of what the runtime does with a few lines of code |
   | APIs & Networking (Callum Rook) | One request hop by hop, what crosses the wire at each |
   | Comparisons (Mira Vance) | One diagram sending the same request through every option, plus a trade-off table |
   | Briefs (Selin Ardent) | The architectural cause, named in one sentence, linked to the Explainer that teaches it |

5. **Overlap check**: `grep -ril "<entity or mechanism>" content/`. When a live Piece already explains the mechanism, don't write a second one: write a Brief that links it, or link it as the first internal link and in `related`.

Done when the note has the primary query, the fan-out queries, the gap, the artifact and the internal link(s).

## 4. Lock the skeleton

Branch first, as its own command: `git switch -c content/<byline-slug>/<piece-slug>`.

When the Lead is in the Intake queue (`.intake/queue.md`), run `make lead ID=<id> KIND=<kind> VERTICAL=<vertical>` (a Brief adds `EXPLAINER=<slug>`): it writes the template, the byline and the dates. Otherwise copy `docs/editorial/<kind>-template.md` to the kind's content path, set `author:` to the byline, and keep `draft: true`.

Map each fan-out query to one H2 in the template's order. A Brief has exactly two sections (`## What happened`, `## Why it matters`): put the queries' answers inside them instead.

## 5. Compile the draft

Write in the byline's style, inside the kind's template and guide:

- **Answer first.** The opening (an Explainer's hook and TL;DR, a Brief's "What happened") states what happened, how it works and what it costs, with numbers and units, in about 60–80 words.
- **Link early.** The internal link from step 3 sits in the first or second paragraph.
- **Each H2 answers its query.** The heading is a plain statement (`question-heading` warns on "?"); its first 40–60 words answer the query on their own, then the evidence follows.
- **The information gain artifact**: the diagram in Mermaid and the table in Markdown, every number with its unit and a Source link.
- **Limits**: state what the Source leaves out or never measured, and mark reconstructions "we infer".
- **Close on the Reader's system**: when to adopt the idea, when to ignore it, what to watch.
- **Short paragraphs**: two or three sentences each.

The build holds the hard limits: a Brief at most 250 words; titles and descriptions per the guide's "Titles" section (title under about 70 characters, description one sentence of 150 characters or fewer). The title is both the page `<title>` and the H1, so write one that names the system and its twist, concrete and free of hype. An FAQ belongs only to a Repo Profile.

The build draws the hero image from the title, at full width. A hand-made hero is PNG or JPEG (`hero:` and `hero_alt:`), never WebP. The builder writes all JSON-LD from the front matter: add none by hand.

## 6. Build and check

1. `make build MODE=preview`. Fix every error: each names the rule and the fix. Clear the `sentence-length` and `banned-word` warnings in the new Piece.
2. Open the built page under `.vercel/output/static/<path>/index.html` and read its JSON-LD: the article type matches the kind, `author` is the byline as an Organization (a Bulletin: the Publisher), headline and dates match the page, dates carry a timezone, the image is absolute. Fix the front matter, never the output.
3. Commit on the branch with a short imperative message in the repo's style ("Draft the Brief on …"), then stop.

Done when the build passes with no error and no warning in the new Piece.

## 7. Review packet

Reply with:

- Kind, byline, branch, file path.
- Primary query, fan-out queries, the citation gap and the information gain artifact.
- Title and description, with their character counts.
- Source URL and its first-post date (UTC); for a Brief, whether it is still inside 3 days.
- Every claim for the Author to check, each with its Source link, and everything marked "we infer".
- Build result, and any warning left with the reason.

End with: "The draft is on `<branch>` for your review. Send edits, or verify it and release it the usual way (`docs/author-runbook.md`)."

---
name: hastcode-editorial
description: Turn one first-party Source URL (a postmortem, release, engineering post) into a search- and answer-ready HastCode draft on a branch, then stop for the Author's review.
disable-model-invocation: true
---

# HastCode editorial: one Source → one draft

The URL in the arguments is the Lead's **Source**. The result is one Piece on a branch with `draft: true`, built and checked, and a **review packet** for the Author. Everything after that (verifying claims, `verified:`, removing `draft: true`, `make release`, pushing, publishing) is the Author's (CLAUDE.md "Releasing", ADR-0007, ADR-0012); the hooks refuse it anyway.

The rules live in the repo, not here. Each step names the file that owns them; read it at that step. Where this skill and a guide disagree, the guide wins.

## 1. Lock the Source

Fetch the URL and read it fully. It must be **first-party**: the company's or project's own blog, postmortem, status page, RFC, release notes, PR or issue. A placeholder, a news write-up of someone else's report, or a page you can't read ends the run here: say why and ask for the first-party link. Note the Source's first-post date in UTC (an incident page updated in place counts from its first post).

Done when you hold the Source's facts with a link for each, and its date.

## 2. Choose the kind and the byline

Read `GLOSSARY.md` (Brief, Bulletin, Explainer, Lead) and pick by what the Source is worth to a backend engineer:

- **Bulletin**: the Reader must act (patch, upgrade, migrate, a deadline). Credited to HastCode, the Publisher, no byline (ADR-0015). Guide: `docs/editorial/bulletin-writing-guide.md`.
- **Brief**: an architecture lesson an existing Explainer teaches, Source at most 3 days old at publication. Guide: `docs/editorial/brief-writing-guide.md`.
- **Case Study**: the Source documents one real system's design or failure in enough depth to explain it. Guide: `docs/editorial/case-study-writing-guide.md`. (Concept and Comparison have their own guides beside it; pick them only when the Source is one of several.)

The byline is not a choice: `site.yaml` `bylines:` maps the area to it, and the build's `byline-area` rule fails any other. Its style guide is `docs/editorial/bylines/<slug>.md`, layered on `docs/editorial/house-byline-voice.md`.

**Search the site first**: `grep -ril "<entity or mechanism>" content/`. When a live Piece already explains this mechanism, don't write a second one: write a Brief that links it, or name it in `related`. A Brief must link at least one existing Explainer (`brief-explainer-link`).

Done when you can name the kind, the Vertical, the byline slug and the Explainer(s) it links.

## 3. Research the queries

Write these down; they shape the draft and go in the review packet:

- **One primary query**: what a developer types to find this (entity + mechanism, e.g. "kafka consumer rebalance storm").
- **Three to five follow-up queries**: the questions a developer asks next (cause, cost, how to avoid it, how it compares).
- **The gap**: what the Source and the current top results leave out that we can add with sourced facts: exact units, the diagram, the failure mechanism, the lesson for the Reader's own system.

## 4. Write the skeleton

When the Lead is in the Intake queue (`.intake/queue.md`), use `make lead ID=<id> KIND=<kind> VERTICAL=<vertical>` (a Brief adds `EXPLAINER=<slug>`): it writes the template, the byline and the dates. Otherwise copy `docs/editorial/<kind>-template.md` to the kind's content path, set `author:` to the area's byline, and keep `draft: true`.

Branch first: `git switch -c content/<byline-slug>/<piece-slug>`.

## 5. Draft it, answer-first

Follow the kind's template, writing guide and the byline's style guide. Search and answer engines are served by doing what those guides already ask, sharply:

- **Answer first.** The opening (an Explainer's hook and TL;DR, a Brief's "What happened") states what happened, how it works and what it cost, with numbers and units, before any background.
- **Each H2 answers one query from step 3.** The heading is a plain statement (`question-heading` warns on "?"); its first two or three sentences answer that query on their own, so the section can be quoted alone.
- **Link early.** The first Explainer link sits in the first or second paragraph.
- **Receipts.** Every claim and number links the Source that states it; "we infer" marks a reconstruction.
- **Close on the Reader's system**: when to adopt the idea, when to ignore it, what to watch.

Titles and descriptions follow the guide's "Titles" section (title under about 70 characters; description one sentence, 150 characters or fewer). A Brief stays within 250 words and exactly two sections; only a Repo Profile has an FAQ. The build draws the hero image from the title; a hand-made hero is PNG or JPEG, never WebP. Structured data is the builder's: it writes the JSON-LD from the front matter, so add none by hand.

## 6. Build and check

1. `make build MODE=preview`, so the draft builds. Fix every error the build names: it names the rule and the fix. Clear the `sentence-length` and `banned-word` warnings in the new Piece.
2. Open the built page under `.vercel/output/static/<path>/index.html` and read its JSON-LD: the article type matches the kind, `author` is the byline as an Organization (a Bulletin: the Publisher), dates carry a timezone, the image is absolute. Change the front matter, never the output, if something is wrong.
3. `make lint` and the tests of any package you touched. Content-only changes need neither.

Commit on the branch with a short imperative message in the repo's style ("Draft the Brief on …"). Then stop.

Done when the build passes with no error and no warning in the new Piece.

## 7. Review packet

Reply with:

- Kind, byline, branch, file path.
- Primary query, follow-up queries and the gap the Piece fills.
- Title and description, with their character counts.
- Source URL and its date (UTC); for a Brief, whether it is still inside 3 days.
- Every claim that needs the Author's check, each with its Source link, and anything labelled "we infer".
- Build result and any warning left, with why.

End with: "The draft is on `<branch>` for your review. Send edits, or verify it and release it the usual way (`docs/author-runbook.md`)."

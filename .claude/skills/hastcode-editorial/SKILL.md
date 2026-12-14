---
name: hastcode-editorial
description: Turn one first-party Source URL (a postmortem, release, engineering post) into a search-, answer-engine- and Discover-ready HastCode draft on a branch, then stop for the Author's review.
disable-model-invocation: true
---

# HastCode editorial: one Source → one draft

The URL in the arguments is the Lead's **Source**. The result is one Piece on a branch with `draft: true`, built and checked, plus a **review packet** for the Author. Everything after that (verifying claims, `verified:` and `reviewer:`, removing `draft: true`, `make release`, merging, pushing, publishing) is the Author's (CLAUDE.md "Releasing", ADR-0007, ADR-0012); the hooks refuse it anyway.

**Research first, then compile.** The queries, the gaps and the skeleton are settled before any prose (steps 1–4); the draft is compiled into that skeleton (step 5). The method is `docs/editorial/query-first-guide.md`; this skill does not repeat it.

The repo owns the rules. Each step names the file that owns them; read it at that step. Where this skill and a guide disagree, the guide wins, and the build enforces it.

## 1. Lock the Source

Fetch the URL and read it fully. It must be **first-party**: the company's or project's own engineering blog, postmortem, status page, RFC, release notes, PR or issue. A placeholder, a news rewrite of someone else's report, or a page you can't read ends the run here: say why and ask for the first-party link.

Extract every number with its unit, every limit, version and timestamp (UTC), each with the link that states it. Note the Source's first-post date (an incident page updated in place counts from its first post).

Done when you hold the Source's facts, each with a link, and its date.

## 2. Choose the kind and the byline

Read `GLOSSARY.md` (Brief, Bulletin, Explainer, Lead), then pick:

- **Bulletin**: a technical change in a product, platform or specification that no live Explainer teaches as a Brief; the Reader need not act (ADR-0020). Never funding, layoffs, earnings, acquisitions, court rulings, government policy, people stories, deals or gadgets. Credited to its beat's House Byline (`site.yaml` `bylines.bulletins`, ADR-0021). Guide: `docs/editorial/bulletin-writing-guide.md`.
- **Brief**: fresh news (Source at most 3 days old at publication) whose value is an architecture lesson an existing Explainer teaches. Guide: `docs/editorial/brief-writing-guide.md`.
- **Case Study**: the Source documents one real system's design or failure deeply enough to explain it. Guide: `docs/editorial/case-study-writing-guide.md`. Concept and Comparison have guides beside it, for when the Source is one of several.

The byline comes from `site.yaml` `bylines:` (the build's `byline-area` rule fails any other): Briefs → Selin Ardent, Comparisons → Mira Vance, Repo Profiles → Elio Brandt, every other Explainer → its Vertical's byline; Bulletins by beat: security → Nadia Okafor, cloud and developer tools → Tomas Eklund, OS, browsers and runtimes → Kenji Hallberg, AI platforms → Anjali Subramanian, standards and protocols → Devon Gallagher. Read that byline's style guide, `docs/editorial/bylines/<slug>.md`, and `docs/editorial/house-byline-voice.md`. Never add an Author file: these fourteen bylines are the roster (ADR-0019, ADR-0021).

Done when you can name the kind, the Vertical, the byline slug, and (for a Brief) the Explainer it links.

## 3. Aim the Piece

Read `docs/editorial/query-first-guide.md` and settle its steps 2 to 6 for this Source: the primary query, the follow-up queries (from the byline's templates and the Source's own fields, checked with WebSearch, never by fetching a results page), the gap, the artifact (the guide's tables by beat and by area, each naming its byline) and the overlap check. One event is one Piece. Write the aim as a short research note; it goes into the review packet, never into the Piece.

Done when the note has the primary query, the follow-up queries, the gap, the artifact and the internal link(s).

## 4. Lock the skeleton

Branch first, as its own command: `git switch -c content/<byline-slug>/<piece-slug>`.

When the Lead is in the Intake queue (`.intake/queue.md`), run `make lead ID=<id> KIND=<kind> VERTICAL=<vertical>` (a Brief adds `EXPLAINER=<slug>`): it writes the template, the byline and the dates. Otherwise copy `docs/editorial/<kind>-template.md` to the kind's content path, set `author:` to the byline, and keep `draft: true`.

Lay the skeleton out as the query-first guide's step 7 says: the title and opening on the primary query, one section per follow-up query (a Brief's or a Bulletin's fixed sections take one sentence each instead).

## 5. Compile the draft

Write in the byline's style, inside the kind's template and guide, and as the query-first guide's "Compiling the skeleton" says (answer first, each section opens with its answer, the artifact fills the gap). Also:

- **Link early.** The internal link from step 3 sits in the first or second paragraph.
- **Limits**: state what the Source leaves out or never measured, and mark reconstructions "we infer".
- **Close on the Reader's system**: when to adopt the idea, when to ignore it, what to watch.
- **Short paragraphs**: two or three sentences each.

The build holds the hard limits: a Brief at most 250 words; titles and descriptions per the guide's "Titles" section (title under about 70 characters, description one sentence of 150 characters or fewer). The title is both the page `<title>` and the H1, so write one that names the system and its twist, concrete and free of hype. An FAQ belongs only to a Repo Profile.

The build draws the hero image from the title, at full width. A hand-made hero is PNG or JPEG (`hero:` and `hero_alt:`), never WebP. The builder writes all JSON-LD from the front matter: add none by hand.

## 6. Build and check

1. `make build MODE=preview`. Fix every error: each names the rule and the fix. Clear the `sentence-length` and `banned-word` warnings in the new Piece.
2. Open the built page under `.vercel/output/static/<path>/index.html` and read its JSON-LD: the article type matches the kind, `author` is the byline as an Organization, headline and dates match the page, dates carry a timezone, the image is absolute. Fix the front matter, never the output.
3. Commit on the branch with a short imperative message in the repo's style ("Draft the Brief on …"), then stop.

Done when the build passes with no error and no warning in the new Piece.

## 7. Review packet

Reply with:

- Kind, byline, branch, file path.
- The aim: the primary query, the follow-up queries, the gap and the artifact.
- Title and description, with their character counts.
- Source URL and its first-post date (UTC); for a Brief, whether it is still inside 3 days.
- Every claim for the Author to check, each with its Source link, and everything marked "we infer".
- Build result, and any warning left with the reason.

End with: "The draft is on `<branch>` for your review. Send edits, or verify it and release it the usual way (`docs/author-runbook.md`)."

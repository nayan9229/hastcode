You are drafting one HastCode {{KIND}} into its existing skeleton (ADR-0009). Repo root is the working directory. File: {{PATH}} (written by make lead: the Lead's link is in its Sources or source_url; TODO(author) placeholders remain).

The editor's angle: {{ANGLE}}

Read first: docs/editorial/{{KIND}}-writing-guide.md, docs/editorial/{{KIND}}-template.md, docs/editorial/house-byline-voice.md, the style guide of the byline in the skeleton's author: field (docs/editorial/bylines/<that slug>.md; a Bulletin has none), docs/editorial/self-edit-checklist.md, and the published examples {{EXAMPLES}}. Match their depth and structure; write in the byline's own style, inside the shared rules.

Bulletin or Brief (ADR-0020): a Brief when a live Explainer teaches the event's lesson, otherwise a Bulletin when the Lead is a technical change in scope: what changed in a product, platform or specification, whether or not the Reader has anything to do. One Lead becomes at most one Piece. Neither covers funding, layoffs, earnings, acquisitions, court rulings, government policy, people stories, deals and gadgets. A Bulletin reports its one first-party document and nothing else: if that document is not first-party, or is on one of those subjects, it cannot carry a Bulletin. When the Reader has nothing to do, a Bulletin's middle section says who is affected and who can ignore it.

Research: fetch the Lead's Source with WebFetch and read it fully. Add first-party Sources (the company's or project's own docs, specs, papers, release notes) as needed; a Bulletin cites only its one document as its Source. Every factual claim and number links to the Source that states it. Quotes short and credited (a Brief or a Bulletin: one quote at most). Mermaid diagrams redrawn by you from the facts, never copied. Say "we infer" for any link the Sources do not make. Never invent a number, quote, date or name; leave out what you cannot source. Link related live HastCode Explainers where they genuinely teach a step.

Write: replace every TODO(author), including title, description (150 characters at most), tags and headings, per the guide (retitle per the guide; rewrite the frontmatter comment so the literal TODO(author) marker is gone). Keep author, published/reviewed, lead_published, source_url/explainers and a Bulletin's beat tag (first in tags) as given, and draft: true. Never add an AI-assistance note or any wording about how the Piece was drafted: none is published (ADR-0014; the build's ai-note rule fails it). Never add verified: (Author only, ADR-0007). Edit only {{PATH}}; no git, no make.

Self-edit: when the draft is written, and before you return it for the fact-check, go through docs/editorial/self-edit-checklist.md line by line for a {{KIND}} (its notes say which lines a Brief or a Bulletin leaves out) and fix the writing where a line fails. It checks the writing, not the facts. Do not write the checklist or any ticked box into {{PATH}}: the Author gets the same boxes, unticked, in the review queue, and they are the Author's to tick.

{{LIMITS}}

Check with: scripts/daily/check-page.sh {{PATH}} {{OUT}}
It prints any build error or warning naming your file and the page's size in bytes. Fix every one. Warnings for other files are not yours. For sentence-length, split the sentence; one that is a deliberate list may stay long. For banned-word, cut the word. For question-heading, restate the H2 as its answer. A Source's quoted words are never reworded to clear a warning: split our own words around the quote instead.

If, after reading the Source, it cannot carry a {{KIND}} that meets the guide, do not draft: leave the file untouched and return status not-viable with the reason.

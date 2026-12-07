# Writing a Repo Profile

A Repo Profile (`GLOSSARY.md`, ADR-0005) tells the Reader, a mid-to-senior backend engineer, what one open-source repository is, how it is built and whether to adopt it. The build renders the facts (header card, Signals, Changelog, hero card) from the Fact Pack. You write the opinion. Choose the repository with [the selection guide](repo-profile-selection.md), write in [the house byline voice](house-byline-voice.md), and hold every sentence to the [Editorial Policy](../../content/pages/editorial-policy.md).

## The flow

1. **Choose.** The repository passes every floor in the selection guide.
2. **Copy** [the template](repo-profile-template.md) to `content/explainers/<vertical>/<slug>.md`, on a branch. The slug is the repository name in lower case (`apache-iggy` when the name alone is ambiguous). Keep `draft: true`.
3. **Fetch.** `make fetch REPO=owner/name MD=content/explainers/<vertical>/<slug>.md` (needs `GITHUB_TOKEN`) writes the Fact Pack beside the Markdown and the README text to `node_modules/.cache/hastcode/readmes/<owner>/<name>/`. A `note: … NOASSERTION` line means GitHub could not classify the license: read the LICENSE file before you go on. Commit the Fact Pack; never edit it by hand.
4. **Draft** against the Fact Pack, the README and the release pages. AI assistance is fine; it is a draft, not a source.
5. **Self-edit** with [the self-edit checklist](self-edit-checklist.md), before anyone checks the facts. It checks the writing (the point, the headings read alone, sentence length, words, the ending), not the claims. The checklist's Repo Profile notes cover the FAQ questions, the verbatim quickstart and the numbers Signals already shows.
6. **Preview.** `make dev`, then push the branch: the Preview workflow posts a preview URL in its run summary. Check the header card, Signals, Changelog and the hero card read right.
7. **The Author verifies** every claim, number, command and diagram against its source, and rewrites what is wrong. Nothing publishes until the Author has done this.
8. **Publish.** Remove `draft: true`, merge, then tag (`scripts/publish.sh vl`, check QA, `scripts/publish.sh cf`).
9. **Day 28.** Fill in a [checkpoint note](checkpoint-note-template.md).

After that, a weekly `make refresh`, run by the Author locally and committed, keeps the facts current, and the 90-day Review re-reads the prose. Neither rewrites the other.

## Ground every claim

- **Three sources, in this order:** the Fact Pack, the README, the release pages (then the repository's own docs and code). No star trackers, no other outlets' summaries, no "people say".
- **Link inline** where you make the claim. Sources lists the README and every release page or doc you cited; the build adds the Fact Pack's sources itself (the repository, releases, contributors, `.github` and README pages on github.com), once each, so citing one of those pages yourself does not repeat it.
- **Do not retype what the Fact Pack carries.** Stars, license, language, release dates and contributor counts render on the card and in Signals, and a Refresh keeps them current. A number in your prose goes stale on the next Refresh. Point at it ("the release cadence in Signals") or say what it means ("releases every few weeks since 2025"). Pointing at Signals meets the house rule that every number carries its unit, date and comparison ([voice rule 7](house-byline-voice.md#voice-rules)).
- **Say "we infer"** when you reconstruct something the sources leave open.

## Section by section

The build fails unless the nine H2s appear exactly as in the template, in that order. Headings match byte for byte, with a straight apostrophe in "Don't". Only Repo Profile FAQ headings may be questions; every H2 is a statement: the FAQ questions are `###` under `## FAQ`, which `question-heading` never reads.

- **Opening (before TL;DR).** One hook sentence: a sourced fact that makes the Reader look twice. Then straight to the TL;DR. No AI note: nothing on the page says how it was drafted (ADR-0014; the build's `ai-note` rule fails wording anywhere a Reader sees it that says AI made the Piece).
- **TL;DR.** Three to five bullets. Answer first: what it is, what sets it apart, who should adopt it.
- **In 60 seconds.** The README's install or quickstart commands, **verbatim**: same commands, same order, same flags, in a fenced block, with a link to the README section. Never improve, shorten or merge them. If the README has none, say so and copy the shortest install the official docs give, linked. When the Author has run the quickstart, say so in one line after the block: when, on what, and whether it worked as written. Never change the commands; report what happened. The shape, in "we" (voice rule 8): "We ran the quickstart on {date} on {OS / machine}, at {repo version}: it worked as written", or "…: it needed {what}". If a step failed or needed a change, the line says so in prose and the block keeps the README's commands. The line is optional, because each run costs the Author time, and it is opinion-side prose: it never goes in the Fact Pack, does not repeat Signals, and a Refresh never touches it; its date shows its age. Only the Author writes it, after a real run; an agent never does. An agent drafting or editing a Profile never writes, fills in or changes the line, even if it ran the commands itself, and never turns the template's comment into a claim.
- **Architecture.** How it is built: the components, how data moves, where state lives. The first Mermaid fence is the diagram slot; walk it in order and link the code or docs behind each claim. *Signals renders after this section: do not write it.*
- **Use it if / Don't use it if.** Two to four bullets each. Take a position and ground it in a fact from above. Each "Don't" says what to use instead.
- **Alternatives.** Three to five, one line each on how it differs. Link our Comparison or Profile where one exists, as a full `/{vertical}/{slug}/` path; otherwise the alternative's own repository or site. *Changelog renders after this section: do not write it.*
- **FAQ.** Five to eight `###` questions phrased the way the Reader types them into a search box: "Is {repo} production ready?", "Does {repo} support {feature}?", "What are the alternatives to {repo}?". Each answer is one to three sentences that stand alone: name the repository, never write "as above". Answers get quoted out of context by search and answer engines.
- **Verdict.** One paragraph: the recommendation, who it is for, and what would change it.
- **Sources.** Last, with at least one link.

## Titles, descriptions and search intent

| Search | Where it goes |
|---|---|
| `{repo}`, "what is {repo}" | Profile title `{repo}: {what it is}`, e.g. "Apache Iggy: a persistent message stream in Rust" |
| "is {repo} production ready" | The first FAQ question, answered plainly |
| "{repo} alternatives" | The Alternatives section, plus an FAQ question "What are the alternatives to {repo}?" |
| "{repo} vs {alternative}" | An FAQ question here; when the pair earns a full piece, a Comparison Explainer titled "{repo} vs {alternative}: …", linked from Alternatives |

The description is one sentence of 150 characters or fewer that names the repository, says what it is and states the trade-off that matters. It is the card's "what it is" line and the search snippet. `who_for` is one line naming the Reader who should adopt it.

## What the build checks

`repo-profile-sections` (headings missing, extra or out of order), `repo-profile-fact-section` (a hand-written Signals or Changelog), `repo-profile-faq` (five to eight questions), `tldr`, `diagram`, `sources`, `ai-note` (wording that says AI made this Piece or our Pieces, such as the old note, "drafted with AI" or "this piece is AI-generated", in anything a Reader sees; AI as a topic passes, ADR-0014), `fact-pack` and `fact-pack-repo` (Fact Pack missing, unparsable or for another repository), `author-placeholder` (a `TODO(author)` left in a production build). Warnings: `fact-pack-stale` (Fact Pack unchanged upstream for over 30 days: the repository may be dormant; check it at the next Review), `section-length` (an H2 over 250 words), `sentence-length` (a sentence over 30 words: split it), `banned-word` (a word on voice rule 5's banned list, outside quotation marks: cut it), `question-heading` (an H2 ending in "?": restate it; the FAQ's `###` questions never warn). The three prose warnings never read code (the quickstart block included), tables, blockquotes, link URLs, or the Signals and Changelog the build renders from the Fact Pack.

## The Friday roundup

The week's roundup is an ordinary Brief, and that Brief is the newsletter issue (sent by hand from Buttondown). "What happened" lists the week's repositories, one line each, linking each Profile by its bare slug (`[Apache Iggy](apache-iggy)`). "Why it matters" is the commentary. `source_url` is the trending page you read (e.g. `https://github.com/trending?since=weekly`), and `explainers` lists every Profile slug you linked. Give it the tag `roundup`: the newest roundup is the sample issue on `/newsletter/`. The Brief gates apply as usual: 250 words at most.

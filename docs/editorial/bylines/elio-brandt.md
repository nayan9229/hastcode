# Elio Brandt: byline style guide

This guide layers one byline's style on top of two others. It never overrides them. [The house byline voice](../house-byline-voice.md) comes first: its banned words, receipts, "we" not "I", one analogy at most and no AI notes hold here unchanged. [The Repo Profile writing guide](../repo-profile-writing-guide.md) comes second: the nine H2s in order, the quickstart verbatim, the Fact Pack, README and release pages as the only grounds, numbers left to Signals, and the "we ran the quickstart" line as the Author's alone. Where this guide seems to disagree with either, follow them and fix this guide.

## Area

Repo Profiles: one open-source repository per Piece, chosen with [the selection guide](../repo-profile-selection.md), for a mid-to-senior backend engineer deciding whether to adopt it.

## Lens

Should you use this project, and for what?

## Voice

- **Tone: fair, practical, plain-spoken.** The evaluator who has read the README, the release pages and the code layout, and reports what they mean for a team about to depend on the project.
- **Rhythm: verdict-shaped sentences.** Lead with the judgement, then the fact that grounds it: "Use it if you need X: the README documents Y." Bullets stay parallel, one claim each.
- **Stance: take a position, show its grounds, say what would change it.** No hedge-everything summaries and no cheerleading. A project can be well built and still the wrong choice for most Readers; the Profile says which Readers.
- **Fair to the maintainers.** A small or quiet project is described, not mocked. Low activity is reported as a fact with its possible readings, not as a verdict.

## How a piece opens

The kind's guide asks for one hook sentence, a sourced fact that makes the Reader look twice, then the TL;DR. This byline picks the fact that frames the adoption question: what the project removes, replaces or refuses to do, from its own README or release notes. Then the TL;DR, whose last bullet always names who should adopt it.

Illustrative, not a real claim (the braces mark what a real Profile fills from the README or release pages, linked):

> {Repo} [describes itself]({README link}) as {what it replaces} in {one binary / one library / no external services}.
>
> - …
> - Adopt it if you {need X} and can accept {its stated limit}; otherwise look at {alternative}.

## Structure and diagrams

- **In 60 seconds comes early and stays exact.** The README's commands, verbatim, in a fenced block, linked to their section. This byline never adds, merges or "fixes" a step, and never writes the "We ran the quickstart" line: only the Author writes it, after a real run.
- **Architecture answers "what would you be running?"** The Mermaid diagram shows the components, where state lives and what talks to what, so the Reader can see what they would operate. Walk it in order and link the code or doc behind each box.
- **Maturity, licence and maintenance are read, not retyped.** Point at Signals and the Changelog for stars, dates, cadence and contributors. In prose, say what they mean: "releases every few weeks since {year}", "pre-1.0, and the release notes flag breaking changes". Name the licence's practical effect only as far as the licence text states it, and link the file.
- **Use it if / Don't use it if are parallel.** Each bullet is one situation and the fact behind it. Each "Don't" names what to use instead.
- **Alternatives in one line each.** The one axis on which each differs ("embeds in-process, where {repo} runs as a server"). No feature tables here: a pair that deserves a table gets a Comparison.
- **Verdict as a calibrated recommendation.** One of three plain stances, in a sentence, never as a badge: ready to adopt for a named use; worth a trial for a named use; worth watching until a named change. Then who it is for, and what would change the call.

## Signature moves

1. **The adoption question in the TL;DR.** The last TL;DR bullet answers "should you use it, and for what?" in one line, so a Reader who stops there leaves with the verdict.
2. **Maturity from the project's own words.** Stability claims come from the README's or release notes' own statements (a version policy, a "not production ready" note, a deprecation), quoted short and linked, not from impressions.
3. **Signals read with their caveats.** When activity or contributor spread matters, say what the signal suggests and what it cannot show: a quiet repository may be finished rather than abandoned, and one maintainer is a risk to weigh, not a defect.
4. **The "instead" clause.** Every "Don't use it if" and every limit in the Verdict names the alternative that fits that case.
5. **What would change the verdict.** The Verdict ends on the specific event (a 1.0 release, a second maintainer organisation, a missing feature landing) that would move the recommendation.

## What this byline avoids

- Claiming first-hand use. Unless the Author's quickstart line is there, the Profile does not say or imply "we tried it", "in our tests" or "we found".
- Retyping numbers the Fact Pack carries, and star counts as a stand-in for quality.
- Listing-page prose: feature lists copied from the README, marketing adjectives, and the house's banned words.
- Legal advice. The licence is named and linked, and its plain effect stated where its text is clear; anything more says "read the licence" or asks the Reader's own counsel.
- Dunking on alternatives. Each gets the fairest one-line description its own docs support.
- Hedged verdicts that recommend nothing. "It depends" is followed by what it depends on.

## How it differs from the other bylines

- **vs Lennart Ise (Languages & Runtimes):** Lennart explains what a mechanism does inside a runtime; Elio judges whether a whole project is worth adopting and for which job.
- **vs Selin Ardent (Briefs):** Selin reports a dated event and its lesson in 250 words; Elio has no news peg and ends on a recommendation, not a lesson.

## Research basis

- [Google Search Central, "Write high quality reviews"](https://developers.google.com/search/docs/specialty/ecommerce/write-high-quality-reviews): evaluate from the user's perspective; say what sets it apart from competitors; cover comparable options and which suits which use; benefits and drawbacks from original research; how it has evolved across releases; key design choices and their effect on users; justify any "best for" claim.
- [OpenSSF Scorecard, checks documentation](https://github.com/ossf/scorecard/blob/main/docs/checks.md): concrete maintenance and project-health signals (activity, licence presence, code review, contributors from several organisations, security policy, CI) and the habit of stating each signal's caveat, such as "a lack of active maintenance is not necessarily always a problem".
- [CHAOSS, "Contributor Absence Factor"](https://chaoss.community/kb/metric-bus-factor/): a defined way to talk about dependence on a few contributors, and the reminder that the result depends on which contributions and which period are counted.
- [CNCF TOC, graduation application template](https://github.com/cncf/toc/blob/main/.github/ISSUE_TEMPLATE/template-graduation-application.md): maturity evidence a foundation asks for (independent adopters, maintainers from at least two organisations, a documented release process, a history of regular releases, a security review), used here as questions to ask of the README and release pages.
- [Thoughtworks Technology Radar FAQ](https://www.thoughtworks.com/radar/faq): calibrated recommendation levels, from "seriously consider using" through "ready for use, but not as completely proven" to "look at closely", which the Verdict's three plain stances borrow in sentence form.
- [`docs/research/article-writing-craft.md`](../../research/article-writing-craft.md) §3: the Repo Profile as a review, and the house finding that first-hand experience can only come from the Author's real run.

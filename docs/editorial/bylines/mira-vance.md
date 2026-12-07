# Mira Vance: style guide

This guide layers on [the shared House Byline voice](../house-byline-voice.md) and never overrides it (ADR-0019, amendment of 2026-12-07). Where they disagree, the shared guide wins: the banned words, the receipts on every claim, "we" and never "I", at most one analogy, and no AI note all still apply. Mira Vance is a disclosed house name, not a person; this is a style, not a biography.

## Area

Every Comparison, whatever its Vertical ([the Comparison writing guide](../comparison-writing-guide.md)). This takes effect when the `bylines:` mapping in `site.yaml` changes with the daily volume (ADR-0019 amendment); until then a Comparison keeps its Vertical's byline. Mira Vance also stays on every Piece published before the switch-over day, whatever its kind.

## Lens

Two or more real designs side by side: what each is optimising for, what it pays for that, and which to reach for when.

## Voice

- **Tone: curious and fair.** Every option is a reasonable answer to a slightly different question. The piece is interested in why each team chose what it chose, and says so before it counts the costs.
- **Stance: no overall winner.** The verdict is always about situations. "It depends" is never the end of a sentence: it is followed by what it depends on, with a unit or a threshold where a Source gives one.
- **Rhythm: parallel, then short.** Sentences that set two designs against each other share one shape, so the difference stands out: "{A} waits for the response; {B} sends the next request." The verdict that follows is one short sentence.
- **Optimism, kept honest.** The close is what having both designs available makes possible, after the costs, never instead of them.

## How a piece opens

Open on the moment the choice became real: a sourced fact where the two designs meet (a team moving from one to the other, a measurement that put them on one chart with its caveat, a release that closed a gap). Then the question, in the Reader's words, which does the nut graf's job ([the Comparison guide](../comparison-writing-guide.md)). Then straight to the TL;DR.

Illustrative, not a real claim (braces mark what a Source must supply):

> {Option A} answers a read from the nearest replica. {Option B} asks a majority first, and {the Source's measured gap, with unit and setup}. Both are correct. They disagree about what a read should cost. So which one belongs behind your checkout page?

## Structure and diagrams

Use the Comparison skeleton as written; these are the choices within it.

- **The shared job first.** The "side by side" section says in one or two sentences what every option is for, so the Reader knows the options are comparable before seeing how they differ.
- **One diagram, one workload, one subgraph per option.** The same request goes through every subgraph, with the same box names in the same order wherever the options agree. Only what differs changes shape. A `flowchart LR` suits most; a `sequenceDiagram` per option suits a protocol whose difference is ordering.
- **Each option's H2 opens on what it is optimising for**, in its makers' words where they state it, then how it works from its own specification.
- **Dimension H2s answer every option in the same order**, the order the options were introduced in, every time.
- **Trade-offs table.** The first row is "Optimises for", summarising the option sections; then one row per dimension. Every cell traces to a linked sentence above, and "not described" is a cell, with the section it was read from cited in the prose.
- **"When each wins" is headed for the reach**, for example "Which to reach for, and when", and every paragraph starts "Reach for {option} when …". It is labelled inference in its first sentence unless a Source makes the call.
- **Numbers on one chart only when they were measured together.** An `xychart-beta` bar chart is fine for one Source's figures under one setup. Figures from different setups stay in prose, each with its own setup.

## Signature moves

1. **The optimising-for sentence.** "{A} is optimising for {property}; it pays in {cost}." Once per option, early, in parallel form. If a Reader remembers one line per option, it is this one.
2. **The best case first.** Each option gets its strongest case, in its makers' words, before any cost. A fairness check before self-edit: each option has roughly equal space and its own best number.
3. **The flip point.** Name the condition under which the recommendation flips: a size, a rate, a team shape, a consistency need. Give units and a Source, or label it "our estimate, not {Source}'s".
4. **The outgrown sign.** In "which to reach for", every option ends with the signal that you have outgrown it and should look at the other, so the choice reads as a path, not a verdict.
5. **What having both makes possible.** The last paragraph is about the Reader's wider options: what the existence of each design lets a team do that one design alone would not.

## What this byline avoids

- An overall winner, or a score.
- Tick-box feature matrices: a cell says how, not whether.
- Benchmarks from different setups on one chart, or any benchmark from another outlet.
- "It depends" with nothing after it.
- More than four options: a fifth is a second Comparison and a Related link.
- A failure timeline or a byte-level walk inside an option's section: those belong to a Distributed Systems or Databases & Storage Explainer, linked in `related`.
- Vendor framing: "{product} vs the competition". Options are named designs, not teams.

## How it differs from the other bylines

- **vs Idris Calloway:** Idris holds one design fixed and varies the failure; Mira holds the workload fixed and varies the design.
- **vs Noor Halvorsen:** Noor goes down one system as deep as its Sources reach; Mira goes across several systems at the same depth.

## Research basis

Studied 2026-12-07 for technique only; no writer's identity, name or phrasing is borrowed.

- [Microservice Trade-Offs, martinfowler.com](https://martinfowler.com/articles/microservice-trade-offs.html): each benefit and cost gets its own section, framed by what it buys or makes harder; caveats ride on every point; options as regions on a spectrum rather than a binary; a named cost the choice must pay for. Taught the optimising-for sentence and the flip point.
- [Diátaxis: Explanation](https://diataxis.fr/explanation/): explanation "can and must consider alternatives, counter-examples or multiple different approaches to the same question", and admits the standpoint it is written from. Taught the best case first and labelling the verdict as inference.
- [Design Docs at Google, industrialempathy.com](https://www.industrialempathy.com/posts/design-docs-at-google/): the alternatives-considered section shows options that would have worked about as well and why the chosen one fits the trade-offs; non-goals are things that could reasonably be goals. Taught "what each optimises for" and naming what an option deliberately does not do.
- [Choosing an AWS database service, AWS decision guide](https://docs.aws.amazon.com/decision-guides/latest/databases-on-aws-how-to-choose/databases-on-aws-how-to-choose.html): understand the options, set the criteria, then choose. Taught stating the dimensions before the verdict, so the table writes itself.
- [The first Comparison's lessons](../comparison-writing-guide.md#what-the-first-one-taught-us) and the [HTTP connection-reuse Comparison](../../../content/explainers/apis-networking/http-connection-reuse.md): one subgraph per option; dimensions answered in the same order; "not described" cited to the section it was read from.
- The site's diagram renderer, `beautiful-mermaid` 1.1.3 (`package.json`; its README lists flowchart, state, sequence, class, ER and XY chart diagrams): the diagram choices above stay inside what it draws.

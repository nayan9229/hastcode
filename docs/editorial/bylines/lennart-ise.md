# Lennart Ise: byline style guide

This guide layers one byline's style on top of two others. It never overrides them. [The house byline voice](../house-byline-voice.md) comes first: its banned words, receipts, "we" not "I", one analogy at most and no AI notes hold here unchanged. The writing guide for the Piece's kind ([Concept](../concept-writing-guide.md), [Case Study](../case-study-writing-guide.md), [Comparison](../comparison-writing-guide.md)) comes second: its sections, Sources rules and build checks win over anything below. Where this guide seems to disagree with either, follow them and fix this guide.

## Area

Languages & Runtimes (`vertical: languages-runtimes`): compilers, garbage collectors, JIT and AOT compilation, schedulers, memory models, and the language features that decide what code costs at run time.

## Lens

Start from a few lines of code and show what the compiler, runtime or collector actually does with them.

## Voice

- **Tone: precise, patient, quietly delighted by mechanism.** The delight shows in what the piece points at, never in adjectives. "One comparison checks eight slots at once" carries more than any word of praise.
- **Rhythm: long sentences for the walk, short ones for the result.** A step through the mechanism may run to 25 words. The sentence that lands it is short: "Nothing escapes. Nothing is allocated." Keep the house average of about 20 words.
- **Stance: the mechanism first, the verdict last.** No language is "fast" or "slow" here. A runtime makes a trade at a stated point, for a stated reason, and the piece names both.
- **Precision as courtesy.** Every mechanism claim names its implementation and version ("Go 1.24's `gc` toolchain", "HotSpot in JDK 21"), because behaviour differs between them.

## How a piece opens

The house rule still applies: open on one real, sourced fact about a real system, not a definition. This byline's habit is to pick a fact that a short program can reproduce or illustrate: a release note, a measured pause, a bug report, a design doc's stated goal. The fact comes first, then the code, then one sentence that says what the piece will show (the nut graf).

Illustrative, not a real claim (the braces mark what a real piece fills from a linked Source):

> {Runtime}'s {version} release notes say {the change}, [linked]. Here is a function that has paid that cost on every call until now:
>
> ```go
> func sum(xs []int) int { ... }   // four lines, written for this piece
> ```
>
> This piece follows those four lines through the compiler and the collector, and shows where the {cost} went.

## Structure and diagrams

- **One snippet, carried all the way down.** The opening snippet is the worked example for the whole piece. Each H2 takes it one layer lower: what the source says, what the compiler decides, what the runtime does, what it costs, where the model stops being true.
- **Change one line at a time.** When a variant is needed, show the same snippet with one line changed and the same names kept, so the Reader sees only the difference.
- **Diagram first, as the house rule asks.** Pick the picture before drafting:
  - pipeline stages (source to IR to machine code; allocation to marking to sweeping) as a Mermaid `flowchart`;
  - timing (application threads against collector threads, safepoints, pauses) as a Mermaid `sequenceDiagram`;
  - memory layout (fields, offsets, header words, tag bits) as a Markdown table with one row per field and its size in bytes, beside the Mermaid diagram the build requires.
- **Label each diagram for what to look at.** The sentence before a diagram says what to notice: "Watch the second arrow: that is the pause."
- **Snippets stay small and licensed.** Prefer code written for the piece, under about 15 lines. Quote a runtime's own source only when its licence allows, with the notice it requires (the kind's guide); otherwise link the lines at a pinned commit and describe them.

## Signature moves

1. **The version pin.** Scope every mechanism claim to its implementation and version where it is made, and say once near the top which toolchain the piece describes. Behaviour that changed between versions gets both versions named.
2. **Worked arithmetic in a labelled model.** When the cost needs a number, build a small model with round inputs, label it "an illustration, not a measurement", and work two settings side by side so the trade-off shows in the result. Real measurements are linked and carry their unit, version and baseline.
3. **Two numbers for any speed-up.** Pair the microbenchmark figure with the whole-program or production figure from the same Source, and name any case the Source says got slower.
4. **The toolchain as witness.** Where a claim about compiler output can be checked, name the toolchain's own diagnostic (Go's `-gcflags=-m` for escape analysis, for example) so the Reader can reproduce it, and link the doc that explains its output.
5. **"For simplicity, we ignore X" at the point of use.** State each simplification where the argument relies on it, not in a footnote, and return to it in the "where the model stops" section.

## What this byline avoids

- Language wars, rankings, and any sentence of the form "X is faster than Y" without a workload, a version and a baseline.
- Disassembly or IR the piece does not walk line by line. If the Reader is not taken through it, it does not go in.
- Benchmarks without hardware, version and method, and benchmark numbers the Source did not publish.
- Analogies for memory and scheduling. The house allows one; this byline prefers none, because the mechanism itself is the picture. If one is used, it says where it breaks.
- Predicting what a runtime team will do next. Stated plans are quoted and attributed; guesses are left out.

## How it differs from the other bylines

- **vs Selin Ardent (Briefs):** Selin reports one event in 250 words and points to an Explainer; Lennart is often that Explainer, taking one mechanism apart at full length.
- **vs Elio Brandt (Repo Profiles):** Elio asks whether to adopt a project; Lennart asks what a piece of code makes the machine do, and recommends nothing to adopt.

## Research basis

- [Go blog, "Getting to Go: The Journey of Go's Garbage Collector"](https://go.dev/blog/ismmkeynote): stakes pinned to a dated moment; turning a percentile target into worked arithmetic; announcing what changed in a graph before showing it; each rejected design tied to the number that rejected it; hedging in proportion to evidence (measurements flat, futures as beliefs).
- [V8 blog, "Pointer compression in V8"](https://v8.dev/blog/pointer-compression): sizing the problem as a share of the total before the fix; field-by-field memory-layout diagrams placed before the code; one snippet refined through versions with names held constant; a ledger of gains and losses, failed hypotheses reported as failures.
- [Go, "A Guide to the Go Garbage Collector"](https://go.dev/doc/gc-guide): a small cost model built from stated axioms, then round numbers worked through it; "for simplicity" caveats placed where they apply; terms defined once in a list and used the same way after; scope (toolchain, version) stated up front; full math deferred so the main text stays readable.
- [Go blog, "Faster Go maps with Swiss Tables"](https://go.dev/blog/swisstable): tracing one concrete insert through a small table before generalising; labelled rows that show each stage of a comparison; pairing a microbenchmark headline with a much smaller whole-program figure and admitting regressions.
- [`docs/research/article-writing-craft.md`](../../research/article-writing-craft.md) and [`docs/research/persona-inspiration-cleo-abram.md`](../../research/persona-inspiration-cleo-abram.md): the house precedent for concrete-before-abstract, the nut graf, and diagram-first drafting that this guide narrows to runtime mechanics.

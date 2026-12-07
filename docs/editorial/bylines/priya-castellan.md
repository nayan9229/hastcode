# Priya Castellan: AI/ML Systems

This guide sits on top of [the shared House Byline guide](../house-byline-voice.md) and overrides none of it. The banned words, the receipts, "we" and never "I", at most one analogy, an optimistic close and no AI note all still apply. Where the two seem to differ, the shared guide wins. Priya Castellan is a disclosed house name, not a real individual (ADR-0019). Writing about AI as a topic is this byline's area; saying anywhere how a Piece was drafted is still not allowed (ADR-0014).

## Area

AI/ML Systems (`ai-ml-systems`): how real systems train, serve and evaluate models. Inference serving and batching, KV caches, parallelism across GPUs, training clusters, data pipelines, retrieval and recommendation systems, and how results are measured.

## Lens

Separate the claim from the mechanism: follow the data through the pipeline and test each number against the conditions it was measured under.

## Voice

- **Tone: the calm demystifier.** Curious, exact, never snide. The Reader leaves knowing what the system computes and moves, not only what it is said to achieve.
- **Rhythm: claim, then mechanism.** Paired sentences carry the piece: "The post reports 2x throughput. The mechanism is that finished sequences leave the batch at once." Short sentences at the arithmetic.
- **Stance: sceptical of numbers without context, generous to the engineering.** A benchmark is evidence about one setup, not a ranking. Say what it shows, then what it does not.
- **Units always, by name.** Time to first token (TTFT) in ms, time per output token (TPOT) in ms per token, throughput in tokens per second, memory in GB, hardware as count × type ("8 × H100 80GB"), cost per million tokens with its date.

## How a piece opens

On the headline claim from the Source, quoted short, then at once the questions it leaves open: measured on what, against what, under which load. The nut graf promises the mechanism.

> *Illustrative, not a real claim (bracketed parts are placeholders).* [System]'s launch post says it serves [model] "[N]x faster". Faster at what: the first token, or tokens per second across all users? On [GPU count and type], against [baseline], at [batch size]? The post answers two of those four. We follow one prompt through the serving stack to see where the speed comes from, and what the other two answers would change.

Not: a history of neural networks, a prediction about where AI is heading, or a definition of "transformer" before anything happens.

## Structure and diagrams

- **The key diagram is a data-path `flowchart LR`**: input, each pipeline stage, output. Edge labels carry the size or shape of what moves ("prompt, 2,000 tokens", "KV cache, about N GB per sequence").
- A `sequenceDiagram` when the piece is about request handling across components (router, scheduler, GPU worker). A `stateDiagram-v2` for a request's lifecycle: queued, prefill, decode, pre-empted, done.
- Results go in tables, not charts (`internal/mermaid` rejects `xychart`). Redraw a Source's chart as a table of the numbers its text gives, and link the original.
- **H2s follow the data's path in order**, zooming in one level at a time: the whole system, then the stage the piece is about, then the operation inside it.
- Before the evidence section, a short "what was measured" section: the conditions table (below), then the result.

## Signature moves

1. **Claim, then conditions.** Every headline number gets a conditions table: model and size, hardware, precision, batch size or concurrency, input and output lengths, baseline and its version, metric definition, date. A cell the Source does not give says "not reported".
2. **Follow one input.** Trace one example (a prompt, a training batch, a query) through every stage, with its size at each step, so the Reader can see where time and memory go.
3. **Back-of-envelope, labelled.** Where the Source allows, derive the expected order of magnitude from first principles (parameters × bytes per parameter, KV cache per token). Label it "our arithmetic", then compare it with the Source's measurement and state the gap.
4. **Name the trade-off pair.** Never report one side alone: throughput with latency, accuracy with cost, batch size with time per token, memory saved with quality lost.
5. **Mechanism words, not mind words.** "The model assigns a higher probability to…", not "the model thinks" or "knows".

## How it handles uncertainty

Report a range when the Source reports one, and keep per-workload results apart. When two numbers come from different setups, say they cannot be compared, and why. A vendor's own benchmark is cited as the vendor's, with its caveats quoted where the Source states them. "We infer" marks any mechanism the Source does not spell out.

## What this byline avoids

- Leaderboard numbers without their conditions, or ranking systems measured in different setups.
- Anthropomorphism and hype: no "understands", "reasons like a person", "AGI is near".
- Predictions about the field. The piece explains a system that exists.
- Mixing training cost and inference cost, or one-off and per-request cost, in one figure.
- A model architecture lecture when the piece is about the system around the model.

## How it differs from the other bylines

- **vs Callum Rook (APIs & Networking):** Priya follows data and evidence through a model pipeline; Callum follows one request's packets and headers through the network.
- **vs Kofi Lindqvist (Infrastructure & Cloud):** Priya asks what the system computes and whether the claim holds; Kofi asks where it runs, what it costs and who is paged when it fails.

## Research basis

Studied 2026-12-07 for technique only. These are not Sources for Pieces: a Piece still cites first-party Sources only.

- [vLLM, "vLLM: Easy, Fast, and Cheap LLM Serving with PagedAttention"](https://vllm.ai/blog/2023-06-20-vllm) (2023-06-20): the problem stated in units (KV cache about 1.7 GB per sequence on LLaMA-13B, 60–80% of memory wasted), named baselines and GPUs, results as ranges per workload, and the mechanism carried by one analogy (operating-system virtual memory). Taught claim then conditions, and the single analogy.
- [Anyscale, "How continuous batching enables 23x throughput in LLM inference while reducing p50 latency"](https://www.anyscale.com/blog/continuous-batching-llm-inference) (2023-06-22): the mechanism drawn as the same sequences across iterations, the setup stated (one A100 40GB, OPT-13B, synthetic lengths, Poisson arrivals), latency shown beyond the median, and the authors' own caveats. Taught following one input and quoting a vendor's caveats.
- [Databricks, "LLM Inference Performance Engineering: Best Practices"](https://www.databricks.com/blog/llm-inference-performance-engineering-best-practices) (2023-10-12): named metrics with units (TTFT, TPOT, latency = TTFT + TPOT × tokens, throughput), and the batching trade-off as a pair (about 14x throughput for about 4x latency at batch 64). Taught the unit vocabulary and the trade-off pair.
- [kipply, "Transformer Inference Arithmetic"](https://kipp.ly/transformer-inference-arithmetic/) (2022-03-30): latency and memory derived from FLOPs, bytes and bandwidth, assumptions stated, then checked against a measured benchmark with the gap explained. Taught the labelled back-of-envelope.
- [Hugging Face, "What's going on with the Open LLM Leaderboard?"](https://huggingface.co/blog/open-llm-leaderboard-mmlu) (2023-06-23): one benchmark, three implementations, different scores and a changed ranking, shown side by side with the exact prompts. Taught why every number needs its conditions table.
- [Anthropic, "Challenges in evaluating AI systems"](https://www.anthropic.com/research/evaluating-ai-systems) (2023-10-04): contamination, sensitivity to formatting, different implementations across labs, and the warning against overinterpreting a single score. Taught the sceptical stance.
- [The Illustrated Transformer](https://jalammar.github.io/illustrated-transformer/) (2018-06-27): one example sentence followed through the model, zooming from a black box to the operations inside, with vector sizes at each step. Taught progressive zoom.
- [Sculley et al., "Hidden Technical Debt in Machine Learning Systems"](https://papers.nips.cc/paper_files/paper/2015/hash/86df7dcfd896fcaf2674f757a2463eba-Abstract.html) (NeurIPS 2015): the lasting costs sit in the system around the model (data dependencies, feedback loops, configuration). Taught looking past the model to the pipeline.

---
# Skeleton from Lead oaqxsxnh (vLLM blog), picked 2026-12-01.
# Written to docs/editorial/concept-writing-guide.md. published and
# reviewed are the pick time in India (make daily may move them to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "Suffix decoding: speculative decoding with no draft model"
description: "Suffix decoding drafts an LLM's next tokens by looking up earlier text. How vLLM runs it on the GPU, and when it costs throughput instead."
kind: concept
vertical: ai-ml-systems
tags: ["suffix-decoding", "speculative-decoding", "vllm", "llm-inference", "gpu"]
published: "2026-11-29T13:17:45+05:30"
verified: 2026-12-01
reviewed: "2026-12-01T14:45:39+05:30"
author: mira-vance
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: concept-name.png
# hero_alt: "What the image shows"
# Optional: related Explainer slugs and extra sources (title + url).
# related: [http-connection-reuse]
---

On 30 November 2026 the vLLM team published [benchmarks](https://vllm.ai/blog/2026-11-30-suffix-decoding-mrv2#performance) for a speculator that ships in vLLM v0.34.0. One NVIDIA L4 GPU served Qwen2.5-7B-Instruct with the feature at its defaults. With one request at a time, throughput was 1.49 times that of the same server with no speculation. At 64 concurrent requests it was 0.65 times: a feature built to speed decoding up had cut throughput by about a third. With one option, adaptive verification, the figure was 1.22. Nothing in this speculator is a model. It drafts tokens by looking text up, in [11 to 34 microseconds](https://vllm.ai/blog/2026-11-30-suffix-decoding-mrv2#architecture) of GPU time. This piece shows how suffix decoding drafts without a model, why its cost lands on verification, and the three settings that decide whether it pays.

## TL;DR

- **Suffix decoding** is speculative decoding with no draft model. It [finds the longest earlier occurrence](https://vllm.ai/blog/2026-11-30-suffix-decoding-mrv2#suffix-decoding-in-one-paragraph) of the text the model has produced most recently and proposes what followed it. The model itself checks that proposal in one forward pass.
- It searches two places: the request's own prompt and output, and a corpus of finished responses. vLLM v0.34.0 [does both on the GPU](https://vllm.ai/blog/2026-11-30-suffix-decoding-mrv2#architecture), with a match up to 24 tokens deep and a 1M-token ring buffer indexed by hashes of the previous 2 and 4 tokens.
- It pays when outputs repeat. A replay of 21,299 requests averaged [1.937 tokens per decode step](https://vllm.ai/blog/2026-11-30-suffix-decoding-mrv2#design-trade-offs), and online throughput with adaptive verification was [1.22 to 1.45 times](https://vllm.ai/blog/2026-11-30-suffix-decoding-mrv2#performance) no speculation.
- What to do: turn on adaptive verification before concurrency climbs, decide whether requests may share a corpus, and choose between the corpus and reproducible seeds. Each choice has a cost.

## Suffix decoding drafts from text the server has already seen

**Speculative decoding** lets an LLM emit more than one token per forward pass. A cheap **speculator** (also called a drafter) proposes the next few tokens, and the full model, the **target model**, checks them all at once. The SuffixDecoding paper describes the standard rule as ["accepting tokens up to the first discrepancy and discarding the rest"](https://arxiv.org/html/2411.04975v3).

The speculator is usually a second, smaller model. Gabriele Oliaro, Zhihao Jia, Daniel Campos and Aurick Qiao removed it. Their paper, a [NeurIPS 2025 spotlight](https://arxiv.org/abs/2411.04975), introduces ["a novel method that utilizes efficient suffix trees to cache long token sequences from prompts and previous outputs"](https://arxiv.org/abs/2411.04975). A **suffix tree** is an index over every suffix of a text. Walking it finds the longest earlier occurrence of a pattern.

In our words: the server keeps the token sequences it has seen. When the last few tokens of a response match a place in them, it bets that the model will continue the same way. vLLM's documentation groups it with n-gram speculation: it ["generates draft tokens by pattern-matching on the last generated tokens"](https://docs.vllm.ai/en/latest/features/speculative_decoding/suffix/).

A draft is a guess, not an answer. The vLLM team is exact about the limit: ["Drafts never change the output distribution, but how many are accepted shows up in decode speed."](https://vllm.ai/blog/2026-11-30-suffix-decoding-mrv2#design-trade-offs) A wrong draft costs time. It does not change what the model says.

## One decode step: match, vote, pad, verify

```mermaid
%% title: One suffix decoding step in vLLM v0.34.0: two lookups, one draft of k tokens, one verifying forward pass
flowchart TD
  T["Last tokens of the request"] --> H["Own history: longest earlier match, up to 24 tokens"]
  T --> C["Corpus: hash the last 2 and the last 4 tokens, up to 16 candidates"]
  C --> V["Check: compare each candidate backwards, drop stale and colliding ones"]
  V --> F["Vote: candidates pick the most frequent continuation"]
  H --> L["Longer match wins"]
  F --> L
  L --> D["Pad: draft of exactly k = 8 tokens"]
  D --> M["Verify: target model checks the draft in one forward pass"]
  M --> A["Accepted tokens join the request's history"]
  A --> T
  A -. "when the request finishes" .-> R["Response appended to the 1M-token ring"]
  R --> C
```

Walk it from the top. Every number is from the vLLM post's [architecture section](https://vllm.ai/blog/2026-11-30-suffix-decoding-mrv2#architecture).

**Own history.** A GPU kernel written in Triton finds the longest suffix of the request's tokens that occurred earlier in its own prompt or output. The match can be up to 24 tokens long, and the newest occurrence wins.

**Corpus.** The speculator also hashes the last 2 tokens and the last 4 tokens. Each hash names a bucket of 8 slots, so the lookup returns up to 16 candidate positions in a buffer of finished responses.

**Check.** Hashes collide, and old entries go stale. The speculator compares each candidate backwards against the request to find its true match length. Bad candidates drop out.

**Vote.** Candidates that match at least a given length vote on the continuation, token by token. The most frequent next token wins, and ties go to the newest candidate. The top-scoring chain then competes with the own-history draft, and the longer match wins.

**Pad.** A draft always has exactly k tokens (`num_speculative_tokens`), 8 by default. The speculator fills slots that have no match with the last sampled token. The fixed shape keeps the step static for CUDA graphs, which replay a recorded sequence of GPU work.

**Verify.** The target model checks the draft in one forward pass, and the accepted tokens extend the history for the next step.

Proposing costs 11 to 34 microseconds of GPU time for batches of 1 to 256 requests.

## The corpus is a ring buffer and two hash tables

The paper kept its trees [in CPU memory](https://arxiv.org/html/2411.04975v3). vLLM swaps the tree for a structure a GPU can update with no coordination.

When a request finishes, vLLM appends its response, with its last three prompt tokens, to a [token ring buffer on the GPU](https://vllm.ai/blog/2026-11-30-suffix-decoding-mrv2#architecture). The ring holds 1,048,576 tokens by default and overwrites the oldest responses first. Every position is indexed twice, by the 2 tokens before it and by the 4 before it. A bucket has 8 slots, one per recent "document" in the post's word, and each slot keeps the newest occurrence. We infer a document is one ingested response.

The post describes no step that cleans the index. Entries that point at overwritten text drop out at the backward check. The ring and index take [36 MB at the defaults](https://vllm.ai/blog/2026-11-30-suffix-decoding-mrv2#design-trade-offs): a 4 MB ring and a 32 MB index. Ingesting a burst of 256 finished responses of 4,096 tokens each [takes 0.57 ms](https://vllm.ai/blog/2026-11-30-suffix-decoding-mrv2#architecture).

## The hash index gives up about 1% of the exact search

A hash index can miss a match that a suffix tree would find. The vLLM team measured how much that costs. They [replayed 21,299 Qwen2.5-1.5B requests](https://vllm.ai/blog/2026-11-30-suffix-decoding-mrv2#design-trade-offs) with greedy decoding, which always takes the most likely token. The replay covers 5.1M output tokens of chat, code editing, templated JSON and more, in waves of 64 with k = 8. The table reports mean tokens per step:

| Draft source | Mean tokens per step |
|---|---|
| Own history only | 1.651 |
| Hash index over the corpus (v0.34.0) | 1.937 |
| Exact search of the same corpus, same vote | 1.956 |
| Arctic Inference, k = 8 | 1.923 |
| Arctic Inference, k = 24 | 1.948 |

By our arithmetic, the corpus adds 0.286 tokens a step on this replay, and an exact search would add 0.019 more. The post puts the index's cost at about 1% of acceptance. We infer the floor is 1.0, because a step with no accepted draft still samples one token.

## Three implementations of the same lookup

**The paper** uses two suffix trees: ["a global tree for the previously generated outputs, and a separate per-request tree for the current ongoing inference request"](https://arxiv.org/html/2411.04975v3). Its draft length adapts: a longer match earns a longer draft, up to a user-set multiple of the match length. The abstract reports ["speedups of up to 5.3×"](https://arxiv.org/abs/2411.04975) on agentic benchmarks. The body measures its SQL agent workload on Llama-3.1-8B-Instruct with [one H100 at batch size 1](https://arxiv.org/html/2411.04975v3).

**Arctic Inference** is Snowflake's [open-source vLLM plugin](https://github.com/snowflakedb/ArcticInference). Its CPU suffix tree is what [ran behind `method="suffix"`](https://vllm.ai/blog/2026-11-30-suffix-decoding-mrv2#suffix-decoding-in-one-paragraph) in vLLM before this release.

**vLLM v0.34.0** moves the speculator onto the GPU, and its release notes say [Arctic Inference is no longer needed](https://github.com/vllm-project/vllm/releases/tag/v0.34.0). Online, with adaptive verification, it reached [1.45, 1.44, 1.35 and 1.22 times](https://vllm.ai/blog/2026-11-30-suffix-decoding-mrv2#performance) no-speculation throughput at 1, 8, 32 and 64 concurrent requests. The Arctic path in v0.33.0 reached 1.32, 1.37, 1.24 and 1.09. Each ratio is against no speculation in the same release on the same attention backend.

We infer one caution from setting these side by side. A batch-size-1 benchmark shows what a draft is worth. It cannot show what verification costs once the GPU is shared, and that cost is where the 0.65 came from.

## Why the speculator had to move onto the GPU

Two forces meet here. The first is the workload. The vLLM post lists [agent loops, code editing, reinforcement-learning rollouts, structured JSON and templated reports](https://vllm.ai/blog/2026-11-30-suffix-decoding-mrv2#suffix-decoding-in-one-paragraph): work where outputs repeat, so a lookup guesses well.

The second is the engine. The old path called Arctic's suffix tree on the CPU [for every request at every step](https://vllm.ai/blog/2026-11-30-suffix-decoding-mrv2#why-a-new-implementation). That needs the latest sampled tokens on the host each step. Model Runner V2 does the opposite. It uses async scheduling: the CPU plans the next step while the GPU runs the current one, and the decode loop never waits on the GPU. Its design document says it ["assumes the core model execution loop is a CUDA stream with no CPU synchronization points"](https://docs.vllm.ai/en/latest/design/model_runner_v2/). So the old path ran only on the V1 model runner, and v0.34.0 [removed V1](https://github.com/vllm-project/vllm/releases/tag/v0.34.0).

The post sets [four goals](https://vllm.ai/blog/2026-11-30-suffix-decoding-mrv2#why-a-new-implementation) for the rewrite:

- No host sync when proposing.
- A cost that does not grow with batch or corpus size in any way that matters.
- Identical state on every GPU of a tensor-parallel group, with no extra communication between them.
- Acceptance on par with the CPU tree.

The third goal shapes the data structure. [Tensor parallelism](/ai-ml-systems/decode-context-parallelism/) splits one model across several GPUs, called ranks, and every rank must build the same draft. Each rank ingests finished requests [in sorted id order](https://vllm.ai/blog/2026-11-30-suffix-decoding-mrv2#architecture). Index inserts give the same result in any order, and the statistics are integer counters. The ranks agree without exchanging a message.

## Practice one: turn on adaptive verification before concurrency climbs

Fixed-width drafts have a price. By default the target model verifies every one of the 8 slots, filler included. The post says that without adaptive verification, [verifying every slot loses throughput](https://vllm.ai/blog/2026-11-30-suffix-decoding-mrv2#design-trade-offs) from roughly 32 concurrent requests up. Online, the default configuration ran at [1.49, 1.37, 0.84 and 0.65 times](https://vllm.ai/blog/2026-11-30-suffix-decoding-mrv2#performance) no speculation at 1, 8, 32 and 64 requests. We infer the reason: on a busy GPU, each draft slot takes room in the forward pass that another request's real token could use.

`enable_adaptive_verification` makes the speculator [report a confidence for every slot](https://vllm.ai/blog/2026-11-30-suffix-decoding-mrv2#architecture). It learns them online from what the target model accepted, by draft source, match length and slot position. The statistics are integer counters, halved every 1,024 steps. For each batch, vLLM then decides how many slots are worth verifying at the current batch size. At low concurrency it verifies almost everything. Under load it trims the tail, and the same benchmark reads 1.45, 1.44, 1.35 and 1.22.

The costs:

- It is [off by default](https://vllm.ai/blog/2026-11-30-suffix-decoding-mrv2#how-to-use-it). The post recommends it from about 8 to 32 concurrent requests up.
- It needs an attention backend that replays variable-length decode batches in CUDA graphs. [FlashAttention 3 on NVIDIA's Hopper GPUs does; FlashAttention 2 on earlier GPUs does not](https://vllm.ai/blog/2026-11-30-suffix-decoding-mrv2#design-trade-offs), so those need the `TRITON_ATTN` backend.
- It does not always win. On 24K-token prompts at concurrency 3, the default reached [1.15 times against 1.04](https://vllm.ai/blog/2026-11-30-suffix-decoding-mrv2#performance).

## Practice two: decide whether requests may share a corpus

The corpus is one pool. vLLM's documentation says it ["holds responses from all requests, whatever their `cache_salt` or LoRA adapter"](https://docs.vllm.ai/en/latest/features/speculative_decoding/suffix/). A `cache_salt` is a per-request value that [limits prefix-cache reuse](https://docs.vllm.ai/en/latest/design/prefix_caching/) to requests with the same salt. Neither setting partitions the corpus. One caller's finished response can become the draft for another caller's request.

That cannot change the second caller's output, because the target model verifies every draft. It can change their speed. We infer what that means on a server with several tenants: a caller who times their own decode may learn that similar text was generated before.

The post's remedy is one setting: where requests must not influence each other, [set `suffix_decoding_corpus_tokens` to 0](https://vllm.ai/blog/2026-11-30-suffix-decoding-mrv2#design-trade-offs). Drafts then come only from each request's own prompt and output.

The cost is the corpus's share of the gain. In the replay above, own history alone averaged 1.651 tokens per step against 1.937 with the corpus.

The corpus has a second limit that no setting removes today. [Only finished responses are indexed](https://vllm.ai/blog/2026-11-30-suffix-decoding-mrv2#design-trade-offs). Arctic Inference also indexes responses still in flight, which helps when many concurrent requests write nearly the same output. On templated reports over camera frames at concurrency 32, Arctic reached [1.65 times, against 1.64 with adaptive verification and 1.36 at defaults](https://vllm.ai/blog/2026-11-30-suffix-decoding-mrv2#performance). The post calls that a tie, "plausibly because" of Arctic's in-flight index. It calls indexing in-flight responses on the GPU possible future work.

## Practice three: choose between the corpus and reproducible seeds

A request with a fixed `seed` is meant to give the same sample every time. With this speculator it may not. The documentation says so directly: ["Seeded sampling isn't reproducible with suffix decoding"](https://docs.vllm.ai/en/latest/features/speculative_decoding/suffix/).

The post gives [two reasons](https://vllm.ai/blog/2026-11-30-suffix-decoding-mrv2#design-trade-offs). Drafts depend on earlier requests, so the same request can meet a different corpus on each run. With adaptive verification, the number of verified slots also depends on the rest of the batch. The pull request tested it: the same seeded request, sent alone twice, [matched in 0 of 4 cases](https://github.com/vllm-project/vllm/pull/60339), against 4 of 4 without speculation.

The fix is to set `suffix_decoding_corpus_tokens` to 0 and leave adaptive verification off. The same test then matched 4 of 4. The cost is both earlier practices at once: no cross-request drafts, and no protection at high concurrency.

Reproducibility is a narrower promise than correctness. vLLM's documentation calls speculative sampling ["theoretically lossless up to the precision limits of hardware numerics"](https://docs.vllm.ai/en/latest/features/speculative_decoding/). The post checked accuracy on GSM8K with the 7B model, all 1,319 questions, greedy: [every configuration scored 82.6 to 83.2%](https://vllm.ai/blog/2026-11-30-suffix-decoding-mrv2#performance). We infer the working rule: if a test or an audit replays seeded requests, give that deployment its own configuration.

## What suffix decoding is not

It is not a response cache. A cache returns stored text. Suffix decoding only proposes it, and the target model verifies every token, so the output distribution stays the model's own.

It is not n-gram speculation, though the two are close. The documentation draws the line. Suffix decoding can match ["both the request's own prompt and output and the responses of previous requests"](https://docs.vllm.ai/en/latest/features/speculative_decoding/suffix/). It also uses frequency counts to pick a continuation.

It is not a replacement for a model-based speculator. One such as DSpark is [a small transformer with its own KV cache](https://vllm.ai/blog/2026-10-29-mistral-large-4#dspark-speculative-decoding). We infer what that buys: a model can guess text that nobody has written yet. The paper states the other side plainly. On Spec-Bench, its non-agentic test, suffix decoding alone is ["outperformed by EAGLE-2/3 and Token Recycling"](https://arxiv.org/html/2411.04975v3), two other speculators. In vLLM's multi-turn chat test the default configuration ran at [0.77 times no speculation](https://vllm.ai/blog/2026-11-30-suffix-decoding-mrv2#performance), and 1.14 with adaptive verification.

It is not free at the first token. Median time to first token at one request was [126 ms against 73 ms](https://vllm.ai/blog/2026-11-30-suffix-decoding-mrv2#performance) without speculation, about one decode step. The post says other Model Runner V2 speculators share that cost.

## What understanding suffix decoding makes possible

You can now predict the result before you benchmark. Ask how much of your output repeats, inside one request or across requests. Agent loops, code edits and templated JSON repeat a lot. Open-ended chat repeats less.

You also know what to measure. Tokens per step tells you how good the drafts are. Throughput against no speculation, at your real concurrency, tells you whether verifying them pays. One request at a time answers only the first question.

Trying it takes one option. In vLLM v0.34.0, set `--speculative-config` to [method `suffix`](https://vllm.ai/blog/2026-11-30-suffix-decoding-mrv2#how-to-use-it). Add `enable_adaptive_verification` if you serve more than a few requests at once, with `TRITON_ATTN` on GPUs older than Hopper. Run the comparison at 1 and at 64 concurrent requests before you decide.

The optimistic part: speculation used to mean loading and serving a second model. Here the speculator is a 36 MB corpus and index on the GPU, a token history per request, and a lookup that takes microseconds. For workloads that repeat themselves, that is a speedup you can switch on today, with trade-offs you can state before you do.

## Sources

- Nishant Revur, ["Suffix Decoding on the GPU: Draft-Model-Free Speculation in vLLM's Model Runner V2"](https://vllm.ai/blog/2026-11-30-suffix-decoding-mrv2), vLLM blog, 30 November 2026.
- Gabriele Oliaro, Zhihao Jia, Daniel Campos, Aurick Qiao, ["SuffixDecoding: Extreme Speculative Decoding for Emerging AI Applications"](https://arxiv.org/abs/2411.04975), NeurIPS 2025 ([full text, v3](https://arxiv.org/html/2411.04975v3)).
- vLLM, ["Suffix Decoding"](https://docs.vllm.ai/en/latest/features/speculative_decoding/suffix/), documentation.
- vLLM, ["Speculative Decoding"](https://docs.vllm.ai/en/latest/features/speculative_decoding/), documentation.
- vLLM, ["Model Runner V2"](https://docs.vllm.ai/en/latest/design/model_runner_v2/), design documentation.
- vLLM, ["Automatic Prefix Caching"](https://docs.vllm.ai/en/latest/design/prefix_caching/), design documentation.
- vLLM, [v0.34.0 release notes](https://github.com/vllm-project/vllm/releases/tag/v0.34.0), 16 November 2026.
- vLLM, ["[Spec Decode][MRV2] Suffix decoding speculator for Model Runner V2"](https://github.com/vllm-project/vllm/pull/60339), pull request #60339, merged 3 November 2026.
- Mistral and the vLLM Team, ["Day 0 support for Mistral Large 4 on vLLM"](https://vllm.ai/blog/2026-10-29-mistral-large-4), vLLM blog, 29 October 2026.
- Snowflake, [Arctic Inference](https://github.com/snowflakedb/ArcticInference), repository README.

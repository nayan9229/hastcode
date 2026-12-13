---
# Skeleton from Lead pn6d7mli (Cloudflare blog), picked 2026-12-13.
# Follows docs/editorial/case-study-writing-guide.md; the Author's check list
# is in the review queue. published and reviewed are the pick time in India (make daily may move them to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "Infire: how Cloudflare splits LLM prefill and decode in Rust"
description: "Infire's servers hand off 64-token FP8 KV pages over RDMA so prefill stops stalling decode, with no authentication between them."
kind: case-study
vertical: ai-ml-systems
tags: ["llm-inference", "disaggregated-inference", "kv-cache", "rdma", "cloudflare"]
published: "2026-12-13T19:05:30+05:30"
verified: 2026-12-13
reviewed: "2026-12-13T19:26:18+05:30"
author: priya-castellan
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: system-name.png
# hero_alt: "What the image shows"
# Optional: related Explainer slugs and extra sources (title + url).
related: [disaggregated-inference, decode-context-parallelism]
---

Cloudflare's benchmark has its Rust inference engine, Infire, running [up to ~44% faster prefill and ~14% faster decode than SGLang 0.5.18](https://blog.cloudflare.com/open-sourcing-infire/#tuning-for-newer-models-and-gpus) at higher concurrency. In the same post, Cloudflare writes ["we don’t currently plan to use it for new model deployments."](https://blog.cloudflare.com/open-sourcing-infire/) Faster under which load, against which setup, and why step back from it? We follow one request through Infire's split prefill and decode servers to see what each GPU computes and moves, and what the design costs.

## TL;DR

- Infire is Cloudflare's [inference engine written in Rust](https://github.com/cloudflareresearch/infire), now open source under Apache 2.0 [as a reference implementation](https://blog.cloudflare.com/open-sourcing-infire/#open-sourcing-infire). Its disaggregated mode runs prefill and decode on [separate servers of 8 × H200 GPUs](https://blog.cloudflare.com/open-sourcing-infire/#prefill-decode-pd-disaggregation).
- Cloudflare split them because [prefill is usually compute-bound while decode is limited by memory bandwidth](https://blog.cloudflare.com/open-sourcing-infire/#prefill-decode-pd-disaggregation). On shared GPUs, prefill work delays decoding.
- A router [sends each request to both servers](https://blog.cloudflare.com/open-sourcing-infire/#prefill-decode-pd-disaggregation). Decode tells prefill where the cache should land. Prefill writes 64-token FP8 pages of KV cache into decode's GPU memory over RDMA, through Mooncake, and hands over the first token.
- The price is [no application-layer authentication](https://blog.cloudflare.com/open-sourcing-infire/#prefill-decode-pd-disaggregation) between the servers, and an engine Cloudflare does not currently plan to use for new model deployments. The surprise: Workers AI's [roughly 3x drop in p90 time per token](https://blog.cloudflare.com/open-sourcing-infire/#prefill-decode-pd-disaggregation) came with disaggregated serving, and Cloudflare does not say Infire produced it.

## One request across a router and two 8-GPU servers

The diagram is ours, redrawn from the text of Cloudflare's post and Infire's [disaggregation docs](https://github.com/cloudflareresearch/infire/blob/main/docs/disagg-pd.md); Cloudflare's own sequence diagram is in [the original](https://blog.cloudflare.com/open-sourcing-infire/#prefill-decode-pd-disaggregation). Read it top to bottom. The router fans one request out to both servers. Prefill builds the cache while decode works out where to receive it. One RDMA transfer moves the cache, and decode streams the answer back. Steps 1 to 5 below walk the numbered messages in order.

```mermaid
%% title: One completion request through Infire's disaggregated prefill and decode (redrawn from Cloudflare's description)
sequenceDiagram
  participant C as Client
  participant R as Router (any node)
  participant P as Prefill server (8 × H200, TP4/PP2)
  participant D as Decode server (8 × H200, TP8/PP1)
  C->>R: 1. OpenAI-compatible completion request
  R->>P: 1. Request, request ID, sampling seed
  R->>D: 1. Same request, same ID and seed
  Note over P: 2. Tokenize, fill the KV cache, sample first token y0
  Note over D: 3. Tokenize the same prompt, count 64-token pages
  D->>P: 3. PUT destination: layout, token digest, Mooncake endpoint, page addresses
  P->>D: 4. FP8 KV pages, GPU to GPU over RDMA (Mooncake)
  P->>D: 4. Transfer receipt carrying y0
  Note over P: 5. Release the KV pages
  D->>R: 5. Stream y0, then y1 onward
  R->>C: 5. Stream the response
```

## Why prefill and decode stopped sharing GPUs

Infire started from one idea: ["higher throughput per GPU could let us serve the same workload with fewer GPUs without sacrificing latency."](https://blog.cloudflare.com/open-sourcing-infire/) At launch in 2025 it [powered Llama 3.1 8B on Workers AI](https://blog.cloudflare.com/cloudflares-most-efficient-ai-inference-engine/), a model that [only required one GPU](https://blog.cloudflare.com/open-sourcing-infire/#tuning-for-newer-models-and-gpus). The models that followed did not fit that shape.

Kimi K2.5 is a mixture-of-experts (MoE) model, whose layers hold many expert sub-networks: each token [picks several experts and combines them](https://blog.cloudflare.com/open-sourcing-infire/#tuning-for-newer-models-and-gpus). It uses Multi-head Latent Attention (MLA), which caches ["a compact latent KV vector and positional key"](https://blog.cloudflare.com/open-sourcing-infire/#tuning-for-newer-models-and-gpus) per token instead of full keys and values per head. Kimi K2.7 Code uses a compatible architecture.

A request to such a model runs in two phases. Prefill reads the whole prompt in one pass and fills the KV cache, the stored keys and values of every prompt token. Decode then produces one token per step and rereads that cache each time. In Cloudflare's words, ["prefill is usually compute-bound, while decode is usually limited by memory bandwidth."](https://blog.cloudflare.com/open-sourcing-infire/#prefill-decode-pd-disaggregation) On shared GPUs, "prefill work can delay decoding, leaving some GPU power unused."

The people who paid were users watching tokens stream. Before Workers AI split the phases, its p90 time per token was ["~100 ms with high variance"](https://blog.cloudflare.com/high-performance-llms/#prefill-decode-pd-disaggregation). Our explainer on [disaggregated inference](/ai-ml-systems/disaggregated-inference/) covers the general pattern.

## Shared GPUs, CPU staging, or someone else's engine

Four choices shape the design. The post argues some outright and implies the rest.

- **Keep both phases on the same GPUs.** Rejected for the interference above. Split, each server can be [tuned for its role, scaled independently and run on different hardware](https://blog.cloudflare.com/open-sourcing-infire/#prefill-decode-pd-disaggregation).
- **Stage the cache through CPU memory.** Infire moves KV data GPU to GPU ["over the network via RDMA, without staging it in CPU memory"](https://blog.cloudflare.com/open-sourcing-infire/#prefill-decode-pd-disaggregation), as SGLang's disaggregated setup does. The post measures no staged path. We infer staging would add a copy out of GPU memory and another back in, on every request.
- **Send the cache in BF16.** Infire's disaggregation only supports FP8, ["halving those sizes and ideal times."](https://blog.cloudflare.com/open-sourcing-infire/#prefill-decode-pd-disaggregation)
- **Build on SGLang or vLLM.** Cloudflare first built its own because building in Rust ["gave us better control over batching, memory use, and CUDA kernels."](https://blog.cloudflare.com/open-sourcing-infire/) The launch post reported [up to 7% faster inference than vLLM 0.10.0](https://blog.cloudflare.com/cloudflares-most-efficient-ai-inference-engine/) on an unloaded H100 NVL. In a ShareGPT test at concurrency 200, Infire's CPU load was 25% against vLLM's 140%.

The deciding argument for the split was the hardware: two phases that load the GPU in different ways run better apart. The engine choice has since reversed. Infire is now ["a generation behind other popular inference engines"](https://blog.cloudflare.com/open-sourcing-infire/) in newer models and serving features, while SGLang and vLLM "have large contributor communities."

## Step 1: the router sends one request to both servers

The router, `infire-server-router`, accepts [OpenAI-compatible completion requests over HTTP](https://blog.cloudflare.com/open-sourcing-infire/#prefill-decode-pd-disaggregation). "For each request, it generates a request ID and supplies a sampling seed unless the client provides one." It forwards the request to both the prefill and decode servers, and it can run on any node.

The router does not tell a server which phase to run. The phase comes from [each process's `--execution-mode` flag](https://github.com/cloudflareresearch/infire/blob/main/docs/disagg-pd.md#router), not the request body. On success the router [waits for both servers' headers](https://github.com/cloudflareresearch/infire/blob/main/docs/disagg-pd.md#router-proxy) and forwards decode's status, headers and body. A prefill error returns `502`, and a decode error keeps its own status.

We infer the shared seed is what lets two processes sample one answer: prefill samples the first token, decode samples the rest, and both draw from the same random sequence. The post does not say so.

The docs say the router [sends both requests concurrently](https://github.com/cloudflareresearch/infire/blob/main/docs/disagg-pd.md#prefill-and-transfer). So decode prepares its side [while prefill works](https://blog.cloudflare.com/open-sourcing-infire/#prefill-decode-pd-disaggregation), not after.

## Step 2: prefill fills the cache on TP4/PP2

Both servers run on [dedicated machines with 8 × H200 GPUs each](https://blog.cloudflare.com/open-sourcing-infire/#prefill-decode-pd-disaggregation), arranged differently: prefill as TP4/PP2, decode as TP8/PP1. Tensor parallelism (TP) splits each layer's matrices across GPUs, which exchange partial results at every layer. Pipeline parallelism (PP) gives each group of GPUs a slice of the layers. So prefill is two stages of four GPUs; decode is one stage of eight.

Cloudflare [improved prefill's pipeline parallelism](https://blog.cloudflare.com/open-sourcing-infire/#tuning-for-newer-models-and-gpus) "by interleaving requests so different GPU stages could work concurrently." The docs also set a larger batch token budget for prefill: [16,384 tokens against decode's 4,096](https://github.com/cloudflareresearch/infire/blob/main/docs/disagg-pd.md#deployment). We infer the reason for the two shapes. A pipeline adds a stage hop that decode would pay on every token, while prefill's long prompts keep both stages busy once requests interleave.

Prefill [tokenizes the prompt, fills the KV cache and samples the first output token](https://blog.cloudflare.com/open-sourcing-infire/#prefill-decode-pd-disaggregation), y0. The memory it fills was prepared earlier: "At startup, Infire preallocates GPU memory for KV cache pages and registers it for RDMA." We infer the startup registration keeps memory setup off each request's path.

## Step 3: decode asks prefill where the cache should land

While prefill works, decode ["independently tokenizes the same input to determine how many cache pages the prompt needs"](https://blog.cloudflare.com/open-sourcing-infire/#prefill-decode-pd-disaggregation). It [reserves those pages](https://github.com/cloudflareresearch/infire/blob/main/docs/disagg-pd.md#decode-bootstrap), then sends prefill `PUT /prefills/<request-id>/destination`.

The post's example body describes the receiving cache exactly. Its layout says `cache_dtype` `fp8_e4m3`, `tokens_per_page` 64, `layer_count` 61, `row_bytes` 576 and `page_bytes` 2,248,704, on `tensor_parallel_size` 8. A `mooncake` block adds decode's transfer endpoint and the GPU address of each reserved page, rank by rank.

Prefill checks before it sends anything. ["Only the KV cache corresponding to the prompt can be transferred"](https://blog.cloudflare.com/open-sourcing-infire/#prefill-decode-pd-disaggregation), and the request ID links the destination to the prefill request. Infire "compares prompt token counts and a digest of token IDs in order" and "checks that the destination KV-cache layout is compatible." The docs list what gets rejected: [a mismatched dtype, row width, page size or layer range, and an unsupported rank topology](https://github.com/cloudflareresearch/infire/blob/main/docs/disagg-pd.md#kv-transfer).

We infer why decode asks, rather than prefill pushing. Decode owns the destination memory, so it reserves pages first and names them. The checks matter too. When Workers AI's SGLang deployment let decode [read pages prefill never filled](https://blog.cloudflare.com/kv-cache-exposure-remediation/), the reply came back as a success ([our case study](/ai-ml-systems/workers-ai-kv-cache-exposure/)). Cloudflare's Infire post draws no link to that incident; the comparison is ours.

## Step 4: 64-token FP8 pages cross over RDMA

Remote direct memory access (RDMA) lets one machine's network card write into another machine's memory without either CPU copying the data. Infire relies on [Mooncake's Transfer Engine](https://blog.cloudflare.com/open-sourcing-infire/#prefill-decode-pd-disaggregation) for this. [Mooncake](https://github.com/kvcache-ai/Mooncake) is the serving platform for Kimi, and its Transfer Engine handles data movement. The post notes Mooncake is written in C++, so Cloudflare wrote [Rust bindings](https://docs.rs/mooncake-rs/) for it. Each server process advertises a Mooncake endpoint, an IP address and port.

The unit of transfer is the page. One page in the example holds 64 tokens across all 61 layers at 576 bytes per token per layer. Our arithmetic: 64 × 61 × 576 = 2,248,704 bytes, exactly the `page_bytes` the body declares.

The receipt in the post shows what page granularity costs. For a 2-token prompt it reports `transferred_bytes` of 17,989,632. Our arithmetic: that is 8 × 2,248,704. We infer one whole page went to each of the eight decode GPUs, so even a tiny prompt moves about 18 MB.

The docs add that each process runs [one transfer engine](https://github.com/cloudflareresearch/infire/blob/main/docs/disagg-pd.md#startup), with [up to four request batches in flight](https://github.com/cloudflareresearch/infire/blob/main/docs/disagg-pd.md#transfer-lifecycle), each spanning all eight destination GPUs.

## What a long prompt moves, in bytes and milliseconds

Cloudflare gives the sizes for Kimi K2.7 Code. A BF16 cache ["totals about 4.50 GB for 8k prompt tokens"](https://blog.cloudflare.com/open-sourcing-infire/#prefill-decode-pd-disaggregation) and 144 GB for 256k tokens, across 8 H200 GPUs. Over eight 400 Gb/s InfiniBand links, fully used, the theoretical transfer times are 11.2 ms and 360 ms.

Our arithmetic reproduces both sizes. Take 2 bytes per BF16 value, 576 values per token per layer and 61 layers: 70,272 bytes per token. Multiply by 8,000 tokens and by 8 GPUs and you get 4.50 GB; 256,000 tokens gives 144 GB. The figures match only if a full copy of the cache sits on each of the eight GPUs. We infer the compact MLA cache is replicated across tensor-parallel ranks, the redundancy [decode context parallelism](/ai-ml-systems/decode-context-parallelism/) exists to remove.

The link speed checks out too. Eight links at 400 Gb/s carry 3,200 Gb/s, or 400 GB/s. That gives about 11.2 ms for 4.50 GB and 360 ms for 144 GB.

Infire sends FP8, so halve everything. Our arithmetic: about 2.25 GB and 5.6 ms for an 8,000-token prompt, and 72 GB and 180 ms at 256,000 tokens. Cloudflare notes that actual times depend on other factors.

## Step 5: decode streams, prefill frees its pages

Prefill answers the `PUT` with a [transfer receipt](https://blog.cloudflare.com/open-sourcing-infire/#prefill-decode-pd-disaggregation): tokens moved, bytes moved, and `first_token`, the y0 it sampled. Decode emits y0 and generates from y1 onward, unless the response ends at y0. The answer streams back through the router to the client.

In Cloudflare's words, ["once the KV cache transfer succeeds, the prefill server releases its KV cache pages."](https://blog.cloudflare.com/open-sourcing-infire/#prefill-decode-pd-disaggregation) Prefill's memory is then free for the next prompt.

A request whose destination never arrives holds memory longer. Infire ["retains the completed cache for up to 300 seconds before releasing those pages"](https://blog.cloudflare.com/open-sourcing-infire/#prefill-decode-pd-disaggregation). We infer the trade: a slow decode server still gets its cache, at the price of prefill pages held idle for up to five minutes.

## What was measured, and under which conditions

The post's numbers come from two setups. They cannot be compared with each other.

| Condition | Infire vs SGLang | Workers AI, before and after the split |
|---|---|---|
| Model | Kimi K2.7 Code | not reported in the section |
| Hardware | 8 × H200 per machine | not reported |
| Engine | Infire vs SGLang 0.5.18 | not named |
| Environment | isolated, "similar to the production setup" | production traffic |
| Load | "higher concurrency levels"; values only in charts | not reported |
| Input and output lengths | not reported | not reported |
| Disaggregated | not reported | yes, before against after |
| Metric | prefill and decode tokens per second | p90 time per token, ms per token |
| Source date | [11 December 2026](https://blog.cloudflare.com/open-sourcing-infire/#tuning-for-newer-models-and-gpus) | [16 April 2026](https://blog.cloudflare.com/high-performance-llms/#prefill-decode-pd-disaggregation) |

## The evidence: faster in one benchmark, steadier in production

Cloudflare's own benchmark gives [up to ~44% faster prefill and ~14% faster decode](https://blog.cloudflare.com/open-sourcing-infire/#tuning-for-newer-models-and-gpus) than SGLang 0.5.18. "Up to" marks the best point on a curve, at higher concurrency. The post's charts plot prefill and decode tokens per second against concurrency, plus time to first token. The text gives no absolute values.

Workers AI's p90 time per token went from ["~100 ms with high variance to 20-30 ms"](https://blog.cloudflare.com/high-performance-llms/#prefill-decode-pd-disaggregation), which Cloudflare calls a 3x improvement. Our arithmetic: 100 ms to 30 ms is 3.3x, and to 20 ms is 5x, so 3x is the cautious end. The Infire post says p90 time per token "fell by roughly 3x" after Workers AI ["shifted production traffic to disaggregated serving"](https://blog.cloudflare.com/open-sourcing-infire/#prefill-decode-pd-disaggregation). We infer it is the same drop. The post does not say which engine served that traffic.

The gaps matter more than the headlines. Neither result comes with prompt or output lengths, tokens per second in the text, or cost per million tokens. The benchmark does not say whether Infire ran disaggregated. The launch-era 7% against vLLM came from [unloaded machines with an H100 NVL GPU](https://blog.cloudflare.com/cloudflares-most-efficient-ai-inference-engine/), a different engine generation and setup.

What the evidence shows is narrower than a ranking: one engine beat one SGLang release on one model and machine. It is not evidence that Infire cut Workers AI's latency. The 3x followed the split, on an engine the post does not name.

## The first cost: no authentication between prefill and decode

Cloudflare states it plainly: ["Infire’s disaggregation has no application-layer authentication."](https://blog.cloudflare.com/open-sourcing-infire/#prefill-decode-pd-disaggregation) Its instruction is to "keep the prefill/decode servers on a private network".

The docs go further. ["PD bootstrap carries raw GPU addresses."](https://github.com/cloudflareresearch/infire/blob/main/docs/disagg-pd.md#prefill-and-transfer) Bootstrap defaults to `0.0.0.0`, which means every network interface. An unknown request ID is "a protocol error, not an identity check." The docs put the fix at the network layer: [restrict router, bootstrap, Mooncake and RDMA/RoCE traffic](https://github.com/cloudflareresearch/infire/blob/main/docs/disagg-pd.md#prefill-and-transfer) with network policy and peer allowlists.

We infer the risk. Nothing in the handshake proves who is asking. A host that can reach prefill and sends a request ID, token count and digest that match is treated as decode, and names where the cache lands. A KV cache is derived from the prompt, so it is customer data. The digest and layout checks guard against mismatched requests, not against an impostor.

## The second cost: a reference engine, not a product

The [repository README](https://github.com/cloudflareresearch/infire) is blunt: "It isn't production-ready". The disaggregated mode is narrower still. Its docs say it [targets H200 only, asserts a Kimi K2 model and is text-only](https://github.com/cloudflareresearch/infire/blob/main/docs/disagg-pd.md). Chat completions are implemented, but "PD end-to-end validation not established".

The deeper cost is upkeep. Kimi K3.1 Pro grows [from 1T to 2.8T parameters](https://blog.cloudflare.com/open-sourcing-infire/), changes its attention architecture and uses different data types. We infer that for a custom engine, each of those changes is new kernel and layout work. Cloudflare says its people "still need to prompt, review, test, deploy, or monitor these changes". It also argues that squeezing more tokens from a GPU "does not always improve the experience people have with an agent."

Its conclusion is to explore ideas "on top of existing open-source engines" and to [publish Infire for others to study](https://blog.cloudflare.com/open-sourcing-infire/#open-sourcing-infire). Cloudflare says it will revisit where to focus its performance work if model architectures and serving techniques stabilize.

## What a readable inference engine makes possible

Infire is now [Apache 2.0 code](https://github.com/cloudflareresearch/infire) you can read end to end. It needs ["the usual Rust toolchain, an NVIDIA driver, and the CUDA toolkit (at least 13.0)"](https://blog.cloudflare.com/open-sourcing-infire/#try-infire-yourself), and it ships a Python API. Cloudflare's own lessons are that ["inference performance depends on more than writing fast kernels"](https://blog.cloudflare.com/open-sourcing-infire/) and that "The latest GPU is not always the best fit for a given workload".

If you run a disaggregated stack, Infire's handshake gives you a checklist to test yours against. Does decode name its destination pages before any bytes move? Does the sender verify token counts, a token digest and the cache layout? Is the transfer path authenticated, or only fenced by the network?

Size your links from bytes per token: layers × cache width × bytes per value × the number of GPUs holding a copy. Price the page floor too: the 18 MB minimum we inferred matters more for short prompts than long ones. Report p90 time per token, not the mean, because Workers AI's problem showed as variance in the tail.

What could go right is a shared, inspectable reference for one of the hardest hand-offs in serving. Larger engines can borrow its checks without paying again for the lessons.

## Sources

- [Open-sourcing Infire: Lessons from building an inference engine in Rust](https://blog.cloudflare.com/open-sourcing-infire/), Sven Sauleau, Cloudflare blog, 11 December 2026
- [Building the foundation for running extra-large language models](https://blog.cloudflare.com/high-performance-llms/), Michelle Chen, Cloudflare blog, 16 April 2026
- [How we built the most efficient inference engine for Cloudflare's network](https://blog.cloudflare.com/cloudflares-most-efficient-ai-inference-engine/), Mari Galicer, Cloudflare blog, 27 August 2025
- [cloudflareresearch/infire](https://github.com/cloudflareresearch/infire), GitHub repository, Apache License 2.0
- [Disaggregated Prefill/Decode](https://github.com/cloudflareresearch/infire/blob/main/docs/disagg-pd.md), Infire documentation
- [Cross-request KV cache exposure in the GLM-5.3 Workers AI model, and our remediation with SGLang](https://blog.cloudflare.com/kv-cache-exposure-remediation/), Michelle Chen, Cloudflare blog, 26 October 2026
- [Mooncake](https://github.com/kvcache-ai/Mooncake), kvcache-ai, GitHub repository
- [mooncake-rs](https://docs.rs/mooncake-rs/), Rust bindings for Mooncake, docs.rs

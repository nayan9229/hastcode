---
# Skeleton from Lead ytpkees5 (Cloudflare blog), picked 2026-12-24.
# Follows docs/editorial/brief-writing-guide.md. published is the pick time in India (make daily may move it to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "Cloudflare's TEPD on Workers AI: check the cache before encoding"
description: "Workers AI moved tokenizing and image encoding off its prefill pods, and p95 TTFT halved. A stage with its own bottleneck earns its own pool."
tags: ["llm-inference", "disaggregated-inference", "kv-cache", "cloudflare"]
published: "2026-12-24T18:43:36+05:30"
verified: 2026-12-24
author: selin-ardent
source_url: "https://blog.cloudflare.com/tepd-disaggregation/"
explainers: [disaggregated-inference, cloudflare-infire-inference-engine]
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: event-name.png
# hero_alt: "What the image shows"
# Optional: related Explainer slugs and extra sources (title + url).
# related: [metastable-failures]
# sources: [{title: "The page's title", url: "https://example.com/page"}]
---

## What happened

On 23 December 2026 at 20:11 UTC, Cloudflare [described TEPD](https://blog.cloudflare.com/tepd-disaggregation/) (tokenize-encode-prefill-decode) disaggregation for multimodal models on Workers AI. TEPD runs CPU tokenizers and GPU vision encoders as [independently scalable](https://blog.cloudflare.com/tepd-disaggregation/) services in front of its [prefill-decode (PD) pods](https://blog.cloudflare.com/high-performance-llms/#prefill-decode-pd-disaggregation). After [DeepSeek-V4.1-Flash-1214's production traffic moved to TEPD](https://blog.cloudflare.com/tepd-disaggregation/), p95 time to first token (TTFT) fell 51.9%, from 10.31 s to 4.96 s, though [traffic mix and fleet size varied](https://blog.cloudflare.com/tepd-disaggregation/). Benchmark hardware is per replica; production runs [four single-GPU encoders](https://blog.cloudflare.com/tepd-disaggregation/).

| Stage | [Benchmark](https://blog.cloudflare.com/tepd-disaggregation/) | [Hands on](https://blog.cloudflare.com/tepd-disaggregation/) | Production |
| --- | --- | --- | --- |
| Tokenize | CPU only | Token IDs, image positions | |
| Encode | 1×H200 | Embeddings | [92.36% skipped](https://blog.cloudflare.com/tepd-disaggregation/) |
| Prefill | 4×H200 | KV cache | [p99 queue 4.43 s → 2.20 s](https://blog.cloudflare.com/tepd-disaggregation/) |
| Decode | 8×H200 | New tokens | |

## Why it matters

Vision encoders got their own GPUs because on prefill pods they [competed with the language model for memory](https://blog.cloudflare.com/tepd-disaggregation/). Tokenizing there could [leave GPUs waiting on the CPU](https://blog.cloudflare.com/tepd-disaggregation/), and relieving either meant [scaling the expensive prefill GPUs](https://blog.cloudflare.com/tepd-disaggregation/). TEPD applies the lesson of [disaggregated inference](disaggregated-inference) twice more: once a stage has its own bottleneck, give it its own pool. TEPD served [4.2 times PD's request throughput](https://blog.cloudflare.com/tepd-disaggregation/) in Cloudflare's warm-cache benchmark at 32 concurrent requests.

Routing by cache before encoding works because tokenizing comes first: the load balancer [finds the KV-cache hit before calling an encoder](https://blog.cloudflare.com/tepd-disaggregation/), and [skips images a cached prefix fully covers](https://blog.cloudflare.com/tepd-disaggregation/). Encoders write embeddings [straight into prefill GPU memory over RDMA](https://blog.cloudflare.com/tepd-disaggregation/), as [Infire](cloudflare-infire-inference-engine)'s prefill writes KV pages into decode's.

If preprocessing shares your GPU machines, time its queue separately and check your cache before spending on it.

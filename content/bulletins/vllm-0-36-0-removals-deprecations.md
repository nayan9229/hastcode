---
# Skeleton from Lead eu7e5peg (vLLM releases), picked 2026-12-26.
# published is the pick time in India; lead_published is the Lead's date,
# at most 72 hours before published. A Bulletin is never moved to a Gap
# Day (ADR-0015). Keep draft: true while bulletins_enabled is off.
# verified: is the Author's alone (ADR-0007).
title: "vLLM 0.36.0 breaking changes: gRPC Render removed, EPLB+LoRA fails"
description: "Before upgrading, check gRPC clients, chat_template arguments, CUDA 13 images and HTTP error handling. The release notes give no removal date."
tags: ["ai-platforms", "vllm", "llm-inference", "deprecations"]
published: "2026-12-26T23:18:54+05:30"
verified: 2026-12-27
lead_published: "2026-12-25T15:51:27+05:30"
author: anjali-subramanian
source_url: "https://github.com/vllm-project/vllm/releases/tag/v0.36.0"
# Optional: the slug of every Explainer the body links, and no other.
explainers: [expert-parallelism, disaggregated-inference]
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: event-name.png
# hero_alt: "What the image shows"
---

## What changed

vLLM [0.36.0](https://github.com/vllm-project/vllm/releases/tag/v0.36.0), published on 25 December 2026 at 10:21 UTC with [1,055 commits](https://github.com/vllm-project/vllm/releases/tag/v0.36.0), removes the gRPC `Render` service from the Rust frontend and deprecates `LLM(chat_template=...)` in favour of `ChatTemplateConfig`. Combining [EPLB](/ai-ml-systems/expert-parallelism/) (Expert Parallel Load Balancer) with LoRA now [fails at startup](https://github.com/vllm-project/vllm/releases/tag/v0.36.0). Its [release notes](https://github.com/vllm-project/vllm/releases/tag/v0.36.0) list `transformers 5.25.1`, `flashinfer-python==0.7.6.post1` and, in Docker images, NCCL 2.32.3. They also list [connector-agnostic KV checksums](https://github.com/vllm-project/vllm/releases/tag/v0.36.0) for [P/D (prefill/decode) disaggregation](/ai-ml-systems/disaggregated-inference/).

## Who is affected and what to do

| Change | Kind | What to do |
|---|---|---|
| [gRPC `Render` service](https://github.com/vllm-project/vllm/pull/71801) | Removed | Stop calling it |
| [`LLM(chat_template=...)`](https://github.com/vllm-project/vllm/pull/73329) | Deprecated | Pass `ChatTemplateConfig` |
| [EPLB with LoRA](https://github.com/vllm-project/vllm/pull/72374) | Fails at startup | Disable one |
| [`oss-harmony` dependency](https://github.com/vllm-project/vllm/pull/71095) | Removed | Retest Harmony parsing |
| [`nixl-cu12` in CUDA 13 images](https://github.com/vllm-project/vllm/pull/71639) | Removed | Check NIXL connectors |
| [`gptq_gemm`, `ExllamaLinearKernel`](https://github.com/vllm-project/vllm/pull/73517) | Replaced by Humming | Retest quantized models |
| [Unreachable media URL](https://github.com/vllm-project/vllm/pull/63916) | HTTP 422 after retries | Handle 422 |
| [Out-of-range `top_k`, `stream_interval`](https://github.com/vllm-project/vllm/pull/71061) | HTTP 400 | Send in-range values |
| [Wheels tagged `cp311-abi3`](https://github.com/vllm-project/vllm/pull/61283) | New tag | Update pinned filenames |

Each row affects only deployments that use what it names. The notes give [no removal version or date](https://github.com/vllm-project/vllm/releases/tag/v0.36.0) for `chat_template`. We infer the last column; the notes give no steps. They [list more](https://github.com/vllm-project/vllm/releases/tag/v0.36.0), including Mamba and Rust frontend changes.

## Why it matters

EPLB with LoRA stops the server at startup, so any deployment catches it. We infer the 422, the 400 and the removed gRPC service appear later, only when a request or client reaches them, so a smoke test that only starts the server misses all three. This week, search launch flags, client code and image builds for each row's name.

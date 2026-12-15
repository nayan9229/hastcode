---
# Skeleton from Lead q4p4dotx (vLLM blog), picked 2026-12-15.
# Follows docs/editorial/brief-writing-guide.md. published is the pick time in India
# (make daily may move it to a Gap Day); make release keeps it (ADR-0012).
# verified: is the Author's alone (ADR-0007).
title: "vLLM Ascend on Atlas 950: wider expert parallelism, faster decode"
description: "DeepSeek-V4.1-Flash on Atlas 950 decoded 93.7% more tokens per NPU at DEP64 than DEP8: each NPU held 7 experts, not 49."
tags: ["expert-parallelism", "mixture-of-experts", "llm-inference", "vllm"]
published: "2026-12-15T22:48:00+05:30"
verified: 2026-12-15
reviewer: johan-s
author: selin-ardent
source_url: "https://vllm.ai/blog/2026-12-14-atlas-950-superpod-deepseek-v41-flash"
explainers: [expert-parallelism]
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: event-name.png
# hero_alt: "What the image shows"
# Optional: related Explainer slugs and extra sources (title + url).
# related: [metastable-failures]
sources: [{title: "Day 6: One More Thing, DeepSeek-V3/R1 Inference System Overview", url: "https://github.com/deepseek-ai/open-infra-index/blob/main/202502OpenSourceWeek/day_6_one_more_thing_deepseekV3R1_inference_system_overview.md"}]
---

## What happened

On 14 December 2026, the Ascend Team on vLLM [reported](https://vllm.ai/blog/2026-12-14-atlas-950-superpod-deepseek-v41-flash) serving DeepSeek-V4.1-Flash on Atlas 950 SuperPoD, whose compute cabinets each hold [64 Ascend 950DT NPUs](https://vllm.ai/blog/2026-12-14-atlas-950-superpod-deepseek-v41-flash#inside-atlas-950-superpod). Widening expert parallelism (EP), which gives each NPU whole experts, from DEP8 to DEP64 raised decode output per NPU by [93.7%](https://vllm.ai/blog/2026-12-14-atlas-950-superpod-deepseek-v41-flash#scaling-decode-with-wider-expert-parallelism). Each Ascend 950DT NPU has [96 GB of HBM at 4.0 TB/s peak](https://vllm.ai/blog/2026-12-14-atlas-950-superpod-deepseek-v41-flash#ascend-950dt-compute-and-memory).

| [32 requests per NPU](https://vllm.ai/blog/2026-12-14-atlas-950-superpod-deepseek-v41-flash#scaling-decode-with-wider-expert-parallelism) | DEP8 | DEP64 |
|---|---|---|
| Layout | not broken down | DP64, EP64, TP1 |
| Experts per NPU | 49 | 7 |
| Engram placement | CPU offload | HBM |
| Output tok/s per NPU | 3,409.63 | 6,604.65 |
| Mean step (ms) | 30.13 | 15.80 |
| MegaMoE (ms/step) | 18.16 | 5.06 |

## Why it matters

Wider EP cut the decode step because each NPU had fewer experts to run. [A wider group spreads 384 routed experts over more devices](https://vllm.ai/blog/2026-12-14-atlas-950-superpod-deepseek-v41-flash#where-wider-ep-saves-time): seven per NPU at DEP64, six plus one redundant copy. The post never calls decode memory-bound, but DeepSeek says EP lowers latency by [reducing memory access demands](https://github.com/deepseek-ai/open-infra-index/blob/main/202502OpenSourceWeek/day_6_one_more_thing_deepseekV3R1_inference_system_overview.md#system-design-principles). We infer that [expert parallelism](/ai-ml-systems/expert-parallelism/) is a memory-bandwidth lever here, not only a capacity one.

One caveat: [only DEP8 kept Engram in CPU memory](https://vllm.ai/blog/2026-12-14-atlas-950-superpod-deepseek-v41-flash#where-wider-ep-saves-time). Among the in-HBM runs, MegaMoE accounted for [about 95% of the step time saved from EP16 to EP64](https://vllm.ai/blog/2026-12-14-atlas-950-superpod-deepseek-v41-flash#where-wider-ep-saves-time). Its W4A4 kernel ran [1.065× to 1.276× faster than W4A8](https://vllm.ai/blog/2026-12-14-atlas-950-superpod-deepseek-v41-flash#ep64-kernel-measurements-at-equal-input-sizes) at EP64, as batch grew from 128 to 1,024.

If you serve a mixture-of-experts model, measure the expert layers' share of each decode step. If they dominate, a wider expert group may shorten it.

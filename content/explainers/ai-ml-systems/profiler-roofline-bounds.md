---
# Skeleton from Lead mhjgf6bo (vLLM blog), picked 2026-12-15.
# Written to docs/editorial/concept-writing-guide.md. published and
# reviewed are the pick time in India (make daily may move them to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "Roofline bound checks: testing a profiler's blame on all-reduce"
description: "Bytes over bandwidth cleared all-reduce of a 7.81 ms stall on 8 × MI355X; the GPUs sat idle in 130–160 ms host gaps instead."
kind: concept
vertical: ai-ml-systems
tags: ["roofline", "profiling", "all-reduce", "tensor-parallelism", "vllm"]
published: "2026-12-14T22:48:02+05:30"
verified: 2026-12-15
reviewer: johan-s
reviewed: "2026-12-15T23:08:15+05:30"
author: priya-castellan
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: concept-name.png
# hero_alt: "What the image shows"
related: [expert-parallelism, disaggregated-inference]
---

An AMD team profiled vLLM serving gpt-oss-120b on eight MI355X GPUs, and the trace blamed all-reduce: at TP8, collective ranges took [roughly half of the profiled step](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#when-the-profiling-trace-blamed-all-reduce). A bound check rejected that blame. Moving the all-reduce's bytes at the bandwidth the machine sustains takes [0.16 to 0.26 ms](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#tldr), yet the ranks waited 7.81 ms. The missing time sat in [130 to 160 ms host gaps](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#tldr), caused by incomplete HIP graph capture and CPU contention.

The post is generous to its profiler: ["The profiler attribution was correct—time elapsed inside the all-reduce range."](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#fix-incomplete-hip-graph-coverage-plus-cpu-contention) So what was wrong? Not where the time went, but why. A trace records which range a GPU sat in. It cannot say whether the work in that range needed that long. A bound can. This is how to compute one from bytes and bandwidth, and how it moved the search from the network to the host.

## TL;DR

- A **bound check** compares the time a profiler blames on a kernel with the least time that kernel's bytes or FLOPs could take. The post's [roofline models](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#roofline-analysis-models) set those floors from the MI355X's 5.0 PFLOP/s and 8 TB/s.
- For an all-reduce, the floor is wire bytes over bandwidth. A 4,096-token TP8 prefill chunk puts [about 39 MB on the wire](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#bound-the-transfer-component): 0.16–0.26 ms at 150–240 GB/s, against a 7.81 ms stagger between ranks.
- A measured time 30 times its floor means the kernel is waiting, not working. Two back-to-back runs of one command gave [53.3 and 42.9 requests/s](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#evaluate-the-first-explanation) with GPU compute within 0.7%; the slow run had the host gaps.
- The post's two-part fix cut bottleneck-rank time [from 6.11 s to 3.94 s](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#ablation-match-each-fix-to-its-metric). The cost: a bound needs a measured bandwidth, and it can reject a blame but never prove one.

## A bound check asks whether the blamed work could take that long

A profiler's attribution says which range the time elapsed in. A bound says the least time the work in that range needs, from what it must move or compute. The two answer different questions, and the gap between them is the evidence.

The post's three [roofline analysis models](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#roofline-analysis-models) supply bounds of three kinds. The kernel roofline compares a kernel's **arithmetic intensity**, its FLOPs per byte moved, with ["the compute and memory-bandwidth limits"](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#roofline-analysis-models). On the MI355X those roofs are 5.0 PFLOP/s and 8 TB/s, so the **ridge point** sits at about 625 FLOP/byte. Below it a kernel is memory-bound; above it, compute-bound.

The collective model splits a collective's time into ["startup and synchronization latency, data-transfer time, and time spent waiting for other ranks or host progress"](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#roofline-analysis-models). The host model checks the CPU side with repeated runs and control experiments.

What does not count: a bound is a floor, not a prediction. A measured time near the floor means the blame stands and the kernel is the place to work. A measured time many times the floor means the kernel is waiting on something else. A bound cannot name that something; a control experiment does.

## What AMD measured, and on what

Every condition below is from the post's [experimental settings](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#experimental-settings), [results](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#end-to-end-results) and [benchmark disclaimer](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#benchmark-disclaimer). The numbers are AMD's own, on its own machine.

| Condition | Value |
|---|---|
| Model | gpt-oss-120b: 36 layers, 128 experts, 4 active per token |
| Precision | MXFP4 expert weights, FP8 activations (W4A8) |
| Hardware | 8 × AMD Instinct MI355X in one node, 2 × AMD EPYC 9575F |
| Software | vLLM 0.23.1rc1 development build, ROCm 7.2, AITER 0.1.16 |
| Parallelism | TP1, TP2, TP4, TP8 |
| Workload | Concurrency 4 to 256; 1K/1K and 8K/1K input/output tokens; 56 configurations |
| Profiler | rocprof, full traces at TP4 and TP8, per-rank GPU and host timelines |
| Date | Collected mid-2026 |

## From trace attribution to the real cause, in four steps

```mermaid
%% title: How a bound check moved the TP8 search from all-reduce to the host
flowchart LR
  T["rocprof trace: collectives about half of the TP8 step"] -->|"blames all-reduce"| B["Bound: 39 MB at 150–240 GB/s = 0.16–0.26 ms"]
  B -->|"stagger 7.81 ms, about 30x the bound"| Q{"Does the bound explain the time?"}
  Q -->|"yes"| K["Tune the collective"]
  Q -->|"no"| C["Control: same command, run twice"]
  C -->|"GPU compute within 0.7%, 53.3 vs 42.9 req/s"| H["Host timeline: 130–160 ms gaps on all 8 ranks"]
  H --> F["Cause: incomplete HIP graph capture plus CPU contention"]
  F -->|"bottleneck rank 6.11 s to 3.94 s"| R["Re-profile: W4A8 MoE GEMM is next"]
```

Walk it from the left. The **trace** showed collective ranges at about half of the profiled TP8 step. The slowest rank took [about twice as long as the fastest](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#when-the-profiling-trace-blamed-all-reduce), an imbalance of about 61%. The post defines imbalance as the slowest rank minus the fastest, divided by the mean across ranks.

The **bound** came next. The data transfer needed 0.16–0.26 ms, and the cross-rank stagger was 7.81 ms, ["about 30 times larger than the transfer component"](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#bound-the-transfer-component). The bound did not explain the time, so the team took the "no" branch.

The **control run** repeated the same serving command. GPU work stayed the same and throughput did not, which put the difference outside the kernels.

The **host timeline** showed where: gaps of 130–160 ms with no GPU work. Fixing their [causes](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#fix-incomplete-hip-graph-coverage-plus-cpu-contention) moved the bottleneck, and the next **re-profile** found it in the MoE expert GEMM.

## The latency budget, bound against measurement

Each line puts a measured time next to the floor or the reference it should be compared with. All rows are AMD's figures from the post.

| Component (TP8 unless stated) | Measured | Floor or reference | Ratio |
|---|---|---|---|
| All-reduce transfer, one 4,096-token prefill chunk | [0.16–0.26 ms](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#bound-the-transfer-component) (bound) | 39 MB at 150–240 GB/s | n/a |
| Cross-rank stagger at that all-reduce | [7.81 ms](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#bound-the-transfer-component) | 0.16–0.26 ms bound | about 30× |
| Late rank's own pass through the collective | [0.17 ms](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#tldr) | Seven early ranks wait about 6–8 ms | n/a |
| Host gaps, slow run | [130–160 ms](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#evaluate-the-first-explanation) | Quiet machine: worst 2.7 ms, median 32 µs | about 50× the worst quiet gap |
| Decode expert GEMM, M = 16 | [about 76% of peak](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#one-kernel-two-operating-regimes) | 8 TB/s memory roof | 3.8 FLOP/byte |
| Prefill expert GEMM, large M | [about 24% of peak](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#one-kernel-two-operating-regimes) | 5.0 PFLOP/s compute roof | 680 FLOP/byte |

The 50× in the host row is our arithmetic: 130 ms over 2.7 ms is about 48, and 160 ms over 2.7 ms about 59. The two GEMM rows were measured on TP1 shapes, and the decode figure is dated [May 2026 in the post's footnotes](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#footnotes).

## An all-reduce's lower bound is its wire bytes divided by bandwidth

The lower bound for an all-reduce is the bytes each rank must put on the wire, divided by the bandwidth it sustains. The post [builds it in three steps](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#bound-the-transfer-component) for one TP8 prefill all-reduce (the formulas show in its [Markdown source](https://github.com/vllm-project/vllm-project.github.io/blob/main/_posts/2026-12-15-when-the-trace-blamed-all-reduce.md#bound-the-transfer-component)):

1. Payload: 4,096 tokens × 2,880 values × 2 bytes, which the post gives as about 22.5 MB.
2. Wire traffic: a two-pass all-reduce moves 2(p − 1)/p times the payload. With p = 8 ranks that factor is 1.75, about 39 MB.
3. Time: 39 MB at 150–240 GB/s is 0.16–0.26 ms.

The 2(p − 1)/p factor is standard. NVIDIA's nccl-tests documentation [derives it for all-reduce](https://github.com/NVIDIA/nccl-tests/blob/master/doc/PERFORMANCE.md#allreduce): the operation needs 2(n − 1) transfers per element, spread over n links. So the best time is the size over link bandwidth, times 2(n − 1)/n. The bandwidth to use is what your machine sustains. The post measured a clean two-pass collective at [roughly 150–240 GB/s of effective bandwidth](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#bound-the-transfer-component).

Our arithmetic, in decimal units: 4,096 × 2,880 × 2 bytes is 23.6 MB, and 22.5 is that figure in MiB. That gives 41.3 MB on the wire and 0.17–0.28 ms. The verdict holds: 7.81 ms is 28 to 46 times our range, and 30 to 49 times the post's.

The post also calls 39 MB [an upper bound](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#bound-the-transfer-component), because its INT4-quantised all-reduce path moves fewer bytes. Fewer bytes only lower the floor, which widens the gap.

## A trace shows where time elapsed, not why the GPU was idle

Attribution and cause are different answers. The trace was right that time elapsed inside the all-reduce range. The collective is blocking, so ranks that arrive early wait inside it. In the post's Figure 1, [seven ranks wait about 6–8 ms while rank 0 arrives last](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#tldr) and passes through in 0.17 ms. The post's phrase: ["The blocking collective exposed the arrival-time skew."](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#fix-incomplete-hip-graph-coverage-plus-cpu-contention) It did not cause it.

The control experiment separated the two. The team ran [the same serving command twice, back-to-back](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#evaluate-the-first-explanation). Per-iteration GPU compute repeated within 0.7%. End-to-end throughput changed by about 24%: 53.3 requests/s in one run, 42.9 in the other. Same GPU work, different throughput.

The slow run held 130–160 ms host gaps that hit all eight ranks at once. They were centred near the `_fused_add_rmsnorm_pad` operation, ["not inside a long-running data-transfer kernel"](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#evaluate-the-first-explanation). On a machine without a noisy neighbouring workload, the same configuration showed a worst gap of 2.7 ms and a median of 32 µs.

The collective is not free, though. In a clean run, collectives were [about 14% of decode kernel time](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#when-the-profiling-trace-blamed-all-reduce). That is real work to tune later, but it was not the stall.

## Incomplete HIP graph capture and a contended CPU left the GPUs idle

The GPUs idled because some steps missed their captured graph and fell back to CPU launches, and a busy CPU delayed those launches. A **HIP graph** records a sequence of GPU operations once and replays it. In ROCm's words, ["Launching a graph only requires a single call"](https://rocm.docs.amd.com/projects/HIP/en/latest/how-to/hip_runtime_api/hipgraph.html), and the runtime does the rest.

The post traces the [failure path](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#fix-incomplete-hip-graph-coverage-plus-cpu-contention). The serving path used a fixed graph-capture window. Shapes outside it fell back to eager dispatch, where ["the CPU had to submit a longer launch chain"](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#fix-incomplete-hip-graph-coverage-plus-cpu-contention). Then: ["A contended host could interrupt that chain, leaving the GPUs idle."](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#fix-incomplete-hip-graph-coverage-plus-cpu-contention) vLLM's design notes describe the same fallback for CUDA graphs: when no captured graph fits, [it runs eagerly](https://docs.vllm.ai/en/latest/design/cuda_graphs.html). We infer the post's eager path is this one, running on ROCm.

The fix had two parts. Switching affected Triton operations to AITER kernels cut bottleneck-rank time [from 6.11 s to 3.97 s](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#fix-incomplete-hip-graph-coverage-plus-cpu-contention), 1.54×. Sample-iteration stagger fell from 7.81 ms to 0.017 ms, a profiled-window metric, not end-to-end throughput. A wider "widegraph" capture took it to 3.94 s and cut imbalance from 22.5% to 6–12%. On the host, the team added [CPU isolation and pinning, and repeated runs](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#what-changed-in-vllm-and-aiter).

We infer why this hides on a normal day: on a quiet machine the eager path still works, so the gap stays small until a neighbour takes the CPU.

## Decode sits near the memory roof; prefill sits far below the compute roof

Decode's expert GEMM is memory-bound and near its roof; prefill's is past the ridge and far from its roof. With the host fixed, [re-profiling](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#one-kernel-two-operating-regimes) put the next bottleneck in the W4A8 mixture-of-experts (MoE) GEMM. The same method applies: count bytes and FLOPs.

The post's byte model counts MXFP4 weights at 0.5 byte per element plus one scale byte per 32 weights. FP8 activations cost 1 byte and BF16 outputs 2 bytes.

At M = 16 rows, the decode case, arithmetic intensity is about 3.8 FLOP/byte, far left of the 625 ridge. The kernel reached about 76% of the 8 TB/s memory roof, measured at [22.9 TFLOP/s](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#footnotes). Our arithmetic: 3.8 FLOP/byte × 8 TB/s is a ceiling of 30.4 TFLOP/s, and 22.9 is 75% of it, close to the post's figure.

At large M, the prefill case, intensity is about 680 FLOP/byte, past the ridge. The kernel reached 1.19 PFLOP/s, about 24% of the 5.0 PFLOP/s compute roof.

One kernel, two regimes, two opposite fixes. The post's [conclusion](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#conclusion): decode needs fewer bytes, and prefill needs better tile and pipeline choices. We infer the same split is one reason some systems run prefill and decode on [separate GPUs](/ai-ml-systems/disaggregated-inference/).

## TP8 gives roughly 0.56x to 0.64x the per-GPU throughput of TP4

At concurrency 256, one TP8 instance gave [1.12× (1K/1K) and 1.28× (8K/1K)](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#what-a-higher-tp-degree-costs-smaller-k-and-more-padding) the throughput of one TP4 instance. With twice the GPUs, that is roughly 0.56× and 0.64× per GPU. At concurrency 4, TP8 was slower outright: 0.93× and 0.95×.

Bounds explain the cost. **Tensor parallelism** (TP) splits each layer's matrices across GPUs; [our explainer](/ai-ml-systems/decode-context-parallelism/) shows what it shares. The MoE GEMM's K dimension is 2,880 / TP, so it shrinks from 720 at TP4 to 360 at TP8. A smaller K pads more: at TP8 the strided layout adds 6.7% padding, the swizzled one 42.2%. The post's [gate](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#optimization-2-gate-mx-scale-swizzling-by-tensor-parallelism) picks strided at TP4 and TP8, where strided won 23 of 28 configurations.

[Other costs grow with TP](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#what-a-higher-tp-degree-costs-smaller-k-and-more-padding). Expert GEMM strong scaling from TP4 to TP8 is about 61%. The router GEMM is replicated, and at TP8 it rose from roughly 200 µs to 411 µs. A two-stage all-reduce adds a fixed cost to each of roughly 73 collectives per token step. The whole MoE block took 4,363 µs at TP4 and 4,466 µs at TP8, about 2.4% slower on twice the GPUs.

The post's advice: choose between TP8 and two TP4 replicas (DP2×TP4) on latency target, KV-cache requirement and throughput-per-GPU budget. [Expert parallelism](/ai-ml-systems/expert-parallelism/) is the other way to spread an MoE model.

## A bound check is not a benchmark, and not proof

A bound check rejects explanations; a benchmark ranks setups. Readers mix them up because both end in a percentage.

AMD's end-to-end result is a benchmark. Over a published InferenceX baseline, its full stack scored a [1.63× geometric mean on decode-heavy and 1.48× on prefill-heavy](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#end-to-end-results) runs, on the 32 of 56 configurations with a baseline. It is AMD's own measurement against another software snapshot, and it bundles every fix. It cannot say which fix mattered. The [ablation table](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#ablation-match-each-fix-to-its-metric) tries, and it reports the grouped-GEMM tuning's contribution as not isolated.

A bound near the measured time is not proof of cause either. It says the kernel could be the bottleneck. Only a control experiment, or a fix that moves the end-to-end number, says it is.

Nor does a bound check say the profiler was wrong. Here the trace measured correctly. We infer the lesson is about reading: a range's duration includes waiting, and only the bound tells you how much.

## What a bound check lets you do

Before you tune a blamed kernel, write down its floor. For a collective, that is wire bytes over the bandwidth your machine sustains. For a GEMM, it is bytes over memory bandwidth or FLOPs over peak compute, whichever is larger. Compare the floor with the measured time. Within a small factor, work on the kernel. Thirty times over, run the same command twice and read the host timeline.

You can redo the arithmetic yourself. The post publishes the [serving command](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#serving-recipe) it measured.

The optimistic part: the cheapest number in this investigation was a division, 39 MB by 150 GB/s. It kept the team from tuning a collective that was already fast, and pointed them at the 130 ms where eight GPUs sat idle. In the post's words: ["A trace shows the measured time. A roofline shows what the kernel should cost."](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce#conclusion)

## Sources

- AMD Team, ["When the Trace Blamed All-Reduce: Checking a Profiler Against Physical Bounds in vLLM"](https://vllm.ai/blog/2026-12-15-when-the-trace-blamed-all-reduce), vLLM blog, 15 December 2026 ([Markdown source](https://github.com/vllm-project/vllm-project.github.io/blob/main/_posts/2026-12-15-when-the-trace-blamed-all-reduce.md)).
- NVIDIA, ["Performance reported by NCCL tests"](https://github.com/NVIDIA/nccl-tests/blob/master/doc/PERFORMANCE.md), nccl-tests documentation.
- AMD ROCm, ["HIP graphs"](https://rocm.docs.amd.com/projects/HIP/en/latest/how-to/hip_runtime_api/hipgraph.html), HIP documentation.
- vLLM, ["CUDA Graphs"](https://docs.vllm.ai/en/latest/design/cuda_graphs.html), vLLM design documentation.

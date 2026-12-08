---
# Skeleton from Lead bbeoazxv (vLLM blog), picked 2026-12-08.
# Drafted per docs/editorial/case-study-writing-guide.md; the Author's check
# list goes in the review queue. published and reviewed are the pick time in India (make daily may move them to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "vLLM sleep mode: how it frees all but 3 MiB of a GPU for RL"
description: "vLLM's sleep mode checkpoints each worker to host RAM so an RL trainer gets the GPU back, at a cost of 3–6 s to sleep and 4–7 s to wake."
kind: case-study
vertical: ai-ml-systems
tags: ["vllm", "reinforcement-learning", "gpu-memory", "cuda", "llm-inference"]
published: "2026-12-07T09:57:45+05:30"
verified: 2026-12-08
reviewed: "2026-12-08T11:33:25+05:30"
author: priya-castellan
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: system-name.png
# hero_alt: "What the image shows"
# Optional: related Explainer slugs and extra sources (title + url).
# related: [metastable-failures]
---

vLLM's December post takes a sleeping engine's busiest GPU [from 16,730 MiB down to 3 MiB](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu), and says that after the first cycle ["accuracy doesn't change"](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu). Measured on which model and how many GPUs? With code on vLLM's main branch, or with patches still in review? And how much faster does the trainer run with the memory back? The post answers all three, and the last answer is smaller than the headline suggests. We follow one GPU's memory through the three steps that empty it, then count the seconds each sleep and wake cost.

## TL;DR

- vLLM's sleep mode frees the inference engine's GPUs between rollouts, so a reinforcement-learning (RL) trainer on [the same GPUs](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu) can use them. New work takes the busiest GPU from 16,730 MiB to 3 MiB.
- The nightly build's sleep left 16,730 MiB behind, and [anything vLLM leaves is memory the trainer does not get](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu#what-this-buys): on a 46B-parameter trainer, it blocked a micro-batch of 2.
- Three steps empty the GPU. vLLM frees its own allocations and keeps weight backups in pinned host memory. `CUDACheckpointExecutor` copies each worker's remaining device memory to host RAM. Pinned staging, NUMA binding and a driver setting clear a 128 MiB residue.
- The price: [3–6 s to sleep and 4–7 s to wake](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu) after the first cycle, and slower decoding on main. The surprise: once vLLM kept 12.6 GiB or less, freeing the rest [raised trainer throughput by under 1%](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu#what-this-buys).

## One GPU's memory, from 16,730 MiB to 3 MiB in three steps

The diagram is ours, redrawn from the text of vLLM's post; vLLM's own figures are in [the original](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu). It follows one GPU of a [DeepSeek-V4.1-Flash engine run as DP4EP4](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu): data parallelism of 4 with [expert parallelism](/ai-ml-systems/expert-parallelism/) of 4, on one GB300 node. Each step builds on the one before, as the rows of the post's Figure 1 do. Edge labels give what is left on the GPU, and the dotted arrows show what moves to host RAM.

```mermaid
%% title: What each step of vLLM's sleep leaves on one GPU (redrawn from vLLM's description)
flowchart LR
  Awake["vLLM awake: weights, KV cache, CUDA graphs"]
  S0["Nightly level-1 sleep"]
  S1["Step 1: vLLM frees its own allocations"]
  S2["Step 2: CUDACheckpointExecutor checkpoints each worker"]
  S3["Step 3: pinned staging, NUMA policy, uvm_disable_sam_migration"]
  Trainer["Trainer uses the GPU"]
  subgraph Host["Host RAM"]
    Backup[("Weight backups, locked, 80 GiB per GPU")]
    Image[("Checkpoint copy, 4.8 GiB per worker")]
  end
  Awake -->|"sleep"| S0
  S0 -->|"16,730 MiB on the busiest GPU"| S1
  S1 -->|"4,887 MiB"| S2
  S2 -->|"3 MiB, or about 128 MiB on some GPUs"| S3
  S3 -->|"3 MiB on every GPU"| Trainer
  S1 -.->|"weights"| Backup
  S2 -.->|"CUDA context, graphs, driver state"| Image
```

Wake runs the arrows backwards. The sections below take the problem and the options first, then Steps 1, 2 and 3, then the seconds a sleep and a wake spend.

## Why a sleeping engine's leftovers cost the trainer a micro-batch

In the post's words, ["In colocated RL, vLLM sleeps between rollouts so the trainer can use the GPUs."](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu) A rollout is vLLM generating samples; the trainer then updates the model on the same GPUs. Level-1 sleep [keeps the weights in host memory and drops the KV cache](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu), the per-request attention state.

The nightly build still left 16,730 MiB on the busiest GPU. The post measured what that costs a trainer: [a 46B dense model](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu#what-this-buys) with 64 layers, trained on the same four GPUs with [FSDP2](/ai-ml-systems/fully-sharded-data-parallelism/) at sequence length 8,192.

| vLLM asleep, per GPU | Micro-batch | Tokens/s per GPU |
|---|---|---|
| 16.3 GiB (nightly) | 1 | 3,041 |
| 12.6 GiB (part of Step 1) | 2 | 3,235 |
| 4.8 GiB (after Step 1) | 2 | 3,236 |
| 3–129 MiB (after Step 2) | 2 | 3,257 |

The claim is a 6–7% gain. The mechanism is a threshold: [micro-batch 2 fits once vLLM keeps 12.6 GiB or less](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu#what-this-buys). By our arithmetic, 3,041 to 3,235 tokens/s is 6.4%. The next 12.6 GiB freed adds 0.7% by the same arithmetic, which the post reports as under 1%.

The post does not name the GPU type for this run. We infer that the last gigabytes help only when they cross your trainer's next threshold: a larger micro-batch, a longer sequence or a bigger model.

## Why not level-2 sleep, a restart, or level 1 alone

The post rules out three simpler routes.

- **Level-2 sleep** would drop the weights too, and [the trainer would resend them on every wake](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu#step-1-release-what-vllm-owns--4887-mib).
- **A restart** frees everything, but [reloading weights takes 135–175 s](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu#what-this-buys) and recapturing 118 CUDA graphs takes 79–118 s. A CUDA graph is a recorded sequence of GPU kernels that replays without the CPU launching each one. Our arithmetic puts a restart at 214–293 s, against 4–7 s for a wake after the first cycle.
- **Level 1 alone**, even with Step 1's fixes, leaves 4,887 MiB of CUDA context, graph executables and driver state, which ["can only be freed by a checkpoint or a restart"](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu#step-1-release-what-vllm-owns--4887-mib).

The deciding argument is addresses. A driver checkpoint restores memory [at the same addresses, so captured graphs keep working](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu#step-2-checkpoint-each-worker-4887--3-mib). The wake skips the minutes of reload and recapture.

A second choice sits inside Step 2. The merged executor [avoids cross-process memory by disabling custom all-reduce, NVLS and symmetric memory](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu#step-2-checkpoint-each-worker-4887--3-mib). The authors' fork keeps custom all-reduce and NVLS: it releases them before the checkpoint and rebuilds them after. Main took the simpler route, and its cost comes later.

## Step 1: vLLM frees what it allocated, leaving 4,887 MiB

The first step needs no new driver feature. Two vLLM fixes [free the first 3,779 MiB on the busiest GPU](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu#step-1-release-what-vllm-owns--4887-mib), and 3,410 MiB of that is CUDA contexts sitting on GPU0 only. A CUDA context is the driver's per-process state on a GPU.

- **No contexts in API servers.** The processes that serve HTTP [no longer create CUDA contexts](https://github.com/vllm-project/vllm/pull/67756), so they stop taking memory on GPU0.
- **Locked weight backups.** The host copies of the weights now come from [`cudaHostAlloc`](https://github.com/vllm-project/vllm/pull/72037), merged. That is pinned memory: host pages the operating system may not move, which the GPU can copy from directly. Locking them is a separate pull request, [still open](https://github.com/vllm-project/vllm/pull/72093).

Level-1 sleep already [discards the workspace and moves the runtime state to host](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu#step-1-release-what-vllm-owns--4887-mib). That runtime state is [438 MiB of host memory per GPU](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu#appendix-details).

The arithmetic leaves a gap. By our count, 16,730 MiB minus 3,779 MiB is 12,951 MiB, not 4,887 MiB. The prose does not itemise the other 8,064 MiB; the post's Figure 2 breaks one GPU down by component.

What stays is 4,887 MiB of context, graph executables and driver state. vLLM cannot free memory it does not own.

## Step 2: the CUDA driver checkpoints each worker to host RAM

The CUDA driver [can checkpoint a process](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu#step-2-checkpoint-each-worker-4887--3-mib). It copies the process's remaining GPU memory to host RAM, then restores it at the same addresses. `CUDACheckpointExecutor` runs this for every worker after a normal level-1 sleep. AlanFokCo of Alibaba Cloud built it in [vllm#64186](https://github.com/vllm-project/vllm/pull/64186), on a [single-GPU prototype](https://github.com/vllm-project/vllm/pull/56373).

The hard part is links. The post defines them as [memory that points into another process, GPU or network card (NIC)](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu#step-2-checkpoint-each-worker-4887--3-mib), such as buffers registered with a NIC. A checkpoint cannot copy a pointer into memory it does not hold. The merged executor therefore turns off the features that create links. The fork's route instead releases each link, keeps its addresses reserved, and rebuilds it after Restore.

After the checkpoint, `nvidia-smi` shows [3 MiB per GPU, owned by no process](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu#step-2-checkpoint-each-worker-4887--3-mib). The post measured 2.5 MiB. It is state of UVM, the driver's unified memory manager, kept while any process on the host has initialised CUDA. An idle GPU reads 0.

So 3 MiB is the floor while vLLM sleeps on the host. In the first runs, though, [24 of 28 GPUs showed about 128 MiB more](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu#step-2-checkpoint-each-worker-4887--3-mib).

## Step 3: pinned staging, NUMA binding and a driver setting clear 128 MiB

The extra 128 MiB [belongs to the UVM driver](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu#step-3-remove-the-128-mib-residue--3-mib-on-every-gpu). It appears when the GPU keeps reading the same pageable host memory: ordinary pages the kernel may move or age.

The mechanism is specific to Grace. On Grace, [the GPU reads host memory through the CPU's page tables](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu#why-on-grace-the-gpu-uses-the-cpus-page-tables). The kernel's NUMA balancing briefly makes entries inaccessible, and reclaim clears access flags to find unused pages ("aging"). A GPU that touches such an entry faults. The UVM driver [may then move the page into GPU memory](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu#why-some-gpus-keep-128-mib), taking 64 × 2 MiB at once and keeping it until the process exits.

[Each fix](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu#step-3-remove-the-128-mib-residue--3-mib-on-every-gpu) keeps the kernel away from what the GPU reads:

| Fix | GPUs with residue |
|---|---|
| None, first runs | 24 of 28 |
| [Pinned staging](https://github.com/vllm-project/vllm/pull/67899) for weight loads | 6 of 40 |
| NUMA memory policy, low host memory pressure | 0 of 88, against 5 of 24 without |
| Strict NUMA binding, the two most pressured nodes | 3 of 40 |
| `uvm_disable_sam_migration=1` | 0 of 132 GPU samples |

A NUMA policy works because [the kernel skips NUMA balancing for a process that has one](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu#why-some-gpus-keep-128-mib). Aging under pressure can still trigger the fault. The driver setting [stops the driver moving ordinary host memory into GPU memory](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu#step-3-remove-the-128-mib-residue--3-mib-on-every-gpu). It needs a module reload on each host, so vLLM cannot set it. Driver 580 never shows the residue: it [always puts faulting pages in CPU memory](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu#why-some-gpus-keep-128-mib).

## Where the 4 seconds of a sleep and 6 of a wake go

The post times each phase [per rank, in cycles 2 and 3 of the checkpoint run](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu#where-sleep-and-wake-time-goes).

| Phase | Seconds | What moves |
|---|---|---|
| Weight copy to host | 0.75–1.26 | 80 GiB |
| Unmap, release KV cache and graph pool, suspend NCCL | 0.6–0.8 | |
| Checkpoint | 1.8–2.2 | 4.8 GiB copied, context torn down |
| **Sleep total** | **4.1–4.3** | |
| Restore | 2.2–3.0 | context rebuilt, 4.8 GiB copied back |
| Map weight memory | 0.9–1.2 | 532 `cuMemMap`/`cuMemSetAccess` calls |
| Weight copy to GPU | 0.5–1.1 | 80 GiB |
| Resume NCCL | 1.1–1.9 | communicator buffers re-registered |
| **Wake total** | **6.1–6.2** | |

Our back-of-envelope: 80 GiB in 0.75–1.26 s is about 64–107 GiB/s to host. With NUMA binding, [each copy takes 0.4–0.5 s](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu#where-sleep-and-wake-time-goes), about 160–200 GiB/s. The post states no link bandwidth to compare these with.

The weights are not the slow part. Restore moves 4.8 GiB but takes longer than the 80 GiB weight copy. Its time [grows with how much host memory is registered](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu#where-sleep-and-wake-time-goes), not how much it copies. The post's appendix traces most of it to [about 9 million minor page faults per worker](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu#appendix-details). NCCL, the GPU communication library, takes 1.1–1.9 s more to resume.

## What it costs: decode speed and seconds per cycle

The first cost is on main. With custom all-reduce off, as the merged executor requires, [TP4 decode at concurrency 1 is 41% slower](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu#results): 6.02 ms per token against 4.26 ms. TP4 is tensor parallelism across four GPUs. The fork's [custom all-reduce patch](https://github.com/aoshen02/vllm/pull/220) brings it to 5.03 ms. [A second patch](https://github.com/aoshen02/vllm/pull/239) keeps a fused kernel and reaches 4.20 ms, level with the default. On MiniMax-M3.1-Flash, turning off a fused finalize kernel [costs 5.8–6.1% output throughput](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu#a-second-model-on-main-minimax-m31-flash) on top.

The second cost is the checkpoint's own time, and it pairs with what it buys. In the [Results table](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu#results), Step 1 alone sleeps in 1.8–2.0 s and wakes in 2.2–2.3 s on later cycles. With the checkpoint, sleep takes 4.1–4.3 s and wake 6.1–6.2 s. By our arithmetic, the last 4.8 GiB costs about 2 s more per sleep and 4 s more per wake. On the 46B trainer, that memory bought under 1% throughput.

We infer the checkpoint earns its seconds only where the trainer needs those gigabytes. For the trainer the post measured, Step 1 did most of the work.

## What it costs: locked host memory and a slow first wake

Sleep moves memory to the host. It does not remove it. The first sleep [takes 5–12 s longer](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu#where-sleep-and-wake-time-goes) because it allocates and locks the host backups: 86 GB, or 80 GiB, per GPU.

The first wake can be slow: [up to 17.1 s](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu#where-sleep-and-wake-time-goes), against 4.4–6.8 s for later wakes with the checkpoint. The nightly build's first wake took 145 s. The cause is aging again. On a memory-short node, [reclaim ages the worker's registered host memory](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu#slow-first-wake), and Restore then resets each aged page with a TLB flush. In a test, aging 16 GiB took Restore from 0.41 s to 2.43 s.

Three things decide it, per the post:

- **Swap.** Reclaim only ages memory it could swap out, so a container with no swap avoids it.
- **When memory is locked.** [vllm#67898](https://github.com/vllm-project/vllm/pull/67898) locks each worker's memory at startup, because locking an already-aged page does not undo the aging.
- **Binding.** Strict binding made it worse: [8 of 14 strict runs had a slow first wake](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu#slow-first-wake), against 0 of 8 with soft binding.

Even with locking at startup, [2 of 32 runs still had a slow first wake](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu#limits-and-next-steps). The authors have not found which pages aged first.

## What was measured: one GB300 node, three cycles, gsm8k

The headline comes from one setup, and [the post lists its conditions](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu#results):

| Condition | Main run |
|---|---|
| Model | DeepSeek-V4.1-Flash |
| Parallelism | DP4EP4, four GPUs |
| Hardware | one GB300 node |
| Driver | 610.43.02 |
| Kernel | Linux 6.14.0-1013-nvidia-64k, 64 KiB pages |
| Software | nightly `153dc046` plus the authors' branch `blog-validation-fin9` |
| Sleep level | 1 |
| Cycles | three sleep/wake cycles per run |
| Accuracy test | gsm8k, 1,319 questions, before the first sleep and after every wake |
| Weight precision | not reported |
| Baseline | the nightly build, level-1 sleep |

The rows build on each other:

| Setup | Asleep per GPU | Sleep (s) | Wake (s) |
|---|---|---|---|
| Nightly, level 1 | 16,730 MiB | 6.9, first cycle | 145, first cycle |
| + Step 1 | 4,887 MiB | 8.5 / 2.0 / 1.8 | 4.4 / 2.3 / 2.2 |
| + Step 2 | 3 MiB, 125–129 on some GPUs | 9.9 / 4.1 / 4.3 | 5.6 / 6.1 / 6.2 |
| + Step 3, pinned staging and strict binding, 10 runs | 3 MiB, 129 on 3 of 40 GPUs | 9.8–10.9 / 3.1–4.1 | 4.7–13.5 / 4.4–6.5 |

These runs [predate vllm#67898](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu#results), so their first wakes include the slow-first-wake problem.

## The evidence: unchanged accuracy, and a headline main does not yet run

Accuracy holds within noise. On the full 1,319 questions, gsm8k [moves about ±0.01–0.02 between runs of the same engine](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu#results), with or without sleep; one standard error is 0.008. The nightly row went from 0.908 to 0.897 after three wakes, inside that band. Two finer checks agree. On Qwen3-8B, vLLM's log-probabilities [matched the trainer's after each weight sync](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu#what-this-buys). On MiniMax-M3.1-Flash, eight prompts gave [the same tokens, log-probabilities and top-5 tokens](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu#a-second-model-on-main-minimax-m31-flash) after every wake.

The gap is between the headline and main. ["What runs on main today is single-node TP without expert parallelism, on driver 610."](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu#try-it) The headline DP4EP4 run is expert parallel and used the fork. On main, 3 MiB on every GPU and a fast first wake need [four open pull requests](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu#try-it) (vllm#72093, #67898, #67899 and #67900). Under heavy host-memory pressure, each host also needs the driver setting.

The MiniMax run is the closest to main: a nightly build with three changes. It left [3 MiB on one GPU and 127–129 MiB on three](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu#a-second-model-on-main-minimax-m31-flash), slept in 3.1–3.7 s, and reached its first token after wake in 4.3–6.0 s. A normal start took 270–350 s.

The post leaves out the trainer's GPU type, an itemised path from 16,730 to 4,887 MiB in prose, and the cause of the rare slow first wake.

## What a nearly empty sleeping engine makes possible

The scope today is [in-place sleep on the same host, not migration](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu#limits-and-next-steps). Next, the authors plan to land the vLLM pull requests and move the NCCL side to `NCCL_SUSPEND_GPU`. They also plan to validate the driver fix for the IMEX bug and run DP8EP8 over InfiniBand on driver 580. Multi-node setups such as [MNNVL, with an IMEX shim, and RoCE already run end to end](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu#what-runs-with-checkpoint) with driver 610, on the authors' still-open patches.

For your own colocated setup, the post gives you something to measure. Find the memory threshold your trainer crosses, such as the next micro-batch, before paying for the last gigabytes. Then decide whether the checkpoint's 2 s per sleep and 4 s per wake buy you anything. Lock the host memory the GPU reads, early, and check the UVM driver setting on Grace hosts.

What could go right is an inference engine that costs the trainer 3 MiB while asleep and wakes in seconds, not minutes. For an RL loop that switches between generating and training many times, we think that turns colocation from a memory compromise into a scheduling choice, paid for in host RAM.

## Sources

- [vLLM Sleep Now Gives the Trainer the Whole GPU, Leaving Just 3 MiB](https://vllm.ai/blog/2026-12-07-sleep-whole-gpu), Zhixin Huo, Nils Matteson, NVIDIA Team, Ao Shen and Pengrong Xie, vLLM blog, 7 December 2026
- [vllm#67756: no CUDA contexts in API servers](https://github.com/vllm-project/vllm/pull/67756), vLLM, GitHub
- [vllm#72037: `cudaHostAlloc` weight backups](https://github.com/vllm-project/vllm/pull/72037), vLLM, GitHub
- [vllm#72093: lock the backups and worker memory](https://github.com/vllm-project/vllm/pull/72093), vLLM, GitHub
- [vllm#64186: `CUDACheckpointExecutor`](https://github.com/vllm-project/vllm/pull/64186), vLLM, GitHub
- [vllm#56373: single-GPU checkpoint prototype](https://github.com/vllm-project/vllm/pull/56373), vLLM, GitHub
- [vllm#67899: pinned staging](https://github.com/vllm-project/vllm/pull/67899), vLLM, GitHub
- [vllm#67898: lock worker memory at startup](https://github.com/vllm-project/vllm/pull/67898), vLLM, GitHub
- [aoshen02/vllm#220: keep custom all-reduce](https://github.com/aoshen02/vllm/pull/220), GitHub
- [aoshen02/vllm#239: NVLink multicast buffers and fused all-reduce](https://github.com/aoshen02/vllm/pull/239), GitHub

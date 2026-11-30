---
# Drafted from Lead r5xybey4 (PyTorch blog), picked 2026-11-30, per
# docs/editorial/case-study-writing-guide.md. published and reviewed are
# the pick time (make daily may move them to a Gap Day); make release
# keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "ExecuTorch-TensorRT: how PyTorch runs TensorRT without libtorch"
description: "One exported PyTorch graph, split between TensorRT engines and a CUDA fallback, runs on an 8 GB Jetson; each build stays tied to one kind of GPU."
kind: case-study
vertical: ai-ml-systems
tags: ["executorch", "tensorrt", "pytorch", "edge-inference", "robotics"]
published: "2026-11-27T17:07:48Z"
verified: 2026-11-30
reviewed: "2026-11-30T17:37:35Z"
author: mira-vance
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: system-name.png
# hero_alt: "What the image shows"
# Optional: related Explainer slugs and extra sources (title + url).
# related: [metastable-failures]
---

A 3.6-billion-parameter robot policy, pi0.5, [produces a chunk of 50 actions in about half a second](https://pytorch.org/blog/executorch-tensorrt-pytorch-robot-policies-at-nvidia-tensorrt-speed/) on an 8 GB NVIDIA Jetson Orin Nano. On that board PyTorch eager mode runs out of memory, and the process that succeeds never loads PyTorch. This is how ExecuTorch-TensorRT splits one exported graph between two GPU backends, what that buys on a small board, and what it still costs.

## TL;DR

- ExecuTorch-TensorRT is the [workflow in Torch-TensorRT 2.15 and ExecuTorch 1.6](https://pytorch.org/blog/executorch-tensorrt-pytorch-robot-policies-at-nvidia-tensorrt-speed/) that compiles a PyTorch model with TensorRT and saves it as an ExecuTorch program. The program runs from C++ or Python without libtorch.
- Each older route fails a robot somewhere. On the ONNX route [one unknown op fails the build](https://pytorch.org/blog/executorch-tensorrt-pytorch-robot-policies-at-nvidia-tensorrt-speed/), and Torch-TensorRT's usual output needs more than 1 GB of libtorch.
- `torch.export` captures the graph and TensorRT claims what it can convert. ExecuTorch's CUDA backend compiles the rest with AOTInductor, and a small runtime runs both from a `.pte` and a `.ptd` file.
- The price: every build is [tied to one kind of GPU](https://pytorch.org/blog/executorch-tensorrt-pytorch-robot-policies-at-nvidia-tensorrt-speed/), big policies are cut into a chain by hand, and green contexts shorten delays without removing them. The surprise: it ties ONNX-TensorRT and does not clearly beat it. The gain is the [0.7 to 1.4 GB](https://pytorch.org/blog/executorch-tensorrt-pytorch-robot-policies-at-nvidia-tensorrt-speed/) it saves over running the same engines inside PyTorch.

## One graph, two backends, two files

The diagram is ours, redrawn from the text of the PyTorch post; its own two figures are in [the original](https://pytorch.org/blog/executorch-tensorrt-pytorch-robot-policies-at-nvidia-tensorrt-speed/). Read it top to bottom. A build machine with the robot's kind of GPU turns one PyTorch model into two files. The robot then runs those files with a runtime that has no PyTorch in it.

```mermaid
%% title: How ExecuTorch-TensorRT turns one PyTorch policy into a program that runs without libtorch (redrawn from the PyTorch post's description)
flowchart TD
  Big["Step 4: a policy too big to build at once is cut into a chain of programs"]
  subgraph Build["Build machine: the robot's kind of GPU, PyTorch installed"]
    Export["Step 1: torch.export captures the policy as a graph of PyTorch ops"]
    Split["TensorRT claims every part it can convert; the CUDA partitioner takes the rest"]
    TRT["Step 2: TensorRT builds one engine per claimed part"]
    AOTI["Step 2: the CUDA backend compiles its part with AOTInductor"]
  end
  PTE[("policy.pte: the program, its TensorRT engines and the CUDA backend's code")]
  PTD[("aoti_cuda_blob.ptd: the CUDA backend's weights")]
  subgraph Robot["Robot: ExecuTorch runtime, no libtorch"]
    RT["Step 3: the runtime hands each part to its backend, on one CUDA stream"]
    BT["TensorRT backend"]
    BC["CUDA backend"]
  end
  Share["Step 5: several policies share the GPU: shared engines for memory, green contexts for compute"]
  Big --> Export --> Split
  Split --> TRT --> PTE
  Split --> AOTI --> PTD
  AOTI --> PTE
  PTE --> RT
  PTD --> RT
  RT --> BT
  RT --> BC
  Share -.-> RT
```

Steps 1 to 3 below follow the three stages the post numbers: capture and split, compile and pack, load and run. Steps 4 and 5 are our labels for the two side boxes: the chain for a policy too big to build in one piece, and several policies on one GPU.

## Why a robot cannot carry libtorch

A policy is the model that chooses the robot's next moves. It [hands them out in batches called action chunks](https://pytorch.org/blog/executorch-tensorrt-pytorch-robot-policies-at-nvidia-tensorrt-speed/), 50 actions in the post's example. A robot that finishes one chunk before the next is ready has to stop and wait. Sending the work to a server adds a network round trip, which the post says ["can easily take 100 ms"](https://pytorch.org/blog/executorch-tensorrt-pytorch-robot-policies-at-nvidia-tensorrt-speed/), and the robot cannot always rely on that link. So the model runs on the robot's own computer.

That computer is small and shared. One pool of memory [serves the CPU, the GPU, the cameras and every model](https://pytorch.org/blog/executorch-tensorrt-pytorch-robot-policies-at-nvidia-tensorrt-speed/). On the Orin Nano, importing PyTorch alone [takes about 2.2 s and 550 MB](https://pytorch.org/blog/executorch-tensorrt-pytorch-robot-policies-at-nvidia-tensorrt-speed/).

The fastest way to run a model on NVIDIA hardware is [TensorRT, NVIDIA's inference compiler](https://pytorch.org/blog/executorch-tensorrt-pytorch-robot-policies-at-nvidia-tensorrt-speed/). It compiles the model into engines, which ExecuTorch's docs gloss as ["programs optimized for your GPU"](https://docs.pytorch.org/executorch/1.6/backends/tensorrt/tensorrt-overview.html). The trouble is the trip from PyTorch to an engine. Torch-TensorRT, the compiler on the PyTorch side, normally produces output that [needs libtorch to run](https://pytorch.org/blog/executorch-tensorrt-pytorch-robot-policies-at-nvidia-tensorrt-speed/): PyTorch's C++ libraries. The post counts the cost: "That's more than 1 GB of libraries, and a process that loads it holds hundreds of MB that inference never uses."

On a board where everything shares 8 GB, a camera pipeline or a second model cannot have that memory. The benchmark below measures it.

## The four older routes, and where each one stops

The post lists [four ways into TensorRT](https://pytorch.org/blog/executorch-tensorrt-pytorch-robot-policies-at-nvidia-tensorrt-speed/) that existed before.

- **Through ONNX.** Export the model to an [ONNX](https://onnx.ai/) file and build an engine from it. The post calls this fast and well proven. But the model must pass two converters its owner does not control: PyTorch's ONNX exporter and TensorRT's ONNX parser. An op that either one does not know fails the build, and the usual fix is a TensorRT plugin written in C++.
- **By hand.** Write the model again, one layer at a time, against TensorRT's network definition API. That gives full control, but "every new model is new work", and checking the result against PyTorch falls to you.
- **TensorRT Model Connect.** NVIDIA's [public-preview tool](https://github.com/NVIDIA/TensorRT-Model-Connect) builds engines directly from the Hugging Face checkpoints it supports and runs them from C++ with no PyTorch. Its reach ends at its list of supported models.
- **Torch-TensorRT inside PyTorch.** No ONNX file, but the output needs libtorch, as above.

The deciding argument is what happens to an op TensorRT cannot convert. On the ONNX route it fails the build. On the new route it goes to a second GPU backend in the same program, ["instead of failing the build"](https://pytorch.org/blog/executorch-tensorrt-pytorch-robot-policies-at-nvidia-tensorrt-speed/). The parts TensorRT does take are ordinary TensorRT engines, so the post expects about the speed of calling TensorRT directly. We infer the goal from that pairing: keep TensorRT's speed, and stop treating one unsupported op as a failed build.

## Step 1: torch.export captures the graph and TensorRT claims first

[ExecuTorch](https://executorch.ai/) is PyTorch's framework for running models on edge devices. A model is compiled ahead of time into a program, which [a small runtime runs without libtorch](https://pytorch.org/blog/executorch-tensorrt-pytorch-robot-policies-at-nvidia-tensorrt-speed/). Hardware support comes from backends (the docs also say "delegates"). TensorRT is one. The [CUDA backend](https://docs.pytorch.org/executorch/1.6/backends/cuda/cuda-overview.html), ExecuTorch's own way to run models on NVIDIA GPUs, is another.

The compile starts with [`torch.export`](https://docs.pytorch.org/docs/stable/export.html), which [captures the model as a graph of PyTorch ops](https://pytorch.org/blog/executorch-tensorrt-pytorch-robot-policies-at-nvidia-tensorrt-speed/). No second model format sits in the middle. Then the graph is split in a fixed order: ["TensorRT takes what it can first, and the `CudaPartitioner` takes the rest"](https://docs.pytorch.org/TensorRT/user_guide/runtime_performance/executorch.html#export-a-model). The docs do not define a partitioner. From its use, we infer it is the component that assigns parts of the graph to one backend.

The post's worked example is a toy model of three ops, [y = cos(erfinv(tanh(x)))](https://pytorch.org/blog/executorch-tensorrt-pytorch-robot-policies-at-nvidia-tensorrt-speed/). TensorRT has no converter for `erfinv`. So the saved program lists three delegates, in order: [`['TensorRTBackend', 'CudaBackend', 'TensorRTBackend']`](https://docs.pytorch.org/executorch/1.6/backends/tensorrt/tensorrt-overview.html#sending-unsupported-operators-to-the-cuda-backend). The compiler [reports which ops did not go to TensorRT, and why](https://pytorch.org/blog/executorch-tensorrt-pytorch-robot-policies-at-nvidia-tensorrt-speed/).

One confusion is worth clearing up: the GPU fallback is not automatic. By default, the ops TensorRT rejects [run on ExecuTorch's CPU kernels](https://docs.pytorch.org/executorch/1.6/backends/tensorrt/tensorrt-overview.html#sending-unsupported-operators-to-the-cuda-backend), "with a copy in each direction on every call". `erfinv` has no CPU kernel, so without the CUDA partitioner the toy model fails to load.

## Step 2: each backend compiles its part into a .pte and a .ptd

Two compilers now work on one graph. TensorRT [turns each part it claimed into an engine](https://pytorch.org/blog/executorch-tensorrt-pytorch-robot-policies-at-nvidia-tensorrt-speed/). The CUDA backend puts its part through [AOTInductor](https://docs.pytorch.org/docs/stable/torch.compiler_aot_inductor.html), PyTorch's ahead-of-time compiler, to [generate CUDA kernels that run without libtorch](https://docs.pytorch.org/executorch/1.6/backends/cuda/cuda-overview.html). That step needs a CUDA toolkit on the build machine, because the backend [compiles with `nvcc`, the CUDA compiler](https://docs.pytorch.org/executorch/1.6/backends/tensorrt/tensorrt-overview.html).

The output is two files.

| File | What it holds |
|---|---|
| `policy.pte` | The ExecuTorch program and, by default, [the TensorRT engines](https://docs.pytorch.org/executorch/1.6/backends/tensorrt/tensorrt-overview.html) |
| `aoti_cuda_blob.ptd` | [The CUDA backend's weights](https://pytorch.org/blog/executorch-tensorrt-pytorch-robot-policies-at-nvidia-tensorrt-speed/) |

The post's second figure also draws the CUDA backend's compiled code inside the `.pte`. Engines can move out of it: an option [writes them to a `.ptd` beside the `.pte`](https://docs.pytorch.org/executorch/1.6/backends/tensorrt/tensorrt-overview.html#performance-options), and the post says an engine [can be larger than 2 GB](https://pytorch.org/blog/executorch-tensorrt-pytorch-robot-policies-at-nvidia-tensorrt-speed/).

Two details cause trouble in practice. By default the weight file [has the same name for every model](https://docs.pytorch.org/executorch/1.6/backends/tensorrt/tensorrt-overview.html#sending-unsupported-operators-to-the-cuda-backend), so exporting a second model into the same directory replaces the first one's weights. The post's advice is one folder per export, and ship both files. And TensorRT has no float64, so the guide says to [compile a float64 model with `truncate_double=True`](https://docs.pytorch.org/TensorRT/user_guide/runtime_performance/executorch.html#export-a-model); without it, every call fails.

## Step 3: a small runtime runs both backends on one CUDA stream

On the robot, the ExecuTorch runtime [passes each part to the backend that owns it](https://pytorch.org/blog/executorch-tensorrt-pytorch-robot-policies-at-nvidia-tensorrt-speed/). Both backends run in the same program, on the same CUDA stream: an ordered queue of GPU work.

The inputs, the outputs and the tensors that cross between the backends [can stay on the GPU](https://pytorch.org/blog/executorch-tensorrt-pytorch-robot-policies-at-nvidia-tensorrt-speed/), with no detour through the CPU. "Can" matters. By default the program [moves its inputs from CPU to GPU ahead of the first backend](https://docs.pytorch.org/TensorRT/user_guide/runtime_performance/executorch.html#keep-inputs-and-outputs-on-the-gpu) and brings its outputs back after the last. Exported the other way, a camera frame already in GPU memory goes straight in. That choice [is baked into the `.pte`](https://docs.pytorch.org/executorch/1.6/backends/cuda/cuda-overview.html#activation-memory-who-owns-the-gpu-copies): a program expects host tensors or device tensors, not both.

One option trims the cost of each call. With `use_cuda_graphs=True`, each engine's GPU work is [captured one time as a CUDA graph, then replayed in a single launch](https://pytorch.org/blog/executorch-tensorrt-pytorch-robot-policies-at-nvidia-tensorrt-speed/). It is [off by default](https://docs.pytorch.org/TensorRT/user_guide/runtime_performance/executorch.html#cuda-graph-replay), and an engine [gets no replay if its input shapes change on every call](https://docs.pytorch.org/executorch/1.6/backends/tensorrt/tensorrt-overview.html#performance-options).

The robot's install shrinks too. The Python runtime in ExecuTorch 1.6 [runs without the torch library](https://pytorch.org/blog/executorch-tensorrt-pytorch-robot-policies-at-nvidia-tensorrt-speed/): it takes and returns NumPy arrays. A run-only install is about 4.6 GB, against 11 GB for the full one. Note what that number is made of: the runtime, the TensorRT backend, and the TensorRT and CUDA libraries they need. "Small runtime" describes the ExecuTorch part. The saving that matters on the board is in the process's memory, not on its disk.

## Step 4: big policies are chained into smaller programs

A TensorRT engine performs best when it [is built for one kind of GPU](https://pytorch.org/blog/executorch-tensorrt-pytorch-robot-policies-at-nvidia-tensorrt-speed/), so the build happens on the same kind of board as the robot's. A build holds the whole model in memory. On the 8 GB Orin Nano, a 3.6-billion-parameter policy does not fit in one piece.

So the authors [cut pi0.5 and GR00T each into a chain of smaller programs](https://pytorch.org/blog/executorch-tensorrt-pytorch-robot-policies-at-nvidia-tensorrt-speed/). Each program is built by its own process, which loads only that program's weights. The board never holds the full checkpoint.

Both policies produce actions by repeating a single "denoising" step, so [that step is one program](https://pytorch.org/blog/executorch-tensorrt-pytorch-robot-policies-at-nvidia-tensorrt-speed/). It runs ten times for pi0.5 and four times for GR00T. Tensors pass from one program to the next on the GPU.

Loading has the same problem in a smaller form. The TensorRT backend [loads its engines through ExecuTorch's shared GPU memory allocator](https://pytorch.org/blog/executorch-tensorrt-pytorch-robot-policies-at-nvidia-tensorrt-speed/), so no extra copies are made. Without it, the post says, pi0.5's second engine would not load on the Orin Nano at all.

The post does not say how many programs each chain has, where the cuts fall, or how long a build takes on the board. The benchmark's method page adds one hint: compiling the three larger policies on the 8 GB board ["may need swap space"](https://github.com/shoumikhin/lerobot/blob/53bcdad3e4/examples/export/README.md).

## Step 5: several policies share one GPU

Most robots run several models at once. The post describes [a big policy that plans, a perception model on every camera frame, and a small controller at a fixed, high rate](https://pytorch.org/blog/executorch-tensorrt-pytorch-robot-policies-at-nvidia-tensorrt-speed/), all on one GPU.

Memory is the easier half. If a process loads one program twice, for example a policy for each arm, Torch-TensorRT 2.15 holds its engines in GPU memory a single time. On the Orin Nano that cut the second load [from 805 MiB to 76 MiB](https://pytorch.org/blog/executorch-tensorrt-pytorch-robot-policies-at-nvidia-tensorrt-speed/). A second option gives every engine on a device [one shared buffer for temporary results](https://docs.pytorch.org/executorch/1.6/backends/tensorrt/tensorrt-overview.html#performance-options). Its price is that two engines sharing the buffer never run at the same time.

Compute is harder. One big model can occupy every streaming multiprocessor (SM), the units that run GPU work, and [the other models wait](https://pytorch.org/blog/executorch-tensorrt-pytorch-robot-policies-at-nvidia-tensorrt-speed/). NVIDIA's tool for this is the green context: ["a lightweight context associated, from its creation, with a set of specific GPU resources"](https://docs.nvidia.com/cuda/cuda-programming-guide/04-special-topics/green-contexts.html#green-contexts). Work sent to one can use only the SMs and work queues it was given.

ExecuTorch runs every GPU backend [on the CUDA stream the caller picks](https://pytorch.org/blog/executorch-tensorrt-pytorch-robot-policies-at-nvidia-tensorrt-speed/). So the recipe is one green context per policy, one stream per green context, and one thread per policy. The thread is needed because `forward()` blocks until its GPU work is done. Each policy's work then stays on its own SMs.

## What it costs: one GPU per build, hand-cut chains, a partial fence

The first cost is portability. By default, each engine is [tied to the operating system, the GPU and the TensorRT version of the machine that exports it](https://docs.pytorch.org/executorch/1.6/backends/tensorrt/tensorrt-overview.html). A fleet with two kinds of board needs two builds, each made on its own kind of board.

The second is the chain, which someone cuts by hand today. NVIDIA is [working on compiling big models without splitting them](https://pytorch.org/blog/executorch-tensorrt-pytorch-robot-policies-at-nvidia-tensorrt-speed/), so the Orin Nano can build each as a single program "with lower latency and a simpler workflow". We infer from that wording that the chain costs some latency now. The post gives no figure.

The third is that a green context fences compute only. The post lists [the limits](https://pytorch.org/blog/executorch-tensorrt-pytorch-robot-policies-at-nvidia-tensorrt-speed/) itself:

- Memory bandwidth and other GPU resources stay shared, "so delays get shorter but don't go away".
- Jetsons have few SMs, 8 on the Orin Nano and 20 on the AGX Thor, so they split only a few ways.
- Torch-TensorRT sizes each engine for the whole GPU, so an engine whose kernels need more SMs than its context holds can fail.

NVIDIA's own guide adds that even with separate SMs, ["concurrent execution of independent GPU work is not guaranteed"](https://docs.nvidia.com/cuda/cuda-programming-guide/04-special-topics/green-contexts.html#motivation-when-to-use).

The fourth is version pinning. The wheels target [CUDA 13.2, so a Jetson needs JetPack 7.2 or newer](https://pytorch.org/blog/executorch-tensorrt-pytorch-robot-policies-at-nvidia-tensorrt-speed/). They cannot reuse JetPack 7.2's own TensorRT 10, because Torch-TensorRT 2.15 needs TensorRT 11.4.

## The evidence: within 4% of ONNX-TensorRT

The post ran four policies from LeRobot, Hugging Face's robot-learning library, [five ways on a Jetson Orin Nano Super](https://pytorch.org/blog/executorch-tensorrt-pytorch-robot-policies-at-nvidia-tensorrt-speed/) (8 GB), with the same weights and inputs and nothing quantized. Each cell below is milliseconds per action chunk, then the MiB the policy's process holds, CPU and GPU together. "OOM" is out of memory.

| Policy | ExecuTorch-TensorRT | ONNX-TensorRT | Torch-TensorRT | torch.compile | PyTorch eager |
|---|---|---|---|---|---|
| ACT (52M) | 26 ms, 407 MiB | 25, 415 | 26, 1083 | 42, 1642 | 48, 1435 |
| SmolVLA (450M) | 120, 1146 | 121, 1178 | 120, 2615 | 159, 4125 | 765, 3095 |
| pi0.5 (3.6B) | 467, 5538 | 452, 5429 | OOM | OOM | OOM |
| GR00T 1.7 (3B, fine-tuned) | 215, 5301 | 208, 5272 | 215, 6464 | OOM | OOM |

Each time is the median of three runs of 100 chunks, after 20 warm-up chunks, on the released Torch-TensorRT 2.15.0 and ExecuTorch 1.6.0. The method page dates the runs to [November 12 and 13, 2026](https://github.com/shoumikhin/lerobot/blob/53bcdad3e4/examples/export/README.md).

ExecuTorch-TensorRT does not clearly beat the ONNX route. It is [within 4% of it on every policy](https://pytorch.org/blog/executorch-tensorrt-pytorch-robot-policies-at-nvidia-tensorrt-speed/), and the post calls differences of a few milliseconds run-to-run noise. Against PyTorch eager mode it is up to 6.4 times faster.

The gain is against the Torch-TensorRT column, which runs the same TensorRT engines inside PyTorch. That costs [0.7 to 1.4 GB more](https://pytorch.org/blog/executorch-tensorrt-pytorch-robot-policies-at-nvidia-tensorrt-speed/). On GR00T it is 6,464 MiB against 5,301, a gap of 1,163 MiB (our subtraction). pi0.5 does not fit at all. On the high-end Jetson AGX Thor all five ways fit, and the compiled paths perform alike.

## What the benchmark leaves out

The rows cannot be compared with each other. The method page gives [chunk sizes of 100 actions for ACT, 50 for SmolVLA and pi0.5, and 16 for GR00T](https://github.com/shoumikhin/lerobot/blob/53bcdad3e4/examples/export/README.md). So pi0.5's 467 ms produces 50 actions and GR00T's 215 ms produces 16: about 9 ms and 13 ms per action (our division).

The big policies leave little room. On pi0.5 the process holds 5,538 MiB, about 5.4 GiB (our conversion). The board's 8 GB also serves the CPU, the cameras and every other model, and the post shows no second model running beside pi0.5.

Some cells are older than the rest. The method page says the out-of-memory results [come from an earlier run with pre-release builds](https://github.com/shoumikhin/lerobot/blob/53bcdad3e4/examples/export/README.md) and were not retried on the released packages. Its accuracy check, each compiled policy against the original on 50 frames, comes from that earlier run too. The page is plain about that check's reach: "They do not show that the robot is safe or that it does the task."

The post publishes no build times, no latency for a chain against a single program, and no measurement of green contexts under load. A [26-billion-parameter Gemma 4 run on an A100](https://pytorch.org/blog/executorch-tensorrt-pytorch-robot-policies-at-nvidia-tensorrt-speed/) is reported only as producing the same output tokens as the CUDA backend alone, with no timings.

## What it makes possible on a small board

The post is a release announcement and names no robot in production. Next on its list are single-program builds for big policies and, with Hugging Face, [ExecuTorch export for LeRobot policies](https://pytorch.org/blog/executorch-tensorrt-pytorch-robot-policies-at-nvidia-tensorrt-speed/), tracked per policy and GPU in [a public issue](https://github.com/pytorch/executorch/issues/24353).

The table settles one decision. If your model already builds through ONNX, this route will not make it noticeably faster or smaller; the two are tied. Move when an op blocks the ONNX build, or when you run TensorRT inside PyTorch and need that 0.7 to 1.4 GB back.

Before you commit, three checks answer what the post cannot:

- Run the export and read the compiler's report of ops that left TensorRT. Each one is a boundary between backends. Without the CUDA partitioner it is a CPU copy on every call.
- Build on the target board. If the model does not fit in one piece, you cut a chain by hand until single-program builds arrive.
- Count your SMs before planning green contexts. Eight split only a few ways.

The shape is useful beyond robots. A fast, narrow compiler claims first, and a general one takes the rest on the same device. In our view, the lesson is to treat a compiler's coverage gap as a routing decision, not a failed build. What could go right is a deploy target with no training framework on it. The model leaves PyTorch once, at build time, and the memory PyTorch held goes back to the robot.

## Sources

- [ExecuTorch-TensorRT: PyTorch Robot Policies at NVIDIA TensorRT Speed](https://pytorch.org/blog/executorch-tensorrt-pytorch-robot-policies-at-nvidia-tensorrt-speed/), PyTorch blog, last updated 24 November 2026
- [Torch-TensorRT: ExecuTorch deployment guide](https://docs.pytorch.org/TensorRT/user_guide/runtime_performance/executorch.html), Torch-TensorRT documentation
- [TensorRT Backend](https://docs.pytorch.org/executorch/1.6/backends/tensorrt/tensorrt-overview.html), ExecuTorch 1.6 documentation
- [CUDA Backend](https://docs.pytorch.org/executorch/1.6/backends/cuda/cuda-overview.html), ExecuTorch 1.6 documentation
- [Green Contexts](https://docs.nvidia.com/cuda/cuda-programming-guide/04-special-topics/green-contexts.html), NVIDIA CUDA Programming Guide
- [LeRobot export examples: benchmark method and full tables](https://github.com/shoumikhin/lerobot/blob/53bcdad3e4/examples/export/README.md), the method page the PyTorch post links
- [torch.export](https://docs.pytorch.org/docs/stable/export.html), PyTorch documentation
- [AOTInductor](https://docs.pytorch.org/docs/stable/torch.compiler_aot_inductor.html), PyTorch documentation
- [ExecuTorch](https://executorch.ai/)
- [ONNX](https://onnx.ai/)
- [TensorRT Model Connect](https://github.com/NVIDIA/TensorRT-Model-Connect), NVIDIA
- [ExecuTorch issue 24353: LeRobot policy export tracking](https://github.com/pytorch/executorch/issues/24353)

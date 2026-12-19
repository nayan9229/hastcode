---
# Skeleton from Lead kjxuqzwp (github.com), picked 2026-12-19, drafted per
# docs/editorial/case-study-writing-guide.md. published and reviewed are the pick time in India (make daily may move them to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "Rattle: how Anthropic's verified language carries proofs to x86"
description: "Rattle proves function contracts over MIR and down to x86-64 bytes, but trusts its frontend and only tests its model of x86 and Linux."
kind: case-study
vertical: languages-runtimes
tags: ["formal-verification", "compilers", "rust", "proof-assistants", "anthropic"]
published: "2026-12-19T21:06:36+05:30"
verified: 2026-12-19
reviewed: "2026-12-19T22:18:54+05:30"
author: lennart-ise
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: system-name.png
# hero_alt: "What the image shows"
related: [parallel-compiler-frontend, agentic-development]
---

Rattle is Anthropic's [Rust-like, dependently typed language](https://github.com/anthropics/rattle#rattle), published as a research preview. Each function carries `requires` and `ensures` contracts [written in AnTT](https://github.com/anthropics/rattle#overview), the proof assistant in the same repository. The compiler turns those contracts into proof obligations over MIR, its intermediate representation. Verified backends then [prove they preserve that meaning](https://github.com/anthropics/rattle#overview) down to an x86-64 Linux executable. That is why the README's `Vec` accessor `at` ["has no bounds check, since each caller proves that the index is in bounds."](https://github.com/anthropics/rattle#overview) This piece follows `at` down the chain and marks each link as proved, trusted or only tested.

## TL;DR

- Rattle is a research-preview language whose functions state contracts in AnTT, and whose compiler [lifts those contracts into proof obligations over MIR](https://github.com/anthropics/rattle#overview).
- Anthropic wants high-performance programs with strong guarantees and [a relatively small trusted codebase](https://github.com/anthropics/rattle#rattle), as language models write more of the code.
- The chain runs source, trusted frontend, MIR with formal semantics, verified backends, then an executable whose [x86 and Linux model is tested, not proved](https://github.com/anthropics/rattle#security-considerations).
- The price: one userspace process on [x86-64 Linux with no glibc](https://github.com/anthropics/rattle#open-questions), known holes, no audit. The surprise: a verified zlib that decompresses [about 1.5x as fast as libdeflate](https://github.com/anthropics/rattle#rattle-1) in a preliminary benchmark.

## The chain from contract to running process

The diagram is ours, redrawn from the text of [Rattle's README](https://github.com/anthropics/rattle); the README has no figure of its own. Watch the status in each box: the proof covers only the two middle boxes. Everything we describe is the repository's `main` branch, as we read it in December 2026.

```mermaid
%% title: Where Rattle's proof holds, from source to a running process (redrawn from the README's description)
flowchart TD
  Src["Rattle source: at, with requires and ensures written in AnTT"] --> FE["Frontend: Rattle source to MIR. TRUSTED"]
  FE --> MIR["MIR with formal semantics: contracts lifted to proof obligations, checked in AnTT. PROVED"]
  MIR --> BE["Verified backends: each proves it preserves the program's semantics. PROVED"]
  BE --> Exe["x86-64 Linux executable, no glibc, one userspace process"]
  Exe --> Model["Model of x86 and Linux: match with real hardware and kernel TESTED, not proved"]
  C["Calls to C: declared contract taken as an axiom. TRUSTED"] -.-> MIR
  Tool["AnTT kernel, serializer and caches, the Rust toolchain, the unverified rattle binary. TRUSTED"] -.-> MIR
```

Each label comes from one line of a Source:

| Box | Status | Where the Source says it |
|---|---|---|
| Frontend, source to MIR | Trusted | [Overview](https://github.com/anthropics/rattle#overview) |
| MIR semantics and proof obligations | Proved | [Overview](https://github.com/anthropics/rattle#overview) |
| Verified backends | Proved | [Overview](https://github.com/anthropics/rattle#overview) |
| x86-64 Linux, no glibc, one process | Scope | [Open questions](https://github.com/anthropics/rattle#open-questions) |
| x86 and Linux model | Tested | [Security considerations](https://github.com/anthropics/rattle#security-considerations) |
| Calls to C | Axiom | [Open questions](https://github.com/anthropics/rattle#open-questions) |
| AnTT kernel, serializer, Rust toolchain | Trusted | [AnTT trusted base](https://github.com/anthropics/rattle/blob/main/antt/README.md#trusted-base), [Security considerations](https://github.com/anthropics/rattle#security-considerations) |

The sections below walk the boxes top to bottom, then the side boxes, then what the chain buys and costs.

## Why Anthropic wants proofs, not more tests

The goal is [end-to-end verification of general-purpose programs](https://github.com/anthropics/rattle#rattle), down to the bytes of the executable on the target processor. The README sets [three goals](https://github.com/anthropics/rattle#rattle): correctness, fast compilation and fast binaries. Correctness starts at memory safety by default and, in the README's words, "scales up to functional correctness proofs of large systems".

The motivation is who writes the code. The authors call formal verification [a critical technology when language models write most code](https://github.com/anthropics/rattle#rattle). A test samples behaviour; a proof covers every input the contract allows. We infer the appeal for machine-written code: a reviewer checks a short contract instead of reading every line the model produced. The README itself lists [legible contracts for readers who do not know AnTT](https://github.com/anthropics/rattle#open-questions) as an open question, so that benefit is not yet shown.

The README names no design it rejected. It credits [Rust, RustBelt, CompCert and related verified-compilation work](https://github.com/anthropics/rattle#acknowledgments) as the ground it builds on. If you already run agents behind guides and checks, a proof is the strictest check of the kind our [harness engineering explainer](/languages-runtimes/agentic-development/) describes.

## Contracts in AnTT: what `at` promises and what callers owe

A Rattle contract is a precondition and a postcondition, both [expressed in AnTT](https://github.com/anthropics/rattle#overview). The README's `at` takes `&self` and an `index: usize` and returns `&T`. Its `requires` clause is `index < length self.now`. Its `ensures` clause is `specs.IsAt self.now index result.now`: the result is the element at that index.

The body is an `unsafe` pointer offset and a dereference, with no comparison and no branch. That is safe only because the obligation moved: [each caller proves](https://github.com/anthropics/rattle#overview) that its index is in bounds.

The compiler handles the routine proofs itself. It [discharges the routine obligations from the borrow checker](https://github.com/anthropics/rattle/blob/main/rattle/README.md#how-it-works) and leaves the rest to a tactic or a handwritten proof.

Here is the saving in a model of our own (our numbers, not Anthropic's). A loop that calls a checked accessor on every element of a 1,000-element `Vec` runs 1,000 compare-and-branch pairs. With `at`, we infer it runs none, because the loop's own bound discharges `index < length`. Anthropic publishes no number for this saving.

The `at` example also carries `#[total]`, which the README does not define. In the zlib example, a crate marked `#![total]` has its functions [proven to terminate and to never panic](https://github.com/anthropics/rattle/blob/main/rattle/examples/zlib/README.md#the-top-level-theorem). We infer `#[total]` makes the same promise for one function.

## Step 1: the frontend turns source into MIR, and is trusted

The first link is not proved. In the README's words, ["the frontend's compilation of Rattle source to MIR is trusted"](https://github.com/anthropics/rattle#overview). The reason given is that the surface language has no defined semantics yet. You cannot prove a translation preserves meaning when the source has none on paper.

For `at`, the compiler's reading of `index < length self.now` and the pointer arithmetic is taken on trust. This is not hypothetical. The threat model says the frontend [silently miscompiles some programs](https://github.com/anthropics/rattle/blob/main/rattle/docs/THREAT_MODEL.md#known-bugs-in-the-front-end). Those programs can still be verified, because the proof describes the MIR the frontend produced. The proof then holds for the wrong program.

The frontend is [proven memory safe apart from its calls into AnTT](https://github.com/anthropics/rattle/blob/main/rattle/README.md#how-it-works), but trusted, not proved, to be correct. We infer the trust sits here because the surface language changes fastest during a preview.

## Step 2: MIR carries the semantics and the proof obligations

MIR is where meaning is fixed. Rattle has [fully defined formal semantics on its MIR](https://github.com/anthropics/rattle#overview), and the compiler lifts each function's contracts into proof obligations over that MIR.

For `at`, the obligation is to show that, on any state where `index < length self.now` holds, the MIR body returns a reference that satisfies `specs.IsAt`. For each caller, the obligation is the precondition at the call site. AnTT's checker accepts or rejects each proof.

This is also where memory safety comes from. The README promises it [by default](https://github.com/anthropics/rattle#rattle), and we infer it is stated in the same MIR semantics, since the unchecked dereference in `at` is legal only under the proved bound. The README adds a limit at this layer: the semantics [model stack and heap overflows but cannot yet rule them out](https://github.com/anthropics/rattle#open-questions).

## Step 3: verified backends carry the proof to x86-64 bytes

A proof about MIR says nothing about machine code unless the lowering is proved too. Rattle lowers MIR to an x86 Linux executable through verified backends, and ["each backend has to prove that it preserves the original program's semantics"](https://github.com/anthropics/rattle#overview).

So the `at` that runs is the `at` that was proved. The backend's theorem carries proofs to the executable [for programs without foreign code](https://github.com/anthropics/rattle/blob/main/rattle/README.md#how-it-works), and such a program has no undefined behaviour. The speed claim sits here too: a [fully verified, self-hosted O3 backend](https://github.com/anthropics/rattle#rattle) the README calls competitive with LLVM O3. It gives no benchmark for that comparison.

The output target is narrow. Rattle [supports only x86-64 Linux with no glibc](https://github.com/anthropics/rattle#open-questions), and it [verifies a single userspace Linux process](https://github.com/anthropics/rattle#open-questions).

## Step 4: the x86 and Linux model is tested, not proved

The proof stops at a model. The proofs end at a model of x86 and Linux, ["whose match with the real ones is tested, not proved."](https://github.com/anthropics/rattle#security-considerations) The model's instruction semantics are [based on the Intel and AMD manuals](https://github.com/anthropics/rattle#acknowledgments) and on synthesis of observed experimental data.

The model is large. Linux boots on it [from reset to a shell on four processors](https://github.com/anthropics/rattle#the-formal-x86-processor-model), and GCC, Python, Java with its JIT, nginx and Doom run on it.

The testing is stated. The processor model got [red-teaming by Claude and fuzz testing on real hardware](https://github.com/anthropics/rattle/blob/main/x86-model/README.md#validation). The Linux model was [tested against builds of Linux 6.18.63 and 6.18.66](https://github.com/anthropics/rattle/blob/main/x86-model/x86-user/docs/CLAIM.md#linux-itself), often on an emulated processor. A round compares at least 50,000 calls, and it skips about half of the programs with threads.

The model also assumes its environment, and [nothing checks those assumptions at run time](https://github.com/anthropics/rattle#security-considerations). Examples: no processor or kernel bugs, no debugger attached, nobody writing the process's memory through `/proc`. For `at`, we infer such a write could break the bound the caller proved.

## What sits outside the proof: C calls and the toolchain

Two side boxes in the diagram are trusted, not proved.

Calls to C are axioms. In the README's words, ["Calls to C take their declared contract as an axiom, and no theorem covers the resulting executable."](https://github.com/anthropics/rattle#open-questions) One wrong C contract can make every proof that relies on it hold for a program that does not exist.

The toolchain is the second. The compiler is [bootstrapped directly from AnTT](https://github.com/anthropics/rattle#overview), which is [unverified and uses the Rust toolchain](https://github.com/anthropics/rattle#security-considerations). The bootstrap ends with [two O3 builds that must match byte for byte](https://github.com/anthropics/rattle/blob/main/rattle/README.md#bootstrapping), but the final `rattle` executable is not verified. Theorems about the compiler [do not strictly carry over](https://github.com/anthropics/rattle#security-considerations) to that binary, which statically links AnTT and musl.

The checker is trusted too. `antt check` trusts [the fast kernel, the serializer, caches from earlier runs, native extensions, three crates and the Rust toolchain](https://github.com/anthropics/rattle/blob/main/antt/README.md#trusted-base). The threat model adds that [no person has read the kernel line by line](https://github.com/anthropics/rattle/blob/main/rattle/docs/THREAT_MODEL.md#what-is-trusted).

Two operating rules follow. A check does not defend against hostile build files or forged caches, so do not [share AnTT's or Bazel's cache](https://github.com/anthropics/rattle#security-considerations) with jobs you do not trust. And Rattle [makes no guarantees](https://github.com/anthropics/rattle#security-considerations) for a program built without proofs.

## AnTT: a cubical type theory that also checks Mathlib

AnTT is the proof assistant in which contracts and proofs are written. It implements [predicative Cartesian cubical type theory](https://github.com/anthropics/rattle/blob/main/antt/README.md#antt), with univalence and higher inductive types, and is most directly inspired by Cubical Agda and cooltt. Its [minimal kernel rechecks each term](https://github.com/anthropics/rattle/blob/main/antt/README.md#antt) that its elaborator produces.

Anthropic tests the checker on mathematics. Nearly all of Lean's Mathlib is ported, with [over 230,000 theorems translated and checked](https://github.com/anthropics/rattle#antt). The AnTT README puts a cold check at [about six minutes on 16 cores](https://github.com/anthropics/rattle/blob/main/antt/README.md#antt), preliminary. A Lean proof of the Generalized Riemann Hypothesis became [1.4 GB of AnTT proof terms](https://github.com/anthropics/rattle#antt) and was checked; that proof has not been peer-reviewed.

The point is scale: the checker that accepts `at` and its callers also accepts research mathematics.

## The evidence: a verified zlib, about 1.5x libdeflate

The headline result is zlib. Rattle's verified zlib [decompresses whole files about 1.5x as fast as libdeflate](https://github.com/anthropics/rattle#rattle-1), which the README calls the fastest unverified library in its preliminary benchmark. Three implementations meet [the same 500-line specification](https://github.com/anthropics/rattle#rattle-1), and the inline AVX-512 assembly is proved too.

The method is in the [zlib example](https://github.com/anthropics/rattle/blob/main/rattle/examples/zlib/README.md#performance-preliminary). It runs every compression level of zlib, zlib-ng, zlib-rs, miniz_oxide, libdeflate, Intel's ISA-L and lean-zip on an AMD EPYC 9R45 (Zen 5). The corpus is a held-out set of 42 public files. The text gives no speed-up number, only plots. On [the decompression plot](https://github.com/anthropics/rattle/blob/main/rattle/examples/zlib/plots/decompression.svg), the two fast Rattle builds reach 1,880 MiB/s against libdeflate's 1,179. By our arithmetic that is nearer 1.6x.

The theorem is narrower than "zlib". The reference decoder, about 500 lines, follows the RFCs. That it matches the format used in practice [cannot be proven, so it is tested against zlib](https://github.com/anthropics/rattle/blob/main/rattle/examples/zlib/README.md#what-is-trusted). The port [lacks streaming and preset dictionaries](https://github.com/anthropics/rattle/blob/main/rattle/examples/zlib/README.md#performance-preliminary).

The other demos: an [expression compiler](https://github.com/anthropics/rattle#rattle-1) whose specification is an interpreter, and a ray tracer called competitive with industry ray tracers (preliminary). The ray tracer's own README names the rival, [Intel Embree 4.4](https://github.com/anthropics/rattle/blob/main/rattle/examples/ray_tracer/README.md#performance-preliminary): on par on scenes with millions of shapes, taking 1.2x to 1.6x as long on small ones.

## Against Rust: a compile-speed target, and safety by proof

Rattle's speed claim against Rust is a goal, not a measurement. It [aims for 10x faster debug builds than Rust](https://github.com/anthropics/rattle#rattle) and incremental builds with an edit-to-binary time under 100 ms. The README publishes no measured build times against `rustc`; our explainer on [rustc's parallel frontend](/languages-runtimes/parallel-compiler-frontend/) shows where Rust's own check time goes.

Building the toolchain itself is slow today: a full build from source takes [four to six hours on 12 cores with 32 GiB of memory](https://github.com/anthropics/rattle/blob/main/rattle/README.md#building-from-source).

On safety, the difference is where the guarantee comes from. Rattle's memory safety is a theorem about MIR, and `at` drops its check because the caller's proof covers it. A program built without proofs gets no guarantee at all. The README calls adoption [inside an existing Rust crate graph](https://github.com/anthropics/rattle#open-questions) an open question.

## What it costs

The README states its own limits plainly. Rattle is ["not security audited"](https://github.com/anthropics/rattle#rattle) and should not be used to deploy or verify untrusted or malicious code. [AnTT and Rattle both have known holes](https://github.com/anthropics/rattle#security-considerations), and there may be more. The repository is a research preview, [not maintained and not accepting contributions](https://github.com/anthropics/rattle#rattle).

The scope is narrow: one userspace process, x86-64 Linux, no glibc. The README lists more gaps as [open questions](https://github.com/anthropics/rattle#open-questions):

- no way yet to rule out stack and heap overflow;
- termination can be proved, but not liveness, constant time or freedom from side channels;
- how to compose theorems across languages, so that C need not stay an axiom;
- a monorepo-like setup driven by Bazel, and no package registry.

There is also the proof itself. Every caller of `at` owes a proof of its index. The README does not say how long those proofs take to write or check.

## What it makes possible

Today Rattle is a research preview with three Rattle demos. The README asks next how to [scale to large distributed systems](https://github.com/anthropics/rattle#open-questions), more targets and kernel development, and states no dates.

The lesson for your own systems is the map, not the language. Any claim that code is "verified" covers a chain of links. Ask which are proved, which are trusted and which are only tested, and where the C calls sit. Rattle's README answers all four in its own text, which makes it a model for reading any such claim.

What could go right is a bounds check that disappears because a proof replaced it, with no loss of safety. A contract becomes the thing a reviewer reads, and the machine code follows from it. The cost is a narrow target, trusted links at both ends and proofs every caller must write.

## Sources

- [anthropics/rattle: README](https://github.com/anthropics/rattle), Anthropic, GitHub, read December 2026; code under the Apache License 2.0
- [Rattle compiler README](https://github.com/anthropics/rattle/blob/main/rattle/README.md), Anthropic, GitHub
- [Rattle threat model](https://github.com/anthropics/rattle/blob/main/rattle/docs/THREAT_MODEL.md) and [its details](https://github.com/anthropics/rattle/blob/main/rattle/docs/THREAT_MODEL_DETAILS.md), Anthropic, GitHub
- [AnTT README](https://github.com/anthropics/rattle/blob/main/antt/README.md), Anthropic, GitHub
- [x86 model README](https://github.com/anthropics/rattle/blob/main/x86-model/README.md) and [the Linux process claim](https://github.com/anthropics/rattle/blob/main/x86-model/x86-user/docs/CLAIM.md), Anthropic, GitHub
- [A verified zlib in Rattle](https://github.com/anthropics/rattle/blob/main/rattle/examples/zlib/README.md) and [its decompression plot](https://github.com/anthropics/rattle/blob/main/rattle/examples/zlib/plots/decompression.svg), Anthropic, GitHub
- [A verified ray tracer](https://github.com/anthropics/rattle/blob/main/rattle/examples/ray_tracer/README.md), Anthropic, GitHub

---
# Drafted by hand from
# https://www.amazon.science/blog/trusting-the-bytes-automated-formal-verification-at-the-machine-code-level
# (not in the Intake queue) per docs/editorial/case-study-writing-guide.md.
# published and reviewed are the draft time in India; make release keeps
# it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "mlkem-native: how Amazon proves the machine code, not the C"
description: "Amazon proves compiled mlkem-native binaries correct in HOL Light, taking the compiler out of the trusted base at the cost of one proof per build."
kind: case-study
vertical: languages-runtimes
tags: ["formal-verification", "compilers", "post-quantum", "proof-assistants", "amazon"]
published: "2026-12-21T09:40:00+05:30"
verified: 2026-12-21
reviewed: "2026-12-21T09:44:45+05:30"
author: lennart-ise
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: system-name.png
# hero_alt: "What the image shows"
related: [anthropic-rattle, google-anneal, hybrid-post-quantum-key-exchange]
---

Amazon's Automated Reasoning Group reports that [11 complete binaries](https://www.amazon.science/blog/trusting-the-bytes-automated-formal-verification-at-the-machine-code-level) of two post-quantum libraries took "no more than three days each to verify". The same kind of work used to take more than a year by hand. The proofs are not about the C source. They are about the instruction bytes a compiler produced from it. Here is the kind of C those bytes come from:

```c
/* Written for this piece, not taken from mlkem-native. */
uint16_t ct_select(uint16_t a, uint16_t b, uint16_t secret_bit)
{
    uint16_t mask = (uint16_t)(0 - secret_bit); /* 0x0000 or 0xFFFF */
    return (uint16_t)((a & ~mask) | (b & mask));
}
```

The C has no `if` on `secret_bit`. Nothing in the language stops a compiler from adding one. [Rattle](/languages-runtimes/anthropic-rattle/) answers that by proving its own compiler's backends; Amazon proves each binary instead. This piece follows `ct_select` from C to bytes and marks each link as proved, trusted or tested.

## TL;DR

- Amazon proves compiled binaries of [mlkem-native](https://github.com/pq-code-package/mlkem-native/) and mldsa-native match FIPS 203 and FIPS 204, in [HOL Light on s2n-bignum's Arm and x86-64 models](https://www.amazon.science/blog/trusting-the-bytes-automated-formal-verification-at-the-machine-code-level).
- The reason: a proof about C trusts the compiler, and a size-optimizing compiler once put a branch on secret data into Kyber's reference code.
- Claude Opus 5.5 wrote the specifications in hours and each binary's proof in a day or two; the proofs are [replayed in independent checkers](https://www.amazon.science/blog/trusting-the-bytes-automated-formal-verification-at-the-machine-code-level).
- The price is one proof per build and a trusted instruction model. The surprise: proved ML-KEM assembly about 1.2 to 1.6 times as fast as the optimized baseline.

## The path from C source to proved bytes

The diagram is ours, redrawn from the text of [Amazon's post](https://www.amazon.science/blog/trusting-the-bytes-automated-formal-verification-at-the-machine-code-level) and the [Nativity proof repository](https://github.com/hol-light-family/nativity); Amazon's own figures are in the post. Watch the second box: the compiler sits outside every proof. Everything here describes mlkem-native and mldsa-native v2.1 and Nativity's `main` branch, as we read them in December 2026.

```mermaid
%% title: What Amazon proves about an mlkem-native binary, and what it trusts (redrawn from Amazon's description)
flowchart TD
  Src["C source, such as ct_select"] --> CC["GCC or Clang at -O2, -O3 or -Os. OUTSIDE THE PROOF"]
  CC --> Bin["Binary: the instruction bytes that run"]
  Bin --> Model["s2n-bignum decoder and Arm or x86-64 model. TRUSTED, tested against Sail models"]
  Model --> Thm["Theorem: matches FIPS 203, stays in its buffers, no secret-dependent branches or addresses. PROVED"]
  Spec["Specification written by Claude, checked against the FIPS pseudocode"] -.-> Thm
  Script["Proof script written by Claude. NOT TRUSTED"] -.-> Kernel["HOL Light kernel, trace replayed in HolLean"]
  Kernel --> Thm
  Hyp["memset, memcpy, randombytes: contracts kept as hypotheses"] -.-> Thm
```

| Box | Status | Where the Source says it |
|---|---|---|
| Compiler | Outside the proof | [Amazon's post](https://www.amazon.science/blog/trusting-the-bytes-automated-formal-verification-at-the-machine-code-level) |
| Instruction model | Trusted, tested | [s2n-bignum soundness, B1](https://github.com/awslabs/s2n-bignum/blob/main/SOUNDNESS.md#b1-isa-model-fidelity) |
| Theorem | Proved | [Nativity's build notes](https://github.com/hol-light-family/Nativity/blob/main/mlx-native/README.md#mlx-native) |
| Proof script | Not trusted | [Amazon's post](https://www.amazon.science/blog/trusting-the-bytes-automated-formal-verification-at-the-machine-code-level) |
| Library calls | Hypotheses | [Nativity's build notes](https://github.com/hol-light-family/Nativity/blob/main/mlx-native/README.md#mlx-native) |

## Why a proof about the C misses the branch a compiler adds

ML-KEM is the post-quantum half of [hybrid key exchange in TLS](/apis-networking/hybrid-post-quantum-key-exchange/), so its timing matters. A proof about its source code holds only if the compiler keeps the source's meaning and its security. Amazon's post gives the case. An early Kyber reference implementation was written never to branch on secret data. Yet ["a compiler optimizing for code size on x86-64 processors introduced exactly such a branch"](https://www.amazon.science/blog/trusting-the-bytes-automated-formal-verification-at-the-machine-code-level).

That is `ct_select` going wrong. The mask trick is correct C, and C promises the result, not the instructions that compute it. The authors put it in one line: ["A proof about the C code cannot catch this type of vulnerability, whereas a proof about the machine code does."](https://www.amazon.science/blog/trusting-the-bytes-automated-formal-verification-at-the-machine-code-level)

The team had already done the source half. In [earlier work](https://www.amazon.science/blog/verifying-and-optimizing-post-quantum-cryptography-at-amazon) it proved mlkem-native's C free of safety issues such as buffer overflows. It also proved correctness and no information leakage for the parts written directly in assembly. The gap was the compiled C between them.

## Two ways to close the gap: trust the compiler, or prove each build

The post weighs source-level proofs against binary-level ones. Source-level proofs are written once, but they keep the compiler in the trusted base. Binary-level proofs [remove the compiler from the trusted base](https://www.amazon.science/blog/trusting-the-bytes-automated-formal-verification-at-the-machine-code-level), and pay twice for it.

The first payment is detail. A proof over bytes must track whether a value sits in a register or in memory, which source code never says. The second is repetition: a different compiler or flag gives different bytes, ["so every build needs its own proof"](https://www.amazon.science/blog/trusting-the-bytes-automated-formal-verification-at-the-machine-code-level).

Hand proofs made that second cost prohibitive. Verifying [mlkem-native's assembly routines by hand](https://www.amazon.science/blog/trusting-the-bytes-automated-formal-verification-at-the-machine-code-level) took over a year. The AI-driven proofs of mldsa-native's routines took less than a quarter. We infer that this drop is what made per-build proofs worth trying: at a year a build, nobody would.

## Step 1: GCC and Clang build the binaries, outside the proof

The team [compiled mlkem-native and mldsa-native](https://www.amazon.science/blog/trusting-the-bytes-automated-formal-verification-at-the-machine-code-level) with GCC and Clang at several optimization levels. It then proved [11 binaries in total](https://github.com/hol-light-family/nativity), from basic building blocks up to the top-level operations.

The proof repository, Nativity, lists its builds in a table. When we read it, the table had [more rows than the post's 11](https://github.com/hol-light-family/Nativity/blob/main/mlx-native/README.md#the-builds). It names GCC 12.3.0 at `-O2`, `-O3` and `-Os`, Clang 17.0.6 at `-O2` and `-O3`, and later Clang versions. It also covers RV32IM RISC-V builds and three hand-written assembly versions. We infer it grew after the post.

Nothing about the compiler enters the proof. A buggy compiler cannot make a proved binary wrong; it can only make the proof fail. For `ct_select`, that means no one asks whether Clang emitted a branch. The theorem about the bytes answers it.

## Step 2: s2n-bignum turns the bytes into Arm or x86-64 instructions

The proofs run on [s2n-bignum's models of Arm and x86-64](https://www.amazon.science/blog/trusting-the-bytes-automated-formal-verification-at-the-machine-code-level), built on the HOL Light theorem prover. A decoder reads the bytes into instructions, and the model says what each instruction does to registers, flags and memory.

That model is trusted, and it was [written by hand from the Arm and Intel reference manuals](https://github.com/pq-code-package/mlkem-native/blob/main/SOUNDNESS.md#b1-isa-model-fidelity-assembly). The s2n-bignum project tests it by [co-simulation](https://github.com/awslabs/s2n-bignum/blob/main/SOUNDNESS.md#b1-isa-model-fidelity): random encodings and register states run through the model and through an independent backend, and the results are compared. The repository calls that test "inherently incomplete".

So the team added a second check. It compared the instruction models with [independently written Sail models](https://www.amazon.science/blog/trusting-the-bytes-automated-formal-verification-at-the-machine-code-level) of Arm and x86. That exposed discrepancies in Arm's load instruction and x86's shift instruction. The post says no existing code depended on those cases.

## Step 3: the theorem covers the answer, the memory and the timing

Each compiled ML-KEM build carries theorems that [its functions](https://github.com/hol-light-family/Nativity/blob/main/mlx-native/README.md#mlx-native) "compute what FIPS 203 or FIPS 204 specifies". A second set says their memory accesses stay within the buffers they are given. A third says their branches, memory addresses and division operands depend only on public values.

For `ct_select`, the third theorem is the one that matters. It is a statement about the bytes. If a compiler had turned the mask into a branch on `secret_bit`, the proof would fail.

The coverage has edges. For the compiled ML-KEM builds, the theorems name `keypair`, `enc`, `dec` and their deterministic `_derand` forms, plus the key checks `check_pk` and `check_sk`. `memset`, `memcpy` and `randombytes` are not in the binary, so [their contracts remain hypotheses](https://github.com/hol-light-family/Nativity/blob/main/mlx-native/README.md#mlx-native) of the final theorems.

## Step 4: Claude writes the proof, and the kernel checks it

The proof scripts came from a model. The team [asked Claude Opus 5.5](https://www.amazon.science/blog/trusting-the-bytes-automated-formal-verification-at-the-machine-code-level) to verify the complete binaries compiled from both libraries. With minimal human guidance, Claude took a few hours to formalize the specifications and a day or two to prove each binary.

A script is not trusted. HOL Light accepts a theorem only through its kernel, which s2n-bignum describes as [about 400 lines of OCaml](https://github.com/awslabs/s2n-bignum/blob/main/SOUNDNESS.md#c1-trusted-computing-base-hol-light-kernel-and-ocaml-runtime) with 10 inference rules and 3 axioms. But the post notes that proof scripts could still subvert that check.

So each reasoning step is recorded, building on [HOLTrace](https://github.com/pq-code-package/mlkem-native/pull/1972). The trace is then replayed in HOL Light and in [HolLean](https://github.com/hol-light-family/HolLean), a reimplementation of HOL Light's kernel in Lean. The [v2.1.0 release notes](https://github.com/pq-code-package/mlkem-native/releases/tag/v2.1.0) of mlkem-native say this capture and replay removes "the need to review and trust HOL Light proof scripts". The post's version: [the proof scripts, and the AI that wrote them, then no longer need to be trusted](https://www.amazon.science/blog/trusting-the-bytes-automated-formal-verification-at-the-machine-code-level).

## Step 5: a second check that the specification says FIPS 203

A kernel proves what the specification says, not what the standard means. Claude wrote [deliberately abstract specifications](https://www.amazon.science/blog/trusting-the-bytes-automated-formal-verification-at-the-machine-code-level), and a wrong one would make every proof below it worthless.

The team checks them from another direction. A prototype compiler translates the pseudocode of FIPS 203 and FIPS 204 into Isabelle/HOL, a different prover. The team then proves the two descriptions equivalent. Known-answer tests and a Cryptol equivalence check add sanity checks on top.

Two links stay manual. Nativity's notes say two checks run by hand, outside `make` and CI. One is [that the transcriptions match the binaries](https://github.com/hol-light-family/Nativity/blob/main/mlx-native/README.md#mlx-native). The other is the proofs that its second models of FIPS 203 and FIPS 204 equal the specifications. We infer those are the points a reviewer of a new build must still look at.

## The evidence: proved assembly about 1.2 to 1.6 times as fast

Once whole binaries could be proved, the team went further. It [asked Claude Opus 5.5 to write ML-KEM directly in assembly](https://www.amazon.science/blog/trusting-the-bytes-automated-formal-verification-at-the-machine-code-level), as one program, and to prove it against FIPS 203. The Arm version took three days. The x86-64 AVX2 and AVX-512 versions took five more.

All of them are fully proved, and they run [about 1.2 to 1.6 times as fast](https://www.amazon.science/blog/trusting-the-bytes-automated-formal-verification-at-the-machine-code-level) as mlkem-native's optimized code. The main gain is cross-function batching. Hashing dominates ML-KEM's run time, and vector code computes four Keccak hashes at once. One program can batch hashes across function boundaries, which C's function structure makes hard. The post says Claude either remembered or rediscovered the method of [a recent paper](https://eprint.iacr.org/2026/2666).

Part of the gain is the baseline, the post admits. mlkem-native's Arm code had not hand-optimized every hot routine, and it had no AVX-512 version. For a second number, mlkem-native's own [v2.1.0 AVX-512 Keccak backend](https://github.com/pq-code-package/mlkem-native/releases/tag/v2.1.0) reports 11 to 16% fewer cycles on AMD c7a and 16 to 23% on Intel c7i and c8i, for ML-KEM-1024.

## What the Source leaves out

The post's text names no CPU, compiler flags or benchmark method for the 1.2 to 1.6 range, as far as we read it. It gives proof times as ranges, not per binary. Nativity adds one figure: on a 64-core machine with 12 domains, [the link of one build takes about 20 minutes to 3 hours](https://github.com/hol-light-family/Nativity/blob/main/mlx-native/README.md#running-the-proofs).

The post also does not say how often Claude's proof attempts failed, or how much "minimal human guidance" meant in hours. Nor does it reconcile its 11 binaries with Nativity's longer table.

On scope, the authors are direct. Asked whether binary-level verification should now be routine, their answer is ["Not yet."](https://www.amazon.science/blog/trusting-the-bytes-automated-formal-verification-at-the-machine-code-level) The post sets cryptographic code apart from arbitrary programs: those with complex data structures or file system and system interactions bring challenges it did not meet. The authors say ["it is not yet clear how far it generalizes"](https://www.amazon.science/blog/trusting-the-bytes-automated-formal-verification-at-the-machine-code-level).

## What it costs

Every build needs its own proof. Here is the arithmetic in a small model, an illustration, not a measurement. Say a library ships two architectures, two compilers and three optimization levels: 12 builds. At the post's "a day or two" each, that is 12 to 24 days of proof work per release. Ship only `-O2` on one compiler and it is 2 to 4 days.

The model under the proof has its own limits. mlkem-native's soundness notes say it is non-speculative, so [Spectre-class side channels are not addressed](https://github.com/pq-code-package/mlkem-native/blob/main/SOUNDNESS.md#b3-model-omissions-assembly). The proof also [cannot guarantee that hardware runs those instructions in constant time](https://github.com/awslabs/s2n-bignum/blob/main/SOUNDNESS.md#a3-constant-time-execution). The s2n-bignum notes point to opt-in features for that, such as Arm's DIT bit from Armv8.4-A.

For simplicity, we ignored the library calls in Step 3. They remain hypotheses: a wrong `memcpy` breaks the theorem's conclusion without breaking its proof.

## What it makes possible

Amazon's authors expect the remaining work to be ["mostly a tooling and automation problem"](https://www.amazon.science/blog/trusting-the-bytes-automated-formal-verification-at-the-machine-code-level). Their list is long: every OS, architecture, compiler and setting, larger code bases, state and side effects, and machine code generated from C++.

For your own systems, the lesson is where a claim of "verified" attaches. If a crypto library's proof is about its C, your compiler and flags are still trusted. If it is about the binary, it holds only for that build: rebuild with a new flag and the proof no longer applies. Ask which one you ship.

Ignore this if your hot code has no secrets and no hand-tuned assembly. Watch it if you ship constant-time code, or let a model write machine code. There, the post warns, [verification becomes the sole source of trust](https://www.amazon.science/blog/trusting-the-bytes-automated-formal-verification-at-the-machine-code-level).

What could go right is code that is both faster and proved, because the proof, not the compiler, carries the guarantee. The cost is a proof per build and an instruction model you must still trust.

## Sources

- [Trusting the bytes: Automated formal verification at the machine code level](https://www.amazon.science/blog/trusting-the-bytes-automated-formal-verification-at-the-machine-code-level), Hanno Becker, John Harrison and Ceren Kocaogullar Sener, Amazon Science, December 16, 2026
- [Verifying and optimizing post-quantum cryptography at Amazon](https://www.amazon.science/blog/verifying-and-optimizing-post-quantum-cryptography-at-amazon), Amazon Science
- [Nativity](https://github.com/hol-light-family/nativity) and [its mlx-native build notes](https://github.com/hol-light-family/Nativity/blob/main/mlx-native/README.md), hol-light-family, GitHub, read December 2026
- [mlkem-native](https://github.com/pq-code-package/mlkem-native/), its [v2.1.0 release notes](https://github.com/pq-code-package/mlkem-native/releases/tag/v2.1.0) and its [soundness notes](https://github.com/pq-code-package/mlkem-native/blob/main/SOUNDNESS.md), PQ Code Package, GitHub
- [HOLTrace capture and replay, pull request 1972](https://github.com/pq-code-package/mlkem-native/pull/1972), mlkem-native, GitHub
- [s2n-bignum soundness notes](https://github.com/awslabs/s2n-bignum/blob/main/SOUNDNESS.md), AWS Labs, GitHub
- [HolLean](https://github.com/hol-light-family/HolLean), hol-light-family, GitHub
- [IACR ePrint 2026/2666](https://eprint.iacr.org/2026/2666), the paper on batched Keccak the post cites

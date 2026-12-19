---
# Drafted by hand from https://github.com/google/anneal (not in the Intake
# queue) per docs/editorial/case-study-writing-guide.md. published and
# reviewed are the draft time in India; make release keeps it (ADR-0012).
# verified: is the Author's alone (ADR-0007).
title: "Anneal: how Google checks unsafe Rust with proofs in Lean 4"
description: "Anneal checks Lean 4 proofs against the MIR rustc compiled, so verified Rust is free of undefined behaviour. Today it covers a scalar subset."
kind: case-study
vertical: languages-runtimes
tags: ["formal-verification", "rust", "proof-assistants", "unsafe-rust", "google"]
published: "2026-12-19T21:44:36+05:30"
reviewed: "2026-12-19T21:44:36+05:30"
author: lennart-ise
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: system-name.png
# hero_alt: "What the image shows"
related: [parallel-compiler-frontend]
draft: true
---

Google's Anneal is a formal verifier for Rust, and its README states the goal in one line: extend "if it compiles, it works" [beyond safe Rust (to unsafe Rust)](https://github.com/google/anneal#anneal). Its alpha guide proves the claim on three lines of Rust, published under BSD-2-Clause, Apache-2.0 or MIT ([the example's `lib.rs`](https://github.com/google/anneal/blob/main/trusted/cargo-anneal/assets/scalar/lib.rs)):

```rust
pub fn zero() -> u64 {
    0
}
```

Change the `0` to a `1` and [the same proof fails](https://github.com/google/anneal/blob/main/docs/alpha.md#try-a-proof), with `[FAIL]` and exit code 1. Anneal starts where rustc's [type checking and borrow checking](/languages-runtimes/parallel-compiler-frontend/) end, on the compiler's own intermediate form. This piece follows `zero()` from source to receipt and marks each link as checked by a proof, trusted, or left to a human.

## TL;DR

- Anneal is Google's formal verifier for Rust: given a program, a specification and a proof, it [produces a receipt](https://github.com/google/anneal#anneal) of what is proven, what is assumed and what is wrong.
- It exists because Rust's type system [cannot express every rule `unsafe` code must follow](https://github.com/google/anneal#why-safe-rust-is-not-enough-for-unsafe-code), so some type-correct values still trigger undefined behaviour.
- It captures rustc's MIR into Lean 4 data, then lets [untrusted tactics find a proof that Lean's small kernel checks](https://github.com/google/anneal#how-anneal-earns-your-trust), inside an OS sandbox.
- The price today: alpha software that [verifies a pointer-free scalar subset](https://github.com/google/anneal/blob/main/docs/alpha.md#mir-verifier-alpha) of Rust on x86-64 Linux, with specifications that a human must still review.

## Anneal at a glance: one function, four files, one receipt

TODO(author): anthropic-rattle (draft) also proves contracts over MIR. When it is live, link it in the second paragraph ("Rattle takes the other route: a new language") and add it to `related`. Delete this line then.

Watch the colours of the boxes: only the blue ones are trusted. The diagram is ours, redrawn from the text of [the README](https://github.com/google/anneal#how-anneal-earns-your-trust) and [How Anneal Earns Your Trust](https://github.com/google/anneal/blob/main/docs/how-anneal-earns-trust.md#2-a-chain-is-only-as-strong-as-its-weakest-link); Anneal's repository has no figure of it.

```mermaid
%% title: How Anneal checks zero() (redrawn from Anneal's README and trust document)
flowchart TD
  Src["lib.rs: pub fn zero() -> u64"] --> Rustc["Pinned rustc: type check, borrow check, MIR cleanup. Runs outside the sandbox"]
  Rustc --> Cap["MIR capture to Lean data. TRUSTED"]
  Spec["Spec.lean: zero returns 0. Reviewed by a human"] --> Audit
  Proof["Proof.lean: tactics and proof libraries. UNTRUSTED, sandboxed"] --> Audit
  Cap --> Audit["Boundary and specification audit. TRUSTED"]
  Sem["Mechanized MIR semantics. TRUSTED"] --> Audit
  Audit --> Kernel["Lean 4 kernel checks the proof term"]
  Kernel --> Receipt["Receipt: proven, assumed, failed. TRUSTED"]
  classDef trusted fill:#dbeafe,stroke:#1d4ed8
  class Cap,Audit,Sem,Receipt trusted
```

The four blue boxes are the four parts of Anneal's [Trusted Computing Base](https://github.com/google/anneal#how-anneal-earns-your-trust) (TCB), the code whose bugs could let a false claim through. The sections below walk the diagram top to bottom: capture, specification, proof, kernel and audit, then the receipt.

This piece describes [`anneal-v0.2.0-alpha.19`](https://github.com/google/anneal/releases/tag/anneal-v0.2.0-alpha.19), released 2026-12-16, and the repository's documents as read on 2026-12-19.

## Why safe Rust's promise stops at unsafe code

Safe Rust is memory safe because the type checker [rejects any safe implementation that could break memory safety](https://github.com/google/anneal#why-safe-rust-is-not-enough-for-unsafe-code). A safe function must handle every value its types allow. The README contrasts two standard-library functions to show where that ends. The unsafe one is declared like this:

```rust
pub unsafe fn unchecked_div_exact(self, rhs: usize) -> usize;
```

Its safety contract says it is undefined behaviour [when `rhs == 0` or `self % rhs != 0`](https://github.com/google/anneal#why-safe-rust-is-not-enough-for-unsafe-code). No Rust type says "a pair of `usize`s such that `rhs != 0`". So `1usize.unchecked_div_exact(0)` compiles and fails at run time.

Anneal's README puts the difference in one line. In unsafe Rust, ["some type-safe values are still illegal"](https://github.com/google/anneal#why-safe-rust-is-not-enough-for-unsafe-code). Today a person checks each `unsafe` block against its contract. Anneal's own comparison table lists that [review surface](https://github.com/google/anneal#why-safe-rust-is-not-enough-for-unsafe-code) as "all `unsafe` blocks and their safety invariants". Anneal aims to make those contracts machine-checked, the way types already are.

## Why Anneal checks proofs instead of trusting a prover

A test suite says that certain inputs behave. A verifier claims [no valid input misbehaves](https://github.com/google/anneal/blob/main/docs/how-anneal-earns-trust.md#how-anneal-earns-your-trust). Anneal's trust document draws the consequence: if that claim can be faked, "a green check is **worse** than no check at all".

So Anneal [separates finding a proof from checking it](https://github.com/google/anneal#how-anneal-earns-your-trust). Every obligation is a theorem in Lean 4. Tactics, proof libraries and scripts search for the proof, and none of them is trusted. Lean's small kernel then checks the finished proof term. A buggy or hostile proof can make verification fail. It [cannot get a false theorem past the kernel](https://github.com/google/anneal#how-anneal-earns-your-trust).

The documents name one existing route that Anneal does not take. [Aeneas verifies safe Rust crates](https://github.com/google/anneal/blob/main/docs/extending/aeneas-interop-bridge.md#1-motivation-and-zero-tcb-architecture) by translating them into pure Lean programs. When a safe crate calls an unsafe leaf, Aeneas leaves a hook that an engineer fills with a Lean definition. Anneal's own design note names the gap: ["nothing links the hand-written Lean `def` to the real Rust implementation"](https://github.com/google/anneal/blob/main/docs/extending/aeneas-interop-bridge.md#1-motivation-and-zero-tcb-architecture). Anneal works on the compiled MIR instead. A bridge between the two is [planned, not shipped](https://github.com/google/anneal/blob/main/docs/extending/aeneas-interop-bridge.md).

## Step 1: capture copies rustc's MIR into Lean, without rewriting it

Capture hooks into a pinned rustc [after type checking, borrow checking and MIR cleanup](https://github.com/google/anneal/blob/main/docs/how-anneal-earns-trust.md#2-a-chain-is-only-as-strong-as-its-weakest-link). MIR, the Mid-level Intermediate Representation, is the form rustc lowers a function body to before code generation. Capture transcribes it into Lean data definitions "without semantic normalization". The trust document calls this ["mindless translation"](https://github.com/google/anneal/blob/main/docs/how-anneal-earns-trust.md#2-a-chain-is-only-as-strong-as-its-weakest-link), chosen to keep the trusted Rust code small.

For `zero()`, the result is a Lean value, `Captured.program`, holding one body that returns a 64-bit zero. Capture also [records the target layout, feature gates, panic strategy and overflow-check settings](https://github.com/google/anneal/blob/main/docs/how-anneal-earns-trust.md#2-a-chain-is-only-as-strong-as-its-weakest-link).

Two compiler flags are [enforced during capture](https://github.com/google/anneal/blob/main/docs/alpha.md#stage-0--mir-profile-v1-supported-vs-refused): `-Zmir-preserve-ub` and `-Zmir-opt-level=0`. We infer the reason from their names: an optimisation pass must not remove the undefined behaviour the proof is meant to rule out. The guide does not say so in those words.

The step outside the sandbox is the compiler itself. rustc, and any build script or procedural macro, [runs as the caller](https://github.com/google/anneal/blob/main/docs/alpha.md#mir-verifier-alpha). A passing result assumes an intact build host.

## Step 2: the specification says what zero() must return

The specification is a Lean module. For the example, `Spec.lean` defines the expected outcome, a returned scalar of value 0, and a property, [`returnsZero`](https://github.com/google/anneal/blob/main/trusted/cargo-anneal/assets/scalar/Spec.lean). It says the function returns that value and does not diverge.

In the alpha, specifications [live out of line in Lean modules](https://github.com/google/anneal#why-safe-rust-is-not-enough-for-unsafe-code). An untrusted tool lowers a Rust-like syntax into them; inline Rust specification syntax is roadmap work. A request file, `request.json`, names the function to verify and labels each Lean module as [`specification` or `proof`](https://github.com/google/anneal/blob/main/trusted/cargo-anneal/assets/scalar/request.json).

The label matters. Specification modules pass a [default-deny syntax check before Lean elaborates them](https://github.com/google/anneal/blob/main/docs/how-anneal-earns-trust.md#3-external-grounding-vs-internal-checks), which keeps them declarative and blocks custom axioms. The specification is also what a human must read. If it says the wrong thing, a correct proof proves the wrong thing.

## Step 3: the proof is untrusted, so it runs in a sandbox

`Proof.lean` holds the proof that `zero()` meets `returnsZero`. Here it is a few lines of Lean that [evaluate the captured body and compare the outcome](https://github.com/google/anneal/blob/main/trusted/cargo-anneal/assets/scalar/Proof.lean) with the expected return. For real code, Anneal ships agent skills for [writing specifications and scaling proofs](https://github.com/google/anneal#agent-skills).

Proof modules are deliberately free: only their import headers are [checked before elaboration](https://github.com/google/anneal/blob/main/docs/how-anneal-earns-trust.md#3-external-grounding-vs-internal-checks). Lean elaboration can run arbitrary metaprograms, so Anneal contains it at the OS level instead. On Linux, elaboration runs under [`bwrap` or Landlock with seccomp](https://github.com/google/anneal/blob/main/docs/alpha.md#mir-verifier-alpha), with no network and read-only inputs.

When no sandbox is available, verification fails closed. Passing `--allow-unsandboxed-elaboration` overrides that and [taints the receipt](https://github.com/google/anneal/blob/main/docs/how-anneal-earns-trust.md#3-external-grounding-vs-internal-checks).

## Step 4: the audit and the kernel decide

Before the kernel's verdict counts, the audit checks where each symbol in the theorem came from. Every symbol in a top-level theorem's statement must come from [`trusted/`, Lean's pinned foundation, the captured program or the reviewed specification](https://github.com/google/anneal/blob/main/docs/how-anneal-earns-trust.md#1-when-proving-theorems-about-code-its-the-destination-not-the-journey). The trust document calls this statement-origin separation. A proof can define helpers, but it cannot redefine what is being proved.

The audit then rejects the escape hatches a proof could use. Those are `sorry`, [custom axioms, `native_decide` and compiler overrides](https://github.com/google/anneal/blob/main/docs/how-anneal-earns-trust.md#2-a-chain-is-only-as-strong-as-its-weakest-link) such as `@[implemented_by]`. The Lean kernel checks what is left.

On newer Lean toolchains, the proof can also be replayed in [two independent kernels, `nanoda` and `con-ron`](https://github.com/google/anneal#how-anneal-earns-your-trust). That guards against a bug in Lean's own kernel. It is opt-in, for Lean `v4.35.0` and later.

## Step 5: the receipt says what was proved and what was assumed

A passing run writes a receipt, [`"schema_version": 3`](https://github.com/google/anneal/blob/main/docs/alpha.md#mir-verifier-alpha). It names the verified scope, the compilation settings, the digests of every input, the sandbox used and the assumptions.

The human-readable card prints [`[SCOPED]` for a selected function](https://github.com/google/anneal/blob/main/docs/alpha.md#try-a-proof). It prints `[OK]` only when a whole crate verified with no taint. For `zero()` the card says `[SCOPED]`, because the request names one function.

Now change the `0` to a `1`. Capture produces a different body, the kernel rejects the unchanged proof, and the card reads [`[FAIL]` with exit code 1](https://github.com/google/anneal/blob/main/docs/alpha.md#try-a-proof). Anneal also deletes any earlier success files from the artifacts directory first, so [a failing rerun never leaves old success evidence behind](https://github.com/google/anneal/blob/main/docs/alpha.md#try-a-proof).

## What it costs: a narrow subset today, and two things to review

The alpha is narrow. Profile v1 covers integers, `bool`, `char`, unit and [fieldless crate-local enums](https://github.com/google/anneal/blob/main/docs/alpha.md#stage-0--mir-profile-v1-supported-vs-refused). It refuses references, raw pointers, slices, structs, floats and generic types. It runs on x86-64 Linux with glibc, for one crate [with no required dependencies](https://github.com/google/anneal/blob/main/docs/alpha.md#mir-verifier-alpha). Anything outside the profile is refused, never approximated.

An experimental Profile v2 adds [borrowed slices and raw pointers](https://github.com/google/anneal/blob/main/docs/alpha.md#experimental-mir-profile-v2-borrowed-slices-and-raw-pointers). It does not model Rust's aliasing rules (Stacked or Tree Borrows). So it refuses any body that mixes references with raw pointers, which is where much real unsafe code lives.

Even a pass is conditional. Anneal promises correctness [only *if* the TCB audit log is correct](https://github.com/google/anneal#why-safe-rust-is-not-enough-for-unsafe-code), its assumptions hold, and the run raised no errors in an uncompromised environment. You still read two things: the specifications and the TCB audit log. The alpha guide adds that complete review-surface reporting is [still under development](https://github.com/google/anneal/blob/main/docs/alpha.md#mir-verifier-alpha).

## The evidence it works, and what the Source leaves out

Anneal tests its own semantics against outside references, not only its own tests. In blocking CI, it [proves refinement theorems against a pinned `lean-miri` model](https://github.com/google/anneal#how-anneal-earns-your-trust) for the Profile v1 subset. Differential tests run the same programs through [rustc at `-O0` and `-O2`, Miri with Tree Borrows](https://github.com/google/anneal#how-anneal-earns-your-trust), and Anneal's semantics, then compare results.

Two defences aim at the checker itself. Guard-mutation checks [break security guards on purpose](https://github.com/google/anneal/blob/main/docs/how-anneal-earns-trust.md#3-external-grounding-vs-internal-checks) and fail CI if the tests still pass. An agent-driven red-team harness [attacks the capture, sandbox and audit boundaries](https://github.com/google/anneal#how-anneal-earns-your-trust).

The alpha guide names one realistic target. A CI script checks the [endianness conversion in Starnix's `ebpf_core`](https://github.com/google/anneal/blob/main/docs/alpha.md#stage-0--mir-profile-v1-supported-vs-refused).

What the documents do not publish: how long a proof takes to write or check, and how many crates have been verified. They give no count of bugs found. The TCB [has not had an independent audit](https://github.com/google/anneal/blob/main/docs/alpha.md#mir-verifier-alpha). We found no paper by the team.

## What it makes possible

The README is plain about the present. Anneal is "not yet a trustworthy oracle for program correctness", but it [*is* "a useful oracle for program bugginess"](https://github.com/google/anneal#anneal). Its maturity is tracked as [Stage 0 to Stage 2](https://github.com/google/anneal/blob/main/docs/alpha.md#mir-verifier-alpha) in public issues, with no dates.

For your own code, the change it points at is who reviews what. Today every `unsafe` block, and its `SAFETY` comment, waits on a careful reader. Anneal moves the reading to a specification and an audit log, and hands the case-by-case checking to a machine.

What to watch: an aliasing model for Profile v2, dependencies between crates, and the planned Aeneas bridge. If those land, scalar helpers and byte-level parsers like `ebpf_core` are the first candidates. Until then, run it on small pure functions and read the receipt's assumptions line by line.

## Sources

- [google/anneal: README](https://github.com/google/anneal), Google, GitHub, read 2026-12-19; licensed BSD-2-Clause OR Apache-2.0 OR MIT, which covers the code quoted above
- [MIR verifier alpha guide](https://github.com/google/anneal/blob/main/docs/alpha.md), Google, GitHub
- [How Anneal Earns Your Trust](https://github.com/google/anneal/blob/main/docs/how-anneal-earns-trust.md), Google, GitHub
- [Zero-TCB Anneal–Aeneas interoperability architecture](https://github.com/google/anneal/blob/main/docs/extending/aeneas-interop-bridge.md), Google, GitHub
- The scalar example: [`lib.rs`](https://github.com/google/anneal/blob/main/trusted/cargo-anneal/assets/scalar/lib.rs), [`Spec.lean`](https://github.com/google/anneal/blob/main/trusted/cargo-anneal/assets/scalar/Spec.lean), [`Proof.lean`](https://github.com/google/anneal/blob/main/trusted/cargo-anneal/assets/scalar/Proof.lean) and [`request.json`](https://github.com/google/anneal/blob/main/trusted/cargo-anneal/assets/scalar/request.json), Google, GitHub
- [anneal-v0.2.0-alpha.19 release](https://github.com/google/anneal/releases/tag/anneal-v0.2.0-alpha.19), Google, GitHub, 2026-12-16

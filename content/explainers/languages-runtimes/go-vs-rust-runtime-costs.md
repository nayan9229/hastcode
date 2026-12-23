---
# Skeleton from Lead t4spm5gy (PlanetScale blog), picked 2026-12-23.
# Written to docs/editorial/comparison-writing-guide.md. published and reviewed are the pick time in India (make daily may move them to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "Go vs Rust: where each pays for memory safety and concurrency"
description: "Rust pays for safety at compile time; Go pays at run time in heap, GC and race tests. What each costs a backend service, and when to pick which."
kind: comparison
vertical: languages-runtimes
tags: ["go", "rust", "garbage-collection", "concurrency", "postgres-extensions"]
published: "2026-12-23T10:03:26+05:30"
verified: 2026-12-23
reviewed: "2026-12-23T19:28:05+05:30"
author: mira-vance
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: option-a-vs-option-b.png
# hero_alt: "What the image shows"
related: [parallel-compiler-frontend, planetscale-neki-differential-testing, structured-concurrency]
---

Go and Rust both give a backend service memory safety and cheap concurrency. They pay for it in different places. Rust pays at compile time: the borrow checker rejects code that could break memory safety and LLVM optimises the rest into a binary with no runtime. Go pays at run time: a concurrent garbage collector lets the heap grow to [about twice the live size](https://planetscale.com/blog/go-vs-rust#how-each-manages-memory), goroutines [start at 2 KB](https://planetscale.com/blog/go-vs-rust#how-each-handles-concurrency), and data races surface only under `-race`. PlanetScale runs both: [Vitess and Neki in Go, its Postgres search extensions in Rust](https://planetscale.com/blog/go-vs-rust#when-to-pick-which). So where does each language send the bill, and which one fits your service?

## TL;DR

- **Rust** proves memory safety and the absence of data races in the compiler, then ships a binary with no runtime; the cost is a slower build and the borrow checker's rules.
- **Go** compiles fast and moves the work into a runtime bundled with every binary: a concurrent garbage collector, a scheduler for 2 KB goroutines, and a race detector you run in tests.
- They differ most in when the cost lands: Rust's at build time, once; Go's in RAM, CPU and tail latency, for as long as the service runs.
- We infer: pick Go for network services and APIs, where a team's speed matters more than the last millisecond at p99. Pick Rust for tight memory, strict tail latency, heavy CPU work, or code inside a C host such as Postgres.

## One request handler through two pipelines

Both languages compile to native code and are statically typed, which is where PlanetScale places [a big part of the speedup in Anthropic's rewrite and Laravel's benchmarks](https://planetscale.com/blog/go-vs-rust#the-shared-baseline-compiled-and-static). The compiler knows each field's type and byte offset, so an addition can become [one machine instruction](https://planetscale.com/blog/go-vs-rust#the-shared-baseline-compiled-and-static). PlanetScale cites Anthropic's move of its Messages API from Python to Rust, which [uses "about 70% less CPU per request"](https://www.anthropic.com/research/migrating-api-to-rust), a third-party figure for that one service. The difference is what each compiler is asked to prove, and what it leaves for later.

The diagram sends the same handler through both. In Rust, `rustc` type-checks and borrow-checks it, LLVM optimises it, and the binary carries no runtime; memory is freed when its owner goes out of scope, and Tokio runs the handler as a task. In Go, `cmd/compile` type-checks it and runs escape analysis, its own backend optimises it, and the binary carries the Go runtime; a garbage collector reclaims memory, and the scheduler runs the handler as a goroutine.

```mermaid
%% title: One request handler, compiled and run by Rust and by Go
flowchart LR
  subgraph R["Rust: pay at compile time"]
    R1["Handler source"] --> R2["rustc: type check and borrow check"]
    R2 --> R3["LLVM: inline, remove dead code, tune loops"]
    R3 --> R4["Binary: your code, no runtime"]
    R4 --> R5["Memory: freed when the owner leaves scope"]
    R5 --> R6["Tasks: Tokio futures on a few OS threads"]
  end
  subgraph G["Go: pay at run time"]
    G1["Handler source"] --> G2["cmd/compile: type check and escape analysis"]
    G2 --> G3["Go backend: inline, remove dead code"]
    G3 --> G4["Binary: your code plus the Go runtime"]
    G4 --> G5["Memory: concurrent GC, heap target about 2x live"]
    G5 --> G6["Tasks: goroutines from 2 KB on an M:N scheduler"]
  end
```

## Rust: the compiler proves it before the binary exists

Rust is optimising for safety with no run-time collector; it pays in compile time and in rules the programmer must satisfy. Its ownership model has three rules, in [the Rust book's words](https://doc.rust-lang.org/book/ch04-01-what-is-ownership.html#ownership-rules): "Each value in Rust has an owner," "There can only be one owner at a time," and "When the owner goes out of scope, the value will be dropped." The compiler inserts the cleanup itself, so no collector runs.

The borrow checker enforces those rules. PlanetScale's example returns a reference to a local `String`, and `rustc` refuses it with [`error[E0515]`](https://doc.rust-lang.org/error_codes/E0515.html): the value would be freed while the reference lived on. In the compiler, [borrow checking uses MIR](https://rustc-dev-guide.rust-lang.org/overview.html), an intermediate form of your code. Code generation then goes to LLVM, which PlanetScale describes as "[a heavy-duty compiler optimizer also used by C++ and Swift](https://planetscale.com/blog/go-vs-rust#what-each-compiler-puts-in-the-binary)."

What comes out carries no collector or scheduler: PlanetScale says Rust ships [with no runtime attached](https://planetscale.com/blog/go-vs-rust#what-each-compiler-puts-in-the-binary). Concurrency follows the same pattern. The [Rustonomicon](https://doc.rust-lang.org/nomicon/races.html) states that "Safe Rust guarantees an absence of data races." An async runtime such as Tokio is a library you add, not part of the language.

## Go: the runtime handles it while the program runs

Go is optimising for fast builds and simple concurrent code; it pays in memory, CPU and latency at run time. Its compiler, `cmd/compile`, [does not use LLVM](https://planetscale.com/blog/go-vs-rust#what-each-compiler-puts-in-the-binary). It still inlines small functions and removes dead code, but it skips the heavy optimisation passes.

Go has no borrow checker. Instead, a [garbage collector linked into every binary](https://planetscale.com/blog/go-vs-rust#what-each-compiler-puts-in-the-binary) frees memory nothing points to any more. The same runtime schedules goroutines. The [Go FAQ](https://go.dev/doc/faq#goroutines) describes the idea as multiplexing "independently executing functions—coroutines—onto a set of threads." That is an M:N scheduler: many goroutines over a few OS threads.

The cost is that checks Rust does once, at build time, Go does continuously or not at all. A collector reclaims memory while the service runs, and a data race compiles.

## Compile time and binary size: Rust pays before the build ends

Rust builds are slower because its compiler does more checking and optimising, and Go binaries are larger because they carry a runtime. Laravel ran [100 cold builds per framework on Laravel Cloud](https://laravel.com/blog/laravel-rust-benchmark#build-times), a third-party figure. PlanetScale's [reading of those builds](https://planetscale.com/blog/go-vs-rust#what-each-compiler-puts-in-the-binary) is 1 min 4 s for Laravel Go and 3 min 1 s for Laravel Rust, about 2.8 times longer by our arithmetic. Laravel notes the apps are "intentionally simple."

**Rust** spends that time in borrow checking and LLVM. The everyday loop is cheaper: [`cargo check`](https://doc.rust-lang.org/cargo/commands/cargo-check.html) compiles "without performing the final step of code generation, which is faster than running cargo build." For how the Rust team is cutting check time itself, see our explainer on [rustc's parallel frontend](/languages-runtimes/parallel-compiler-frontend/).

**Go** spends less time compiling and puts more into the file. The [Go FAQ](https://go.dev/doc/faq#Why_is_my_trivial_program_such_a_large_binary) says a statically linked C "hello, world" is around 750 kB, while the Go equivalent "weighs a couple of megabytes." We infer that much of the gap is the runtime PlanetScale says every Go binary bundles. Neither Source gives a size for a Rust binary, so we leave that number out.

## Escape analysis: Go moves the value to the heap, Rust refuses the code

When a function returns a pointer to a local variable, Go's compiler moves that variable to the heap; Rust's compiler rejects the function. The same few lines produce a compile error in one language and a heap allocation in the other.

**Rust** stops at `E0515`, described in the error index as [returning a reference to a local variable](https://doc.rust-lang.org/error_codes/E0515.html). You change the code: return the owned `String`, so ownership moves to the caller.

**Go** compiles and runs PlanetScale's equivalent function. The [Go FAQ](https://go.dev/doc/faq#stack_or_heap) gives the rule: "if a variable has its address taken, that variable is a candidate for allocation on the heap." The compiler's escape analysis then decides whether the variable outlives the function. Values that do are said, in the [GC guide's words](https://go.dev/doc/gc-guide#Where_Go_Values_Live), to "escape to the heap." Build with `go build -gcflags=-m` and the compiler prints [`moved to heap: s`](https://planetscale.com/blog/go-vs-rust#how-each-manages-memory) for that function.

The difference is not that Go is unsafe here. Both programs are memory-safe. Rust makes you state who owns the value; Go decides for you and hands the bill to the garbage collector.

## Garbage collector vs borrow checker: the latency cost lands in Go's heap

The borrow checker costs nothing at run time; Go's collector costs heap headroom and, under some loads, tail latency. Go's GC is a concurrent mark-and-sweep collector whose initial pause is [usually under a millisecond](https://planetscale.com/blog/go-vs-rust#how-each-manages-memory), per PlanetScale.

**Go** sizes the heap with `GOGC`. The [GC guide](https://go.dev/doc/gc-guide#GOGC) sets the target heap to the live heap plus (live heap + GC roots) × `GOGC`/100. By default, PlanetScale says, that lets the heap grow to ["about 2x your live memory size"](https://planetscale.com/blog/go-vs-rust#how-each-manages-memory). So 4 GB of live data needs about 8 GB, our arithmetic. The guide states the trade: "doubling GOGC will double heap memory overheads and roughly halve GC CPU cost."

Latency comes from the work the collector does while your code runs. The guide's [list of latency sources](https://go.dev/doc/gc-guide#Latency) includes the GC taking 25% of CPU in the mark phase and user goroutines "assisting the GC in response to a high allocation rate." The runtime also collects on a timer: [`forcegcperiod`](https://github.com/golang/go/blob/master/src/runtime/proc.go) is two minutes.

That timer is what Discord hit, in a 2020 case PlanetScale cites. Its Read States service, graphed on Go 1.9.2, held tens of millions of Read States in each cache and saw latency and CPU spikes "roughly every 2 minutes." Discord wrote that Go ["will force a garbage collection run every 2 minutes at minimum"](https://discord.com/blog/why-discord-is-switching-from-go-to-rust), and moved the service to Rust.

**Rust** frees each value when its owner leaves scope, at a point the compiler fixed. No collector runs, so no timer fires.

## Cost per task: 2 KB goroutines, 2 MiB threads, small Tokio tasks

A Go goroutine starts with a 2 KB stack; a Rust OS thread reserves 2 MiB; a Tokio task needs one small allocation. By our arithmetic, 10,000 concurrent handlers start at about 20 MB of goroutine stacks, against the 20 GB of reserved thread stacks PlanetScale gives below.

**OS threads** in Rust's standard library get a default stack that is ["platform-dependent and subject to change"](https://doc.rust-lang.org/std/thread/index.html#stack-size), currently 2 MiB on all Tier-1 platforms. PlanetScale's example spawns 10,000 threads and so [reserves 20 GB of virtual stack](https://planetscale.com/blog/go-vs-rust#how-each-handles-concurrency). It adds that one process usually meets an OS thread limit of "a few thousand to a few tens of thousands."

**Go goroutines** have started at [2,048 bytes since Go 1.4](https://go.dev/doc/go1.4), down from 8,192; the runtime's [`stackMin`](https://github.com/golang/go/blob/master/src/runtime/stack.go) is still 2048. The stack [grows and shrinks as needed](https://planetscale.com/blog/go-vs-rust#how-each-handles-concurrency). The [Go FAQ](https://go.dev/doc/faq#goroutines) puts it plainly: "A newly minted goroutine is given a few kilobytes, which is almost always enough."

**Tokio tasks** are smaller again. The [Tokio tutorial](https://tokio.rs/tokio/tutorial/spawning) says a task requires "only a single allocation and 64 bytes of memory." PlanetScale puts a task at [a few hundred bytes](https://planetscale.com/blog/go-vs-rust#how-each-handles-concurrency). We infer the two agree: 64 bytes is the task's own overhead, and the future it runs adds whatever state it holds across each `.await`.

## Data races: a compile error in Rust, a -race run in Go

Rust rejects a data race at compile time; Go compiles it and finds it only if a `-race` run executes the racing path. A data race, in the [Rustonomicon's definition](https://doc.rust-lang.org/nomicon/races.html), is two or more threads accessing one memory location at once, at least one writing and at least one unsynchronized.

**Rust** refuses PlanetScale's two-thread increment of `user.age` with [`error[E0499]`](https://doc.rust-lang.org/error_codes/E0499.html), a variable borrowed as mutable more than once. You wrap the field in a `Mutex` before it compiles. The cost is design time: shared state has to be shaped to satisfy the checker.

**Go** compiles and runs the same program with two goroutines writing `user.Age`. The fix is a `sync.Mutex`, but nothing forces it. The [race detector](https://go.dev/doc/articles/race_detector) finds the bug when you build with `-race`, and it finds only races that happen at run time, on code paths your tests execute. It is not free either: the same page lists memory use up 5 to 10 times and execution time up 2 to 20 times. PlanetScale's advice: "[don't wait to find them in prod](https://planetscale.com/blog/go-vs-rust#how-each-handles-concurrency)."

## Embedding in Postgres: fork() copies one thread, and Go's runtime needs several

Rust can be built as a library a C host loads; Go's runtime breaks inside a host that forks, such as Postgres. PlanetScale [lists embedding in C programs](https://planetscale.com/blog/go-vs-rust#when-to-pick-which) as a reason to pick Rust.

**Postgres** uses a ["process per user"](https://www.postgresql.org/docs/current/connect-estab.html) model: a supervisor process spawns a new backend process for every connection. PlanetScale says Postgres [forks that process](https://planetscale.com/blog/go-vs-rust#what-each-compiler-puts-in-the-binary), so the rule for `fork()` matters. In the [Linux manual page](https://man7.org/linux/man-pages/man2/fork.2.html), "The child process is created with a single thread—the one that called fork()."

**Go** runs its runtime on background threads. After a fork, PlanetScale notes, those threads [don't come with it](https://planetscale.com/blog/go-vs-rust#what-each-compiler-puts-in-the-binary), so the child holds a runtime with its workers missing. We infer that anything waiting on those threads, from garbage collection to goroutine scheduling, can stall or misbehave. [`-buildmode=c-shared`](https://pkg.go.dev/cmd/go#hdr-Build_modes) builds a C shared library, but PlanetScale says it "boots the full Go runtime inside the host process," and calls from C into Go are costly.

**Rust** has no runtime to lose. Postgres loads extension code as [shared libraries, on demand](https://www.postgresql.org/docs/current/xfunc-c.html), and [pgrx](https://github.com/pgcentralfoundation/pgrx) is "a framework for developing PostgreSQL extensions in Rust." PlanetScale says its full-text search extensions, [TIN](https://planetscale.com/blog/introducing-tin) and [Lead](https://planetscale.com/blog/introducing-lead), are [written in Rust](https://planetscale.com/blog/go-vs-rust#when-to-pick-which).

## Trade-offs

Each cell summarises a section above, where its source is linked.

| Question | Rust | Go |
|---|---|---|
| Optimises for | Safety with no run-time collector; pays in build time and borrow rules | Fast builds and simple concurrency; pays in RAM, CPU and latency |
| Compile step | `rustc` borrow check, then LLVM; cited cold build 3 min 1 s (Laravel) | `cmd/compile`, no LLVM; cited cold build 1 min 4 s (Laravel) |
| What ships in the binary | Your code, no runtime; size not given by the Sources | Your code plus the runtime; hello world "a couple of megabytes" vs 750 kB in C |
| Memory reclamation | Freed when the owner leaves scope, at a compile-time point | Concurrent GC; heap about 2x live by default; 25% CPU while marking; forced GC every 2 min |
| Cost per concurrent task | Thread: 2 MiB stack; Tokio task: one allocation, 64 bytes plus the future's state | Goroutine: 2 KB stack, grows as needed, on an M:N scheduler |
| How a data race is caught | Compile error (`E0499`) | `-race` at run time, on executed paths; 5–10x memory, 2–20x time |
| Embedding in a C host | Shared library via pgrx; nothing lost on `fork()` | Runtime threads lost on `fork()`; `c-shared` boots the full runtime |

## Go or Rust for a backend service: which to reach for, and when

PlanetScale makes the first two calls below; the flip points and outgrown signs are our inference from the sections above.

**Reach for Go when** the service is a network service, API, CLI, proxy or distributed system, the list PlanetScale gives for Go and the shape of [Vitess and Neki](https://planetscale.com/blog/go-vs-rust#when-to-pick-which). Builds stay short, goroutines make 10,000 connections cheap, and the collector keeps ownership out of your code. Budget about twice the live heap, run your tests with `-race`, and tune `GOGC` before you rewrite. The outgrown sign is a p99 that tracks GC cycles, as at Discord, or a heap that cannot afford its 2x headroom.

**Reach for Rust when** [PlanetScale's conditions](https://planetscale.com/blog/go-vs-rust#when-to-pick-which) hold: strict p99 latency, tight RAM, heavy CPU work, or code that runs inside a C host such as Postgres. Use `cargo check` in the edit loop and save full builds for CI. The outgrown sign runs the other way: if most of a team's time goes to satisfying the borrow checker on I/O-bound glue code, that service would ship sooner in Go.

The flip point is where the cost lands for you. A build-time cost is paid once per change, by developers; a run-time cost is paid per request, by every machine. PlanetScale's own stack shows the two can live side by side: Go where the work is coordination across a network, Rust where it has to share a process with someone else's C.

## Sources

- Ahmed Darwich, [Go vs Rust: What happens under the hood](https://planetscale.com/blog/go-vs-rust), PlanetScale blog, 16 December 2026 (all sections; the Laravel, Discord and Anthropic figures as cited there).
- Go documentation: [A Guide to the Go Garbage Collector](https://go.dev/doc/gc-guide#GOGC) (GOGC, Latency, Where Go Values Live); [Go 1.4 Release Notes](https://go.dev/doc/go1.4) (Changes to the runtime); [Data Race Detector](https://go.dev/doc/articles/race_detector); [Go FAQ](https://go.dev/doc/faq) (goroutines, stack or heap, binary size); [cmd/go build modes](https://pkg.go.dev/cmd/go#hdr-Build_modes).
- Go source, [`runtime/proc.go`](https://github.com/golang/go/blob/master/src/runtime/proc.go) (`forcegcperiod`) and [`runtime/stack.go`](https://github.com/golang/go/blob/master/src/runtime/stack.go) (`stackMin`).
- Rust documentation: [The Rust Programming Language, 4.1 What Is Ownership?](https://doc.rust-lang.org/book/ch04-01-what-is-ownership.html#ownership-rules); [`std::thread`, Stack size](https://doc.rust-lang.org/std/thread/index.html#stack-size); error index [E0515](https://doc.rust-lang.org/error_codes/E0515.html) and [E0499](https://doc.rust-lang.org/error_codes/E0499.html); [The Rustonomicon, Data Races](https://doc.rust-lang.org/nomicon/races.html); [rustc dev guide, Overview of the compiler](https://rustc-dev-guide.rust-lang.org/overview.html); [The Cargo Book, cargo check](https://doc.rust-lang.org/cargo/commands/cargo-check.html).
- Tokio, [Tutorial: Spawning](https://tokio.rs/tokio/tutorial/spawning) (Tasks).
- PostgreSQL documentation, [How Connections Are Established](https://www.postgresql.org/docs/current/connect-estab.html) and [C-Language Functions](https://www.postgresql.org/docs/current/xfunc-c.html).
- Linux man-pages, [fork(2)](https://man7.org/linux/man-pages/man2/fork.2.html).
- [pgrx](https://github.com/pgcentralfoundation/pgrx) repository README.
- PlanetScale blog, [Introducing TIN](https://planetscale.com/blog/introducing-tin) and [Introducing Lead](https://planetscale.com/blog/introducing-lead).
- Sam Rose, [Laravel Rust: 18× the throughput of Laravel PHP](https://laravel.com/blog/laravel-rust-benchmark#build-times), Laravel blog, 1 December 2026 (Build times), cited by PlanetScale.
- Cited by PlanetScale: Jesse Howarth, [Why Discord is switching from Go to Rust](https://discord.com/blog/why-discord-is-switching-from-go-to-rust), Discord blog, 4 February 2020; [Migrating our Messages API to Rust](https://www.anthropic.com/research/migrating-api-to-rust), Anthropic, 25 November 2026.

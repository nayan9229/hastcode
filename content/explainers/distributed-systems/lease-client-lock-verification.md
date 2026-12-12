---
# Skeleton from Lead inx6inud (Marc Brooker), picked 2026-12-12.
# Drafted per docs/editorial/case-study-writing-guide.md. published and reviewed are the pick time in India (make daily may move them to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "Lease-client: a proven lock core, and the fork bug beside it"
description: "Marc Brooker's lease-client proves its pure lock core; of 37 issues since, one broke safety, via fork(), and most hit liveness and timeouts."
kind: case-study
vertical: distributed-systems
tags: ["distributed-locks", "leases", "formal-verification", "rust", "testing"]
published: "2026-12-09T21:25:38+05:30"
verified: 2026-12-12
reviewed: "2026-12-12T21:46:44+05:30"
author: idris-calloway
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: system-name.png
# hero_alt: "What the image shows"
related: [lease-fenced-writes, deterministic-simulation-testing]
---

On 5 December 2026, [issue #11](https://github.com/marcbrooker/lease-client/issues/11) reported that Marc Brooker's lease-client let two processes hold one lock. A parent built a client, forked two workers, and both acquired the same lock at fence 1, in [13 of 13 runs](https://github.com/marcbrooker/lease-client/issues/11). This piece walks that fault through the client's layers, and shows which guarantees the proofs kept, which the driver lost, and what Brooker added.

## TL;DR

- lease-client is Brooker's [lease-based distributed lock client in Rust for DynamoDB and Aurora DSQL](https://github.com/marcbrooker/lease-client). A pure decision core, `lock-core`, sits under an async driver, `lock-client`, that does all the I/O.
- Eight days after he [called it his lowest-bug-density code](https://brooker.co.za/blog/2026/11/30/correctness.html), he had [closed 37 issues, at least 35 of them real](http://brooker.co.za/blog/2026/12/08/incorrectness.html). One broke safety: forked workers drew the same owner ID from a userspace random-number generator. The fix was the system RNG.
- Most of the rest were liveness and timeout bugs in integration and error-handling code, which the core/driver split [protected far less than it protected safety](http://brooker.co.za/blog/2026/12/08/incorrectness.html).
- The response is more checking aimed at the seam between core and driver. It adds wider Shuttle runs and proofs of the timing logic and `cas_outcome`. It drops futures at every `await`, black-holes store calls and checks simulation traces against the Veil model.

## One acquire, from the application to the store and back

The diagram is ours, redrawn from the README's [layer table](https://github.com/marcbrooker/lease-client#how-it-is-built) and Brooker's [two](https://brooker.co.za/blog/2026/11/30/correctness.html) [posts](http://brooker.co.za/blog/2026/12/08/incorrectness.html). It follows one acquire of a free lock. The order of calls inside the driver is our inference.

```mermaid
%% title: One acquire through lease-client's layers, and the check that covers each step (redrawn from the README and Brooker's posts)
sequenceDiagram
  participant App as Application
  participant Drv as lock-client driver
  participant Core as lock-core, no I/O
  participant S as Store, DynamoDB or DSQL
  Note over Drv: t0: LockClient::new draws a random owner ID
  App->>Drv: acquire(key)
  Drv->>S: read the lock record
  S-->>Drv: free: no record, or released
  Drv->>Core: step(state, event, now, nonce)
  Note over Core: t1: Lean proofs, Veil model, refinement
  Core-->>Drv: command: conditional write on the version read
  Drv->>S: t2: conditional write
  alt the answer arrives
    S-->>Drv: applied, conflict or error
    Note over Core: t3: cas_outcome sorts it into Ok, Conflict, Unknown or Fatal
  else the answer is lost
    Note over Drv: rpc_timeout of 2 s ends the wait, but the write may still land
  end
  Drv-->>App: a Lease, or None
  Note over App,Drv: t4: the caller may drop this future at any await
```

The fault model comes first. The client must survive these:

- a holder that crashes, and a write that [lands late](https://github.com/marcbrooker/lease-client#what-is-model-checked);
- latency, link failures and partitions, and a store call that is [never answered](https://github.com/marcbrooker/lease-client#what-is-tested);
- by default, clock rate error up to [1,000 parts per million](https://github.com/marcbrooker/lease-client#configuration) (A1), and a pause of up to 2 s between a check and the action it guards (A3);
- a future [dropped at any `await`](https://github.com/marcbrooker/lease-client#what-is-proved).

It assumes a [linearizable store, nothing else writing lock records, and unique owner IDs](https://github.com/marcbrooker/lease-client#what-the-library-cannot-check-for-you). The sections below walk t0 to t4.

## A proven core, then 37 issues in eight days

On 30 November, Brooker described the layers of checking behind the client. A [Veil](https://veil.dev/) model of the protocol is searched exhaustively on a small instance, which [explores 10,198,126 unique states](https://brooker.co.za/blog/2026/11/30/correctness.html). [Aeneas](https://aeneasverif.github.io/projects/) translates the Rust into Lean, and a refinement proof links the model Aeneas extracts to the Veil model. [turmoil](https://docs.rs/turmoil/latest/turmoil/) simulations inject failures and timing changes, and Shuttle tests concurrency. His verdict: the code ["is likely to have the lowest bug density of any code I've written in 30 years of writing software for money"](https://brooker.co.za/blog/2026/11/30/correctness.html).

The 8 December follow-up counts what came next. In his words, ["I've closed 37 issues, at least 35 of which were real."](http://brooker.co.za/blog/2026/12/08/incorrectness.html) Eight days separate the posts, by our count from their dates. [Some were gaps in documentation or proof coverage, build-script bugs or misunderstandings](http://brooker.co.za/blog/2026/12/08/incorrectness.html). Then the key line: ["only one was a real _safety_ bug"](http://brooker.co.za/blog/2026/12/08/incorrectness.html).

A **safety** property says nothing wrong ever happens: two holders never act at once. A **liveness** property says something right eventually happens: a waiter does get the lock. Brooker says [the majority were to do with liveness or timeousness](http://brooker.co.za/blog/2026/12/08/incorrectness.html), in two forms. In one, ["the client couldn't tolerate a fault, timeout, or reordering without making things worse"](http://brooker.co.za/blog/2026/12/08/incorrectness.html). In the other, lease takeover ["would take longer than expected"](http://brooker.co.za/blog/2026/12/08/incorrectness.html). The post gives no count for each kind.

## The choice: prove the decisions, test the I/O

Brooker traces the liveness bugs to [two causes](http://brooker.co.za/blog/2026/12/08/incorrectness.html): little proof and test coverage of liveness in the core, and not following practices such as ["timeouts on every remote call"](http://brooker.co.za/blog/2026/12/08/incorrectness.html). The gap in proof coverage, he writes, came from ["a design decision we made early on to separate a pure and strongly-proven core from a messier real-world API and drivers"](http://brooker.co.za/blog/2026/12/08/incorrectness.html).

The core is [`lock-core`](https://github.com/marcbrooker/lease-client/tree/main/crates/lock-core). The README calls it "Sans-IO Rust" with one entry point, [`step(state, event, now, nonce) -> (state, command)`](https://github.com/marcbrooker/lease-client#how-it-is-built). The driver [only reads the clock, draws nonces, applies timeouts and sends requests](https://github.com/marcbrooker/lease-client#how-it-is-built), so the time and the nonce reach the core as arguments. [`lock-client`](https://github.com/marcbrooker/lease-client/tree/main/crates/lock-client) is the async driver: the `Store` trait and the DynamoDB and DSQL backends.

Neither post names an alternative it rejected. We infer the one the split avoids: proving the driver too would mean modelling an async runtime, two AWS SDKs and the network. A pure function of its inputs can be translated to Lean; the driver is tested instead. The price, we infer, is that whatever the driver feeds into `step` is trusted, not proved. That includes the clock reading and the random values.

## t0: the owner ID that fork copied

The owner ID is how the store names the holder: only [that client's heartbeats and releases apply](https://github.com/marcbrooker/lease-client#what-is-proved) (P4). `LockClient::new` made [a client with a fresh random owner id](https://github.com/marcbrooker/lease-client#acquiring). Before the fix, that ID came from the `rand` crate's thread generator, [and the driver's nonces came from the same generator](https://github.com/marcbrooker/lease-client/issues/11). The issue quotes the crate's documentation: "`ThreadRng` is not automatically reseeded on fork."

Walk the reproducer on its timeline:

1. The parent builds a client, which uses the thread generator, then forks two workers.
2. Each worker builds its own client after the fork and draws an owner ID. Both draw the same one.
3. Both read the lock as free. The reproducer's store delays each write by 50 ms.
4. Both write the record at fence 1. Both get a lease.
5. Twelve seconds later, [both still report `Held`](https://github.com/marcbrooker/lease-client/issues/11).

## Why fork broke safety, and why the proofs missed it

Brooker's core safety property is that ["any two clients who believe they have a valid lease are the same client"](http://brooker.co.za/blog/2026/12/08/incorrectness.html). With one owner ID, two processes are one client to the store. We infer that [fenced writes](/distributed-systems/lease-fenced-writes/) do not catch it either: both workers carry the same owner and fence, so the store's check passes for each.

The proofs could not see this. Brooker writes: ["Nowhere in the spec did it promise `fork` safety, or consider `fork`."](http://brooker.co.za/blog/2026/12/08/incorrectness.html) He calls it ["a kind of composition debt"](http://brooker.co.za/blog/2026/12/08/incorrectness.html): an OS mechanism and userspace PRNGs, each mostly fine alone, ["compose together in really horrid ways"](http://brooker.co.za/blog/2026/12/08/incorrectness.html). The fix ditched ["the userspace PRNG in favor of using the system RNG"](http://brooker.co.za/blog/2026/12/08/incorrectness.html) for [IDs and nonces](https://github.com/marcbrooker/lease-client/issues/11). The workers then took the lock [in turn, at fences 1 and 5](https://github.com/marcbrooker/lease-client/issues/11). The issue notes its limits: it did not test a multi-thread runtime, DynamoDB or DSQL. One rule stays with the caller: a client built before `fork` carries its ID into the child, so the README says to [build each worker's client after forking](https://github.com/marcbrooker/lease-client#what-the-library-cannot-check-for-you).

## t1: lock-core decides, and the proofs follow the decision

Every decision the client makes is in [`lock-core`](https://github.com/marcbrooker/lease-client#how-it-is-built). Charon and Aeneas translate it into Lean, and a refinement proof shows the core implements the Veil model's client. The README lists [what is proved](https://github.com/marcbrooker/lease-client#what-is-proved):

- **P2, P3 and P4** have kernel-checked Lean proofs for any number of clients. The store's fence never goes down. Fenced writes commit in fence order. A heartbeat or release the store would apply is by the client it names.
- **P1 and P5** are [proved for all sizes with the cvc5 solver](https://github.com/marcbrooker/lease-client#what-is-proved-with-an-smt-solver), whose answers are trusted. P1 is mutual exclusion; P5 is "no spurious loss".

Name the clock. The [refinement links](https://github.com/marcbrooker/lease-client#what-is-proved) the core's lease check to the predicate P1 is stated over. `is_valid()` holds only if every client's clock runs within its rate bound and the action follows the check [within `max_pause`](https://github.com/marcbrooker/lease-client#relying-on-the-lock). With the defaults, a holder treats its 20 s lease as valid for [17.96 s](https://github.com/marcbrooker/lease-client#configuration). The follow-up says the proofs now cover ["more of the timing and clock comparison logic"](http://brooker.co.za/blog/2026/12/08/incorrectness.html).

The core held. Brooker writes that the split ["bore fruit on safety"](http://brooker.co.za/blog/2026/12/08/incorrectness.html), and, we infer, the one safety bug sat in an input the core takes on trust.

## t2: a store call that never answers

A call that fails returns an error the driver can handle. A call that never returns gives it nothing. The new [black-hole tests](https://github.com/marcbrooker/lease-client#what-is-tested) set up an endpoint that "takes the request and never answers, with the connection left open", and every call "must return within its bound". They found that `DynamoStore::fenced` had no bound at all. It now has `with_fenced_timeout`, [5 s by default](https://github.com/marcbrooker/lease-client#what-is-tested). For DSQL, the server goes silent after its k-th message, for every k from startup to the call's last.

A worked example shows why one unbounded call matters. With the [defaults](https://github.com/marcbrooker/lease-client#configuration), `rpc_timeout` is 2 s and the lease is 20 s. The README bounds one waiter's takeover after a holder crash (P9) at [`t + lease + 2 * rpc`](https://github.com/marcbrooker/lease-client#what-is-proved) of its local time, where `t` is when it saw the record. By our arithmetic that is 24 s. The proof assumes each read and the write are [answered within `rpc`](https://github.com/marcbrooker/lease-client#what-is-proved). Take one bound away and, we infer, the sum has no upper limit: a liveness bug, never a safety one.

Brooker's list adds [resource leak tests](http://brooker.co.za/blog/2026/12/08/incorrectness.html) to the black holes. In the README's words, ["Once the store is dropped, nothing may be left"](https://github.com/marcbrooker/lease-client#what-is-tested): no open connection at the server, no store task still running.

## t3: cas_outcome decides what an answer means

A conditional write can come back four ways. `lock_core::cas_outcome` turns the store's answer, plus [a read-back after a write that did not apply](https://github.com/marcbrooker/lease-client#what-is-proved), into one of `Ok`, `Conflict`, `Unknown` or `Fatal`. Classifying each backend's own errors is left to its adapter.

`Unknown` exists because a timeout is ambiguous. The README warns that ["a write that times out may still land later"](https://github.com/marcbrooker/lease-client#configuration), and a custom store must report an uncertain write as `Unknown`, [never as a failure](https://github.com/marcbrooker/lease-client#what-the-library-cannot-check-for-you). We infer the risk on each side. A landed write read as a failure leaves a record the client does not know it owns, and waiters must sit out a full lease. A failed write read as success is worse: a client could act on a lock it does not hold.

This is the "error classification logic" the follow-up says is [now proved](http://brooker.co.za/blog/2026/12/08/incorrectness.html). We infer why it was worth moving under proof: it sits exactly on the seam, where the driver's messy errors become the core's clean events. Brooker also fixed the test and validation scripts, which [had treated runtime and platform errors as successes](http://brooker.co.za/blog/2026/12/08/incorrectness.html).

## t4: the caller drops the future

Cancellation here means a caller drops a future part-way, so it is never polled past its current `await`. Brooker's test for it is to ["stop polling at every `await`"](http://brooker.co.za/blog/2026/12/08/incorrectness.html). On 4 December, Russell Cohen pointed out that cancellation was [not covered well in the testing or proof](https://brooker.co.za/blog/2026/11/30/correctness.html). Brooker extended the tests to drop at every `await`. That uncovered two bugs: ["a case where `acquire` could return a dead lease rather than `None`"](https://brooker.co.za/blog/2026/11/30/correctness.html), and a futurelock case in the DSQL support.

The README now describes [the drop tests](https://github.com/marcbrooker/lease-client#what-is-tested). `acquire` and `release` are dropped at every `await` they have, and `acquire` is also left unpolled for three leases at each one. A `Lease` is dropped with its holder task at each store `await`. Thirteen one-line cancellation mutants, small deliberate bugs, were all caught.

[Shuttle](https://github.com/awslabs/shuttle), which Brooker uses [to randomly test concurrency behaviour in the core](https://brooker.co.za/blog/2026/11/30/correctness.html), was widened to catch [some thread-safety and drop-safety bugs](http://brooker.co.za/blog/2026/12/08/incorrectness.html). The README reports [20,000 schedules per test under each of two schedulers, across five tests](https://github.com/marcbrooker/lease-client#what-is-tested).

Brooker does not claim this is solved: ["I still don't know how to think about cancellation safety in Rust,"](http://brooker.co.za/blog/2026/12/08/incorrectness.html) and he suspects it will remain a source of bugs.

## What it costs: the split guarded safety, not liveness

The trade is in one sentence of Brooker's: the split ["bore fruit on safety, but significantly less on liveness or timeousness"](http://brooker.co.za/blog/2026/12/08/incorrectness.html). The proofs covered the part that decides. The bugs gathered where the decisions meet the world. Brooker names those places as ["Integration with services. Integration with the OS. And in error handling code."](http://brooker.co.za/blog/2026/12/08/incorrectness.html) He points to [Yuan et al.](https://www.usenix.org/conference/osdi14/technical-sessions/presentation/yuan) for evidence that such code tends to carry the highest bug density.

Liveness is now checked against the model too. The follow-up adds [simulation coverage around liveness, with the traces validated against the Veil code](http://brooker.co.za/blog/2026/12/08/incorrectness.html). In the README, a [model monitor](https://github.com/marcbrooker/lease-client#how-it-is-built) replays simulation traces through the Veil model's executable transitions. We infer the gain: a simulated run that the model would not allow fails, even if no assertion fired. Our [deterministic simulation testing](/distributed-systems/deterministic-simulation-testing/) Explainer covers the method.

We infer a further cost: each new layer here answers a fault someone found first. Brooker says he and Kiro were ["a little too conservative about pushing for deep testing in these places"](http://brooker.co.za/blog/2026/12/08/incorrectness.html). The common misreading is that a proven core means a proven client. It does not: the proofs cover `lock-core` against its spec, and the fork bug sat outside both.

## Which guarantees hold, and where they stop

| Property | Holds | Does not hold | Holds only if |
|---|---|---|---|
| Fenced writes (P3) | Kernel-checked in Lean, any number of clients, no clock | For a [resource outside the store](https://github.com/marcbrooker/lease-client#relying-on-the-lock) that does not check the fence | The store is linearizable; owner IDs are unique (we infer) |
| Mutual exclusion by `is_valid()` (P1) | Proved for all sizes, cvc5 trusted | When two processes share an owner ID (issue #11) | Clock error within 1,000 ppm and action within 2 s, at the defaults |
| Takeover after a crash (P9, one waiter) | Within `t + lease + 2 * rpc`, 24 s at the defaults | In some closed issues, takeover took longer than expected | Reads and the write are answered within `rpc` |

Each cell traces to a linked sentence above.

## The evidence, and what the posts leave out

The numbers are Brooker's own: [37 issues closed, at least 35 real, one safety bug](http://brooker.co.za/blog/2026/12/08/incorrectness.html). The fork reproducer failed in [13 of 13 runs](https://github.com/marcbrooker/lease-client/issues/11) before the fix. The README adds [20 DynamoDB and 17 DSQL error-handling tests](https://github.com/marcbrooker/lease-client#what-is-tested) besides the black holes.

Outside tools helped. Brooker thanks [the Ephyra and Specular folks "for breaking my code"](http://brooker.co.za/blog/2026/12/08/incorrectness.html), and credits AWS's C2, which "inspired the original work".

The gaps are real. The post gives no count per category, and does not say which crate each bug lived in. We infer from his account that the liveness bugs were in the driver and its integration, but he does not tally them. He does not say which issues the outside tools found. Neither post reports production use, load or latency. The checking now covers the faults that were found. It cannot show that none are left, and Brooker [warns against trusting any one tool](http://brooker.co.za/blog/2026/12/08/incorrectness.html).

## What a proven core lets you build

The lesson travels beyond locks. A pure core with time and randomness passed in can be proved. Everything that feeds it cannot, and that is where to aim the rest.

Three checks you can run on your own client this week. List every input your core takes on trust: clock readings, random IDs, a store's answers. Ask of each what happens under `fork`, a dropped future and a call that never returns. Then put a timeout on every remote call, and test it with a peer that never answers. A takeover bound holds only if every call inside it has one.

Brooker [expects "a golden age of software quality"](http://brooker.co.za/blog/2026/12/08/incorrectness.html), with the caveat that no method is a panacea. Once you know exactly where your proofs stop, you can build right up to that line.

## Sources

- [Correct Software II: What Went Wrong](http://brooker.co.za/blog/2026/12/08/incorrectness.html), Marc Brooker, 8 December 2026 (CC BY 4.0)
- [Building Correct Systems Software](https://brooker.co.za/blog/2026/11/30/correctness.html), Marc Brooker, 30 November 2026 (CC BY 4.0)
- Marc Brooker, [lease-client](https://github.com/marcbrooker/lease-client) repository: README, [`lock-core`](https://github.com/marcbrooker/lease-client/tree/main/crates/lock-core) and [`lock-client`](https://github.com/marcbrooker/lease-client/tree/main/crates/lock-client) crates (Apache-2.0)
- [Issue #11: Workers forked after the parent used `rand`'s thread generator get the same owner id from `LockClient::new` and hold one lock at once](https://github.com/marcbrooker/lease-client/issues/11), lease-client, 5 December 2026
- [Shuttle](https://github.com/awslabs/shuttle), Amazon Web Services Labs
- [Yuan et al., OSDI '14](https://www.usenix.org/conference/osdi14/technical-sessions/presentation/yuan), USENIX
- [Veil](https://veil.dev/), [Aeneas](https://aeneasverif.github.io/projects/) and [turmoil](https://docs.rs/turmoil/latest/turmoil/), project pages

---
# Skeleton from Lead iiwhm575 (Marc Brooker), picked 2026-12-03.
# Drafted per docs/editorial/concept-writing-guide.md. published and reviewed are the pick time in India (make daily may move them to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "Fenced writes: lock safety that does not depend on the clock"
description: "A fenced write is one the store rejects once a newer lock holder exists, so a lease stays safe through process pauses and clock drift."
kind: concept
vertical: distributed-systems
tags: ["fencing", "leases", "distributed-locks", "dynamodb", "aurora-dsql"]
published: "2026-12-02T17:36:53+05:30"
verified: 2026-12-03
reviewed: "2026-12-03T18:38:51+05:30"
author: mira-vance
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: concept-name.png
# hero_alt: "What the image shows"
related: [deterministic-simulation-testing, etcd]
---

On 30 November 2026, Marc Brooker [wrote up](http://brooker.co.za/blog/2026/11/30/correctness.html) his [lease client](https://github.com/marcbrooker/lease-client), ["a distributed lock client backed by Aurora DSQL or DynamoDB"](http://brooker.co.za/blog/2026/11/30/correctness.html), written in Rust. Its API offers [two ways to act while holding the lock](https://github.com/marcbrooker/lease-client#relying-on-the-lock). One is a check, `lease.is_valid()`. The other is `store.fenced()`, a write the store itself accepts or refuses. The project's spec is blunt about the first. It rests on a bound on the time between check and action, and the spec calls that bound ["the assumption real systems violate"](https://github.com/marcbrooker/lease-client/blob/main/docs/spec.md#4-assumptions). The second needs no clock. When the model checker let waiters take the lock with no waiting at all, the fenced properties still held: ["fencing needs no timing assumption"](https://github.com/marcbrooker/lease-client#what-is-model-checked). This is why a lease alone cannot promise exclusion, how a fenced write closes the gap, and what the store must give you in return.

## TL;DR

- A **fenced write** is a write the store applies only while the lock record still names the writer's session. Once a later session has acquired the lock, [no fenced operation from an earlier session succeeds](https://github.com/marcbrooker/lease-client/blob/main/docs/spec.md#p3-fenced-effects-are-totally-ordered-unconditional--v-t).
- A lease's own check gives mutual exclusion only [under timing assumptions](https://github.com/marcbrooker/lease-client/blob/main/docs/spec.md#p1-mutual-exclusion-timing-dependent--v-t): clocks run within a rate bound, and the holder acts soon after checking. A pause between the check and its effect [breaks it](https://github.com/marcbrooker/lease-client#relying-on-the-lock).
- A fence needs no clock. Every new holder gets [a larger fence number](https://github.com/marcbrooker/lease-client/blob/main/docs/spec.md#p2-fence-monotonicity-unconditional--v-t), and the store compares it in the same transaction as the writes. In Brooker's model check of a small two-client instance, a run with no waiting at all explored [17,895,192 states and found no violation](https://github.com/marcbrooker/lease-client#what-is-model-checked).
- The cost: the store must offer [linearizable reads and a compare-and-swap with strict serializability](http://brooker.co.za/blog/2026/11/30/correctness.html), and data outside it must [check the fence itself](https://github.com/marcbrooker/lease-client#relying-on-the-lock).

## A fenced write is a write the store can refuse

Martin Kleppmann described the **fencing token** in a [2016 post](https://martin.kleppmann.com/2016/02/08/how-to-do-distributed-locking.html): a number that increases every time a client acquires the lock. The client sends it with each write, and the storage server refuses ["any writes on which the token has gone backwards"](https://martin.kleppmann.com/2016/02/08/how-to-do-distributed-locking.html).

The lease client calls it a **fence**. A **lease** is a lock held for a limited time: the holder [renews by rewriting the record every heartbeat period](https://github.com/marcbrooker/lease-client#how-it-works). The **lock record** names the current owner and its fence, in the spec's words ["The fencing token"](https://github.com/marcbrooker/lease-client/blob/main/docs/spec.md#12-the-lock-record). The fence [grows with every new holder](https://github.com/marcbrooker/lease-client#how-it-works) and [stays the same across one session's renewals](https://github.com/marcbrooker/lease-client#holding-the-lease). A **session** runs from acquiring the lock until it is [lost, failed or released](https://github.com/marcbrooker/lease-client#holding-the-lease). A **fenced write** carries a guard: the session's key, owner and fence. The store applies it only if the lock record [still names that owner and fence and is not released](https://github.com/marcbrooker/lease-client/blob/main/docs/spec.md#13-the-abstract-store-interface).

The spec numbers its promises. [P1](https://github.com/marcbrooker/lease-client/blob/main/docs/spec.md#p1-mutual-exclusion-timing-dependent--v-t) is the lease's mutual exclusion. [P2](https://github.com/marcbrooker/lease-client/blob/main/docs/spec.md#p2-fence-monotonicity-unconditional--v-t) says a later session's fence is larger. [P3](https://github.com/marcbrooker/lease-client/blob/main/docs/spec.md#p3-fenced-effects-are-totally-ordered-unconditional--v-t) says no fenced write from an earlier session succeeds once a later one holds the lock.

Brooker's post shows the two calls, in separate blocks (code from [the post](http://brooker.co.za/blog/2026/11/30/correctness.html), CC BY 4.0):

```rust
// Timing-based exclusion: check before acting, act within max_pause.
if lease.is_valid() { /* ... */ }

// Clock-free exclusion for data in the same store: a fenced write.
match store.fenced(&lease.guard().unwrap(), writes).await {
    FencedOutcome::Applied => { /* done */ }
    FencedOutcome::Rejected => { /* lost the lock: stop */ }
    _ => { /* see "Fenced writes" below */ }
}
```

A fresh look at the lease right before writing does not count. Kleppmann notes that [a lock-expiry check before the write does not fix the problem](https://martin.kleppmann.com/2016/02/08/how-to-do-distributed-locking.html).

## One takeover, with and without a fence

```mermaid
%% title: One takeover with the lease client's defaults: after a long pause, the timing check is stale and the fenced write is rejected
sequenceDiagram
  participant A as Holder A
  participant S as Store with lock record
  participant B as Waiter B
  A->>S: Renew record at fence n
  Note over A: Lease valid for 17.96 s
  B->>S: Read record, start 20 s wait
  A->>A: is_valid() returns true
  Note over A: Long pause, no heartbeats
  B->>S: Unchanged for 20 s, take lock at larger fence m
  B->>S: fenced(guard m, writes)
  S-->>B: Applied
  A->>S: fenced(guard n, writes)
  S-->>A: Rejected, record names B
```

Walk the diagram from the top with the lease client's [default settings](https://github.com/marcbrooker/lease-client#configuration). The lease is 20 s, a heartbeat goes every 5 s, `max_pause` is 2 s and the clock-rate error is 1,000 parts per million.

Holder A renews the record at fence n. It then treats its lease as valid for [17.96 s from when it sent that renewal](https://github.com/marcbrooker/lease-client#configuration). That hold window is [the lease less allowances](https://github.com/marcbrooker/lease-client#how-it-works) for clock-rate error and for the time between checking and acting. By our arithmetic from the README's formula, `max_pause` takes 2 s of the 2.04 s gap and the clock allowance about 40 ms.

Waiter B reads the record and starts its own timer. A calls `is_valid()`, gets true, then stalls. Its heartbeats stop. After 20 s of an unchanged record on B's clock, B takes the lock with a larger fence, m. Its fenced write comes back `Applied`.

A wakes and sends the write it checked for. An unfenced write would land, and two holders would have acted. A fenced write carries fence n, but the record names B at m. The store returns `Rejected`.

The pause length decides which guard you are relying on. Up to 2 s, the timing check holds ([A3](https://github.com/marcbrooker/lease-client/blob/main/docs/spec.md#4-assumptions)). Past it, only the fence protects the data. Kleppmann notes that garbage-collection pauses ["have sometimes been known to last for several minutes"](https://martin.kleppmann.com/2016/02/08/how-to-do-distributed-locking.html).

## Where the fence check lives in DynamoDB and Aurora DSQL

The store must check the fence in the same atomic step as the writes. Each backend gets there differently.

On **DynamoDB**, `fenced` [takes `TransactWriteItem`s and adds a `ConditionCheck` on the lock record](https://github.com/marcbrooker/lease-client#relying-on-the-lock). A `ConditionCheck` [checks that an item exists or checks the condition of specific attributes](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/transaction-apis.html#transaction-apis-txwriteitems). DynamoDB transactions are [serializable](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/transaction-apis.html#transaction-isolation-serializable) with standard writes such as `PutItem` and `UpdateItem`. One transaction holds [up to 100 write actions](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/transaction-apis.html#transaction-apis-txwriteitems), which, we infer, caps the size of one fenced write.

On **Aurora DSQL**, `fenced` runs one transaction that [first writes the lock row](https://github.com/marcbrooker/lease-client/blob/main/docs/spec.md#13-the-abstract-store-interface), a no-op `UPDATE` matching owner, fence and not released, then the resource writes. DSQL uses [optimistic concurrency control and snapshot isolation](https://docs.aws.amazon.com/aurora-dsql/latest/userguide/working-with-concurrency-control.html#dsql-transaction-conflicts): an explicit transaction reads from a [snapshot taken at its `BEGIN`](https://docs.aws.amazon.com/aurora-dsql/latest/userguide/working-with-concurrency-control.html#dsql-transaction-snapshots), and conflicts are checked at commit. The spec warns that a transaction which only reads the lock row ["does not conflict with a concurrent steal"](https://github.com/marcbrooker/lease-client/blob/main/docs/spec.md#dsql), because snapshot isolation checks only write-write conflicts. In its words: ["That is write skew, and it breaks P3."](https://github.com/marcbrooker/lease-client/blob/main/docs/spec.md#dsql) The old holder's write and the new holder's takeover each commit, because neither wrote what the other changed. Writing the row makes DSQL [abort the transaction if a takeover commits while it is open](https://github.com/marcbrooker/lease-client#relying-on-the-lock).

**etcd** draws the same line. The project's post on its Jepsen results says an etcd lock ["only safely guarantees mutual exclusion inside etcd’s own keyspace and transactions with revision checking"](https://etcd.io/blog/2020/jepsen-343-results/). Our [etcd Explainer](/distributed-systems/etcd/) covers the store itself.

## Why lock clients lean on timing anyway

Leases exist because a crashed holder cannot release its lock. A lease lets a waiter [take over once the record goes quiet](https://github.com/marcbrooker/lease-client#how-it-works). The spec states a bound on that takeover (P9) of [about one lease plus a poll interval and two RPC timeouts](https://github.com/marcbrooker/lease-client/blob/main/docs/spec.md#p9-holder-crash-progress-bounded-liveness--a-one-waiter-local-time-t). Its own analysis comes out one or two RPC timeouts higher. The project's simulation [checked it after each of 1,299 holder crashes](https://github.com/marcbrooker/lease-client#what-is-tested).

Leases can also avoid comparing clocks across machines. The Java [amazon-dynamodb-lock-client](https://github.com/awslabs/amazon-dynamodb-lock-client), the Rust client's [predecessor](http://brooker.co.za/blog/2026/11/30/correctness.html), stores [only the relative lease duration in DynamoDB](https://github.com/awslabs/amazon-dynamodb-lock-client), never an absolute time. A waiter [starts a timer](https://github.com/awslabs/amazon-dynamodb-lock-client) when it reads a lock's record version number and expires the lock if that number stays unchanged for the lease duration. Local elapsed time still matters, which is why the Rust spec's [A1 bounds each client's clock rate](https://github.com/marcbrooker/lease-client/blob/main/docs/spec.md#4-assumptions).

Fencing needs something timing does not: the resource's help. Kleppmann notes it ["requires the storage server to take an active role in checking tokens"](https://martin.kleppmann.com/2016/02/08/how-to-do-distributed-locking.html). An email or a call to someone else's API cannot check a number. For those, `is_valid()` is the only tool, and the README says to use it ["only for effects nothing can fence"](https://github.com/marcbrooker/lease-client#relying-on-the-lock).

## Practice one: keep the guarded data in the lock's store

The strongest form puts the lock record and the data it guards in one store, so one transaction carries both. That is the case P3 covers: ["real mutual exclusion for resources in the same store, independent of clocks"](https://github.com/marcbrooker/lease-client/blob/main/docs/spec.md#p3-fenced-effects-are-totally-ordered-unconditional--v-t). The spec rests it on three [assumptions](https://github.com/marcbrooker/lease-client/blob/main/docs/spec.md#4-assumptions). A **compare-and-swap** writes a record only if it still holds an expected value. **Linearizable** means each operation appears to take effect at one instant between its call and its return. Reads and compare-and-swaps on one record are linearizable (A5). A fenced write is serializable with every compare-and-swap on the lock record (A6). Lock records are never deleted while a fence might still be in use (A7).

The costs show up in the outcomes. `FencedOutcome` has [five](https://github.com/marcbrooker/lease-client#relying-on-the-lock): `Applied`, `Rejected`, `Retry` for a failure unrelated to the lock, `Unknown` when the writes may or may not have landed, and `Fatal` for configuration or permission errors.

Plan for `Unknown`. In the project's network simulation, 200 runs of 60 s each, the store applied [1,476 writes whose acknowledgement the client never received](https://github.com/marcbrooker/lease-client#what-is-tested). The README's advice: ["read the data before retrying; a retry is fenced too"](https://github.com/marcbrooker/lease-client#relying-on-the-lock). On DynamoDB, a transaction cancelled by a false condition [still consumes capacity](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/transaction-apis.html#transaction-capacity-handling), so every rejected write still costs you.

## Practice two: send the fence to resources outside the store

For a resource in another system, the fence travels with the request. The README's rule: ["Send `lease.fence()` with each request and have the resource reject any request with a fence lower than the largest it has seen."](https://github.com/marcbrooker/lease-client#relying-on-the-lock) The library ["does not do that part"](https://github.com/marcbrooker/lease-client#relying-on-the-lock).

Kleppmann's example shows why the resource must remember. [Client 1 gets token 33](https://martin.kleppmann.com/2016/02/08/how-to-do-distributed-locking.html), pauses, and its lease expires. Client 2 gets 34 and writes. When client 1's write arrives with 33, the server has already processed 34, so it rejects 33.

The cost moves to the resource. It must [remember the largest fence it has seen](https://github.com/marcbrooker/lease-client#relying-on-the-lock). We infer that it must compare in the same atomic step as the write, with the same kind of compare-and-swap the lock store provides. A7 reaches here too: a lock record must not be deleted while a [fenced resource might still use its fence](https://github.com/marcbrooker/lease-client/blob/main/docs/spec.md#4-assumptions). We infer the reason: a recreated record would hand out fences from a lower number.

## Practice three: keep timing for effects nothing can fence

For effects that cannot carry a number, the README says to [check immediately before each action](https://github.com/marcbrooker/lease-client#relying-on-the-lock). The guarantee then rests on two [settings](https://github.com/marcbrooker/lease-client#configuration). `max_clock_rate_error_ppm` bounds how fast or slow a clock runs (A1). `max_pause` bounds the time from check to effect (A3). The README names what breaks A3: ["A garbage-collection pause, a swapped-out process or a slow network call between the check and its effect"](https://github.com/marcbrooker/lease-client#relying-on-the-lock).

Each bound has a price. The hold window is [the lease less allowances](https://github.com/marcbrooker/lease-client#how-it-works) for both. By our arithmetic from the README's formula, each extra second of `max_pause` takes about a second off the time a holder may act after each renewal. A longer lease wins it back but slows recovery, because [P9's takeover bound](https://github.com/marcbrooker/lease-client/blob/main/docs/spec.md#p9-holder-crash-progress-bounded-liveness--a-one-waiter-local-time-t) grows with the lease.

Set `max_pause` from measured pauses, not a guess. In a 2012 GitHub outage, traffic between its access switches was ["blocked for roughly a minute and a half"](https://blog.github.com/news-insights/the-library/downtime-last-saturday/), GitHub wrote, far past any default here.

## How Brooker checked the clock-free claim

Brooker's post lays out [layers of checking](http://brooker.co.za/blog/2026/11/30/correctness.html) for low-level code like this client. He split the code in two. [`lock-core`](https://github.com/marcbrooker/lease-client/tree/main/crates/lock-core) is ["The sans-IO decision core"](https://github.com/marcbrooker/lease-client/tree/main/crates/lock-core): the lease algorithm with no network or storage calls. [`lock-client`](https://github.com/marcbrooker/lease-client/tree/main/crates/lock-client) holds the DynamoDB and DSQL calls. That split lets correctness work focus on the protocol ["without the messiness of the real world"](http://brooker.co.za/blog/2026/11/30/correctness.html).

- **Model checking.** [Veil](https://veil.dev/) searches every state of a small instance, two clients and three writes, and [explores 10,198,126 unique states](http://brooker.co.za/blog/2026/11/30/correctness.html). A run where waiters take the lock with no wait finds [no violation of P2, P3 or P5](https://github.com/marcbrooker/lease-client#what-is-model-checked).
- **Proof.** [Aeneas](https://aeneasverif.github.io/projects/) and Charon [translate the core crate into Lean](https://github.com/marcbrooker/lease-client/tree/main/crates/lock-core). Then ["a refinement proof in Lean which links the abstract Veil model and the model Aeneas extracted from the code"](http://brooker.co.za/blog/2026/11/30/correctness.html) ties code to model. Inductive invariants prove some properties at every size, which [adds cvc5 to the trusted base](http://brooker.co.za/blog/2026/11/30/correctness.html).
- **Simulation.** [turmoil](https://docs.rs/turmoil/latest/turmoil/) tests run against a simulated store and [force 15 rare protocol transitions](http://brooker.co.za/blog/2026/11/30/correctness.html). The README's network simulation ran [200 seeds of 60 s each](https://github.com/marcbrooker/lease-client#what-is-tested), covering 5,488 acquisitions and 19,795 fenced writes. Our [deterministic simulation testing](/distributed-systems/deterministic-simulation-testing/) Explainer covers the method.

The limits are stated too. P5, "no spurious loss" (a client does not wrongly conclude it lost the lock over a conflict with its own write), is [only model checked](http://brooker.co.za/blog/2026/11/30/correctness.html). Brooker asks whether the code is bug free, and answers: ["No, that seems unlikely."](http://brooker.co.za/blog/2026/11/30/correctness.html)

## What a fenced write is not

It is not a lease. A lease is permission the holder judges by its own clock, and the spec labels the lease's guarantee, P1, [timing-dependent](https://github.com/marcbrooker/lease-client/blob/main/docs/spec.md#p1-mutual-exclusion-timing-dependent--v-t). A fence is a number the store judges. The two work together: acquiring the lease [sets the fence to the record's version plus one](https://github.com/marcbrooker/lease-client/blob/main/docs/spec.md#31-acquire).

It is not optimistic locking on the data. In DynamoDB's optimistic locking, each item has [a version attribute that increments with every update](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/BestPractices_OptimisticLocking.html), and a write fails if that version moved. A fenced write's condition sits on the lock record, not on the item. We infer the practical difference: optimistic locking guards an item against any concurrent change, while a fence guards it against stale holders.

It does not remove the need for a strong store. The safety moves into the store, which must offer [linearizable reads and a strictly serializable compare-and-swap](http://brooker.co.za/blog/2026/11/30/correctness.html). **Strict serializability** means transactions appear to run one at a time, in an order that matches real time. We infer that a store without those cannot carry a fence.

## What fenced writes make possible

You can now audit a lock with one question per effect: can the store refuse this write? If yes, fence it, and the guarantee survives pauses and clock trouble. If no, write down the `max_pause` you are assuming and compare it with the longest pause you have measured in garbage collection, swap or slow calls.

You can also read any lock library for the same line. The lease client's spec labels its first three properties [timing-dependent or unconditional](https://github.com/marcbrooker/lease-client/blob/main/docs/spec.md#2-properties), and that label tells you which promises survive a stalled process.

To try it, the [repository](https://github.com/marcbrooker/lease-client) ships the spec, the model and the simulation, with a README section on [re-checking after a change](https://github.com/marcbrooker/lease-client#re-checking-after-a-change). The optimistic part: the promise that matters most, that a stale holder cannot overwrite a newer one, trusts no clock. We infer that any store with linearizable reads and a strictly serializable compare-and-swap can give it to you in one transaction, for the data it holds.

## Sources

- [A Correctness Approach for Modern Systems Software](http://brooker.co.za/blog/2026/11/30/correctness.html), Marc Brooker, 30 November 2026 (CC BY 4.0).
- Marc Brooker, [lease-client](https://github.com/marcbrooker/lease-client) repository: [README](https://github.com/marcbrooker/lease-client#distributed-lock-client), ["Lock client: properties and assumptions"](https://github.com/marcbrooker/lease-client/blob/main/docs/spec.md), [`lock-core`](https://github.com/marcbrooker/lease-client/tree/main/crates/lock-core) and [`lock-client`](https://github.com/marcbrooker/lease-client/tree/main/crates/lock-client) crates (Apache-2.0).
- Martin Kleppmann, ["How to do distributed locking"](https://martin.kleppmann.com/2016/02/08/how-to-do-distributed-locking.html), 8 February 2016.
- Amazon Web Services, ["Amazon DynamoDB Transactions: How it works"](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/transaction-apis.html), Amazon DynamoDB Developer Guide.
- Amazon Web Services, ["Optimistic locking with version number"](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/BestPractices_OptimisticLocking.html), Amazon DynamoDB Developer Guide.
- Amazon Web Services, ["Concurrency control in Aurora DSQL"](https://docs.aws.amazon.com/aurora-dsql/latest/userguide/working-with-concurrency-control.html), Amazon Aurora DSQL User Guide.
- Amazon Web Services Labs, [amazon-dynamodb-lock-client](https://github.com/awslabs/amazon-dynamodb-lock-client), README.
- Xiang Li, etcd, ["Latest Jepsen Results against etcd 3.4.3"](https://etcd.io/blog/2020/jepsen-343-results/), 30 January 2020.
- Mark Imbriaco, GitHub, ["Downtime last Saturday"](https://blog.github.com/news-insights/the-library/downtime-last-saturday/), 26 December 2012.
- [Veil](https://veil.dev/), [Aeneas](https://aeneasverif.github.io/projects/) and [turmoil](https://docs.rs/turmoil/latest/turmoil/), project pages.

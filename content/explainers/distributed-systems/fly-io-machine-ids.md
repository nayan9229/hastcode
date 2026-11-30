---
# Skeleton from Lead dyd54eev (Fly.io Infra Log), picked 2026-11-30.
# Follow docs/editorial/case-study-writing-guide.md; no author notes are
# left. published and reviewed are the pick time (make daily may move them to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "Fly.io Machine IDs: how a wiped counter reissued IDs in use"
description: "Fly.io's flyd mints Machine IDs from a node ID and a local counter; two reinstalled hosts kept the first, lost the second and reissued old IDs."
kind: case-study
vertical: distributed-systems
tags: ["unique-ids", "orchestration", "gossip", "incidents", "fly-io"]
published: "2026-11-30T17:07:48Z"
verified: 2026-11-30
reviewed: "2026-11-30T17:37:35Z"
author: mira-vance
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: system-name.png
# hero_alt: "What the image shows"
# Optional: related Explainer slugs and extra sources (title + url).
related: [fly-io-6pn-routing]
---

For roughly two weeks, some new Machines created on two Fly.io worker hosts in DFW, [its Dallas region](https://docs.fly.io/reference/regions), [never started](https://fly.io/infra-log/duplicate-machine-ids/). Each sat in `pending` while its create request timed out with a `408`. Both hosts had been reinstalled, had started counting from zero again, and were handing out Machine IDs they had issued before. This is how `flyd` mints a Machine ID, how a reinstall broke the rule that scheme depends on, and the guard Fly.io built to make `flyd` refuse to start.

## TL;DR

- The host that creates a Fly Machine mints its ID. [`flyd`, the service each worker host runs](https://fly.io/blog/machine-migrations/), computes ["a hashid of two things"](https://fly.io/infra-log/duplicate-machine-ids/): the host's node ID and a counter in that host's local state database.
- The scheme holds only while every node ID is unique and every counter only goes up. Fly.io [reinstalled two hosts, which wiped their state databases, and forgot to assign new node IDs](https://fly.io/infra-log/duplicate-machine-ids/), so both counters restarted from zero and `flyd` reissued old IDs.
- A reissued ID that still belonged to a live Machine [failed Fly.io's ownership check](https://fly.io/infra-log/duplicate-machine-ids/), because Corrosion, its state propagation system, knew the ID as another host's. `flyd` retried for about 8 minutes. Fly.io later failed out roughly 275 Machines stuck in `pending`, not all of them necessarily collisions.
- The fix is a guard: `flyd` [registers a random nonce for each fresh state database against its node ID](https://fly.io/infra-log/duplicate-machine-ids/) and refuses to start on a mismatch. The price, we infer, is a host that stays down until it gets a new node ID. The surprise: a recycled ID worked whenever its first Machine was gone, which helped hide the bug.

## A Machine ID's path: mint, reinstall, ownership check, guard

The diagram is ours, redrawn from the text of Fly.io's Infra Log entry, which has no figure; [the original is here](https://fly.io/infra-log/duplicate-machine-ids/). It follows one Machine ID from the host that mints it to the check that accepts or blocks it. The dotted arrow is the incident: a reinstalled host feeding old inputs back into the mint.

```mermaid
%% title: How a reinstalled host reissues a Machine ID, and where the new guard stops it (redrawn from Fly.io's description)
flowchart TD
  Host["Worker host: a node ID, and a local state database holding a counter"]
  Host --> Mint["flyd mints a Machine ID: a hashid of the node ID and the counter"]
  Reinstall["Reinstall: state database wiped, counter back to zero, node ID kept"]
  Reinstall -.->|"before the guard: same inputs, same IDs"| Mint
  Mint --> Check{"Ownership check: does Corrosion know this ID as belonging to another host?"}
  Check -->|"no"| Ok["The create goes through"]
  Check -->|"yes"| Stuck["Machine sits in pending, flyd retries for about 8 minutes, the create times out with a 408"]
  Reinstall --> Guard{"New guard when flyd starts: has another state database claimed this node ID?"}
  Guard -->|"yes"| Refuse["flyd refuses to start"]
  Guard -->|"no"| Register["A fresh state database registers a random nonce against the node ID"]
```

Step 1 below is the mint, Step 2 the reinstall, Step 3 the ownership check, and Step 4 the guard Fly.io added afterwards. First, what the failure looked like from outside.

## What broke: creates on two DFW hosts sat in pending

The symptom was narrow. [Some new Machines created on two worker hosts in DFW never started](https://fly.io/infra-log/duplicate-machine-ids/). Each sat in `pending` while the create request timed out with a `408`, HTTP's [Request Timeout](https://www.rfc-editor.org/rfc/rfc9110.html#name-408-request-timeout) status.

Everything else looked healthy. In [the entry's words](https://fly.io/infra-log/duplicate-machine-ids/), existing Machines on those hosts and everywhere else "kept running normally", and "The Machines API itself stayed available." We infer that this kind of failure is hard to see on a dashboard: the API answered, running Machines ran, and only creates placed on two hosts hung.

A hanging create also goes against how the platform is meant to behave. In Fly.io's post on `flyd`, [creating a Machine reserves space on a worker, and the whole process can fail](https://fly.io/blog/carving-the-scheduler-out-of-our-orchestrator/). The post says what it wants to avoid: "What we don’t want is a `pending` state waiting for the weather to clear up." Its API docs tell callers the same thing: ["This request can fail, and you’re responsible for handling that failure."](https://docs.fly.io/machines/api/machines-resource#create-a-machine) That post is about scheduling, not this incident; we read a Machine left in `pending` as the outcome it set out to avoid.

The public [list of Machine states](https://docs.fly.io/machines/machine-states) does not name `pending`. We infer it is an internal state that a caller is not meant to see for long.

## Why the fix is code in flyd, not a checklist

The entry names two defences. The first is a provisioning checklist, which we take to mean a written step: give a reinstalled host a new node ID. Fly.io rules it out. ["This was not the first time a reinstalled host came back with its old node ID"](https://fly.io/infra-log/duplicate-machine-ids/), it writes, "so a provisioning checklist clearly isn’t enough". The second is the guard in Step 4, which Fly.io built.

The entry discusses no other design. The next three are ours, each with our reason it would lose.

- **Random IDs.** No counter, so nothing to wipe. The price is length. A random ID needs far more bits than a counter to make a repeat unlikely, and Fly.io's IDs are short: one example in the docs is [`1857156b526dd8`](https://docs.fly.io/machines/api/machines-resource#create-a-machine), 14 characters.
- **A central allocator.** One service hands out every ID. That goes against `flyd`'s design, in which ["no state is shared between the `flyd` instances, and no consensus protocol runs"](https://fly.io/blog/carving-the-scheduler-out-of-our-orchestrator/).
- **Ask Corrosion before minting.** This would catch an ID whose first Machine is alive, which the ownership check already does. It would miss an ID whose first Machine is gone, so `flyd` would still issue recycled IDs.

The deciding argument, as we read it: the guard keeps minting local and adds one check at the moment a wiped host first comes back. A rule a person had to remember becomes a rule `flyd` enforces.

## Step 1: flyd mints an ID from a node ID and a counter

Fly.io's worker hosts [run a service, `flyd`](https://fly.io/blog/machine-migrations/), which "manages a couple of databases that are the source of truth for all the Fly Machines running there". The entry does not name the state database. An earlier post says every `flyd` [keeps a BoltDB database of its current state](https://fly.io/blog/carving-the-scheduler-out-of-our-orchestrator/).

`flyd` mints IDs itself. ["A Machine (or volume) ID is a hashid of two things"](https://fly.io/infra-log/duplicate-machine-ids/). One is the issuing host's node ID, the identifier Fly.io assigns that host. The other is a counter kept in that host's local state database.

A hashid is not a hash. The entry names no library, but the Hashids project, [now called Sqids](https://sqids.org/), builds short IDs from one or more non-negative numbers. [Its FAQ](https://sqids.org/faq) says: "Generated IDs are not hashes and could be decoded back into numbers." What matters here: the same two numbers give the same ID. The incident shows `flyd`'s scheme behaves that way.

Take a host with node ID 42 that has minted 10,000 IDs. The numbers are ours; we assume a numeric node ID and a counter that steps by one from zero. Its next ID encodes the pair (42, 10,000). No other host has node ID 42, and this host never reuses a counter value, so no other ID encodes that pair. The entry states the rule: ["As long as every host has a unique node ID and its counter only goes up, IDs never collide."](https://fly.io/infra-log/duplicate-machine-ids/)

We infer the appeal: minting needs no network call and no agreement with any other host.

## Step 2: a reinstall resets the counter and keeps the node ID

The rule has two halves, and they live in different places. The counter lives in the state database on the host. The node ID is assigned: [the entry says](https://fly.io/infra-log/duplicate-machine-ids/) Fly.io "forgot to assign them new node IDs". It also survived the wipe, so we infer it is kept outside the state database.

A reinstall splits the halves. Fly.io [reinstalled the two hosts](https://fly.io/infra-log/duplicate-machine-ids/), "which wiped their state databases". Both kept their old node IDs, "and their counters started over from zero".

Go back to the host with node ID 42. After the wipe, its first mint encodes (42, 0), the same pair as the first ID it ever issued. Its next 10,000 mints repeat its first 10,000 IDs, in order. In the entry's words, `flyd` "started reissuing IDs it had already handed out months earlier". We infer `flyd` could not tell: its fresh database had never issued those values.

The old IDs had not left with the old disk. [The entry says](https://fly.io/infra-log/duplicate-machine-ids/) a recycled ID could still belong to "a live Machine somewhere else in the fleet", on a different host. Fly.io [moves Machines between hosts](https://fly.io/blog/machine-migrations/), and its docs call the ID ["A stable identifier for the Machine."](https://docs.fly.io/machines/api/machines-resource) We infer the Machines these hosts once created had moved elsewhere before the reinstall and kept their IDs.

So an ID can outlive the host that minted it. We infer that this is why an emptied host still cannot reuse its node ID.

## Step 3: the ownership check stops the duplicate from booting

What happened next depended on the ID's first holder.

If that Machine was still alive, the new Machine ["failed our ownership check"](https://fly.io/infra-log/duplicate-machine-ids/): "Corrosion, our state propagation system, already knew that ID as belonging to a different host." [Corrosion](https://fly.io/blog/corrosion/) is "a Rust program that propagates a SQLite database with a gossip protocol", and under Fly.io's orchestration model "workers own their own state". Our [6PN Explainer](/apis-networking/fly-io-6pn-routing/) follows another reader of that data: hosts looking up where a Machine lives now.

Corrosion runs with ["no locking, no central servers, and no distributed consensus"](https://fly.io/blog/corrosion/) and applies updates to tables last-write-wins, ordered by logical timestamps. We infer that Corrosion alone would not refuse a second claim on an ID, and that the ownership check is a separate step that reads it. The entry does not say which component runs the check.

It does say what followed: ["`flyd` retried for about 8 minutes before the API gave up"](https://fly.io/infra-log/duplicate-machine-ids/). We infer no retry could succeed while the first holder lived: the conflict was permanent.

If the first Machine no longer existed, ["the create went through fine, which is part of why this took a while to notice"](https://fly.io/infra-log/duplicate-machine-ids/). Host 42's earliest IDs belonged to its oldest Machines. We infer many of those were long gone, so failures arrived mixed in with successes.

A Machine that failed the check did not boot. That kept the incident small: ["The duplicate Machines never booted, so no two running Machines ever shared an ID."](https://fly.io/infra-log/duplicate-machine-ids/)

## Step 4: a nonce ties each node ID to one state database

Fly.io's fix is [a guard in `flyd`](https://fly.io/infra-log/duplicate-machine-ids/). On its first start with a fresh state database, `flyd` creates a random nonce (a value used once). It keeps one copy locally and registers the nonce against its node ID. On every later start, it compares the registered nonce with its own. Then the rule: "If another state database has already claimed that node ID, `flyd` refuses to start instead of quietly minting duplicate IDs."

Walk host 42 through it. Before the reinstall, its state database holds nonce A, and the registration says node ID 42 belongs to A. The reinstall wipes the database. `flyd` starts, finds a fresh database, generates nonce B and goes to register it. Node ID 42 is already claimed by A. `flyd` stops before it mints anything.

The nonce gives the state database an identity of its own. The node ID names the host. The nonce names one life of that host's counter. A match tells `flyd` that its counter is the one that has been issuing IDs for this node ID.

The entry leaves two things open. It does not say where the nonce is registered. We infer it is somewhere off the host, because a record on the same disk would be wiped along with the counter. It also does not say whether the guard already runs on every host.

## What it costs: a host that will not start

Stopping is the point, and it has a price. We infer that a reinstalled host with an old node ID now runs no Machines until it gets a new one. We think that is the right trade. A host that is down is visible. A host reissuing IDs was not, for roughly two weeks.

The entry names no costs, so the next three are ours.

- **A new dependency at start-up.** We infer `flyd` must reach the place where nonces are registered before it can start. The entry does not say what `flyd` does when it cannot.
- **Half the rule is still unguarded.** The guard protects the first half of [the entry's rule](https://fly.io/infra-log/duplicate-machine-ids/), "a unique node ID". The other half is "its counter only goes up". We infer that a state database restored from an older backup would carry the right nonce and a counter that had gone backwards. The guard as described would let it start.
- **The recycled IDs that worked.** Creates that ["went through fine"](https://fly.io/infra-log/duplicate-machine-ids/) gave new Machines the IDs of Machines that no longer exist. The entry does not say whether Fly.io replaced them. We infer that anything keyed by Machine ID over time, such as logs or metrics, could show two Machines as one.

## The evidence: four numbers and many unknowns

The entry is short and its numbers are few. It gives two hosts, roughly two weeks and about 8 minutes of retries. It also gives [roughly 275 Machines stuck in `pending`](https://fly.io/infra-log/duplicate-machine-ids/), "though not every one of those was necessarily a collision".

The entry states the clean-up plainly. Fly.io [stopped placing new Machines on both hosts](https://fly.io/infra-log/duplicate-machine-ids/) and, in its words, "failed out" the stuck ones. Then it "drained the hosts and set them up again with fresh node IDs".

Its strongest claim is a negative one: no two running Machines ever shared an ID.

What it leaves out is longer:

- **Dates.** The entry is dated October 29 and gives no year. It gives no start or end date for the two weeks.
- **Detection and reach.** It does not say how Fly.io noticed, how many customers or creates were affected, or how many recycled IDs succeeded.
- **Volumes.** Volume IDs come from the same scheme. The entry reports no volume collisions and does not rule them out.
- **The retry.** It does not say what `flyd` retried for those 8 minutes, or how long a caller waited for the `408`.
- **The guard in use.** It does not say whether the guard has stopped a host yet.

## What a start-up guard makes possible

The guard lets Fly.io keep the design it had. Every host still mints short IDs with no round trip. The mistake behind this incident is meant to stop at `flyd`'s first start, not two weeks into production.

If you mint IDs from a machine number plus a local sequence, you have the same two-part rule. Four things to check in your own system:

- **Write down what your IDs assume.** Find what stores each half of the rule and what can reset it: a reinstall, a restored backup, a cloned disk image.
- **Give state its own identity.** Put a random value in the state when it is created, register it under the machine's name somewhere else, and compare the two at every start.
- **Keep a second check downstream.** Fly.io's ownership check compared each new ID with what Corrosion knew. It stopped every duplicate of a live Machine from booting.
- **Measure creates per host.** We infer two hosts failing some creates barely moves a fleet-wide rate. A per-host rate of creates that time out could show the fault sooner.

## Sources

- [Two reinstalled hosts handed out duplicate Machine IDs](https://fly.io/infra-log/duplicate-machine-ids/), Fly.io Infra Log, entry dated October 29
- [Carving The Scheduler Out Of Our Orchestrator](https://fly.io/blog/carving-the-scheduler-out-of-our-orchestrator/), Fly.io blog
- [Making Machines Move](https://fly.io/blog/machine-migrations/), Fly.io blog
- [Corrosion](https://fly.io/blog/corrosion/), Fly.io blog
- [Fly.io docs: Machines API, Create a Machine](https://docs.fly.io/machines/api/machines-resource#create-a-machine)
- [Fly.io docs: Machine states and lifecycle](https://docs.fly.io/machines/machine-states)
- [Fly.io docs: Regions](https://docs.fly.io/reference/regions)
- [Sqids (formerly Hashids)](https://sqids.org/)
- [Sqids FAQ](https://sqids.org/faq)
- [RFC 9110: HTTP Semantics, 408 Request Timeout](https://www.rfc-editor.org/rfc/rfc9110.html#name-408-request-timeout)

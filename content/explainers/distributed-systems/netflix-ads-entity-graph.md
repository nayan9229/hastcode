---
# Skeleton from Lead aqlmrwrx (Netflix TechBlog), picked 2026-12-26.
# Follows docs/editorial/case-study-writing-guide.md. published and reviewed are the pick time in India (make daily may move them to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "Netflix Ads Entity Graph: how 245 entity types reach Neptune"
description: "Per-entity CDC pipelines and idempotent Gremlin upserts keep a 165M-element Neptune graph about 3 s behind its sources; one writer is the limit."
kind: case-study
vertical: distributed-systems
tags: ["graph-databases", "change-data-capture", "graphql", "idempotency", "netflix"]
published: "2026-12-26T23:18:54+05:30"
verified: 2026-12-27
reviewed: "2026-12-27T00:14:44+05:30"
author: idris-calloway
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: system-name.png
# hero_alt: "What the image shows"
related: [durable-execution, apache-iceberg-table-format]
---

Netflix's Ads Entity Graph, as [its post of 21 December 2026](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371) describes it, copies 245 entity types from its federated GraphQL services into one Amazon Neptune graph of about 165 million elements. A change [typically lands within about 3 seconds](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371). Each change arrives as a key that may be replayed, through pipelines that never coordinate, into a database with one writer. This piece follows one change from key to upsert, and shows which guarantees hold through a replay and where each one stops.

## TL;DR

- Ads Entity Graph is a [queryable mirror](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371) of Netflix's ads sources of truth: a labeled property graph in Amazon Neptune with about 65 million vertices and 100 million edges. It owns no entity and replaces no datastore.
- Netflix built it because its federated GraphQL schema [only points downward](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371). A question that walks from line items up to advertisers cannot be expressed there, and the downward one takes at least 4 service calls.
- Each entity type has its own pipeline. A change data capture (CDC) source emits a key, a Flink processor fetches the entity through the federated API, and Data Mesh sends one Avro record to an Iceberg sink and a Neptune sink. The Neptune sink writes it as [one idempotent `mergeV` and `mergeE` request](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371).
- The price is an [eventually consistent](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371), shared mirror behind Neptune's single writer. For one entity, Netflix reports changes arriving within 3 s at P50 and 10 s at P99.

## One change, from CDC key to Neptune upsert

The diagram is ours, redrawn from the text of Netflix's post; Netflix's own figures are in [the original](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371). It follows one change to campaign `c-1`, the post's example key. The step numbers are ours. Netflix's own labels, t0 to t5, belong to a second example, in the stub section below.

```mermaid
%% title: One campaign change, from CDC key to Neptune upsert (redrawn from Netflix's description)
sequenceDiagram
  participant CDC as CDC source
  participant F as Flink enrichment processor
  participant API as Federated GraphQL API
  participant I as Iceberg sink
  participant NS as Neptune sink
  participant W as Neptune writer
  Note over CDC: Step 1: campaign c-1 changes
  CDC->>F: key c-1, at least once on replay
  F->>API: Step 2: enrichment query for c-1
  API-->>F: fields of c-1, flight inline
  F->>I: Step 3: Avro record through Data Mesh
  F->>NS: the same Avro record
  Note over NS: Step 4: deterministic ids from the key
  NS->>W: Step 5: one request of mergeV and mergeE
  alt first delivery
    Note over W: vertices and edges created
  else the same record again
    Note over W: same ids matched, nothing changes
  end
  Note over I,W: Step 6: Iceberg and Neptune compared, every 30 minutes by default
```

The fault model comes first. [The post](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371) lists none; we infer four faults from what its design handles:

- a CDC source replayed from the start, which emits every key at least once, so duplicates are ordinary;
- two pipelines that write related entities in either order;
- updates that outrun a pipeline, typically during a backfill;
- a gap between what the Iceberg tables and Neptune hold.

The post requires every CDC source to be keyspace-complete, which Step 1 defines. The post does not describe a failed enrichment call, a rejected write or the loss of the writer. The sections below walk the six steps in order, then the costs.

## Why Netflix's federated GraphQL cannot answer the inverse question

Netflix's federated GraphQL schema joins services in the direction its references point, so a cross-service question that runs the other way has no query. Netflix's answer is a graph mirror: a precomputed copy of the entities and their relationships that [can be traversed in any direction](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371), while each service stays the source of truth.

Ads data at Netflix is a chain. An advertiser buys through ad accounts, accounts hold campaigns, and campaigns break down into line items. Across all 245 entity types the post counts [about 100 million relationships](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371). Different teams own the entities. Each team exposes a GraphQL service, and federation composes them behind the Federated GraphQL Gateway.

Take the post's first question: which line items under this advertiser are pacing behind plan this quarter? Through GraphQL it [needs at least 4 service calls](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371), from advertiser to account to campaign to line item. Turn it around: which advertisers have line items at risk of under-delivering? That one, in Netflix's words, ["cannot be expressed in GQL today, because the schema only points downward."](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371)

The post puts part of the cost on ["the N+1 associated with the query engine"](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371). An N+1 query fetches a list, then makes one more call per item. Through the graph, the first question becomes 1 call, and the second is one traversal.

## The three designs Netflix turned down

The post has no list of alternatives. It names three designs in passing, each with the reason Netflix went another way.

- **References added to the federated schema.** Advertisers could carry line-item references, or the reverse. Netflix calls that ["technically possible"](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371). For entities that are hops apart it lists the costs: "human coordination overhead", "implied hidden layer contracts" and new couplings in storage and service. In many cases, it says, they "can make this prohibitively expensive".
- **Temporal batches.** Netflix chose [an event-driven write pipeline](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371) instead, with changes "typically landing within ~3s end to end rather than hours".
- **One monolithic ingestion job.** Every entity type gets [its own declarative Data Mesh pipeline](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371), so Netflix can "add, change or retire an entity type without touching the rest".

The deciding argument is about who pays. Schema references spread coordination and coupling across the owning teams, which Netflix says works against being "highly aligned and loosely coupled". The graph answers the inverse question without asking those teams to [absorb additional complexity](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371). A mirror moves that work to one platform. It needs one thing per entity type: a stream of changed keys.

## Step 1: the CDC source emits a key, at least once

Onboarding an entity type needs one input: a CDC source that [emits the entity's key whenever it changes](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371). CDC is a feed of changes read from a datastore. The event carries the key. The fields come in Step 2.

The source must also be keyspace-complete, which Netflix defines in one clause: ["replaying it from the start emits every key at least once"](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371). A new pipeline backfills by replaying the source.

Everything downstream uses that key. Netflix [marks it with a `@primaryKey` annotation](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371), because a type can have several keys. The CDC source key, the enrichment query's argument and the Neptune ids all derive from it.

We infer the benefit of a key-only event. It says "read this entity again", not "apply this change". A duplicate then costs one more read, and it cannot apply a change twice. The post does not name the CDC technology or the datastores behind it.

## Step 2: Flink fetches the entity through the federated API

A GraphQL enrichment processor, running on the stream processor Flink, [fills in each key with source-of-truth data](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371). It runs that entity's enrichment query against the federated API.

The query follows one rule: [expand value types inline and stop at keyed types](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371), taking only their keys. An entity is a keyed business object, such as an advertiser or a line item. A value type has no key and exists only inside its parent. A reference points at another entity.

The AdAccount query enriches the account's own fields and takes only the keys of its campaigns. The Campaign query enriches the campaign in full, including its Flight, a value type. Netflix adds that the Campaign type ["has no understanding of the AdAccount that references it"](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371).

Netflix's Unified Data Architecture (UDA) lifts each service schema into a domain model. The enrichment query, the Iceberg Avro schema and the graph elements [all derive from it](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371).

We infer the record holds the entity's state when Flink asks, not when it changed. The post does not say how two changes to one key are ordered, or what happens when the API call fails.

## Step 3: one Avro record goes to two sinks

Data Mesh, Netflix's data movement platform, [sends each enriched Avro record to two sinks](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371). Avro is a record format with a schema, and a sink is a store the pipeline writes to. The Iceberg sink stores history for warehouse analysis and audits. Our [Iceberg Explainer](/databases-storage/apache-iceberg-table-format/) covers that table format. The Neptune sink is new, and Steps 4 and 5 are its work.

In Netflix's words, ["One enrichment feeds two sinks, so Iceberg and Neptune receive identical records."](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371) Step 6 depends on that: two stores fed the same records can be compared.

## Step 4: every vertex and edge gets a deterministic id

A CDC-to-graph pipeline is safe to replay only if a repeated write lands on the same element. Netflix's Neptune sink gets that by [giving every vertex and edge a deterministic id](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371), derived from the entity's primary key. The same record produces the same ids on every delivery.

Neptune holds a labeled property graph: vertices and edges, each with a label and properties. Three rules name its elements:

- **A keyed entity** gets a URN (uniform resource name): `urn:nflx:uda:<domain>:<entity type>:<encoded key values>`. The post's example is `urn:nflx:uda:bfg_adscampaigns:Campaign:c-1`.
- **A value type** takes its id [from its parent and its position](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371), or from a hash of its content when it sits in a list.
- **An edge** is named by its two endpoints and its label.

Netflix states the consequence: ["Because IDs are deterministic, writes are idempotent: replaying an event changes nothing."](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371) AWS's guidance agrees. Its upsert page says to [use your own user-supplied ids](https://docs.aws.amazon.com/neptune/latest/userguide/gremlin-efficient-upserts.html#gremlin-upserts-vertices) where possible, because Neptune optimizes upserts for highly concurrent use around ids.

## Step 5: one mergeV and mergeE request per record

The Neptune sink writes each record as one Gremlin request built from `mergeV` and `mergeE`, the upsert steps for vertices and edges. An upsert, in AWS's definition, ["reuses a vertex or edge if it already exists, or creates it if it doesn't"](https://docs.aws.amazon.com/neptune/latest/userguide/gremlin-efficient-upserts.html). Matched on a deterministic id, a second delivery finds what the first one wrote.

Netflix puts it in one sentence: ["Each record becomes one idempotent Gremlin request built from mergeV and mergeE, so replays need no coordination."](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371) Gremlin is the graph query language Netflix uses with Neptune. Both steps need [Neptune engine version 1.2.1.0 or later](https://docs.aws.amazon.com/neptune/latest/userguide/gremlin-efficient-upserts.html).

"Idempotent" needs its scope: the same record, written again. Ask where a crash between writing to Neptune and recording that write leaves the pipeline. The post names no exactly-once mechanism. We infer delivery is at-least-once: the pipeline sends the record again, and the request matches the same ids. Our [durable execution Explainer](/distributed-systems/durable-execution/) covers that pairing of retries and idempotency.

A retry is the other source of repeats. AWS says concurrent modifications to the same part of the graph [can force transactions to roll back](https://docs.aws.amazon.com/neptune/latest/userguide/gremlin-efficient-upserts.html), and calls infrequent errors of that kind on short updates ["typically transient and safe to retry"](https://docs.aws.amazon.com/neptune/latest/userguide/transactions-exceptions.html#scenario-1-occasional-cme). The post mentions no retries.

## Stub vertices make arrival order irrelevant

When one entity refers to another, the sink writes an edge to a stub vertex, a vertex that [holds only the key](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371). The referenced entity's own pipeline fills in the rest, before or after. Either order ends in the same graph, so two pipelines never wait for each other.

We infer why the design needs a stub at all. `mergeE` cannot create an edge to a missing vertex. AWS: ["All vertices referenced by `mergeE()` must exist for the step to create the edge."](https://docs.aws.amazon.com/neptune/latest/userguide/gremlin-efficient-upserts.html#gremlin-upserts-edges) The [TinkerPop reference](https://tinkerpop.apache.org/docs/current/reference/#mergeedge-step) says the same. An account that arrives before its campaigns needs something to point at.

Netflix [walks one account](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371), `a-42`, with campaigns `c-1` and `c-2`, on its own timeline:

- **t0.** The account pipeline is created. Its backfill upserts `a-42` and writes a stub for each campaign "if it does not already exist".
- **t1.** The campaigns exist only as keys. The account vertex is already complete.
- **t2 and t3.** The campaign pipeline is created. It fills in both stubs "without touching the account".
- **t4 and t5.** Both campaigns are enriched. Flight, which has no key, is stored as a vertex under its campaign.

Ownership is the rule underneath. Each sink [rewrites only what the model says it owns](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371), fields and relationships alike, so a delete takes out only that pipeline's own writes. Writing a stub never replaces an existing vertex.

## Step 6: a 30-minute comparison with Iceberg catches drift

Netflix checks the mirror by comparing the Iceberg tables with Neptune, [every 30 minutes by default](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371), tunable per entity. Both sinks receive the same records, so the two stores should describe the same entities, apart from changes still in flight.

The post calls this ["a deterministic health check"](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371) that validates "compositional symmetry", with "leeway for inflight deltas". When the check finds a gap, Netflix says to look at the Neptune sink first, because Data Mesh's Iceberg sink is the mature one.

We infer the check's boundary from where a fault sits. A record that reached Iceberg and never reached Neptune appears as a gap. So does one the new sink converted wrongly. A fault before the fan-out does not. A missed CDC event or a stale enrichment gives both sinks the same record, and they agree.

The post leaves three things open: what is compared (counts, keys or full records), how much leeway is allowed, and what follows a gap. We infer the repair is a replay of the affected keys, which Step 1 made safe to repeat.

## Which guarantees hold, and where each stops

| Guarantee | Holds | Does not hold | Holds only if |
|---|---|---|---|
| Replay safety: deterministic ids with `mergeV` and `mergeE` | [Replaying an event changes nothing](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371) | For a conflicting concurrent write, which can roll back and need a retry | Every id derives from the primary key on every delivery |
| Order across pipelines: ownership and stubs | Stub first or owner first, the same graph | A type with no pipeline yet stays a key-only vertex | Each field and relationship has one owning sink (we infer) |
| Drift detection: Iceberg against Neptune | Checked every 30 minutes by default | For a fault before the fan-out, which both sinks share (we infer) | Both sinks received the same records |
| Freshness | About 3 s typical; 3 s P50 and 10 s P99 for one entity | During a backlog, typically a backfill | Load stays under the pipeline's capacity |
| Rebuild from events | [About 21 minutes](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371) for 165M elements at 130k elements a second | With upsert contention or sink overhead, both set to 0 in the estimate | Every CDC source is keyspace-complete (we infer) |

Each cell traces to a linked sentence in the sections around it.

## The first cost: one Neptune writer sets the write ceiling

A Neptune cluster has [only one primary instance](https://docs.aws.amazon.com/neptune/latest/userguide/feature-overview-db-clusters.html#feature-overview-primary-instance), the writer, and it coordinates all write operations. The AWS pages we cite give no upserts-per-second limit. Netflix's figures are [up to about 8,000 element upserts a second](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371) across all entities, and about 130,000 graph elements a second in a benchmark.

Reads scale out instead, to [up to 15 read replicas](https://docs.aws.amazon.com/neptune/latest/userguide/feature-overview-db-clusters.html#feature-overview-read-replicas), which share the storage volume and serve as failover targets. Netflix accepts the split. With a single writer, Neptune ["must scale vertically"](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371), and that "fits our current workload and future forecast".

The benchmark ran the writer on an r8g.24xlarge instance at a batch size of 50. Its result is roughly 16 times the 8,000 figure, by our arithmetic. Netflix expects the graph to grow 10x and does not say in which measure. If it is the upsert rate, 80k a second would be about 60% of the benchmark, by the same arithmetic.

Read the benchmark with care. The post does not say what a batch of 50 counts, or which instance type production runs.

## The second cost: an eventually consistent mirror that every reader shares

Netflix names the model: [the graph is eventually consistent](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371). When updates outpace a pipeline, its backlog grows and the graph lags further. Given enough capacity and time, the pipeline catches up.

Separate liveness from safety here. A backlog is a liveness cost: the right state arrives late, and the pipeline writes nothing wrong. We infer it becomes a safety question where a reader treats the mirror as current. Authorization is the challenge the post names, without tying it to lag. The mirror must apply ["the same authorization rigor as the source of truth systems"](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371). For that, it must hold a superset of the relations an authorization decision needs. The post does not describe how access is enforced.

What the graph is not: a source of truth. [No entity in the graph is owned by the graph](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371). "Real-time" here is a typical figure, not a bound.

The last cost is concentration. In Netflix's words, ["The trade-off is the graph becomes a shared dependency, and Neptune's single writer is something we will keep an eye on."](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371) Every pipeline ends at the same writer.

## The evidence: 3 s at P50 and 10 s at P99, for one entity

Netflix reports that changes typically land within about 3 seconds. For one example entity, new changes [arrive within a 3 s P50 and a 10 s P99](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371), the median and the 99th percentile. The post gives no measurement period for either figure, and no percentile across all 245 types.

Behind the figures sits a capacity model, [`C ≈ N / (L̄ + S̄eff)`](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371). `C` is a pipeline's capacity in events a second. `N` is processor concurrency. `L̄` is the average API time in seconds. `S̄eff` is the extra time a slot stays occupied while a batch flushes and the sink completes. Netflix's reading: "a slow sink can limit throughput as much as a slow API".

Netflix measured one entity against the model over 24 hours. Load [peaked at 22.8 events a second](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371), against a maximum capacity of 24.5 and a safe level of 19.6, which is 80% of the maximum. That peak is 93% of capacity, by our arithmetic. Note the unit: the same caption says one event "expands to N graph elements (vertices and edges)", so events a second and the 8k element upserts count different things.

The post publishes no latency for graph queries, no cost and no count of the gaps its check found.

## What a replay-safe mirror lets you build

Today the graph [joins 245 entity types into one shape](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371), and many services and agents read it at once. In Netflix's words, "a question's cost no longer grows with the number of services, or teams, it crosses". Netflix says a second post will cover a query layer for natural-language questions.

The design travels to any team that mirrors data it does not own. It rests on four choices. Make the event a key, so a replay is a re-read. Derive every id from that key, so a repeat lands on the same element. Give each writer its own fields, so order stops mattering. Keep a second store fed by the same records, so you can measure drift against it.

Then measure your own boundary. Time how long a processor slot stays busy, API and sink together. Hold peak load against 80% of the capacity that gives you. Track lag at P50 and P99 per entity type, and size backfills against the single writer.

Once you know which faults the upserts absorb and which they pass along, each team can add an entity type without asking the others.

## Sources

- [Building a Real-Time Ads Entity Graph](https://netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371), Gerard Taylor, George Pesmazoglou, Alejandro Quesada and Nathaniel Navarro, Netflix TechBlog, 21 December 2026
- [Making efficient upserts with Gremlin `mergeV()` and `mergeE()` steps](https://docs.aws.amazon.com/neptune/latest/userguide/gremlin-efficient-upserts.html), Amazon Neptune User Guide
- [Amazon Neptune DB Clusters and Instances](https://docs.aws.amazon.com/neptune/latest/userguide/feature-overview-db-clusters.html), Amazon Neptune User Guide
- [Exception Handling and Retries](https://docs.aws.amazon.com/neptune/latest/userguide/transactions-exceptions.html), Amazon Neptune User Guide
- [Apache TinkerPop reference documentation: MergeEdge Step](https://tinkerpop.apache.org/docs/current/reference/#mergeedge-step), version 3.8.3

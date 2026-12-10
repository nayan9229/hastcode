---
# Skeleton from Lead krvjs43e (Cloudflare blog), picked 2026-12-10.
# Drafted per docs/editorial/case-study-writing-guide.md; the Author's check
# list goes in the review queue. published and reviewed are the pick time in India (make daily may move them to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "Artifacts: how Cloudflare stores 40 million Git repos in SQLite"
description: "How Cloudflare Artifacts streams each Git push into one repo's SQLite, hidden until verified, and what a single-writer object per repo costs."
kind: case-study
vertical: databases-storage
tags: ["git", "sqlite", "durable-objects", "streaming", "cloudflare"]
published: "2026-12-09T22:05:00+05:30"
verified: 2026-12-10
reviewed: "2026-12-10T23:17:14+05:30"
author: noor-halvorsen
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: system-name.png
# hero_alt: "What the image shows"
related: [cloudflare-d1, github-agent-scale-git]
---

One `git push` to a Cloudflare Artifacts repo is parsed a chunk at a time inside a server with a [128 MB memory limit](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/). It lands in SQLite as hidden rows, made visible only after every object verifies. Artifacts does this for [more than 40 million repositories, with over 500,000 new ones a day](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/). This piece follows that one push down from the packfile to SQLite rows, then back up as a file read, and counts what each stop costs.

## TL;DR

- Artifacts is Cloudflare's [versioned storage behind a Git-compatible interface](https://developers.cloudflare.com/artifacts/); each repository is [one Durable Object with its own embedded SQLite database](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/).
- Cloudflare built it this way because a container or warm replica per repo was, in its words, ["too slow and too expensive"](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/). Most of its tens of millions of repos are [small and short-lived](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/).
- A push arrives as a packfile. The engine streams it into SQLite in small batches as hidden rows, verifies it, then flips the rows visible. One thread per repo orders the writes, so no lock service is needed.
- The price is one thread and 128 MB of memory per repo. The surprise: the memory limit was met by streaming, not by the language, so Cloudflare [swapped its Zig engine for TypeScript](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/) behind a flag, with no data migration.

## One push, from packfile to visible rows

The diagram is ours, redrawn from the text of [Cloudflare's post](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/), which has no architecture figure of its own. Down is toward storage. The push enters at the top, reaches the one Durable Object that owns the repo, and becomes rows in that object's SQLite database. The read path comes back up on the right.

```mermaid
%% title: One git push into a Cloudflare Artifacts repo, and one readFile back (redrawn from Cloudflare's description)
flowchart TD
  Client["Agent or app: git push, or readFile through the API"]
  Client -->|"packfile stream"| DO["The repo's Durable Object: one thread, one write at a time, 128 MB memory"]
  DO -->|"one chunk at a time"| Engine["gitty-js: decompress to find object boundaries, verify hashes, index commits and trees"]
  Engine -->|"small batches of rows"| Hidden[("SQLite rows marked hidden, tagged with the push's staging ID")]
  Hidden -->|"everything arrived and verified"| Visible[("Same rows marked visible, in batches; no data copied")]
  Visible --> Tables[("Raw compressed Git objects beside SQL tables for commits, trees and history")]
  Tables -->|"commit, tree, file: local reads, about 42 ms p50"| Client
```

Steps 1 to 4 below walk the write path down. Then the read goes back up, and the engine swap shows how Cloudflare replaced the parser in the middle box while the rows stayed put.

## Why a container per repo did not fit the workload

Artifacts serves a different shape of Git than a large code host. Cloudflare contrasts providers [scaling one large monorepo](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/) for many agents and CI runners with its customers, who create a new repo for each project, agent session or task.

The numbers describe many small repos created quickly:

- More than 40 million repositories, [roughly 5x growth over the last 90 days](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/).
- Over 500,000 new repos a day, and a peak of [up to 750,000 in a single day](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/).
- A [median repo size of about 120 KB](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/).
- [More than 60,000 forks a day](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/), often from the same starter template.
- About [1.5 billion operations per month](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/).

As our arithmetic from those figures: 500,000 repos a day averages about 5.8 new repos every second. Cloudflare's list of priorities follows: [near-instant creation, strict isolation between repos, zero overhead when idle](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/), and programmatic reads without a sandbox.

## Why one Durable Object per repo, and no lock service

Cloudflare names two designs it turned down. A dedicated container per repo, or warm replicas on shared fileservers, is ["too slow and too expensive when you are heading toward tens of millions, or eventually billions, of repos"](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/). We infer the expense is capacity kept running for repos that mostly sit idle.

It chose [Durable Objects](https://developers.cloudflare.com/durable-objects/), a kind of Worker that [combines compute with storage](https://developers.cloudflare.com/durable-objects/). Cloudflare describes them as ["lightweight, single-threaded servers with their own private embedded SQLite database"](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/), addressed by name. The deciding property is cost at rest: they ["cost nothing (but storage) when inactive"](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/). A median repo of 120 KB that nobody touches costs its 120 KB of storage and nothing else.

The same choice removes a third component. Because each Durable Object handles writes one at a time, Cloudflare says it does [not need a separate lock service](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/). Compare GitHub's Spokes, which is [narrowing the scope of its write quorum](https://github.blog/engineering/architecture-optimization/the-bridge-to-agent-scale-git-infrastructure/#no-repository-left-behind) from the whole repository to individual references ([our Case Study](/infrastructure-cloud/github-agent-scale-git/)). Artifacts avoids the lock by giving each repo its own thread. That holds only while one thread is enough for one repo.

Cloudflare's [D1](/databases-storage/cloudflare-d1/) uses the same building block: it is [built on SQLite-backed Durable Objects](https://blog.cloudflare.com/d1-read-replication-beta/#under-the-hood-how-d1-read-replication-is-implemented), exactly one per database when it is not replicated.

## Step 1: the repo's Durable Object takes one write at a time

The push reaches the Durable Object that owns the repo. Each Durable Object [handles writes one at a time on a single thread](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/), so every push finishes before the next one starts.

That order decides races. When two agents update the same branch at once, ["one succeeds and the other is cleanly rejected"](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/). Git's push protocol already carries what is needed. Each update command names a ref with its [old ID and new ID](https://git-scm.com/docs/gitprotocol-pack#_reference_update_request_and_packfile_transfer), and the server checks that the ref has not changed while the request was processed. The server answers each ref with [`ok` or `ng` and an error](https://git-scm.com/docs/gitprotocol-pack#_report_status).

We infer that the losing agent fails that old-ID check, because the winner's push has already moved the branch. The post does not say which message the loser receives.

Isolation is the other half. Each repo has its own compute and its own SQLite, so [a heavy push to one repo does not slow another](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/). A namespace pinned to the EU or the U.S. keeps [every repo in it inside that jurisdiction](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/).

## Step 2: the packfile streams in a chunk at a time

A push arrives as a [packfile](https://git-scm.com/docs/gitformat-pack#_pack_pack_files_have_the_following_format): Git's single-file bundle of compressed objects. Its layout, from Git's format specification:

| Offset | Size | Field | What it is for |
|---|---|---|---|
| 0 | 4 bytes | Signature `PACK` | Marks the stream as a pack |
| 4 | 4 bytes | Version, network byte order | Git accepts 2 or 3 and generates 2 |
| 8 | 4 bytes | Number of objects, network byte order | How many entries follow |
| 12 | n bytes per entry | 3-bit type and a variable-length size | Commit (1), tree (2), blob (3), tag (4), or a delta (6, 7) |
| after each header | variable | Compressed object or delta data | The object itself |
| end | one hash | Pack checksum | A checksum of everything above |

The object types are listed in [the specification's type table](https://git-scm.com/docs/gitformat-pack#_object_types). The pack checksum is computed with [SHA-1 in a SHA-1 repository and SHA-256 in a SHA-256 one](https://git-scm.com/docs/gitformat-pack#_checksums_and_object_ids).

Artifacts' engine, gitty-js, reads this stream as it arrives. Data comes in over standard Web Streams and is [decompressed a chunk at a time](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/) to find object boundaries, verify hashes, and index commits and trees. It saves base objects using ["the exact compressed bytes the client sent"](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/), so they are not compressed again.

The memory bound follows. Once a push flows straight into SQLite, ["the memory a repo needs depends on the size of a single object"](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/), not on the push or the repo.

## Step 3: rows land hidden, in small batches

The engine saves objects to SQLite [in small batches](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/) as they arrive. The post gives no batch size. The engine writes every row in those batches as hidden. Cloudflare says incoming rows ["are marked as hidden while the push is still in progress"](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/), so a reader never sees half a push.

What marks them is a staging ID. The `AsyncLocalStorage` API [tracks each push's temporary staging ID](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/) across async steps, to keep its rows hidden until the push completes. We infer that each row carries that ID or a visibility flag in a column. The post does not publish the schema.

Here is what this is not. It is not one long SQLite transaction holding the whole push. We infer the hidden flag exists so that each small batch can commit on its own, keeping memory bounded, while readers still see the push as all or nothing.

Between chunks, gitty-js [yields to the event loop](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/), so reads can run in the middle of a large push. The single thread serialises writes, not every request.

## Step 4: verify, then flip the rows visible

When the last object has arrived, the engine checks the whole push. Once Cloudflare verifies ["that nothing is corrupted or missing"](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/), it marks the rows visible in batches, ["without ever copying the file data again"](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/).

This is the durability point, and it comes in two parts. We infer the Git objects were durable as each batch committed. The push becomes visible only at the flip.

Underneath, Durable Object SQLite gives [durable writes as soon as they finish](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/). Cloudflare's 2024 post explains the mechanism. An [output gate](https://blog.cloudflare.com/sqlite-in-durable-objects/) holds a Durable Object's response until its writes are confirmed. The Storage Relay Service forwards each change log [to five follower machines](https://blog.cloudflare.com/sqlite-in-durable-objects/#under-the-hood-storage-relay-service) and confirms the write once three of them have it. We infer that the push's final reply waits on that gate. The assumption beneath it: three followers holding the log is a durable write.

The running tally for one push, from the Sources:

- **Bytes read:** the packfile once, a chunk at a time.
- **Compression:** none for base objects; their client bytes are stored as sent.
- **Data rows:** written once, hidden.
- **Visibility:** one flip per batch, with zero copies of file data.
- **Memory:** bounded by the largest single Git object, inside 128 MB.
- **Locks:** none outside the Durable Object's own thread.

## The read back up: SQL tables answer in about 42 ms

Storage keeps two forms of each repo. Inside SQLite, Cloudflare stores ["the raw compressed Git objects right alongside structured SQL tables for commits,"](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/) directory trees and commit history. Git clients clone and push against the raw objects. The API reads the tables.

Reading a file walks a chain of lookups, [from a commit to a directory tree to the file](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/). SQLite sits in the same process, so each lookup is a local read, backed by an in-memory cache, not a network round trip. Cloudflare's 2024 post adds that queries [return synchronously](https://blog.cloudflare.com/sqlite-in-durable-objects/), with storage in the same thread as the application.

The result: `readFile` and `readTree` [return in around 42 ms at p50](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/) (the median) without unpacking Git blobs on every request. These reads have grown [over 200x since early September](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/), to more than 30 million a day. That is about 350 reads a second averaged over a day, our arithmetic. More accounts now use them than `git pull`.

A clone reads the other form. The list of objects to send is [written to SQLite instead of held in memory](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/). Stored objects go out byte for byte, and data is produced only as fast as the client reads it. Both directions keep memory bounded by one Git object.

## The engine swap: Zig to TypeScript behind a flag

The first engine, gitty, was written in Zig and compiled to a [WebAssembly binary of about 100 KB](https://blog.cloudflare.com/artifacts-git-for-agents-beta/). Cloudflare chose Zig because [Durable Objects have a 128 MB memory limit](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/), and it wanted manual memory management to parse packfiles and resolve deltas inside it. Gitty carried Artifacts through [its first tens of millions of repositories](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/).

Two lessons led to the rewrite. Staying inside 128 MB depended [not on the language but on end-to-end streaming](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/) through push and fetch. And one language would let one team and one toolset cover the API, the Git protocol and storage.

The swap worked because the bytes stayed where they were. Gitty-js shares [the same core object and ref tables](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/) as the Zig engine, with only additive schema changes. Cloudflare ran both engines ["behind a feature flag checked on every Git operation"](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/), and moved tens of millions of repos to gitty-js without a data migration.

We infer that a per-operation flag let Cloudflare move any repo back to Zig on its next push, since both engines read the same rows. The post does not describe a rollback.

## What it costs: one thread, one memory budget, two forms of data

**One thread per repo.** Ordering without locks means a repo's writes are serial. Cloudflare's 2024 post says plainly that a single Durable Object is [limited in throughput since it runs on a single thread](https://blog.cloudflare.com/sqlite-in-durable-objects/) of one machine. The limits page gives a soft limit of [1,000 requests per second per Durable Object](https://developers.cloudflare.com/durable-objects/platform/limits/). For a 120 KB repo per agent task, that ceiling is far away. For a monorepo with hundreds of writers, we infer it would be the first wall.

**One memory budget.** Streaming bounds memory by the largest single Git object. In April, Cloudflare wrote that [large Git objects are chunked and stored across multiple rows](https://blog.cloudflare.com/artifacts-git-for-agents-beta/), against a 2 MB row limit then. The limits page now gives [8 MB per string, BLOB or row](https://developers.cloudflare.com/durable-objects/platform/limits/). The new post does not say whether chunking remains.

**Bounded storage per repo.** A SQLite-backed Durable Object holds [10 GB on Workers Paid](https://developers.cloudflare.com/durable-objects/platform/limits/); past that, writes fail with `SQLITE_FULL`. The free tier caps [32 MB per repo](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/).

**Two forms of the same history.** Each repo keeps raw objects and SQL tables for commits, trees and history. We infer that some commit and tree data is stored twice, trading storage bytes for reads that skip decompression. The post gives no overhead figure.

## The evidence, and what the post leaves out

Cloudflare's evidence is scale and one latency figure. It reports more than 40 million repos, over 500,000 created a day, and 1.5 billion operations a month. Direct reads take around 42 ms at p50. The engine swap itself is evidence for the layout: two engines read the same tables, across [tens of millions of repositories](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/), with no migration.

The gaps are specific. The post publishes no p99 for reads and no latency for push or clone. It gives no batch size and no peak memory per push, and it does not say where the 42 ms is measured. It does not publish the table schema. It does not say what happens to hidden rows when a push is abandoned halfway. It gives no figure for rejected concurrent pushes, and no comparison of the Zig and TypeScript engines in memory or time.

## What one Durable Object per repo makes cheap

The layout makes three operations cheap. Creating a repo costs one named Durable Object, which costs nothing but storage while idle. A file read costs a chain of local SQLite lookups, around 42 ms at p50. A concurrent push costs a rejection, not a lock service.

That is what lets customers create [a repository per project, user, session, or task](https://developers.cloudflare.com/artifacts/). Artifacts is now generally available, [including on the Workers free tier](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/). A new shallow fork API copies [one commit's tree into an empty repo](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/) as a single commit. A new user can then start from a starter template without its commit history.

For your own systems, the reusable part is the hidden-then-visible write. If a large upload must stream in small committed batches, tag its rows with an upload ID and flip them visible after verification. Memory then stays bounded by one item, and readers see all or nothing. Before you choose one Durable Object per tenant, measure your busiest tenant's writes per second against a single thread.

## Sources

- [What we learned from scaling Git to 40 million repos in 3 months](https://blog.cloudflare.com/scaling-artifacts-to-40-million-repos/), Dina Kozlov, Zebulon Piasecki and Dhruvil Moradiya, Cloudflare blog, 10 December 2026
- [Artifacts: versioned storage that speaks Git](https://blog.cloudflare.com/artifacts-git-for-agents-beta/), Cloudflare blog, 16 April 2026
- [Zero-latency SQLite storage in every Durable Object](https://blog.cloudflare.com/sqlite-in-durable-objects/), Cloudflare blog, 26 September 2024
- [Sequential consistency without borders: How D1 implements global read replication](https://blog.cloudflare.com/d1-read-replication-beta/), Cloudflare blog, 10 April 2025
- [The bridge to agent-scale Git infrastructure](https://github.blog/engineering/architecture-optimization/the-bridge-to-agent-scale-git-infrastructure/), GitHub blog, 21 October 2026
- [Cloudflare Artifacts documentation](https://developers.cloudflare.com/artifacts/)
- [Durable Objects documentation](https://developers.cloudflare.com/durable-objects/)
- [Durable Objects: Limits](https://developers.cloudflare.com/durable-objects/platform/limits/)
- [Git documentation: gitformat-pack](https://git-scm.com/docs/gitformat-pack)
- [Git documentation: gitprotocol-pack](https://git-scm.com/docs/gitprotocol-pack)

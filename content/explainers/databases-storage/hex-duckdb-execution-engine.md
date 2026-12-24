---
# Skeleton from Lead bsbwdplm (DuckDB blog), picked 2026-12-24.
# Follow docs/editorial/case-study-writing-guide.md; the Author's check list
# is in the review queue. published and reviewed are the pick time in India (make daily may move them to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "Hex's DuckDB execution engine: a Rust Hub and in-process workers"
description: "Hex 4.0 runs each project step on DuckDB, warehouse or Python workers behind a Rust Hub, embedding DuckDB instead of running a database service."
kind: case-study
vertical: databases-storage
tags: ["duckdb", "apache-arrow", "query-engines", "rust", "hex"]
published: "2026-12-24T18:43:37+05:30"
verified: 2026-12-24
reviewed: "2026-12-24T21:48:50+05:30"
author: noor-halvorsen
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: system-name.png
# hero_alt: "What the image shows"
related: [apache-iceberg-table-format, ducklake-lakehouse-format]
---

One run of Hex's Agent Usage Metrics project took [180 s before Hex 4.0 and 12 s after](https://duckdb.org/2026/12/23/hex-agent-infrastructure.html#performance-in-practice). The new execution engine is a multithreaded Rust Hub that [routes requests to independent Python, DuckDB and warehouse workers](https://duckdb.org/2026/12/23/hex-agent-infrastructure.html#removing-python-from-the-mandatory-data-path) and caches intermediate results as Arrow. DuckDB runs embedded in its workers, not as a database service. This piece follows one project run from the Hub to each worker and back, and names what that design costs.

## TL;DR

- Hex 4.0's execution engine runs a project's steps through [a central Hub written in Rust](https://duckdb.org/2026/12/23/hex-agent-infrastructure.html#removing-python-from-the-mandatory-data-path); each DuckDB worker is a Rust binary that embeds DuckDB and returns results as Arrow.
- Hex rebuilt it because every cell's result used to become a pandas DataFrame in Python memory, and in some projects [loading data and building DataFrames took more than 90% of runtime](https://duckdb.org/2026/12/23/hex-agent-infrastructure.html#stage-three-rebuilding-for-an-agent-native-product).
- The Hub sends independent branches to warehouse, DuckDB and Python workers in parallel, keeps intermediate results as Arrow, [reruns only the steps a changed input affects](https://duckdb.org/2026/12/23/hex-agent-infrastructure.html#removing-python-from-the-mandatory-data-path), and starts no Python process for an app made only of SQL cells.
- Hex reports [4 to 15 times shorter runtimes](https://duckdb.org/2026/12/23/hex-agent-infrastructure.html#performance-in-practice) on four critical apps. The price is an engine Hex must schedule, cache and size itself; the post publishes no cache, memory or failure figures.

## One project run: the Hub fans steps out to three kinds of worker

The diagram is ours, redrawn from the text of [the DuckDB blog post](https://duckdb.org/2026/12/23/hex-agent-infrastructure.html) and [Hex's 4.0 announcement](https://hex.tech/blog/introducing-hex-4-0/). The DuckDB post has no figure of the engine; Hex's figures of its earlier design are in [its 2024 engine post](https://hex.tech/blog/lazy-dataframes/).

```mermaid
%% title: One Hex 4.0 project run, from the Rust Hub to each worker and back (redrawn from DuckDB's and Hex's descriptions)
flowchart TD
  Input["A run or a changed input, from a person, an app viewer or an agent"]
  Hub["Hub: Rust, multithreaded, follows the project's explicit dependencies"]
  WH["Warehouse worker: the step's SQL runs in the customer's warehouse"]
  DW["DuckDB worker: Rust binary with DuckDB embedded"]
  PY["Python worker: a Python process, started only for user Python code"]
  Cache[("Hub cache: intermediate results as Arrow")]
  Out["Charts, tables and KPIs, each shown when its step finishes"]
  Input --> Hub
  Hub -->|"warehouse SQL step"| WH
  Hub -->|"DuckDB SQL, filter, export"| DW
  Hub -.->|"only if the step is Python"| PY
  WH -->|"result"| Cache
  DW -->|"result as Arrow"| Cache
  PY -.->|"result"| Cache
  Cache -->|"inputs to downstream steps"| Hub
  Cache --> Out
```

A run enters at the top. The Hub decides which steps can start, and sends each to one worker. Results land in the cache, which feeds the next steps and the page. The dashed path is the one an app made only of SQL never takes. The sections below walk the Hub, then the DuckDB worker, then the Python worker, then a rerun after a filter changes.

## Every cell result used to become a pandas DataFrame

The old engine spent most of some projects' runtime loading data because every cell's output became a pandas DataFrame in the Python kernel's memory. In the original design, [pandas DataFrames were the common interchange format between cells](https://duckdb.org/2026/12/23/hex-agent-infrastructure.html#stage-three-rebuilding-for-an-agent-native-product). "SQL queries, charts, pivots, maps, and spreadsheets all materialized results in the Python kernel's memory," the DuckDB post says, "even when the project never used those results in Python."

Hex's own 2024 post gives the mechanism. For every cell, the relevant data was [streamed into the kernel and turned into a DataFrame](https://hex.tech/blog/lazy-dataframes/). Once custom cell types were common, some projects spent "upwards of 90% of the total project runtime" on that streaming and construction.

We infer the shape of the cost. It grew with the number of cells and the size of each result, not with how much Python a project ran. A dashboard of ten SQL cells and no Python paid for ten DataFrames.

Hex had fixed part of this in 2024. Non-Python cells began returning a [stub called a LazyDF](https://hex.tech/blog/lazy-dataframes/), holding no data at first. Results went as Arrow tables to an S3 cache that Hex calls its table store, queried by DuckDB. The stub still lived in the kernel, though, so a Python process stayed on every run's path. That 2024 change reported [5 to 10 times shorter execution times](https://hex.tech/blog/lazy-dataframes/) for certain project types. Hex 4.0 removes the kernel from the path.

## Embedding DuckDB instead of running a database service

Hex embeds DuckDB inside its own worker binaries; it does not run DuckDB as a separate database service. The post says the team [could embed DuckDB directly](https://duckdb.org/2026/12/23/hex-agent-infrastructure.html#removing-python-from-the-mandatory-data-path) rather than run it as a separate database service, and gives the reason as expertise. "We're not a database company. We don't want to be a database company," [says Caitlin Colgrove](https://duckdb.org/2026/12/23/hex-agent-infrastructure.html#an-execution-engine-without-building-a-database), Hex's co-founder and CTO.

The choice has a history. In 2021 Hex [considered several approaches, including working directly in pandas](https://duckdb.org/2026/12/23/hex-agent-infrastructure.html#stage-one-bridging-sql-and-python). It chose DuckDB because DuckDB could query a pandas DataFrame as if it were a table. That became the DataFrame SQL feature, and with it a directed acyclic graph (DAG) of connected steps. Colgrove says the team had it running "within a couple days".

The post names no database service that Hex evaluated for 4.0, and no benchmark against one. We infer the deciding argument from what an embedded engine removes. No network hop sits between a worker and its query engine. No separate cluster needs capacity planning, upgrades or failover. The engine's lifetime is the worker's lifetime.

A third option is the customer's warehouse itself. In 2024 Hex named [pushing operations down into customer warehouses](https://hex.tech/blog/lazy-dataframes/) as a direction. In 4.0, [warehouse workers](https://duckdb.org/2026/12/23/hex-agent-infrastructure.html#removing-python-from-the-mandatory-data-path) sit beside DuckDB workers; we infer a step can run where its data already is. Atlan made a similar call, [running DuckDB inside each job instead of a cluster](/briefs/atlan-spark-to-duckdb-migration/).

## The Rust Hub routes each step and runs branches in parallel

The Hub is the engine's scheduler: a multithreaded Rust program that sends each step to a worker, runs independent branches at once, and keeps their results. The DuckDB post's wording: "Written in Rust and heavily multithreaded, the Hub runs independent branches of an app in parallel [and caches intermediate results as Arrow](https://duckdb.org/2026/12/23/hex-agent-infrastructure.html#removing-python-from-the-mandatory-data-path)."

It can tell which branches are independent because Hex 4.0 [treats projects as code with explicit dependencies](https://duckdb.org/2026/12/23/hex-agent-infrastructure.html#stage-three-rebuilding-for-an-agent-native-product). Hex's announcement says each project's logic is now backed by code files that specify [every dependency, the full DAG](https://hex.tech/blog/introducing-hex-4-0/). Two queries that do not depend on each other "run at the same time instead of waiting in line".

The post names three worker types: [Python, DuckDB and warehouse](https://duckdb.org/2026/12/23/hex-agent-infrastructure.html#removing-python-from-the-mandatory-data-path). The post does not say how a warehouse worker talks to a warehouse. We infer that it sends the step's SQL to the customer's warehouse and brings the result back to the Hub, as the diagram draws it.

Results reach the page as they finish. Each chart, table or KPI [appears when its own step completes](https://hex.tech/blog/introducing-hex-4-0/), not when the whole app does. We infer this is where parallel branches pay off most on a dashboard: a chart on a 2-second branch no longer waits for a 30-second one (our numbers, not Hex's).

The post does not say how many threads the Hub runs, how many workers a project gets, or what happens when a worker fails.

## The DuckDB worker: DuckDB in-process, Arrow out

A DuckDB worker runs DuckDB inside its own process and hands results back as Arrow. The post: each DuckDB worker is [a Rust binary that embeds DuckDB, communicates with the Hub, and returns results as Arrow](https://duckdb.org/2026/12/23/hex-agent-infrastructure.html#removing-python-from-the-mandatory-data-path). Apache Arrow is a [columnar in-memory format](https://arrow.apache.org/docs/format/Columnar.html): each column's values sit together in contiguous buffers.

DuckDB's own blog answers the zero-copy question for one hop. Its 2021 post describes [zero-copy streaming of data between DuckDB and Arrow and vice versa](https://duckdb.org/2021/12/03/duck-arrow.html#streaming-data-fromto-arrow), in batches. We infer that inside the worker, then, a result can become Arrow without being rewritten value by value.

The next hop is open. The worker is a separate binary that communicates with the Hub. We infer that its Arrow result crosses a process boundary, which usually means writing the bytes once more. Hex does not say how, or whether shared memory avoids it.

This worker does much of Hex's interactive work. DuckDB [powers much of that work, including filtering, app interactivity and CSV exports](https://duckdb.org/2026/12/23/hex-agent-infrastructure.html#an-execution-engine-without-building-a-database). Hex's table store [serves about 800 million queries a month](https://duckdb.org/2026/12/23/hex-agent-infrastructure.html#an-execution-engine-without-building-a-database). The post does not say what share of those queries DuckDB runs, nor whether the 4.0 Hub cache is the same store as the 2024 S3 table store.

## Python starts only when a step is user Python code

An app made entirely of warehouse SQL and DuckDB SQL cells [doesn't need to start a Python process](https://duckdb.org/2026/12/23/hex-agent-infrastructure.html#removing-python-from-the-mandatory-data-path). The post's rule is that Python is involved only when a project runs user Python code.

This is the change from 2024. Then, a LazyDF stub [lived in the kernel](https://hex.tech/blog/lazy-dataframes/) even when data did not. Now the kernel is one worker among three, and the Hub can leave it off a run.

A Python step still costs what Python costs. In 2024 referencing a LazyDF in a Python cell [converted it into a real pandas DataFrame](https://hex.tech/blog/lazy-dataframes/), and Hex warned that some Python cells might look slower than they should. The 4.0 posts do not say how a Python worker receives its input. We infer it still has to build a DataFrame from the Arrow result before user code can touch it.

## A changed input reruns only the steps that depend on it

When an input changes, the engine [reruns only the steps affected by an updated input](https://duckdb.org/2026/12/23/hex-agent-infrastructure.html#removing-python-from-the-mandatory-data-path). Hex's announcement puts it as a filter: "Change a filter and Hex reruns that step and whatever depends on it. [Everything else stays cached.](https://hex.tech/blog/introducing-hex-4-0/)"

Follow one filter change through a small project. The project is ours, not Hex's. A warehouse step loads `orders`. Two DuckDB steps read it: `revenue_by_day` feeds a line chart, and `top_customers` applies a region filter and feeds a table.

1. A viewer changes the region from `EU` to `US`.
2. The engine finds the steps downstream of the filter: `top_customers` and its table.
3. `orders` and `revenue_by_day` stay in the cache. The warehouse is not queried again.
4. One DuckDB worker reruns `top_customers` against the cached `orders` result.
5. The new table appears when that step finishes.

The tally for this change, in our example: one step rerun, zero warehouse queries, zero Python processes started. Under the 3.0 architecture, Hex says, one 4.0 project's live filter changes on hover and click [would have taken minutes](https://hex.tech/blog/introducing-hex-4-0/).

The same rule serves agents. An agent can build an analysis across dependent steps [without rerunning the whole project after every change](https://duckdb.org/2026/12/23/hex-agent-infrastructure.html#removing-python-from-the-mandatory-data-path).

## What embedding an engine costs

Hex now owns an execution engine instead of running a database service. We infer that this removes a cluster to operate and moves its work into Hex's own code.

**Scheduling and caching are Hex's code.** The Hub decides what reruns and what stays cached. The posts do not say how long results stay cached, how much memory the cache may use, or how a stale entry is found. Those are the questions a database service would have answered for Hex.

**Each worker carries its own engine.** We infer that a DuckDB worker's memory must fit the largest intermediate result it is asked to process, since no shared cluster absorbs a spike. The post gives no worker sizes or memory limits.

**Python-heavy projects gain less.** Hex said in 2024 that projects with many Python references [would see less dramatic improvements](https://hex.tech/blog/lazy-dataframes/). We infer the same holds in 4.0, since the Python worker is the part of the engine the rebuild did not remove.

**Not every next step is smooth.** On lakehouse data read with Iceberg and DuckDB, the post says [earlier experiments encountered rough edges](https://duckdb.org/2026/12/23/hex-agent-infrastructure.html#where-hex-goes-next).

## Four apps ran 4 to 15 times faster; the setup is unpublished

Hex reports [4 to 15 times speedups across a wide range of critical apps](https://duckdb.org/2026/12/23/hex-agent-infrastructure.html#performance-in-practice), measured internally. These are the post's four test projects:

| Test project | Runtime before (s) | Runtime after (s) | Speedup |
|---|---|---|---|
| EPD KPIs | 144 | 35 | 4× |
| PLG Metrics | 180 | 16 | 11× |
| Agent Usage Metrics | 180 | 12 | 15× |
| CFO Dashboard | 30 | 6 | 5× |

Source: [DuckDB blog, "Performance in Practice"](https://duckdb.org/2026/12/23/hex-agent-infrastructure.html#performance-in-practice), 23 December 2026. Before is the earlier engine, after is Hex 4.0.

The largest saving in seconds is Agent Usage Metrics: 168 s per run, our arithmetic from the post's figures. The smallest ratio, 4×, still cut 109 s.

The gaps matter more than the ratios. The post does not say what "runtime" covers: a full app run, a dashboard load, or warehouse time included. Hex's own 4.0 chart of dashboard load times says [4 to 12 times faster on each dashboard](https://hex.tech/blog/introducing-hex-4-0/), while the DuckDB post's table runs to 15×. Neither gives data sizes, hardware, run counts or variance. Neither splits a saving between parallel branches, caching and the missing Python process.

## What an in-process engine makes cheap

The design makes one operation cheap in processes and round trips: rerunning a few SQL steps over results already held as Arrow, with zero Python processes started and zero warehouse queries. That is the operation a dashboard filter, an app viewer and an agent all repeat. Agents already reach Hex through the [Model Context Protocol (MCP)](https://duckdb.org/2026/12/23/hex-agent-infrastructure.html#stage-two-a-foundation-for-agents), with DuckDB handling the queries behind the scenes.

The next steps the post sketches extend the same engine. One is a lighter, [Iceberg-based option alongside existing warehouses](https://duckdb.org/2026/12/23/hex-agent-infrastructure.html#where-hex-goes-next); [open table formats](/databases-storage/apache-iceberg-table-format/) let DuckDB read tables straight from files. Another is possibly running more work in the browser through DuckDB's WebAssembly build.

For a team building its own analytics product, the lesson is about where the data waits between steps. Measure the share of runtime spent converting results into your application's in-memory format. Hex found more than 90% in some projects. If yours is large, an embedded engine and a columnar interchange format can remove that conversion. The cost is a scheduler, a cache and worker sizing that you write and operate yourself.

## Sources

- [From SQL Bridge to Agent Infrastructure: DuckDB at Hex](https://duckdb.org/2026/12/23/hex-agent-infrastructure.html), Caitlin Colgrove, Sam Harkness, Geertjan Wielenga and Tim Cox, DuckDB blog, 23 December 2026
- [Introducing Hex 4.0](https://hex.tech/blog/introducing-hex-4-0/), Olivia Koshy, Hex blog, 27 October 2026
- [Lazier and faster: under the hood of our new compute engine](https://hex.tech/blog/lazy-dataframes/), Dylan Scott, Hex blog, 26 September 2024
- [DuckDB Quacks Arrow: A Zero-Copy Data Integration between Apache Arrow and DuckDB](https://duckdb.org/2021/12/03/duck-arrow.html), Pedro Holanda and Jonathan Keane, DuckDB blog, 3 December 2021
- [Arrow Columnar Format](https://arrow.apache.org/docs/format/Columnar.html), Apache Arrow documentation

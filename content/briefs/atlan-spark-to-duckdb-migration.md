---
# From Lead nme2ep7f (DuckDB blog), picked 2026-12-03.
# published is the pick time in India (make daily may move it to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "Atlan's DuckDB move: the table lives in files, not a server"
description: "Atlan replaced Spark and StarRocks with DuckDB on S3. Open table formats let the engine run inside each job, so it can be swapped."
tags: [duckdb, open-table-formats, object-storage, atlan]
published: "2026-12-03T17:36:52+05:30"
verified: 2026-12-03
author: mira-vance
source_url: "https://duckdb.org/2026/12/01/atlan-metadata-platform-duckdb.html"
explainers: [apache-iceberg-table-format]
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: event-name.png
# hero_alt: "What the image shows"
# Optional: related Explainer slugs and extra sources (title + url).
# related: [metastable-failures]
# sources: [{title: "The page's title", url: "https://example.com/page"}]
---

## What happened

On 1 December, [a DuckDB blog post co-written by Atlan engineer Mustafa Khan](https://duckdb.org/2026/12/01/atlan-metadata-platform-duckdb.html) described Atlan's move off Spark and StarRocks. Until 2024, its metadata pipelines [ran on Apache Spark with Delta Lake](https://duckdb.org/2026/12/01/atlan-metadata-platform-duckdb.html#processing-metadata-on-spark) and regularly failed with out-of-memory errors. Now [DuckDB runs inside each worker's Python process](https://duckdb.org/2026/12/01/atlan-metadata-platform-duckdb.html#how-the-pipelines-run-today), on Kubernetes pods and in Temporal workflows, reading Parquet from S3 and writing results back. In October, Atlan [shut down its StarRocks clusters](https://duckdb.org/2026/12/01/atlan-metadata-platform-duckdb.html#replacing-starrocks-and-clickhouse) for an in-house DuckDB service on ephemeral compute, at [about 40% lower cost](https://duckdb.org/2026/12/01/atlan-metadata-platform-duckdb.html), the post says.

## Why it matters

The lesson is not that DuckDB beats Spark; the post publishes no benchmarks. It is that [the engine stopped being a cluster you keep running](https://duckdb.org/2026/12/01/atlan-metadata-platform-duckdb.html#how-the-pipelines-run-today). We infer why: no server owns the table. In an [open table format](/databases-storage/apache-iceberg-table-format/) such as Iceberg, files on object storage hold the table's state; a catalog keeps only a pointer to the current version.

We infer what the post leaves unsaid: when files hold the table's state, the engine has nothing to keep between jobs. It can start per job, or as [an isolated instance per tenant](https://duckdb.org/2026/12/01/atlan-metadata-platform-duckdb.html#replacing-starrocks-and-clickhouse), then stop. [Other engines can read the same files](https://duckdb.org/2026/12/01/atlan-metadata-platform-duckdb.html#how-the-pipelines-run-today), so you can swap it without moving the data. The price: table upkeep, such as [compacting small files and expiring snapshots](https://iceberg.apache.org/docs/latest/maintenance/), becomes jobs you own.

If your query engine disappeared, would your tables survive? If they live in an open table format on object storage, yes, and a per-job engine is worth pricing against your cluster.

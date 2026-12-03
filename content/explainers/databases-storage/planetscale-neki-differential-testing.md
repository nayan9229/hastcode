---
# Skeleton from Lead zkde6lub (PlanetScale blog), picked 2026-12-03.
# Follows docs/editorial/case-study-writing-guide.md. published and reviewed are the pick time in India (make daily may move them to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "Neki differential tests: how PlanetScale uses Postgres as oracle"
description: "How PlanetScale tests sharded Neki against vanilla Postgres by forcing thousands of plan variants, a sampled search rather than a complete one."
kind: case-study
vertical: databases-storage
tags: ["postgres", "sharding", "testing", "query-planning", "neki"]
published: "2026-12-03T17:36:52+05:30"
verified: 2026-12-03
reviewed: "2026-12-03T18:38:51+05:30"
author: mira-vance
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: system-name.png
# hero_alt: "What the image shows"
# Optional: related Explainer slugs and extra sources (title + url).
# related: [metastable-failures]
---

Neki, PlanetScale's sharded Postgres, is tested with [about 9,800 queries](https://planetscale.com/blog/what-would-postgres-do#plans-from-sharding-differently). In one recent CI run, Andres Taylor wrote on 2 December 2026, those tests [executed 37,000 plan variants](https://planetscale.com/blog/what-would-postgres-do#plans-from-sharding-differently). No one wrote the expected rows for any of them: [vanilla Postgres runs each query too](https://planetscale.com/blog/what-would-postgres-do), and Neki must match it. This is how PlanetScale turns one query into many checks, the plan search at its centre, and what that search cannot promise.

## TL;DR

- Neki's differential tests send [the same query to a vanilla Postgres server and a Neki cluster](https://planetscale.com/blog/what-would-postgres-do) and compare the rows or the error. Postgres supplies the expected result, so nobody writes one by hand.
- One run per query was not enough. Clients connect to Neki [as if to regular Postgres](https://planetscale.com/blog/what-would-postgres-do), a wrong result is the worst outcome, and the one plan the test data picks leaves every other plan untested.
- It works in six steps: a query corpus with Postgres as oracle, two topologies (one bad on purpose), and a planner treated as a pure function. A search fakes its statistics, every plan variant runs through production code, and four protocol modes are compared with Postgres.
- The price: the search [is not guaranteed to find all plan variations](https://planetscale.com/blog/what-would-postgres-do#testing-the-plan-variants), and two planners plus a bad topology multiply the runs. The surprise: a self-join over `random()` went wrong [only in plan variants](https://planetscale.com/blog/what-would-postgres-do#one-bug) the test data never chose.

## From one query to many checks against Postgres

The diagram is ours, redrawn from the text of PlanetScale's post; PlanetScale's own figures are in [the original](https://planetscale.com/blog/what-would-postgres-do). A query enters at the top. Postgres runs it, and its rows or error become the expected result. Neki runs the same query many times, varying one input at a time, and every answer must match.

```mermaid
%% title: How one test query becomes many checks of Neki against Postgres (redrawn from PlanetScale's description)
flowchart TD
  Corpus["Step 1: query corpus: Postgres regression tests, TPC-H, anonymized user queries, fuzzer output"]
  Corpus --> PG["Vanilla Postgres: the expected rows or error"]
  Corpus --> Topo["Step 2: Neki under two topologies: push-down friendly, and sharded by primary key"]
  Topo --> Pure["Step 3: planner as a pure function of statistics, query and topology"]
  Pure --> Search["Step 4: plan search: fake statistics from random points, bisect where the plan flips, deep and fast planners"]
  Search --> Exec["Step 5: each plan variant runs through production code, statistics set by a backdoor"]
  Exec --> Proto["Step 6: four protocol modes, results and wire messages"]
  Proto --> Cmp{"Same as Postgres?"}
  PG --> Cmp
  Cmp -->|"no"| Bug["A bug to fix"]
```

The steps below walk the diagram from top to bottom. We drew the dimensions in a line; the post lists them separately and does not say whether every plan variant also runs in every protocol mode.

## Why one plan per query was not enough

Neki's promise is compatibility. Users connect to it [as if they were connecting to regular Postgres](https://planetscale.com/blog/what-would-postgres-do), and Taylor calls wrong results ["the worst possible outcome"](https://planetscale.com/blog/what-would-postgres-do). Sending each query to both systems once catches part of that. Taylor's verdict on that alone: ["not enough"](https://planetscale.com/blog/what-would-postgres-do).

The reason is the planner. The post's [example query](https://planetscale.com/blog/what-would-postgres-do#the-query) counts shipped orders per warehouse and keeps the top five. It joins `order_tracking`, sharded on `user_id`, with `warehouses`, sharded on `warehouse_id`, on `country_code`. The post's figure puts the two tables in different [shard groups](https://planetscale.com/blog/what-would-postgres-do#the-query), and a shard group is ["the unit of co-location in Neki"](https://planetscale.com/blog/shard-groups-the-unit-of-co-location). The join column is neither table's shard key, so Neki [cannot hand the join to Postgres](https://planetscale.com/blog/what-would-postgres-do#the-query) on the shards. The grouping is not on a shard key either, so the [final grouping happens on the router](https://planetscale.com/blog/what-would-postgres-do#the-query), Neki's [single Postgres wire-protocol endpoint](https://planetscale.com/blog/the-architecture-of-neki#router) in front of the shards.

On the post's [test data](https://planetscale.com/blog/what-would-postgres-do#the-query), 9 rows in `order_tracking` and 4 in `warehouses`, the answer is two rows: Dallas Fulfillment with 2 shipped orders, Frankfurt Central with 1. The planner picks one plan for those row counts. With the deep planner, the same query has [18 different execution plans](https://planetscale.com/blog/what-would-postgres-do#testing-the-plan-variants). A test that runs only one of them leaves 17 unchecked.

## Why Postgres writes the answers, not the test author

The post names few alternatives, and the first two lose to one idea: Postgres already knows the answer.

- **Hand-written expected rows.** Neki's end-to-end tests [do not need assertions spelling out the expected result rows](https://planetscale.com/blog/what-would-postgres-do). A test oracle is whatever tells a test the right answer. As Taylor puts it, matching Postgres means ["you have a great oracle to test against"](https://planetscale.com/blog/what-would-postgres-do). We infer the saving grows with the corpus: 9,800 hand-written answers would each need upkeep whenever the test data changed.
- **One differential run per query.** It tests one plan, one topology and one protocol mode. Taylor adds [three dimensions](https://planetscale.com/blog/what-would-postgres-do): planner statistics, how tables are sharded, and the protocol mode, simple or extended.
- **Varying predicate selectivity.** The plan search takes its idea from [Picasso](https://dsl.cds.iisc.ac.in/projects/PICASSO/) plan diagrams, which [changed predicate selectivity](https://planetscale.com/blog/what-would-postgres-do#testing-the-plan-variants); Neki changes statistics instead. We infer why: statistics are what Neki's planner costs plans with, so changing them moves it between plans without touching the query.

The deciding argument is leverage. Every input dimension multiplies the checks, and none multiplies the expected results, because Postgres computes those.

## Step 1: a corpus of real queries, with Postgres as the oracle

The queries come from four places. PlanetScale imported [most of the Postgres regression test scripts](https://planetscale.com/blog/what-would-postgres-do#one-bug), the [SQL files](https://github.com/postgres/postgres/tree/master/src/test/regress/sql) in Postgres's own source tree. It adds [queries from TPC-H and query logs from users](https://planetscale.com/blog/what-would-postgres-do#beyond-the-one-query). TPC-H is a [decision support benchmark](https://www.tpc.org/tpch/); the user logs are [anonymized queries with no data](https://planetscale.com/blog/what-would-postgres-do#beyond-the-one-query). A fuzzer, a program that generates queries, supplies the rest, and the team [runs its queries against both Postgres and Neki](https://planetscale.com/blog/what-would-postgres-do#beyond-the-one-query).

Many are negative tests: [queries that must fail the way Postgres fails](https://planetscale.com/blog/what-would-postgres-do#plans-from-sharding-differently). The check is the same either way. If Neki does not return the same results or errors as Postgres, in the post's words, ["we have a problem"](https://planetscale.com/blog/what-would-postgres-do).

The comparison [accounts for unordered results and nondeterministic values where needed](https://planetscale.com/blog/what-would-postgres-do#every-way-a-client-can-send-a-query). We infer that clause carries real weight. Without `ORDER BY`, SQL promises no row order, and a router merging rows from several shards can return them in another order than Postgres. A strict row-by-row diff would then fail on correct answers. The post does not say how nondeterministic values are matched.

## Step 2: two topologies, one sharded badly on purpose

A [data topology](https://planetscale.com/blog/what-would-postgres-do#plans-from-sharding-differently), in the post's term, is how the tables are sharded (their shard layout). The main test topology chooses shard keys [to allow as much push-down as possible](https://planetscale.com/blog/what-would-postgres-do#plans-from-sharding-differently): work sent down to Postgres on the shards. In a co-located topology, Neki can send a join intact to each Postgres instance, [which joins its local rows and returns the results](https://planetscale.com/blog/the-lifecycle-of-a-sharded-postgres-query). Otherwise, ["we have to bring the matching rows together in the router"](https://planetscale.com/blog/the-lifecycle-of-a-sharded-postgres-query).

That left a gap. In the good topology, router-side joins [rarely win](https://planetscale.com/blog/what-would-postgres-do#plans-from-sharding-differently), so the router's join code, in Taylor's words, ["spent most of the test run on the bench"](https://planetscale.com/blog/what-would-postgres-do#plans-from-sharding-differently): it was rarely used. The router has real join code to test. It picks [a nested-loop, hash or merge join by estimated cost](https://planetscale.com/blog/the-architecture-of-neki#router).

So a second topology shards eligible tables by primary key: in the post's words, ["we also shard badly on purpose"](https://planetscale.com/blog/what-would-postgres-do#plans-from-sharding-differently). In its example, `orders` is sharded by `order_id`. A join of `orders` and `users` on `user_id` then [cannot be pushed down](https://planetscale.com/blog/what-would-postgres-do#plans-from-sharding-differently), and the router's join variants get tested. Our [sharding schemes Explainer](/distributed-systems/hash-vs-range-vs-directory-sharding/) shows which keys keep a join on one shard.

## Step 3: the planner is a function of statistics, query and topology

Neki's planner chooses plans from statistics. It gathers [row counts and distinct values from each shard](https://planetscale.com/blog/what-would-postgres-do#planning-a-query), and a global stats system combines them. Each operator gets a cost. Sending rows over the wire costs the row count times one constant; loading data into RAM uses a different constant. The planner keeps the cheapest option, and sometimes ordered or grouped alternatives too.

Taylor's key move is a framing. ["The query planner is like a pure function"](https://planetscale.com/blog/what-would-postgres-do#planning-a-query) that takes statistics, query and data topology in, and returns a plan. Fix the query and the topology, change the statistics, and each different plan that comes out is a **plan variant**.

A plan variant is not a different query, and it may not return a different answer. It is the same query, executed another way, and it must produce the same rows as Postgres.

The framing is what makes the search possible. A pure function can be probed: in the post's words, ["we can vary its inputs and see which plans fall out"](https://planetscale.com/blog/what-would-postgres-do#testing-the-plan-variants). We infer the condition this sets for the code. The planner must read nothing else, such as a clock or a cache, or the same inputs would not reproduce a plan.

## Step 4: search the statistics and bisect where the plan flips

The search starts from random points in the space of statistics. When two points give different plans, it [bisects between them](https://planetscale.com/blog/what-would-postgres-do#testing-the-plan-variants) to find where the switch happens. A search budget caps it, because exploration ["can run for a really long time"](https://planetscale.com/blog/what-would-postgres-do#testing-the-plan-variants).

Here is bisection with our own numbers, not PlanetScale's. Suppose a nested loop join wins with 100 rows in `warehouses` and a hash join wins with 100,000. The search tries about 50,000 rows, keeps the half where the plan still changes, and repeats. About 17 halvings pin the switch to a single row count. A third plan between the two can surface at one of the midpoints.

For the example query, the post's diagram varies two dimensions, the row counts of `order_tracking` and `warehouses`, and shows [9 different plans](https://planetscale.com/blog/what-would-postgres-do#testing-the-plan-variants). The full search with the deep planner found 18.

Larger queries go much further. For TPC-H query 8, exploration found [more than 4,000 plan variants](https://planetscale.com/blog/what-would-postgres-do#testing-the-plan-variants), and was still finding new ones. Some differed only in the order of tables in the `FROM` clause of the SQL sent to the shards; more than 1,000 were genuinely different plans.

## Step 5: every plan variant runs through production code

A plan found is not yet a plan tested. The team executes each variant using [a backdoor that sets the statistics the planner uses](https://planetscale.com/blog/what-would-postgres-do#testing-the-plan-variants); the rest of the code is the same as production. Every plan must then agree with Postgres [no matter how far off the fake statistics are](https://planetscale.com/blog/what-would-postgres-do#testing-the-plan-variants). A plan costed for huge tables must still return the right two rows on the small test data.

The [bug the post shows](https://planetscale.com/blog/what-would-postgres-do#one-bug) explains why. A common table expression (CTE, a named subquery in a `WITH` clause), `values_once`, selects each `user_id` with a `random()` value. The query joins the CTE to itself on `user_id` and asks, with `bool_and`, whether the two values always match. Postgres [materializes a CTE](https://planetscale.com/blog/what-would-postgres-do#one-bug), computing it once and keeping the rows, when it is used more than once or holds a volatile expression. A volatile expression can return a different value on every call. So each row gets one random value, and the answer is `true`.

Neki's plan for the test data materialized the CTE correctly. Some variants [used a nested loop join and calculated `random()` multiple times](https://planetscale.com/blog/what-would-postgres-do#one-bug), and returned `false`. Taylor: without testing many plan variants of the same query, ["we would not have found this issue"](https://planetscale.com/blog/what-would-postgres-do#one-bug). Our [Explainer on expression volatility](/databases-storage/volatile-expressions-sharded-sql/) covers why a sharded router must track how often a volatile function runs.

## Step 6: four protocol modes, compared message by message

Postgres clients can send a query two ways. The simple protocol sends SQL text. The extended protocol adds parameters, typed by the client or inferred by the server, and [results in binary or text](https://planetscale.com/blog/what-would-postgres-do#every-way-a-client-can-send-a-query). Neki's tests run each query in four modes: ["simple protocol, extended, extended with the literals pulled out as untyped parameters, and extended with the parameter types declared up front"](https://planetscale.com/blog/what-would-postgres-do#every-way-a-client-can-send-a-query).

The format matters wherever Neki computes a value itself. In the example query the router computes `count(*)`, so it must [encode the count in the client's format](https://planetscale.com/blog/what-would-postgres-do#every-way-a-client-can-send-a-query). As text, a count of two is `2`. In binary it is eight big-endian bytes, which we write as `00 00 00 00 00 00 00 02`. Simple queries return text. For parameterized extended queries, [a hash of the query selects text, binary or a per-column mix](https://planetscale.com/blog/what-would-postgres-do#every-way-a-client-can-send-a-query). We infer the hash spreads the corpus across formats without anyone choosing one per test.

A second suite checks the wire itself. [Protocol integration tests](https://planetscale.com/blog/what-would-postgres-do#beyond-the-one-query) send the same messages to Postgres and Neki and require every message to be identical, except three fields that point into Postgres's source code. For a division by zero, Postgres reports `LOCATION:  int4div, int.c:846`: a function, a file and a line. The tests skip those fields.

## The first cost: a search that samples the plan space

Taylor states the limit plainly: the method ["is not guaranteed to find all plan variations"](https://planetscale.com/blog/what-would-postgres-do#testing-the-plan-variants). The search runs under a budget and starts from random points, so additional runs [increase coverage of the search space](https://planetscale.com/blog/what-would-postgres-do#testing-the-plan-variants).

That makes coverage probabilistic. We infer two consequences. A plan that occupies a thin slice of the statistics space may go unvisited for many runs. Its bug can then surface in a CI run long after the change that caused it. And a passing run says the plans it found agree with Postgres, not that no disagreeing plan exists.

Not every query yields variants either. [Queries that fail during planning don't produce executable variants](https://planetscale.com/blog/what-would-postgres-do#plans-from-sharding-differently), though runtime failures can. That is one reason, the post notes, why the 9,800 queries and 37,000 variants are not a simple ratio.

## The second cost: two planners and a topology nobody would choose

Neki has two planners, and both must be tested. `deep` [can take longer and use more memory](https://planetscale.com/blog/what-would-postgres-do#testing-the-plan-variants); `fast` is quicker but much less thorough. They sometimes produce different plans for the same query and statistics. So the team runs the plan-variant exercise with both, and [all plans produced by either planner must return the same results](https://planetscale.com/blog/what-would-postgres-do#testing-the-plan-variants).

The primary-key topology is a cost of the same kind. Queries run again under a topology chosen to be bad, so that the router's join code gets the use the good topology denies it.

We infer the price: each dimension multiplies the work for every query, and the post gives no CI time to show what that costs. We also infer the reasoning for paying it. A customer whose schema cannot co-locate a join will hit the router's join code on every such query, whatever topology the tests prefer.

## The evidence: 37,000 plan variants and more than 70 fuzzer bugs

PlanetScale gives four pieces of evidence:

- [About 9,800 queries](https://planetscale.com/blog/what-would-postgres-do#plans-from-sharding-differently) across multiple schemas, topologies and data sets, and 37,000 plan variants executed in one recent CI run.
- More than 4,000 plan variants for [TPC-H query 8](https://planetscale.com/blog/what-would-postgres-do#testing-the-plan-variants) alone.
- [More than 70 bugs found and fixed with the fuzzer alone](https://planetscale.com/blog/what-would-postgres-do#beyond-the-one-query) since the work started in March; the post does not give the year.
- One bug shown in full, the `random()` CTE, found only because many variants ran.

The gaps are wider than the numbers. The post does not say how long a CI run takes or how often one runs. It gives no count of bugs found by the plan search or the protocol tests. It does not say how often a mismatch was a test artefact rather than a Neki bug. Nor does it say how much of a query's plan space one run covers, the number that would turn probabilistic coverage into a measured risk.

What it does show is the multiplier. One query file yields [a plan search, at least eighteen executed plans, four protocol modes and two topologies](https://planetscale.com/blog/what-would-postgres-do#what-would-postgres-do), and in Taylor's words, ["we wrote none of the expected results"](https://planetscale.com/blog/what-would-postgres-do#what-would-postgres-do).

## What a borrowed oracle makes possible

PlanetScale [introduced Neki](https://planetscale.com/blog/introducing-neki) in platform preview on 10 September 2026. Its tests hold it to one rule: match Postgres [no matter the statistics, the protocol, or the data topology](https://planetscale.com/blog/what-would-postgres-do#what-would-postgres-do).

The method fits any system built to behave like another one: a Postgres-compatible database, a proxy in front of MySQL, a new server for an old API. The post's moves carry over:

- Make the existing system the oracle, and spend your effort on inputs, not expected outputs.
- Keep the planner a function of its inputs alone, and add a test-only backdoor that sets them.
- Search the input space from random points and bisect where the output flips, under a budget.
- Configure one test environment badly on purpose, so code the good path leaves idle still runs.

The cost is a suite that can claim only that every plan it found agreed, never that every plan is correct. What could go right is a suite whose coverage grows with each query added: plans, topologies and protocol modes multiply it, and nobody writes an expected row. If you test a query engine, start by counting how many distinct plans your tests execute per query.

## Sources

- [What would Postgres do?](https://planetscale.com/blog/what-would-postgres-do), Andres Taylor, PlanetScale blog, 2 December 2026
- [The architecture of Neki](https://planetscale.com/blog/the-architecture-of-neki), Harshit Gangal, PlanetScale blog, 18 September 2026
- [The lifecycle of a sharded Postgres query](https://planetscale.com/blog/the-lifecycle-of-a-sharded-postgres-query), PlanetScale blog
- [Shard design doesn't start from your tables](https://planetscale.com/blog/shard-groups-the-unit-of-co-location), Rohit Nayak, PlanetScale blog, 23 October 2026
- [Introducing Neki](https://planetscale.com/blog/introducing-neki), Nick Van Wiggeren, PlanetScale blog, 10 September 2026
- [PostgreSQL regression test scripts](https://github.com/postgres/postgres/tree/master/src/test/regress/sql), PostgreSQL source tree on GitHub
- [Picasso](https://dsl.cds.iisc.ac.in/projects/PICASSO/), project page
- [TPC-H](https://www.tpc.org/tpch/), Transaction Processing Performance Council

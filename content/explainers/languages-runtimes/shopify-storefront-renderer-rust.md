---
# Skeleton from Lead wb63x4qf (Shopify Engineering), picked 2026-12-10.
# Drafted per docs/editorial/case-study-writing-guide.md; the Author's check
# list goes with the review. published and reviewed are the pick time in India (make daily may move them to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "Storefront Renderer in Rust: how Shopify rewrote it in 90 days"
description: "Shopify's Liquid renderer moved from Ruby to Rust behind Envoy routing rules, then had to rebuild the overload safety Ruby's workers gave for free."
kind: case-study
vertical: languages-runtimes
tags: ["rust", "ruby", "migration", "load-shedding", "shopify"]
published: "2026-12-10T22:05:00+05:30"
verified: 2026-12-10
reviewed: "2026-12-10T23:17:14+05:30"
author: lennart-ise
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: system-name.png
# hero_alt: "What the image shows"
# Optional: related Explainer slugs and extra sources (title + url).
# related: [metastable-failures]
---

On Black Friday 2026, Shopify's Storefront Renderer [served 80 billion requests from Rust](https://shopify.engineering/rust), twelve weeks after the Rust version passed its first 20 specs. Its core job is rendering merchants' Liquid themes, a few lines like these (written for this piece):

```liquid
{% for product in collection.products %}
  <li>{{ product.title }}: {{ product.price | money }}</li>
{% endfor %}
```

Until this year, a Rust virtual machine ran those lines [inside a Ruby process](https://shopify.engineering/rust), and Ruby ran everything around them. This piece follows the three lines down the new all-Rust path: the routing that moved them, the test that judged them, and the overload rules rebuilt by hand.

## TL;DR

- The Storefront Renderer is the Shopify service behind millions of storefronts. In 2026 a small team [rewrote it from Ruby to Rust in about 90 days](https://shopify.engineering/rust), moving most traffic before Black Friday week.
- Ruby had run out of speed-ups. Every template read crossed from a Rust VM into Ruby, and [over a third of request time went to waiting for data](https://shopify.engineering/rust).
- Envoy routing rules moved traffic path by path and shop by shop. Inside one Rust process, admission control, typed request stages, LiquidVM, one batching IO client and per-shard circuit breakers carry each request.
- The price: one multi-threaded process lost the limits Ruby's worker processes gave for free, so each was rebuilt. The result: pages [in less than half the CPU, with a 48% lower median server response time](https://shopify.engineering/rust).

## One request's path from Envoy to a database shard

The diagram is ours, redrawn from the text of Shopify's post; Shopify's own figures are in [the original](https://shopify.engineering/rust). Watch the dotted arrows first. They are how Shopify tested Rust before Rust answered any buyer.

```mermaid
%% title: One storefront request's path through Shopify's Rust renderer (redrawn from Shopify's description)
flowchart TD
  Buyer["Buyer's request for a storefront page"] --> Envoy["Envoy routing layer: rules by route, set of shops and share of sessions"]
  Envoy -->|"no rule matches"| Ruby["Ruby renderer"]
  Envoy -->|"a rule matches"| Adm
  Envoy -.->|"read-only copy while Ruby answers"| Adm
  Ruby -.-> Verifier["Verifier: compare both renderers' output"]
  subgraph Proc["One multi-threaded Rust process per pod"]
    Adm["Admission control: fixed slots, short queue, a share per shop"]
    Stages["Typed request stages: the endpoint gets only its declared inputs"]
    VM["LiquidVM: compiled template, every object behind one trait"]
    IO["IO client: one batch of reads per scheduler turn"]
    CB["Circuit breaker per database shard: a binomial test"]
    Adm --> Stages --> VM --> IO --> CB
  end
  Proc -.-> Verifier
  CB --> DB[("Database shard replicas")]
  Adm -.->|"pressure, once a second"| AS["Autoscaler"]
```

Step 1 is the routing layer and Step 2 the parity check against Ruby. Steps 3 to 8 walk the Rust process from admission to the breaker. The post describes each part but draws no single sequence, so the order inside the process box is our inference. We also infer the Verifier arrows: the post does not say how mirrored output was compared.

## Why Ruby ran out of ways to get faster

Earlier in 2026, runtime work and out-of-band garbage-collector tuning [cut fleetwide latency by more than 20 percent](https://shopify.engineering/rust), and the returns were flattening. In [Shopify's words](https://shopify.engineering/rust): "We had nearly run out of ways to make the Ruby renderer faster."

The renderer was already a carve-out. Shopify had been splitting it from its Rails monolith [since 2019](https://shopify.engineering/how-shopify-reduced-storefront-response-times-rewrite). Liquid itself ran on a VM that was [already Rust inside the Ruby process](https://shopify.engineering/rust), with roots in [liquid-c](https://github.com/Shopify/liquid-c/tree/8412f0b52f483932a972d17785c337e802700388) from 2014.

The cost sat at the border. Each value a template reads from a shop object was [a call from Rust into Ruby](https://shopify.engineering/rust) across a foreign function interface. In our snippet, `product.title` and `product.price` are two such calls, once per product. The rest of the request, [nearly half of CPU time](https://shopify.engineering/rust), stayed in Ruby's object model and lock contention. The cost was spread across call sites, so no single fix removed it.

Waiting was the other half. Ruby's global VM lock lets [one thread run Ruby at a time](https://shopify.engineering/rust), and over a third of the remaining request time went to waiting for data. A split Ruby and Rust runtime was a poor fit for concurrent IO.

## Why a full rewrite, not another partial port

Shopify names three ways forward it did not take, [each with its reason](https://shopify.engineering/rust).

- **More YJIT.** [YJIT](https://shopify.engineering/ruby-yjit-is-production-ready), Ruby's JIT compiler, already sped up the Ruby side. But the crossing from the native VM enters Ruby through the C API as generic dispatch, C code YJIT cannot touch.
- **More threads.** The global VM lock still runs one thread of Ruby at a time.
- **Port one more piece.** Moving objects to native code one at a time gave shrinking returns, and each port only moved the boundary.

So the team rewrote the whole renderer. The post cites the textbook warning against rewriting a working system from scratch. Its answer is the [Strangler Fig pattern at the routing layer](https://shopify.engineering/rust): the new system grows around the old one and takes it over a route at a time. The post names no other language it weighed.

The deciding argument was one runtime for the whole request. Routing then added a requirement: with both renderers live, either could serve any buyer, so both [had to return the same page](https://shopify.engineering/rust). That requirement shapes the next two steps.

## Step 1: Envoy moves traffic one routing rule at a time

Both renderers ran side by side behind [Envoy](https://shopify.engineering/rust), and routing rules moved whole requests between them. A rule [matches requests by route, by set of shops and by share of buyer sessions](https://shopify.engineering/rust). Each move was a rule [published to the routing layer's control plane, with no deploy](https://shopify.engineering/rust), and withdrawing the rule undid it.

A session share is [settled by a hash of the buyer's session](https://shopify.engineering/rust), which pins a buyer to one renderer. The two renderers shared carts and sessions, so a buyer moved back to Ruby kept both. Before anything moved, Shopify exercised the routing and its kill switches with a Ruby process standing in for Rust.

The ramp ran on a calendar, [per the post](https://shopify.engineering/rust):

| Week | Move |
|---|---|
| 5 | First mirrored copies of read-only requests reach Rust |
| 9 | Canary release of the first shops, then shares of sessions |
| 11 | Rust's traffic deliberately failed over to Ruby and back, in a company-wide scale test |
| 12 | The largest shops move |

The condition at each step was [rollback safety](https://shopify.engineering/rust). We infer why that matters for a rewrite: a move withdrawn by one rule change needs no build, no deploy and no data migration to undo. Shopify moved larger cohorts until going all-in was safest, because one system is easier to run than several modes side by side.

## Step 2: correct means the same bytes Ruby sends

A storefront page mixes [more than 300 Shopify objects, filters and tags, the theme, shop data and settings, the request, and Liquid's semantics](https://shopify.engineering/rust). Themes lean on quirks. `{% if cart.item_count %}` passes on an empty cart, because in Liquid only `nil` and `false` are false. So [Shopify decided](https://shopify.engineering/rust) that "correctness would mean rendering the same bytes as the Ruby renderer for the same request", against the same state.

Its existing check, the Verifier, [replays shadowed requests out of band](https://shopify.engineering/rust) and compares the output. That loop was slow: each guess cost [a deploy of more than 40 minutes](https://shopify.engineering/rust). The fix was a local loop. A spec is a JSON file: [given patched database rows, when a request is sent, then each check must hold](https://shopify.engineering/rust). It runs in a fraction of a second. [About half the specs](https://shopify.engineering/rust) came from Ruby's own tests; the other half came from Verifier differences, kept only when Ruby passes and Rust fails.

One spec is a worked example. A buyer in Sweden views a product that costs 100.00 CAD, at a rate of 7.0 and a 2% conversion fee: [100.00 × 7.0 × 1.02 shows as `714,00 SEK`](https://shopify.engineering/rust). Every later change had to reproduce it.

Specs were also the work queue for [a fleet of AI agents](https://shopify.engineering/rust); that factory is a story of its own. By Black Friday, Rust had [more than 34,000 passing specs and more than a billion live comparisons against Ruby](https://shopify.engineering/rust). For the same oracle idea in a database, see [Neki's differential tests](/databases-storage/planetscale-neki-differential-testing/).

## Step 3: admission control caps work per process and per shop

In Ruby, each Kubernetes pod ran [many worker processes, each rendering one page at a time](https://shopify.engineering/rust), the pre-fork model. The worker count was the concurrency limit. The Rust renderer is one multi-threaded process per pod, serving many requests at once, so that limit vanished.

A saturation test showed the gap: [a cache connection pool ran dry before the CPU did](https://shopify.engineering/rust). Nothing capped how many renders asked for a connection at once.

The replacement is explicit. Each Rust process has [a fixed number of execution slots behind a short queue](https://shopify.engineering/rust):

- A render that finds every slot busy waits in the queue.
- A render that finds the queue full is refused at once with a 503, which is load shedding: dropping work early so admitted work still finishes.
- Each shop may hold [at most a fixed share of the slots and queue places](https://shopify.engineering/rust), so one shop's flash sale leaves slots for its neighbours.

The post does not give the slot count, the queue length or the per-shop share.

The database side changed too. Each shard first had [a bulkhead like Ruby's, a fixed number of tickets for reads](https://shopify.engineering/rust). The tickets held back a busy, healthy shard as hard as a slow one. Shopify replaced them with a bounded connection pool, and a wait that times out counts toward the shard's breaker (Step 8).

## Step 4: pressure tells the autoscaler how far past full a process is

An autoscaler needs a number that keeps rising after a process is full. CPU reads low while requests wait on IO, and slot occupancy [stops at 100%](https://shopify.engineering/rust). So each process [reports its pressure](https://shopify.engineering/rust) once a second: "how much work it was asked to do, as a multiple of what it can do."

The [formula](https://shopify.engineering/rust) is `pressure = max(CPU, (λ · S) / C)`. Here λ is the render arrival rate, S the mean time a render holds a slot, and C the number of slots. The process does not time renders. Little's law (items inside equal arrival rate times time inside) gives S as busy slots over the admission rate. The second term becomes `(busy slots / C) × (arrivals / admissions)`.

A model with round inputs, an illustration, not a measurement: take C = 100 slots. We read CPU as a fraction of the cores and hold it at 0.5.

| Case | Busy slots | Arrivals per second | Admitted per second | Second term | Pressure |
|---|---|---|---|---|---|
| Healthy | 60 | 400 | 400 | 0.6 × 1 = 0.6 | 0.6 |
| Overloaded | 100 | 1,200 | 400 | 1.0 × 3 = 3 | 3 |

Occupancy would read 100% at any overload. Pressure reads 3, matching Shopify's example of three renders arriving [for each one admitted](https://shopify.engineering/rust). The autoscaler resizes each pool of pods on the pool's average pressure.

This is not Linux's [Pressure Stall Information](/infrastructure-cloud/pressure-stall-information/), which measures time tasks spend stalled. Shopify's pressure is a ratio of work.

## Step 5: typed request stages decide what a request may read

The first Rust path passed request facts, such as the shop, between layers [in a bag of untyped values](https://shopify.engineering/rust). A layer could ask for the shop before any layer had resolved it. The team found out at run time.

Typed stages replaced the bag. A request is plain data moving one way, and each stage is a type that carries what it has established. [Shopify's post](https://shopify.engineering/rust) puts the result plainly: "Code that asks for the shop before a stage has resolved it now fails to compile." Here is the idea as a sketch written for this piece; the names are ours, not Shopify's code:

```rust
struct Country;
struct Html;
struct Incoming { host: String, query: String }
struct ShopResolved { shop_id: u64, country: Country }

struct ProductPageInputs { handle: String, country: Country }

fn render_product(req: &ShopResolved, inputs: ProductPageInputs) -> Html { todo!() }
```

Pass an `&Incoming` to `render_product` and `rustc` refuses it with error E0308, mismatched types. Nothing runs, so nothing fails in production.

The second rule is narrower. Each endpoint [declares its inputs as a struct and receives nothing else](https://shopify.engineering/rust), with no raw HTTP request to read. In Ruby, any endpoint could read any header, so the list of inputs that decide cacheability was kept by hand. In Rust the struct is that list. Our snippet's `money` filter needs the buyer's country, as the Swedish spec shows, so country goes in the struct.

## Step 6: LiquidVM reads every object in one runtime

LiquidVM puts every Liquid object, such as `product` or `cart`, [behind one trait](https://shopify.engineering/rust): a contract a type must meet before the compiler accepts it. Reading `product.title` became a single state lookup inside the VM. No border to cross. No call into Ruby.

The trait's defaults supply truthiness, blank checks and iteration. Defaults have a cost: an object that left out the Ruby class's integer conversion [would silently convert to 0](https://shopify.engineering/rust). So each object must port that conversion or declare it undefined.

Before the VM runs a template, an optimizing compiler inherited from the old in-Ruby VM rewrites it. It lowers each template to [static single assignment form](https://shopify.engineering/rust), a graph in which each value is assigned once, and runs six passes over it. In the post's example loop, constant folding settles a constant comparison at compile time, two passes remove the dead branch, and loop vectorization batches the title lookup.

Loop vectorization is where the N+1 problem goes. A loop that looks up an image by handle for each product would make one read per product. For handle lookups, the VM [hands the whole loop's lookups to the data loader as one batch](https://shopify.engineering/rust), and the theme's Liquid does not change.

## Step 7: one IO client batches reads per scheduler turn

A change could await two independent reads one after the other, pass every spec, and [still add a round trip to the page](https://shopify.engineering/rust). Ruby batched reads by hand at each call site, one layer deep.

In Rust, every database read goes through one IO client. [Shopify describes the trigger](https://shopify.engineering/rust): "The first read opens a batch and yields to the scheduler once." Every other read the same request sends to the same database's replicas during that yield [joins the batch](https://shopify.engineering/rust), which goes out as one multi-statement call. It is close to GraphQL's DataLoader, and it batches only reads in flight together.

Shopify's figure gives the arithmetic: [six statements asked for in one scheduler turn go out on two connections](https://shopify.engineering/rust), two round trips in place of six. The client never mixes two requests in one call.

Two more layers sit on top. The data loader holds each answer for the life of the request, so ten page sections that need one product read it once. It also records a page's loads as a plan, and the next request for that kind of page starts them [alongside the render](https://shopify.engineering/rust). A wrong plan wastes work but cannot change the page.

Two guards keep sequential awaits out: a code-checker rule blocks the pattern, and many specs assert the number of IO round trips.

## Step 8: a binomial test decides when a shard's breaker opens

Ruby's workers each kept a breaker per shard through [Semian](https://github.com/Shopify/semian), Shopify's resiliency library, opening after a fixed count of errors. Rust's first breaker counted errors in a time window. A made-up rule of [3 errors in 10 seconds](https://shopify.engineering/rust) is 15% of requests at 2 per second and 0.1% at 300 per second.

One Rust process carries many Ruby workers' traffic, so the count failed both ways. A few slow renders, each failing several reads, could trip it alone. A real failure spread thinly across many processes stayed under it in each.

The replacement is an exact one-sided [binomial test](https://shopify.engineering/rust). It asks whether k failures among the n most recent requests would be improbable, at confidence γ, if the shard's true failure share were at most a ceiling c. If so, the breaker opens. [Shopify's example](https://shopify.engineering/rust): "At an illustrative 10% ceiling and 99.9% confidence, the breaker opens at 6 failures in 10 requests and at 131 in 1,000."

Our arithmetic for the small case: at a 10% share, 6 or more failures in 10 has a chance of about 0.015%, under the 0.1% allowed. Five or more has about 0.16%, which is over. With 10 recent requests to judge, the breaker needs 60% failures. With 1,000, it needs 13.1%, close to the ceiling.

The rule ran [in shadow mode beside the old one](https://shopify.engineering/rust) before it gated any request. Each shard has one breaker shared by the whole process, and an open one lets a single probe through each interval.

## What it costs: the limits Ruby's workers gave for free

Shopify's own heading names the cost: [rebuilding the safety that came free with Ruby's workers](https://shopify.engineering/rust). No spec held those rules. Steps 3, 4 and 8 are three of them. The fourth is recycling. Ruby could recycle one oversized worker; one process cannot recycle part of itself, so a memory watchdog [takes the whole pod out of rotation](https://shopify.engineering/rust) before memory runs out.

Rebuilding also surfaced failures Ruby never had. The first mirroring run without a shop filter [failed many copies, and the logs blamed open breakers](https://shopify.engineering/rust). The real cause: copies had reached a region that could not read their shop's data, and a retry wrapper relabelled the network error as "circuit open". A copy now goes to its shop's own region or is not sent. In all, [more than 50 million mirrored requests](https://shopify.engineering/rust) exposed gaps like this. One gap: on a refused connection, Ruby failed at once while Rust held the request through blind retries, which Shopify removed. Retries that hold work during overload are how [metastable failures](/distributed-systems/metastable-failures/) start.

Specs had a gap too. A change could [pass every spec and still be wrong](https://shopify.engineering/rust), such as splitting `..png` at a dot when Ruby gives it no extension. A required code checker, backed by a small classifier model, now blocks a re-implemented Ruby routine unless its author records a reason.

The effort was large: [nearly 20,000 pull requests, averaging 1.4 million lines changed a week](https://shopify.engineering/rust).

## The evidence: half the CPU, and what the post leaves out

[Shopify reports](https://shopify.engineering/rust), for Rust against Ruby, that "storefront pages now rendered in less than half the CPU and about half the memory". The median server response time [fell 48%, and the 90th percentile on freshly rendered pages fell about 40%](https://shopify.engineering/rust). Several of the largest merchants saw [browser First and Largest Contentful Paint up to 3x faster](https://shopify.engineering/rust).

Black Friday weekend tested it at scale. Rust went in [serving more than 60 billion requests a day, and served 80 billion on the day](https://shopify.engineering/rust), passing a million requests per second for the first time. In one flash sale's opening minute, [one shop's traffic hit 49 times its level ten minutes earlier](https://shopify.engineering/rust), and the median response in that minute was 18 milliseconds. Across five days and [about 350 billion requests](https://shopify.engineering/rust), the post reports no incidents.

Pair the numbers with care. The 48% is fleetwide and median; the 18 ms is one shop in one minute; the 3x is "up to", for several merchants. The intro rounds the median to "half".

The gaps are real. The post gives no hardware, pod counts or absolute CPU figures, and no tail latency beyond p90. It names no page type that got slower. It does not say what the rewrite cost in people's time or in agents' compute. Its team is "a small group of Shopify engineers", unnumbered.

## What a rewrite like this makes possible

Shopify now calls the Rust renderer [the largest buyer-facing application at Shopify](https://shopify.engineering/rust), and says its scope "will continue to expand". It names no roadmap beyond that.

The lesson reaches past Ruby. Moving from one request per worker process to many requests per process removes limits nobody wrote down. Before you consolidate a pre-fork service, list what the worker model enforces. Shopify's case names four: a concurrency cap, breakers sized to one worker's volume, recycling one worker, and busy workers as a capacity signal. Each one needs an explicit replacement. Each threshold needs rescaling, because one process now carries many workers' traffic.

What could go right is a consolidated process doing the same work for half the CPU. Every safety rule is then visible in code, not implied by a process count. The price is that you now own each one.

You can measure one of them today. Take your breaker's error count and divide it by the requests one worker sees in its window, then by the requests a consolidated process would see. If the two shares differ by 150 times, as in Shopify's example of 15% against 0.1%, the count will not survive the move.

## Sources

- [Making the internet faster: Shopify's 90-day Storefront Renderer rewrite in Rust](https://shopify.engineering/rust), Logan Martel, Shopify Engineering, 8 December 2026
- [How Shopify Reduced Storefront Response Times with a Rewrite](https://shopify.engineering/how-shopify-reduced-storefront-response-times-rewrite), Shopify Engineering
- [Ruby 3.2's YJIT is Production-Ready](https://shopify.engineering/ruby-yjit-is-production-ready), Shopify Engineering
- [liquid-c](https://github.com/Shopify/liquid-c/tree/8412f0b52f483932a972d17785c337e802700388), Shopify, GitHub
- [Semian](https://github.com/Shopify/semian), Shopify, GitHub

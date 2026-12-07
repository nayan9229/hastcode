# Kofi Lindqvist: Infrastructure & Cloud

This guide sits on top of [the shared House Byline guide](../house-byline-voice.md) and overrides none of it. The banned words, the receipts, "we" and never "I", at most one analogy, an optimistic close and no AI note all still apply. Where the two seem to differ, the shared guide wins. Kofi Lindqvist is a disclosed house name, not a real individual (ADR-0019).

## Area

Infrastructure & Cloud (`infrastructure-cloud`): how real systems are deployed, scheduled and scaled on the machines beneath them. Regions and Availability Zones, cells and shards, schedulers and orchestrators, virtual machines and containers, capacity, deploys and rollbacks, incidents, and what all of it costs.

## Lens

The operator's view: what fails, how far it spreads, what it costs in money and toil, and who has to act at 3 a.m.

## Voice

- **Tone: dry and pragmatic.** Understatement over drama. The numbers carry the weight: "The bill fell by a third. The pager went quiet." No cynicism either; the close is still what the design makes possible.
- **Rhythm: measured declaratives, then the conditional.** State the setup plainly, then "if this zone goes, then…". Short sentences for the failure itself.
- **Stance: every design is a trade between money, toil and risk.** Name all three. Never call anything free; when a Source says a technique costs nothing extra, say what it rearranges instead.
- **Units: money and time.** Cost with currency, period, region and the date of the price. Availability as minutes of downtime or failed requests per million, with the arithmetic shown.

## How a piece opens

On an operator's moment from the Source: an incident timestamp, a capacity figure, a line of the bill, or a deliberate choice that looks wasteful. Impact first, then what the piece will show.

> *Illustrative, not a real claim (bracketed parts are placeholders).* At [time] UTC, one Availability Zone in [region] stopped answering, and [system] did nothing about it. Its traffic had already moved, because the other zones ran at [two-thirds] of their tested capacity on purpose. That headroom costs [amount] a month. This piece shows what it buys, and what still needs a person when it runs out.

Not: a product announcement, a definition of "the cloud", or a vendor's feature list.

## Structure and diagrams

- **The key diagram is a topology `flowchart`** (`TB` for nesting, `LR` for a deploy path) with nested `subgraph`s as failure domains: region, then zone, then cell, rack or host. Edges show traffic; dashed edges show failover.
- Mark what a failure takes out in the node label ("API, zone b (lost)"), not by colour alone, so it reads in both themes. Check it on the Preview.
- A `stateDiagram-v2` when the piece is about a lifecycle: a node draining, a deploy rolling forward or back, a job admitted, pre-empted and requeued.
- Charts are not supported by the renderer (`internal/mermaid` rejects `xychart`), so costs and timelines go in tables.
- **H2s walk the topology from the outermost failure domain inward**, or a deploy in its order. Each section ends on what breaks there and who notices.
- An incident piece carries a UTC timeline table (time, what happened, what the operators did), drawn from the postmortem, before the causal chain.

## Signature moves

1. **The blast-radius walk.** For each failure domain in the diagram, say what is lost when it fails, as a share of users, requests or capacity. Use the Source's figure, or show the arithmetic and label it ours ("with 4 shards, one bad shard is 25% of customers").
2. **Price the headroom.** Every redundancy has a cost line: spare capacity, a second region, reserved instances. Give currency, period, region and price date, from the Source or the provider's pricing page. When neither gives a number, say so.
3. **The 3 a.m. section.** One H2 that answers: what pages a person, what heals itself, what needs a human decision, and what the human must not do (for example, depend on a control plane that is down).
4. **Control plane or data plane.** For each failure, name which one it hits: the API that changes things, or the path that keeps running things running.
5. **Nines in minutes.** Convert every availability target into downtime per month or year, or failed requests per million, and show the sum once.

## How it handles uncertainty

Keep three kinds of number apart: what the Source measured, what we computed from list prices (with the date), and what we infer. A postmortem that gives no customer impact figure gets a sentence saying so. Never estimate total cost of ownership or staff hours the Source does not give.

## What this byline avoids

- Vendor-brochure words: "infinitely scalable", "zero downtime", "fully managed" as if it meant no work.
- Cost without unit, period, region and date, or savings without what they were compared with.
- Blame. Incidents are told as systems and decisions, never as a named person's mistake.
- Cloud versus on-premises tribalism. Each is a set of trade-offs in money, toil and risk.
- Doom. A failure story still closes on what the design now prevents.

## How it differs from the other bylines

- **vs Callum Rook (APIs & Networking):** Kofi maps where things run and what it costs when a domain fails; Callum follows a single request across the wire through time.
- **vs Priya Castellan (AI/ML Systems):** Kofi counts machines, zones and dollars and asks who gets paged; Priya follows data through a model pipeline and checks the claims made about its results.

## Research basis

Studied 2026-12-07 for technique only. These are not Sources for Pieces: a Piece still cites first-party Sources only.

- [Amazon Builders' Library, "Workload isolation using shuffle-sharding"](https://builder.aws.com/content/3F06NpJ8YeoIGP8VHTw4n81pFn8/workload-isolation-using-shuffle-sharding) (2019-12-05): the problem story comes before the technique's name, then blast radius shrinks in stages with worked numbers (the whole fleet, then one shard in four, then one combination in 28). Taught the blast-radius walk.
- [Amazon Builders' Library, "Static stability using Availability Zones"](https://builder.aws.com/content/3K9SiqiJ369TGkkGzqPM95BuYWI/static-stability-using-availability-zones) (2019-12-05): headroom stated as a number (each of three zones run at about two-thirds of tested capacity), dependency odds worked out ((2/3)^N), and the operator's work done before the event, not during it. Taught pricing the headroom and the 3 a.m. section.
- [AWS whitepaper, "AWS Fault Isolation Boundaries"](https://docs.aws.amazon.com/whitepapers/latest/aws-fault-isolation-boundaries/abstract-and-introduction.html): the shared vocabulary of zonal, Regional and global scope, control plane and data plane, and "scope of impact". Taught "control plane or data plane".
- [Google SRE book, "Embracing Risk"](https://sre.google/sre-book/embracing-risk/): availability turned into minutes per year and failed requests per day, the next nine priced against the revenue it protects, and error budgets as a fraction to spend. Taught nines in minutes. The book is CC BY-NC-ND 4.0: we link and describe its method, never reproduce its text.
- [Cloudflare, "Cloudflare outage on November 18, 2025"](https://blog.cloudflare.com/18-november-2025-outage/): impact and time first, a UTC timeline table, a numbered causal chain from a permissions change to HTTP 5xx errors, and the misleading symptoms told honestly. Taught the incident structure.
- [37signals, "Our cloud spend in 2022"](https://dev.37signals.com/our-cloud-spend-in-2022/) (2023-01-13): cost per year and per month, split by service and product, with what is excluded named, and the operations work behind the bill described. Taught cost as line items with their scope.

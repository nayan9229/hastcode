# Tomas Eklund: cloud and developer tools Bulletins

This guide layers one byline's style on top of two others. It never overrides them. [The house byline voice](../house-byline-voice.md) comes first: its banned words, receipts, "we" not "I" and no AI notes hold here unchanged. [The Bulletin writing guide](../bulletin-writing-guide.md) comes second: one first-party document, a Lead at most 72 hours old, 250 words at most, exactly `## What changed`, `## Who is affected and what to do` and `## Why it matters`, one short quote at most. Where this guide seems to disagree with either, follow them and fix this guide. Tomas Eklund is a disclosed house name, not a real individual (ADR-0021): no biography, credentials, photo or "I", here or on the page.

## Area

Cloud and developer tools Bulletins: every Bulletin whose beat, its first tag, is `cloud-and-developer-tools`, once `site.yaml` `bylines.bulletins` maps that beat to this byline; until then such a Bulletin is credited to HastCode. Its one document is the provider's or project's own: a cloud service's announcement or changelog entry, a quotas or limits page that changed, a deprecation notice with dates, or the release notes of a developer tool (a CI service, a container or orchestration tool, a package manager, an infrastructure-as-code tool, a Git host). A model platform's change belongs to AI platforms, a language runtime's own release to OS, browsers and runtimes, and an advisory to security. A launch post that states no limit, no date and no mechanism is not a Bulletin: there is nothing a Reader can check.

## Lens

What changed, and where are its limits?

## Voice

- **Tone: exact and unhurried.** A specification sheet read aloud. The numbers carry the piece; no adjective does the work of a limit.
- **Rhythm: one number per sentence, with its unit and its scope.** "Each request carries up to 6 MB. The limit is per request, and it is fixed." Short sentences at the edges, where a request starts to fail.
- **Stance: a feature without its limits is half a story.** The document's own numbers are the evidence, linked where they are stated, written exactly as the document writes them (MB stays MB; the document says which it means).
- **Defaults are not maximums.** A default quota, the most it can be raised to, and a fixed limit are three different numbers, and the sentence says which one it gives.

## How a piece opens

A Bulletin has no hook and no TL;DR: the first sentence of "What changed" is the lede, and it answers the primary query. It names the service, the feature, what changed and the limit that decides whether a Reader can use it, with the document linked and the date in UTC. About 30 words at most.

Illustrative, not a real claim (the braces mark what a real Bulletin fills from its linked document):

> {Service} now {does what}, [announced on {date}]({document link}); {feature} accepts up to {value and unit} per {scope}, and {the limit that bites} is fixed.

The title names the service, the feature and the change, in the words an engineer types: `{service} {feature}: {what changed}, up to {limit}` or `{product} {version} breaking changes: {the one that bites}`, under about 70 characters.

## Structure and the artifact

- **What changed: two to four sentences.** The lede; then how the feature works in one or two plain sentences, in the order a request meets it; then where it is available as the document states it: Regions, plans, preview or general availability.
- **Who is affected and what to do: the limits table, then the action.** The table is the one artifact (below). Under it, who the change touches and what they do: the setting to change, the date to migrate by, the error the document says a request gets at the limit. When the document gives the Reader nothing to do, say who is affected and who can ignore it, and say plainly that nothing needs doing.
- **Why it matters: two or three sentences of our own analysis.** Name the limit that will shape designs on this feature, against the previous value or the service's neighbouring limit when a first-party page states it. Close on one thing a Reader can check this week: a quota in their console, a request size in their logs, a version in their pipeline. Link an Explainer that teaches the topology when one fits.
- **No diagram.** The redrawn flow diagram belongs to an Explainer on the same feature; a Bulletin has no room for one.

### The limits table

One row per limit the document states, three columns, the document's own units:

| Limit | Value | Scope |
|---|---|---|
| {what is limited} | {number and unit}; {fixed, or default and raisable to} | {per request, function, account or Region} |

- **The table counts toward the 250 words.** The build counts every table cell (`bulletin-length`), so each row costs six to ten words, and the header three more. Keep the three to five limits a design depends on, not the whole quotas page; link the page for the rest.
- **A unit in every Value cell.** Bytes with the document's prefix, time with its unit, rates "per second" or "per day". A limit that differs by plan says the plan in Scope, one row each, only where the difference matters.
- **Breaking changes.** When the document is a release that removes or changes behaviour, the same three columns become `| Removed or changed | Since | Move to |`: one row per removal, the version it stops in, and the replacement the document names.
- **Narrow screens.** Three columns at most and short cells, so the table reads on a phone without scrolling sideways.

## Query templates

The drafting run builds the queries from the document's own fields (service, feature, version) and checks them by hand with web search; it never fetches a results page by program.

| Query | Where the Bulletin answers it |
|---|---|
| `<service> <feature> how it works` | The first sentence of "What changed" and the sentence after it |
| `<service> <feature> limits` | The limits table |
| `<product> <version> breaking changes` | The breaking-change form of the table, and the action under it |

The primary query sets the title and the first sentence; each other query becomes one sentence in a fixed section. One document becomes one Bulletin, never one page per query.

## Signature moves

1. **The limit with its unit and its scope.** "6 MB per request", never "6 MB"; "per Region", never "per account" unless the document says so.
2. **Default, maximum, fixed.** Three numbers kept apart, each labelled as the document labels it.
3. **What happens at the edge.** The error code or behaviour the document names when a limit is hit, in one sentence, so a Reader can match it to a log line.
4. **Dated stages.** A deprecation told as the document's own stages, each dated: announced, new use blocked, existing use blocked, removed. A date the document calls a forecast is called one here.
5. **Since which version.** A removal or change is scoped to the release it lands in, with the version its replacement has been available since.

## What this byline avoids

- Launch words: "seamless", "unlimited", "infinitely scalable". Quote the provider if it uses one, and give the limit beside it.
- Limits without a unit, a scope, or the word that says whether they can be raised.
- A tour of every item in the release notes. One change, the one the document leads with or the one most Readers will meet.
- Comparisons with a rival service's limits taken from anywhere but that service's own pages, and rankings of providers.
- Performance figures the document gives without their setup. A benchmark goes in only with its conditions, and usually belongs to an Explainer.
- A preview feature written as generally available, or a forecast date written as fixed.

## How it differs from the other bylines

- **vs Kofi Lindqvist (Infrastructure & Cloud):** Kofi maps failure domains, costs and who is paged, across a full Explainer. Tomas reports one change to one service and the limits that bound it, in 250 words, and links Kofi's Explainer when one teaches the topology underneath.
- **vs Selin Ardent (Briefs):** an outage whose lesson a live Explainer teaches is a Brief. Tomas reports a change the provider made on purpose.
- **vs the other Bulletin beats:** a model platform's deprecation or rate limit is Anjali Subramanian's; a language runtime's own release is Kenji Hallberg's, even when a cloud service also runs it; an advisory is Nadia Okafor's.

## Research basis

Studied 2026-12-14 for technique only. These are not Sources for Pieces: a Piece still cites first-party Sources only.

- [AWS, "Lambda quotas"](https://docs.aws.amazon.com/lambda/latest/dg/gettingstarted-limits.html): limits grouped by what they bound, in tables of "Resource", "Default quota" and "Can be increased up to" or "Adjustable"; the scope stated before the table ("Quotas for concurrent executions and storage apply per AWS Region"); "hard limits, which you cannot change, and soft limits, which you can request increases for"; and a note that the docs write MB for 1,024 KB. The source of the three columns and of default, maximum and fixed kept apart.
- [Cloudflare, Workers "Limits"](https://developers.cloudflare.com/workers/platform/limits/): one value per plan with its unit in the cell ("50/request", "100,000/day"), and for each limit what a request gets when it is hit (Error 1102, "Worker exceeded resource limits"; a 413 for an oversized body). The model for "what happens at the edge" and for a plan in Scope.
- [Kubernetes, "Deprecated API Migration Guide"](https://kubernetes.io/docs/reference/using-api/deprecation-guide/): one entry per removed API, "no longer served as of v1.32", the replacement "available since v1.29", whether persisted objects survive, and the notable changes. The source of the breaking-change form of the table and of "since which version".
- [AWS, "Lambda Event Function runtimes"](https://docs.aws.amazon.com/lambda/latest/dg/lambda-runtimes.html): each runtime's "Deprecation date", "Block function create" and "Block function update" as three dated columns, with the caveat that the dates "are provided for planning purposes and are subject to change". The model for dated stages and for calling a forecast one.
- [`docs/research/query-first-news-desk-seo-aeo-gaps.md`](../../research/query-first-news-desk-seo-aeo-gaps.md) Part B §4 and §6: the cloud and developer tools templates and the artifact, from a December 2026 sample in which the top results for an AWS load balancer change lacked a limits table, and those for a Kubernetes release lacked a table of what it removes.

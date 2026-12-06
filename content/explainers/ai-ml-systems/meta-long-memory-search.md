---
# Skeleton from Lead h5ccyut3 (Meta Engineering, ML Applications), picked 2026-12-06.
# Drafted per docs/editorial/case-study-writing-guide.md; the Author's check list
# is in the review queue. published and reviewed are the pick time in India (make daily may move them to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "Long Memory Search: how Meta trades a LastN cutoff for retrieval"
description: "Meta's Long Memory Search finds the relevant weeks of a person's history per ad request, not the last N events: a 1% CTR lift, for a prebuilt index."
kind: case-study
vertical: ai-ml-systems
tags: ["recommendation-systems", "retrieval", "vector-search", "ads-ranking", "meta"]
published: "2026-12-05T17:55:15+05:30"
verified: 2026-12-06
reviewed: "2026-12-06T18:08:11+05:30"
author: mira-vance
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: system-name.png
# hero_alt: "What the image shows"
# Optional: related Explainer slugs and extra sources (title + url).
related: [meta-andromeda-ads-retrieval]
---

Meta's default approach to a person's history in ads recommendations is a LastN cutoff, which [keeps only the last N events or days](https://engineering.fb.com/2026/12/04/ml-applications/meta-long-memory-search/) and drops the rest. Since 2025, Meta's major ads ranking models have done something else: they [treat engagement history as an indexed set of documents](https://engineering.fb.com/2026/12/04/ml-applications/meta-long-memory-search/) and search it on every ad request. This is how Meta built that search, why it beat a longer window, and what keeping it inside the ranking budget costs.

## TL;DR

- Meta Long Memory Search Modeling (Long Memory Search below) is [retrieval-augmented generation (RAG) adapted to ads recommendations](https://engineering.fb.com/2026/12/04/ml-applications/meta-long-memory-search/). Each ad request is a query, and a person's engagement history is the corpus it searches.
- Meta built it because LastN applies one cutoff to everyone and discards relevant history, while feeding models a longer raw history costs [linearly to quadratically more](https://engineering.fb.com/2026/12/04/ml-applications/meta-long-memory-search/) as it grows.
- Before any request arrives, Meta groups history into weekly units, quantizes them and indexes them for nearest-neighbour search. Each request then retrieves a small set, picked with Maximal Marginal Relevance (MMR), and the ranking model reads it as features.
- The price is an index built before every request, and a summary that turns days into weeks. The result: a [1% click-through rate lift for ads on Facebook Feed and Reels](https://engineering.fb.com/2026/12/04/ml-applications/meta-long-memory-search/), at 5 to 10 times the compute efficiency of linear history scaling.

## Two paths, one index: Long Memory Search at a glance

The diagram is ours, redrawn from the text of Meta's post; Meta's own figures are in [the original](https://engineering.fb.com/2026/12/04/ml-applications/meta-long-memory-search/). The top half runs before any request, off the latency-critical path. The bottom half runs once per ad request, inside the ranking system's budget. The index in the middle joins them.

```mermaid
%% title: How Long Memory Search turns history into ranking context (redrawn from Meta's description)
flowchart TD
  subgraph Off["Before the request: asynchronous preparation"]
    Hist["Daily engagement history, per data source"]
    Week["Consecutive days grouped into weekly units"]
    Quant["Learned representations quantized into compact formats"]
    Hist --> Week --> Quant
  end
  Index[("Vector index of history units")]
  Quant --> Index
  subgraph On["Per ad request: inside the ranking latency budget"]
    Req["Ad request"]
    Query["Query: recency, user cohort, ad category, interest topics"]
    NN["Nearest-neighbour search"]
    MMR["MMR: relevant, minus near-copies of what is already picked"]
    Rank["Ranking model reads the retrieved embeddings as features"]
    Req --> Query --> NN --> MMR --> Rank
  end
  Index --> NN
  Index -.->|"same pipeline, training side"| Replay["Older training examples replayed in a second pass"]
  Replay -.-> Rank
```

Step 1 below builds the index. Step 2 is the query and the search. Step 3 is MMR. Step 4 is what the ranking model does with the result, at serving time and in training.

## Why a LastN cutoff throws away the signal

LastN is the default for a reason. Meta says it is [simple and filters noise](https://engineering.fb.com/2026/12/04/ml-applications/meta-long-memory-search/). But it discards relevant history, and it applies the same cutoff to every person. Long-term patterns, such as seasonal shopping habits and evolving interests, [carry signals a short window misses](https://engineering.fb.com/2026/12/04/ml-applications/meta-long-memory-search/).

Meta names [three problems](https://engineering.fb.com/2026/12/04/ml-applications/meta-long-memory-search/) with using more of that history:

- **Relevance.** Not all history matters. The job is to find the subset that maximises advertiser performance, and keep it from being diluted by everything else.
- **Cost.** The cost of storing, serving and processing full histories grows linearly to quadratically with their length. Real-time ranking cannot pay that.
- **Catastrophic forgetting.** Models trained on rolling windows of recent data gradually overwrite older patterns. The model forgets what the window no longer shows.

The second problem is why "use a bigger N" fails. Meta's 2024 post on [sequence learning for ads](https://engineering.fb.com/2024/11/19/data-infrastructure/sequence-learning-personalized-ads-recommendations) puts self-attention's cost at O(N*N), where N is the sequence length. We infer that is the quadratic end: double the history, and that work grows four times.

The post does not say what N is today, or how far back a person's history reaches.

## Searching history instead of lengthening it

Meta weighs Long Memory Search against two designs. The first is LastN itself. The second is linear history scaling, which the post names but does not define. We infer it means handing the model more raw history, at a cost that grows with its length. Meta reports its own results against that second baseline, at [5 to 10 times more efficient on compute](https://engineering.fb.com/2026/12/04/ml-applications/meta-long-memory-search/).

The deciding argument is a change of question. A longer window asks how much history the model can afford. Meta describes its approach as ["treating history scaling as a retrieval problem"](https://engineering.fb.com/2026/12/04/ml-applications/meta-long-memory-search/). It asks which pieces of history matter for this ad, now. It then fetches only those.

That reframing borrows RAG's four parts. In a text RAG system, a question retrieves passages from a document store, and the model reads them as extra context. Meta maps each part to ads:

| RAG part | In Long Memory Search |
|---|---|
| Query | Built per ad request from recency, user cohort, ad category and interest topics |
| Index | History organised into retrievable units across time and topic |
| Retrieval | A retrieval model scores index entries against the query and returns a compact, non-redundant set |
| Augmentation | The set becomes extra context for ranking: embeddings, training examples, or events for user sequence models and GEM |

All four rows come from [Meta's design section](https://engineering.fb.com/2026/12/04/ml-applications/meta-long-memory-search/). GEM is Meta's [ads foundation model](https://engineering.fb.com/2025/11/10/ml-applications/metas-generative-ads-model-gem-the-central-brain-accelerating-ads-recommendation-ai-innovation/), named as one consumer, not as the system itself.

## Step 1: weekly units, built before the request

An index unit is the history version of a document chunk. Each one [summarises engagement from one data source over a defined time period](https://engineering.fb.com/2026/12/04/ml-applications/meta-long-memory-search/). Three of Meta's four infrastructure levers shape these units, and all three act before the request.

**Weekly chunking.** [Consecutive days of history are grouped into coarser weekly units](https://engineering.fb.com/2026/12/04/ml-applications/meta-long-memory-search/), which cuts what is stored and searched. A worked example, with our numbers, not Meta's: a year of daily history per data source is 365 entries. Grouped by week, it is 52, about seven times fewer to store and compare.

**Quantization.** [Learned representations are quantized into compact numeric formats](https://engineering.fb.com/2026/12/04/ml-applications/meta-long-memory-search/), fewer bits per number, which reduces the memory and bandwidth to store and move them. We infer these are the vectors the index holds for each unit; the post does not say so, and gives no bit width.

**Asynchronous preparation.** [Indexing and other preparation happen before a request arrives](https://engineering.fb.com/2026/12/04/ml-applications/meta-long-memory-search/), so none of it sits on the latency-critical path.

We infer that the ranking request never pays for summarising or encoding history. It pays only for the search. The post does not say how often the index is refreshed, or how stale a unit can be when it is read.

## Step 2: a query per ad request, answered by nearest-neighbour search

The ads system ranks [a large number of candidate ads for every request within a tight latency budget](https://engineering.fb.com/2026/12/04/ml-applications/meta-long-memory-search/), and the search must fit inside it. The post gives no figure for that budget.

Each ad request builds a query that encodes [recency, user cohort, ad category and interest topics](https://engineering.fb.com/2026/12/04/ml-applications/meta-long-memory-search/). A query can lean towards topical relevance or towards recency. We infer that this is why the query depends on the ad and not only on the person. The history that matters for a camping-gear ad is not the history that matters for a phone.

The fourth lever answers the query. [History is indexed in a vector database](https://engineering.fb.com/2026/12/04/ml-applications/meta-long-memory-search/), so retrieval finds strong matches quickly without scanning a person's full history for each request. Nearest-neighbour search returns the stored vectors closest to the query vector. The post does not name the index type, or say whether the search is exact or approximate.

This is the step that changes how cost grows. A longer LastN window makes every request carry more history. A search makes every request carry only what it retrieves, however long the history behind it grows.

If you know Meta's ads pipeline, this is not the retrieval stage. [Andromeda](/ai-ml-systems/meta-andromeda-ads-retrieval/) retrieves candidate ads for ranking. Long Memory Search retrieves a person's history for the ranking model that scores those ads.

## Step 3: Maximal Marginal Relevance picks a diverse set

Nearest-neighbour search has a blind spot. The closest matches to a request are often [near-copies of the same recent interest](https://engineering.fb.com/2026/12/04/ml-applications/meta-long-memory-search/): relevant, but adding little, and they crowd out older signals.

Meta's answer is Maximal Marginal Relevance (MMR), a reranking method from [a paper Meta links](https://dl.acm.org/doi/10.1145/290941.291025). MMR scores each candidate on [two things](https://engineering.fb.com/2026/12/04/ml-applications/meta-long-memory-search/). One is how well it fits the current decision, judged against both the person's current interests and the ad being ranked. The other is how different it is from the items already picked. A candidate that closely duplicates one already in the set is penalised, even if it is relevant on its own.

A worked example, with our numbers and a simplified score of our own; Meta publishes no formula. Score each candidate as half its relevance, minus half its similarity to the closest unit already picked. Three weekly units compete for two slots:

| Unit | Relevance | Similarity to A |
|---|---|---|
| A: running shoes, last week | 0.90 | (picked first) |
| B: running shoes, the week before | 0.88 | 0.95 |
| C: hiking boots, five months ago | 0.60 | 0.10 |

A goes first, on relevance alone. Then B scores 0.44 − 0.475 = −0.035, and C scores 0.30 − 0.05 = 0.25. C takes the second slot. Nearest-neighbour order alone would have picked B.

That is the coverage Meta describes. A recent interest, a recurring one and a longer consideration cycle can [all be represented](https://engineering.fb.com/2026/12/04/ml-applications/meta-long-memory-search/), each a different reason a person might care about an ad.

## Step 4: retrieved history reaches ranking, and training

Both uses [share a common pipeline but target different stages](https://engineering.fb.com/2026/12/04/ml-applications/meta-long-memory-search/). We infer the dotted line in our diagram, from the index to replay, from that shared pipeline. The post does not say replay reads the same index.

**At serving time**, ranking models read the retrieved historical embeddings as [additional features](https://engineering.fb.com/2026/12/04/ml-applications/meta-long-memory-search/). Meta's example: a recurring interest can inform a ranking decision months later while staying grounded in the current request. The post does not say how the model combines these features with its other inputs.

**At training time**, the same machinery fights catastrophic forgetting. Meta can [retrieve older training examples and replay them in a second training pass](https://engineering.fb.com/2026/12/04/ml-applications/meta-long-memory-search/), so the model keeps useful older patterns without reprocessing a person's entire history.

The two halves need each other. Training teaches the model when long-horizon signals matter. Retrieval makes those signals available at ranking time. A model never trained on old patterns would not know what to do with a retrieved one. We infer that this is why Meta ships both, not serving-side retrieval alone.

## What it costs: an index per person, and weeks instead of days

The first cost is the index itself. History must be [summarised, quantized and indexed before a request arrives](https://engineering.fb.com/2026/12/04/ml-applications/meta-long-memory-search/). Meta keeps that off the request path. We infer it still spends storage and background compute for people who may never see an ad that needs it. The post publishes no storage or refresh figures.

The second cost is resolution. Weekly units [summarise](https://engineering.fb.com/2026/12/04/ml-applications/meta-long-memory-search/) seven days into one entry, and quantization stores each number in fewer bits. Both trade detail for size. We infer that a day-level pattern, such as a burst of interest on one weekend, reaches the model only as part of its week.

The third is a ranking path with more moving parts. A request now depends on an index built elsewhere, at another time. Meta says the four levers have [kept retrieval at minimal overhead](https://engineering.fb.com/2026/12/04/ml-applications/meta-long-memory-search/), but does not say what happens when the index is late or missing. We infer the model must still rank with nothing retrieved, much as LastN would.

The fourth is tuning. We infer that MMR's balance between relevance and diversity, and the query's lean towards topic or recency, are choices someone must set and keep right. The post does not say how Meta sets them.

## The evidence: a 1% CTR lift, and what the post leaves out

The headline result is a [1% click-through rate (CTR) lift for ads on Facebook Feed and Reels](https://engineering.fb.com/2026/12/04/ml-applications/meta-long-memory-search/). CTR is the share of ad impressions that get a click. The post also reports a [1.2% lift in conversion rate](https://engineering.fb.com/2026/12/04/ml-applications/meta-long-memory-search/), without naming its surface.

The efficiency claim has two wordings. The opening says [5 to 10 times more efficient on compute than linear history scaling](https://engineering.fb.com/2026/12/04/ml-applications/meta-long-memory-search/). The impact section says the system beats linear history scaling on normalised entropy (NE) in its CTR and conversion models. With system improvements, Meta says it [delivers "5-10x better modeling ROI"](https://engineering.fb.com/2026/12/04/ml-applications/meta-long-memory-search/) at minimal end-to-end serving overhead. NE is, in Meta's caption, [an offline metric for model performance](https://engineering.fb.com/2026/12/04/ml-applications/meta-long-memory-search/), where lower is better.

The gaps are wide. The post gives no baseline CTR, no measurement period, no value of N, no history length, no latency budget and no storage cost. It does not say which ranking models use the system, or whether the 1% is measured against LastN or another baseline. It does not split the gain between serving-time features and training-time replay.

The post shows a design and a result in production. It does not give enough to reproduce the result or price the index.

## What history-as-retrieval makes possible

Today Long Memory Search feeds [major ads ranking models](https://engineering.fb.com/2026/12/04/ml-applications/meta-long-memory-search/) at serving time and in training. Next, Meta plans to bring long history into [user sequence models](https://engineering.fb.com/2026/08/05/ml-applications/from-user-sequences-to-scaling-laws-a-multi-stage-architecture-for-metas-ads-ranking/) and to [condense long histories into fixed-length sequences](https://engineering.fb.com/2026/12/04/ml-applications/meta-long-memory-search/), at both the raw-event and learned-representation levels. It also lists longer histories and seasonal patterns that recur year over year.

The lesson travels past ads. If your model reads a user's history (a feed, a search ranker, a support assistant), a recency cutoff is a cost decision disguised as a modelling one. You can measure it: compare the cutoff against a retrieved set of the same size, and watch which old items the retrieval picks. Build the index off the request path, so the request pays only for the search. Pick for diversity, not only closeness, so one recent interest cannot fill every slot.

The cost is a second system to run, and a summary that hides detail. What could go right is a model whose memory grows with a person's history while each request stays the same size. Meta's own conclusion: to scale recommendation quality, larger models and longer raw sequences [are not the only options](https://engineering.fb.com/2026/12/04/ml-applications/meta-long-memory-search/).

## Sources

- [Meta Long Memory Search Modeling: How Meta Is Scaling Extended History Context for Ads Recommendation Modeling](https://engineering.fb.com/2026/12/04/ml-applications/meta-long-memory-search/), Xiaoyu Chen, Ruichen Wang and others, Meta Engineering, 4 December 2026
- [Sequence learning: A paradigm shift for personalized ads recommendations](https://engineering.fb.com/2024/11/19/data-infrastructure/sequence-learning-personalized-ads-recommendations), Sri Reddy, Habiya Beg, Arnold Overwijk and Sean O'Byrne, Meta Engineering, 19 November 2024
- [Meta's Generative Ads Model (GEM): The Central Brain Accelerating Ads Recommendation AI Innovation](https://engineering.fb.com/2025/11/10/ml-applications/metas-generative-ads-model-gem-the-central-brain-accelerating-ads-recommendation-ai-innovation/), Huayu Li and others, Meta Engineering, 10 November 2025
- [From User Sequences to Scaling Laws: A Multi-Stage Architecture for Meta's Ads Ranking](https://engineering.fb.com/2026/08/05/ml-applications/from-user-sequences-to-scaling-laws-a-multi-stage-architecture-for-metas-ads-ranking/), Steven De Gryze and others, Meta Engineering, 5 August 2026
- [The Maximal Marginal Relevance paper Meta links](https://dl.acm.org/doi/10.1145/290941.291025), ACM Digital Library, DOI 10.1145/290941.291025

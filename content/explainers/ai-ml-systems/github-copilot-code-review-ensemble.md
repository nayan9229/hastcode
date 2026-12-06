---
# Skeleton from Lead l4dxebkm (GitHub availability reports), picked 2026-12-06.
# Drafted per docs/editorial/case-study-writing-guide.md; the Author's check list
# goes with the draft. published and reviewed are the pick time in India (make daily may move them to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "Copilot code review: how GitHub combines several AI reviewers"
description: "Copilot code review merges cheaper AI reviewers by vote or agent: more bugs caught until blind spots overlap, at about 6× the cost per tier."
kind: case-study
vertical: ai-ml-systems
tags: ["code-review", "llm", "ai-agents", "ensembles", "github"]
published: "2026-12-06T17:55:14+05:30"
verified: 2026-12-06
reviewed: "2026-12-06T18:08:11+05:30"
author: mira-vance
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: system-name.png
# hero_alt: "What the image shows"
# Optional: related Explainer slugs and extra sources (title + url).
# related: [metastable-failures]
---

GitHub's most thorough Copilot code review, the Max tier, [runs eight reviewers on three models at once](https://blog.github.com/ai-and-ml/github-copilot/more-agents-fewer-blind-spots-inside-github-copilot-code-review/#new-review-tiers), then hands everything they found to one more agent to reconcile. The bet behind it is arithmetic: at a fixed price, GitHub writes, ["several smaller, independent reviewers using complementary models"](https://blog.github.com/ai-and-ml/github-copilot/more-agents-fewer-blind-spots-inside-github-copilot-code-review/) often beat one reviewer on a stronger model. This is how that ensemble works, where its arithmetic breaks, and what its three tiers cost in money, minutes and missed bugs.

## TL;DR

- Copilot code review [runs several AI reviewers on one pull request and merges their findings into one review](https://blog.github.com/ai-and-ml/github-copilot/more-agents-fewer-blind-spots-inside-github-copilot-code-review/#cohesive-reviews), either by a vote threshold or by an agent that reconciles them.
- GitHub built it because one reviewer catches a given bug on some runs and misses it on others, and [each model has its own blind spots](https://blog.github.com/ai-and-ml/github-copilot/more-agents-fewer-blind-spots-inside-github-copilot-code-review/#same-model-and-mixed-model-reviews).
- If one reviewer catches a bug with probability p, n independent reviewers catch it with probability 1 − (1 − p)^n. Shared blind spots break the "independent", which is why mixing models beats repeating one.
- The price is money and time: median cost per review [rises from $0.19 (Lite) to $1.18 (Balanced) to $7.90 (Max)](https://blog.github.com/ai-and-ml/github-copilot/more-agents-fewer-blind-spots-inside-github-copilot-code-review/#how-much-do-the-tiers-cost), and Max takes 12.4 minutes at the median. The surprise: Balanced, not Max, posts the highest precision, the share of findings that are real.

## Many reviewers in, one review out

The diagram is ours, redrawn from the text of GitHub's post; GitHub's own charts are in [the original](https://blog.github.com/ai-and-ml/github-copilot/more-agents-fewer-blind-spots-inside-github-copilot-code-review/). A pull request goes to n reviewers at once. Every tier uses [the same tools and review prompt](https://blog.github.com/ai-and-ml/github-copilot/more-agents-fewer-blind-spots-inside-github-copilot-code-review/#next-review-effort-that-fits-the-change); the tier sets how many reviewers run, on which models, and how their findings merge.

```mermaid
%% title: How Copilot code review turns several reviewers into one review (redrawn from GitHub's description)
flowchart TD
  PR["Pull request: every tier uses the same tools and review prompt"]
  subgraph Panel["Step 1: independent reviewers, run in parallel"]
    R1["Reviewer 1"]
    R2["Reviewer 2"]
    Rn["Reviewer n, on the same model or another provider's"]
  end
  PR --> R1
  PR --> R2
  PR --> Rn
  Merge{"Merge strategy set by the tier"}
  R1 --> Merge
  R2 --> Merge
  Rn --> Merge
  Merge -->|"Lite"| Vote["Step 2a, voting: deduplicate, count votes, suppress findings below a threshold"]
  Merge -->|"Balanced and Max"| Agg["Step 2b, agentic aggregation: one agent reconciles, resolves disagreements, double-checks"]
  Vote --> Review["One cohesive review on the pull request"]
  Agg --> Review
```

Top to bottom: Step 1 is the parallel reviewers and the probability argument for them, followed by why shared blind spots weaken it. Step 2a is voting, the merge Lite uses. Step 2b is agentic aggregation, the merge Balanced and Max use. The sections after that cover the tiers, their cost and GitHub's evidence.

## Why one AI reviewer is not enough

GitHub frames the job as three demands. Agents write more code, and every pull request still needs review. An AI reviewer must [find real bugs without burying them in false alarms](https://blog.github.com/ai-and-ml/github-copilot/more-agents-fewer-blind-spots-inside-github-copilot-code-review/), while holding latency and cost in check. The demands pull against each other: more findings usually means more noise to read.

A single reviewer is also unreliable in a particular way. GitHub's example is a reviewer with [a 60% chance of flagging a given bug](https://blog.github.com/ai-and-ml/github-copilot/more-agents-fewer-blind-spots-inside-github-copilot-code-review/#why-does-this-work-a-simple-example). It catches the bug on some runs and misses it on others, on the same code. We infer that this is the weakness an ensemble exploits: a miss that is random can be fixed by asking again.

The second weakness is not random. GitHub writes: ["Each model also has biases shaped by its training."](https://blog.github.com/ai-and-ml/github-copilot/more-agents-fewer-blind-spots-inside-github-copilot-code-review/#same-model-and-mixed-model-reviews) Models have particular strengths in review but also specific blind spots, and some bugs stay hard for a given model to flag however many times it reviews. Asking again does not help.

The post does not describe how Lite and Balanced were built before this rebuild, so it offers no before-and-after comparison.

## The options: a stronger model, more runs, or a mix

The post compares three ways to spend one review budget.

The first is one reviewer on a stronger model. GitHub's finding is that, at the same price, several smaller independent reviewers ["often outperform a single reviewer powered by a stronger model."](https://blog.github.com/ai-and-ml/github-copilot/more-agents-fewer-blind-spots-inside-github-copilot-code-review/)

The second is to run one model several times. It helps, then flattens: ["We start to see diminishing returns after the third run."](https://blog.github.com/ai-and-ml/github-copilot/more-agents-fewer-blind-spots-inside-github-copilot-code-review/#same-model-and-mixed-model-reviews)

The third is to mix models. GitHub measured this on [ReviewBench](https://review-bench.ai/), its open benchmark of [219 pull requests from 187 public repositories](https://github.blog/ai-and-ml/github-copilot/reviewbench-an-open-benchmark-for-ai-code-review/). It compared GPT-6.1 Sol and Claude Opus 5.5, both at high reasoning, alone and combined. At $3 per pull request, allowing a mix raised the share of critical bugs caught [from 61.3% to 66.2%](https://blog.github.com/ai-and-ml/github-copilot/more-agents-fewer-blind-spots-inside-github-copilot-code-review/#same-model-and-mixed-model-reviews), a gain of 4.9 percentage points. The chart's alt text gives an estimated 4.70 points; the body text says 4.9.

We infer the deciding argument. Copilot code review [can draw on models from different providers](https://blog.github.com/ai-and-ml/github-copilot/more-agents-fewer-blind-spots-inside-github-copilot-code-review/#same-model-and-mixed-model-reviews), so at equal spend a second provider's model buys coverage that a fourth run of the first model cannot.

## Step 1: parallel reviewers, and the 1 − (1 − p)^n bet

The ensemble rests on a short probability argument. Take GitHub's reviewer that flags a given bug with p = 0.6. Run two copies [independently and in parallel](https://blog.github.com/ai-and-ml/github-copilot/more-agents-fewer-blind-spots-inside-github-copilot-code-review/#why-does-this-work-a-simple-example), and the chance that at least one flags it rises to 84%, at double the cost. Three copies reach 94%, at triple the cost.

The general form, for n independent reviewers, is 1 − (1 − p)^n. Each reviewer misses with probability 1 − p. All n miss together with probability (1 − p)^n. Every other outcome is a catch, because only one reviewer needs to find the bug. Four reviewers at p = 0.6 reach about 97% (our arithmetic).

Parallel runs keep the wait short, but not free. The slowest reviewer [sets the wait](https://blog.github.com/ai-and-ml/github-copilot/more-agents-fewer-blind-spots-inside-github-copilot-code-review/#why-does-this-work-a-simple-example), so review time can rise modestly as n grows. Cost rises in full with every reviewer, while the catch rate gains less each time. By our arithmetic, the second reviewer adds 24 points, the third about 10 and the fourth about 4.

## Why shared blind spots cap what repeats can find

The formula depends on one word: independent. The post never says "correlated", but its blind-spot passage makes that argument, and we spell it out here. A blind spot means p is not one number. It is high for some bugs and near zero for others, and runs of the same model share the zeros. Three runs of one model are not three independent reviewers.

A worked example, with our numbers, not GitHub's. A model flags 60% of bugs per run on average. For 80 bugs in 100 it catches each with p = 0.75. The other 20 sit in its blind spot, at p = 0. The average is still 0.8 × 0.75 = 0.6.

Three runs catch 1 − 0.25³ ≈ 98.4% of the 80 visible bugs. That is about 79 of all 100, where the independent formula promised 94. No number of runs passes 80, because every run misses the same 20 bugs.

Only a reviewer that sees some of those 20 can raise that ceiling. That is what a second model adds: different training, so different blind spots. We read GitHub's diminishing returns after the third run, and its 4.9-point gain from mixing, as this ceiling showing up in measurement. The post does not measure how often its reviewers miss the same bug.

## Step 2a: voting keeps what enough reviewers agree on

Several reviewers produce several lists, with overlaps and contradictions. Copilot merges them into [one cohesive review](https://blog.github.com/ai-and-ml/github-copilot/more-agents-fewer-blind-spots-inside-github-copilot-code-review/#cohesive-reviews) by deduplicating findings and removing false positives. Lite does it by voting. Duplicates are grouped, votes counted, and ["Findings with fewer votes than a set threshold are suppressed"](https://blog.github.com/ai-and-ml/github-copilot/more-agents-fewer-blind-spots-inside-github-copilot-code-review/#cohesive-reviews). Deduplication needs only one-shot calls to a large language model (LLM), so voting is fast and cheap.

[GitHub's example](https://blog.github.com/ai-and-ml/github-copilot/more-agents-fewer-blind-spots-inside-github-copilot-code-review/#cohesive-reviews) has three reviewers on a change to `src/catalog/service.py`. All three flag cache expiry in the wrong units, a real bug. Two flag stale cache data after a product rename, also real. One flags a crash on missing products, a false alarm: the unchanged `src/api/products.py` already returns a 404. Precision is the share of kept findings that are real; recall is the share of real bugs kept.

| Vote threshold | Real bugs kept | False alarms kept | Precision | Recall |
|---|---|---|---|---|
| 1 | 2 | 1 | 67% | 100% |
| 2 | 2 | 0 | 100% | 100% |
| 3 | 1 | 0 | 100% | 50% |

GitHub names the catch: ["The challenge is choosing the right threshold, which can vary between pull requests."](https://blog.github.com/ai-and-ml/github-copilot/more-agents-fewer-blind-spots-inside-github-copilot-code-review/#cohesive-reviews) Voting also pulls against Step 1, which needs only one reviewer to find a bug. With our numbers, four independent reviewers at p = 0.6 keep about 97% of bugs at threshold 1, 82% at 2 and 48% at 3. The post does not publish Lite's threshold.

## Step 2b: an agent reconciles the findings instead

Balanced and Max replace the vote with agentic aggregation: one agent [reconciles all the findings into one review](https://blog.github.com/ai-and-ml/github-copilot/more-agents-fewer-blind-spots-inside-github-copilot-code-review/#cohesive-reviews). It can curate and refine findings, resolve disagreements between reviewers and double-check accuracy. In the catalog example, GitHub says an aggregator that checked `src/api/products.py` could drop the false alarm and keep both real bugs, at the cost of a longer, more expensive review.

The false alarm is false because of a file the pull request did not change. An agent that reads that file can disprove the finding, where a vote can only count it. We infer that, for the same reason, a real bug that only one reviewer found can survive. The post does not list the aggregator's tools.

The price is time and money: aggregation takes longer and costs more. In GitHub's experiments it ["produced higher-quality findings"](https://blog.github.com/ai-and-ml/github-copilot/more-agents-fewer-blind-spots-inside-github-copilot-code-review/#cohesive-reviews), and GitHub calls voting useful when cost and latency are tight. Meta's [Catching JiTTests](/ai-ml-systems/meta-jittesting/) face the same filtering problem from the testing side, combining several models' ratings to weed out false positives.

One risk the post does not discuss, which we infer: the aggregator is a single model again. A finding it misjudges can be dropped even when several reviewers agreed on it.

## The three tiers, reviewer by reviewer

GitHub [rebuilt Lite and Balanced and launched Max](https://blog.github.com/ai-and-ml/github-copilot/more-agents-fewer-blind-spots-inside-github-copilot-code-review/#new-review-tiers) on these two ideas:

| Tier | Reviewers | Merge |
|---|---|---|
| Lite | 4 × GPT-5.6 Luna | Voting |
| Balanced | 3 × GPT-6.1 Sol | Agentic aggregation by GPT-6 Astra |
| Max | 4 × GPT-6.1 Sol, 2 × Claude Opus 5.5, 2 × GPT-6 Astra | Agentic aggregation by GPT-6.1 Sol |

The configurations were developed on ReviewBench, then tested in several rounds of online experiments on internal and external traffic. Only Max's panel mixes models, so it is the one tier that applies the blind-spot argument.

A team chooses the tier. The changelog that launched Max [in public preview on 28 October 2026](https://github.blog/changelog/2026-10-28-copilot-code-review-merge-with-confidence-with-max-and-approvals) lets you pick it for one pull request from the Reviewers bar. You can also set a default for a repository, organization or enterprise, and admins can cap the highest level allowed. GitHub's docs make Balanced [the default](https://docs.github.com/en/copilot/concepts/agent-capabilities/agent-powered-workflows-and-operations/code-review). [An Adaptive setting](https://docs.github.com/en/copilot/concepts/agent-capabilities/agent-powered-workflows-and-operations/code-review), also in public preview, lets Copilot choose the tier within that cap.

## What it costs: about 6× per tier, and up to 20 minutes

Each tier has a price band, with [target costs rising roughly 6× from one tier to the next](https://blog.github.com/ai-and-ml/github-copilot/more-agents-fewer-blind-spots-inside-github-copilot-code-review/#how-much-do-the-tiers-cost). These are the measured figures per review, [from the online experiments](https://blog.github.com/ai-and-ml/github-copilot/more-agents-fewer-blind-spots-inside-github-copilot-code-review/#how-long-does-each-tier-take):

| Per review | Lite | Balanced | Max |
|---|---|---|---|
| Median cost | $0.19 | $1.18 | $7.90 |
| Mean cost | $0.27 | $1.50 | $9.27 |
| Median time | 3.8 min | 3.9 min | 12.4 min |
| 90th percentile time | 7.3 min | 7.8 min | 20.0 min |

By our arithmetic, a median Max review costs about 42 times a median Lite one. GitHub's docs give [estimated consumption in AI credits](https://docs.github.com/en/copilot/concepts/agent-capabilities/agent-powered-workflows-and-operations/code-review#estimated-consumption): approximate averages of $0.25, $1.50 and $10, with Max ranging from $1.50 to $25. Consumption generally grows with pull request size and custom instructions.

Lite and Balanced take about the same time. We infer that Max's jump comes from its eight-reviewer panel, since the slowest of eight sets the wait. The last cost is reading: Max leaves about two findings per review, against 1.1 to 1.2 for the others. GitHub's rule for when that pays: ["It’s worth using it where a missed bug would typically cost more than the review."](https://blog.github.com/ai-and-ml/github-copilot/more-agents-fewer-blind-spots-inside-github-copilot-code-review/#how-much-do-the-tiers-cost)

## The evidence: 1.4 million pull requests, with caveats

GitHub measured Lite and Balanced on [1.4 million pull requests, external ones included, from 16 September to 7 October](https://blog.github.com/ai-and-ml/github-copilot/more-agents-fewer-blind-spots-inside-github-copilot-code-review/#how-we-measure). Max ran on 30,000 internal reviews within GitHub and Microsoft, from 2 to 7 October.

| Online result | Lite | Balanced | Max |
|---|---|---|---|
| Precision | 69% | 75% | 73% |
| Recall | 57% | 61% | 67% |
| F1, the harmonic mean of the two | 62 | 67 | 69 |
| Findings per review | 1.24 | 1.14 | 2.01 |
| High-severity findings per review | 0.58 | 0.41 | 0.75 |

Max finds the most, which GitHub says was the goal. Balanced reports fewer issues than Lite, but [a larger share are worth fixing](https://blog.github.com/ai-and-ml/github-copilot/more-agents-fewer-blind-spots-inside-github-copilot-code-review/#what-is-the-difference-in-coverage-and-quality). An agent judged that developers addressed 59.9% of Lite's critical findings, 70.0% of Balanced's and 76.3% of Max's.

Read the gaps with the numbers. Max's column comes from a smaller internal population over six days, so the three columns are not like-for-like. Recall is estimated [against issues that other agents or humans flagged](https://blog.github.com/ai-and-ml/github-copilot/more-agents-fewer-blind-spots-inside-github-copilot-code-review/#how-we-measure). We infer that it is recall relative to those reviewers: a bug nobody found counts against no one. A separate agent labels severity, and an agent judges whether a comment was addressed. The post publishes no vote threshold, no measure of shared misses, and no test that separates the merge strategy from the models.

## What a panel of reviewers makes possible

GitHub calls the tiers ["a snapshot of where the tiers stand today"](https://blog.github.com/ai-and-ml/github-copilot/more-agents-fewer-blind-spots-inside-github-copilot-code-review/#just-a-starting-point) and plans to update each within its price range. It is working toward dynamic code review. That means dispatching reviewers from [a roster of review personas to parts of a pull request](https://blog.github.com/ai-and-ml/github-copilot/more-agents-fewer-blind-spots-inside-github-copilot-code-review/#next-review-effort-that-fits-the-change), with a frontier model only where a part needs one.

The lesson reaches past code review. If you run any LLM judge, checker or classifier, a second opinion is worth only the misses it does not share. Before adding a third run of one model, measure how often two runs miss the same item. If they mostly do, buy a different model instead.

Then choose the merge by budget. A vote is cheap, but it needs a threshold and drops bugs that only one reviewer found. An agent costs more and can read the evidence. Spend the expensive tier where a missed bug costs more than the review.

What could go right is review effort set like any other resource: fast and cheap while a change is moving, thorough before merge. Each level has a known price in money, minutes and findings to read.

## Sources

- [More agents, fewer blind spots: Inside GitHub Copilot code review](https://blog.github.com/ai-and-ml/github-copilot/more-agents-fewer-blind-spots-inside-github-copilot-code-review/), Alejandro Carderera de Diego and Timothée Defoin, The GitHub Blog, 30 November 2026
- [ReviewBench: An open benchmark for AI code review](https://github.blog/ai-and-ml/github-copilot/reviewbench-an-open-benchmark-for-ai-code-review/), Michelle Zhou and Alejandro Carderera de Diego, The GitHub Blog, 5 October 2026
- [ReviewBench](https://review-bench.ai/)
- [Copilot code review: Merge with confidence with Max and approvals](https://github.blog/changelog/2026-10-28-copilot-code-review-merge-with-confidence-with-max-and-approvals), GitHub Changelog, 28 October 2026
- [GitHub Copilot code review](https://docs.github.com/en/copilot/concepts/agent-capabilities/agent-powered-workflows-and-operations/code-review), GitHub Docs

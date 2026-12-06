---
# Skeleton from Lead dz5hdtaa (Shopify Engineering), picked 2026-12-06.
# Drafted per docs/editorial/case-study-writing-guide.md; the Author's check list
# is in the review queue. published and reviewed are the pick time in India (make daily may move them to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "TreeWalker: how Shopify scores related rows with one tree walk"
description: "Shopify's TreeWalker answers tree splits shared by a group once, not per row: 3.96x faster on delivery forecasts, and slower on small groups."
kind: case-study
vertical: ai-ml-systems
tags: ["tree-ensembles", "model-inference", "gradient-boosting", "rust", "shopify"]
published: "2026-12-04T17:55:15+05:30"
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

To show a shopper one delivery date, Shopify's model scores [one row per candidate date](https://shopify.engineering/treewalker), and every row walks the same trees, asking many of the same questions. Shopify's open-source engine, TreeWalker, asks each shared question once per group, and it scored the delivery model [3.96 times faster than Shopify's current delivery evaluator](https://shopify.engineering/treewalker) in internal measurements. This is how it shares that work, what it is measured against, and where it loses.

## TL;DR

- TreeWalker is Shopify's [open-source Rust inference engine for tree ensembles](https://shopify.engineering/treewalker). It scores a group of related rows, such as one package's candidate delivery dates, through a LightGBM or XGBoost model, and training does not change.
- Shopify built it because a delivery estimate scores [one row per forecast horizon, for each shipping method at checkout, inside a small latency budget](https://shopify.engineering/treewalker). Scoring each row alone repeats the same tree tests.
- It resolves splits on fixed features once per group. It sorts each varying feature once and sweeps its thresholds into reusable bitmasks. Then it walks each tree once, with a row mask that skips empty branches.
- The price is preparation: grouped traversal [lost to its own row-by-row walk in 33 Intel and 78 Arm configurations of a 712-configuration campaign](https://shopify.engineering/treewalker), mostly small groups. The surprise: on a credit model, varying 8 of 23 inputs [still left an 8.1 times speedup on Intel](https://shopify.engineering/treewalker).

## One walk per tree for a whole group of rows

The diagram is ours, redrawn from the text of Shopify's post; Shopify's own interactive figures are in [the original](https://shopify.engineering/treewalker). A group of rows enters at the top. Steps 1 to 3 prepare answers that every tree can reuse. Steps 4 and 5 run once per tree, for the whole group, and the result is one score per row. The sections below walk the steps in order, then turn to cost and evidence.

```mermaid
%% title: How TreeWalker scores one group of related rows (redrawn from Shopify's description)
flowchart TD
  Group["A group of related rows, such as 12 candidate delivery dates for one package"]
  Contract["Step 1: the caller declares which features vary; the rest are constant across the group"]
  Const["Step 2: resolve splits on constant features once, such as carrier and weight"]
  Masks["Step 3: sort each varying feature once, sweep its thresholds, keep one bitmask per repeated test"]
  subgraph Walk["Once per tree, for the whole group"]
    Split["Step 4: at a varying split, AND the active row mask with the prepared bitmask; skip an empty side"]
    Leaf["Step 5: a leaf adds its value to every active row's total"]
  end
  Out["Base score and output transformation, one score per row in its original position"]
  Group --> Contract --> Const --> Masks --> Split
  Split --> Leaf
  Leaf -->|"next tree"| Split
  Leaf --> Out
```

We draw Step 2 before Step 3 for clarity. The post describes both as per-group preparation and does not give their order.

## Why a delivery forecast repeats the same tree walks

Shopify shows predicted delivery dates in [agentic search results, product pages, checkout and the Shop app](https://shopify.engineering/treewalker), and the models must be fast enough to keep checkout fast. The main model is a discrete-time hazard model. For each future date, it gives the conditional probability of arrival, such as "given that it didn't arrive on Monday, what's the chance it will arrive on Tuesday?" ([Shopify](https://shopify.engineering/treewalker)). Those probabilities form the distribution that picks a date or a range.

So one forecast is many rows, one per horizon, all scored through the same tree ensemble. In Shopify's words, ["Shipment facts (like weight and carrier) stay fixed while the horizon and calendar features change."](https://shopify.engineering/treewalker) At checkout, each shipping method needs its own forecast, and all of them share one small latency budget.

A gradient-boosted tree ensemble is [many decision trees whose leaf scores add up](https://shopify.engineering/treewalker). Each tree follows tests from its root to a leaf, and the leaf adds a value to the row's running total. The model then adds a base score and applies an output transformation, such as a sigmoid for binary-logistic models. That can mean hundreds of short tree walks per row. Scored row by row, twelve dates for one 2 kg package each ask again whether the weight is over 1 kg.

The post gives no rows per package, no count of shipping methods and no latency budget in milliseconds.

## Compiling the trees answers a different question

The post and paper set TreeWalker against three ways to score a group.

- **Score every row on its own.** This is standard inference, which [treats rows independently](https://arxiv.org/abs/2610.03939) and ignores that they share feature values.
- **Compile the model.** [lleaves](https://github.com/siboehm/lleaves) compiles LightGBM models to machine code, and [TL2cgen](https://tl2cgen.readthedocs.io/en/latest/) generates compiled prediction code. Compilation [cuts execution overhead](https://shopify.engineering/treewalker); grouping asks which work can be shared across inputs. TL2cgen stays faster in [122 of the 712 Intel configurations](https://shopify.engineering/treewalker).
- **Group naively.** A version that copies row lists at each decision [would be slower than plain LightGBM](https://shopify.engineering/treewalker), Shopify writes.

The deciding idea is partial evaluation, which means [specialising on inputs known to be shared, then doing the varying-input work](https://shopify.engineering/treewalker). The paper states the mapping in one line: ["constant features are static, varying features dynamic."](https://arxiv.org/abs/2610.03939) The learned tests and leaf values stay as trained. So this is not an approximation or a smaller model: it is the same model, evaluated with less repeated work.

We infer that compiling and grouping could stack, since they remove different costs. The post does not show a compiled grouped engine.

## Step 1: the caller names the group and what varies

TreeWalker cannot find groups on its own. [The producer of the rows supplies the grouping](https://shopify.engineering/treewalker) and guarantees that constant features are equal across it. Shopify calls that a natural property of how the rows are built: a package keeps its carrier and weight as later dates are asked about.

The library holds the caller to it. Its builder [requires the list of varying features](https://github.com/Shopify/treewalker), so a forgotten list is an error, not a silent "every feature is constant". Groups can have any number of rows.

Shopify's teaching example is one package with twelve candidate dates, [July 4 to July 15](https://shopify.engineering/treewalker):

| Feature | Across the twelve rows |
|---|---|
| Carrier | A, fixed |
| Package weight | 2 kg, fixed |
| Horizon | 1 to 12, varies |
| Day of month | 4 to 15, varies |

Day of month is calendar data. Cross a month boundary and its values change, while horizon numbers do not.

We infer that the grouping belongs where rows are built. A feature declared constant that in fact differs within a group would get one shared answer, and some rows would get the wrong score.

## Step 2: shared splits are resolved once per group

In the example, all three small trees [first check whether the carrier is A and the weight is over 1 kg](https://shopify.engineering/treewalker). Every row has carrier A and weighs 2 kg. So TreeWalker resolves that shared prefix once per group and reuses the result across all three trees.

That is partial evaluation in one move. With the constant features fixed, each tree shrinks to the part that still depends on varying features. The paper proves the work divides into [three terms](https://arxiv.org/abs/2610.03939): the size of that constant-projected subtree, one leaf write per row, and the cost of preparing predicate masks.

By our count, scoring row by row asks that two-test prefix 36 times for this package, 12 rows times 3 trees. Grouped, it is asked once. The post does not say how many splits in the real delivery model test fixed features, so the real saving here is unknown.

## Step 3: varying splits become prepared bitmasks

A varying feature cannot be answered once, but a repeated test on it can. [At model load, TreeWalker finds repeated predicates and matching prefixes](https://shopify.engineering/treewalker). For each group, it sorts the values of each varying numeric feature once and sweeps the distinct thresholds to build reusable predicate masks. A question repeated across hundreds of trees then reuses one answer.

In the example, Trees A and B both ask whether the horizon is at most six days. [TreeWalker prepares that set once](https://shopify.engineering/treewalker), horizons 1 to 6, and both trees reuse it. Tree C tests "horizon ≤ 9" and gets its own mask.

Here are those masks as bits, row 1 on the left (our illustration):

| Test | Mask over 12 rows |
|---|---|
| Horizon at most 6 | 111111 000000 |
| Horizon at most 9 | 111111 111000 |
| Day of month at most 15 | 111111 111111 |

We infer why sorting comes first. Once a feature's values are in order, each threshold's mask is a prefix of that order, so one sweep yields every threshold's mask. [Wider groups need more mask words](https://shopify.engineering/treewalker); we infer twelve rows fit in one.

## Step 4: a row mask walks each tree once

TreeWalker tracks which rows are still in play with [a row mask, where "one bit records whether each row is active."](https://shopify.engineering/treewalker) At a varying split, it ANDs the active mask with the prepared mask. The matches go one way, and the rest of the active rows take the other. Rows keep their original positions, so each result returns to the right output.

Walk Tree A for the July 4 group. All twelve rows reach Tree A's horizon test, and [the group divides into two occupied subsets](https://shopify.engineering/treewalker): 111111 000000 and 000000 111111. The first six reach "weight > 3 kg", a constant test, and all go to the −0.5 leaf.

The other six reach "day of month ≤ 15". Its mask is all ones, so the AND leaves the same six rows, and the other side is empty. TreeWalker skips the empty sibling and continues without recursion, which Shopify calls the "unsplit shortcut". The AND also matters: it stops rows 1 to 6 [re-entering the branch](https://shopify.engineering/treewalker).

Move the first date to [July 23](https://shopify.engineering/treewalker) and horizons 7 to 12 cover July 29 to August 3. Now the node splits: July 29 to 31 reach +0.25, and August 1 to 3 reach +0.5. The model is the same; the group decides.

Nodes are compact, and [the preferred child sits next to its parent](https://shopify.engineering/treewalker), so execution runs as a loop along that path.

## Step 5: leaves still write every row

Grouping removes repeated tests, not outputs. A leaf [adds its value to every active row's total](https://shopify.engineering/treewalker). The July 4 example makes the same 36 leaf additions as row-by-row scoring, 12 rows times 3 trees, and keeps a separate total for each date.

| Horizons | Tree A | Tree B | Tree C | Total |
|---|---|---|---|---|
| 1 to 6 | −0.5 | −0.25 | +0.25 | −0.5 |
| 7 to 9 | +0.5 | +0.25 | +0.25 | +1 |
| 10 to 12 | +0.5 | +0.25 | −0.25 | +0.5 |

The totals and the Tree A and Tree B values are [Shopify's](https://shopify.engineering/treewalker). The post gives Tree C's leaves as plus or minus 0.25; the signs above are our arithmetic from its totals. A total is final only after every tree has added to it. Then the base score and output transformation apply per row, as usual.

## What it costs: preparation, small groups and more varying inputs

Preparation is not free. Sorting, sweeping and storing masks [cost time, especially for small groups](https://shopify.engineering/treewalker). Across a 712-configuration campaign, grouped traversal lost to its own full walk in 33 Intel and 78 Arm configurations, mostly small groups. On the survival datasets, one row per group came out at roughly parity.

More varying inputs means less to share. Shopify built [128 what-if variants of each UCI credit record](https://shopify.engineering/treewalker) and scored them with one LightGBM model over 23 features:

| Features varied | Intel | Arm |
|---|---|---|
| 1 | 15.2x | 9.2x |
| 2 | 12.8x | 8.4x |
| 4 | 10.3x | 7.4x |
| 8 | 8.1x | 6.2x |

Each figure is the speedup over TreeWalker's own full walk. Going from 1 to 8 varied features roughly halves it on Intel and cuts it by about a third on Arm.

Leaf writes stay per row, and wider groups need more mask words. Sharing [removes repeated decisions, not the outputs requested](https://shopify.engineering/treewalker).

The baseline that counts is yours. TL2cgen was faster in [122 of the 712 Intel configurations](https://shopify.engineering/treewalker), and Shopify says the useful comparison includes the engine an application already uses. Last, the caller owns the group contract from Step 1.

## The evidence: 3.96 times on delivery, measured as model scoring

The headline is [3.96 times faster than Shopify's current delivery evaluator](https://shopify.engineering/treewalker), with the same training, trees and results, in internal model-scoring measurements. The paper's abstract adds that for f64 models, outputs [match treelite GTIL up to tree-ordering roundoff](https://arxiv.org/abs/2610.03939).

The paper's wider numbers compare grouped execution with [TreeWalker's own row-independent walk](https://shopify.engineering/treewalker), same model layout, preparation included. On the SUPPORT and FLCHAIN survival datasets, the speedup rises from roughly parity at one row to 7.7 to 9.1 times at 104 to 128 rows. That was single-core on an Intel Xeon Platinum 8581C. On Arm (Google Axion), the abstract's matching figure is [5.5 to 6.0 times](https://arxiv.org/abs/2610.03939).

Shopify fits the curve as S(G) = (G + c) / (a + bG), with G the rows per group. The largest pointwise gap is [about 6.5%](https://shopify.engineering/treewalker), which Shopify calls fit error on the same observations, not a prediction. The code, measurements and figure code are in [the experiment archive](https://github.com/Shopify/treewalker/tree/neurips2026-final).

The gaps matter. These are model-scoring numbers, [not end-to-end service latency](https://shopify.engineering/treewalker). The post does not name the current evaluator, or say whether TreeWalker serves checkout today. It gives no latency in milliseconds, no rows per forecast and no tree count for the real model, only "many more" than three. The paper also tests Expedia hotel-search sessions, but the post reports no number for them.

## What grouped scoring makes possible

Delivery dates are the first case, and Shopify names two more. A click-through model that scores every result for one query has [fixed user and query context and varying result attributes](https://shopify.engineering/treewalker), and still needs one score per result. Scenario analysis that varies a few inputs forms a natural group.

The code is [open source under the MIT licence](https://github.com/Shopify/treewalker), as the Rust crate `treewalker-gbdt`. It loads Treelite v4 binary checkpoints, Treelite JSON and native LightGBM text models. Native XGBoost JSON goes through Treelite first.

You can test the idea on your own workload before installing anything. Count the rows a request scores through the same model. Count how many features differ between them. If you score dozens of rows that differ in a few features, grouping has room to work; at one or two rows, the preparation can cost more than it saves. Then time it against the engine you run today, preparation included, as Shopify did.

What could go right is a cheaper answer to a common shape. Checkout, search and what-if tools already build groups of related rows, and the trees already ask the same questions about them. Grouped scoring lets a team keep its trained model and pay, at inference, for what differs between rows rather than for what they share.

## Sources

- [TreeWalker: Avoiding redundant work across rows and trees](https://shopify.engineering/treewalker), Richard Newman and Durmus Karatay, Shopify Engineering, 2 December 2026
- [TreeWalker: Partial Evaluation for Grouped Tree-Ensemble Inference](https://arxiv.org/abs/2610.03939), Durmus Karatay and Richard Newman, arXiv 2610.03939 v2, 20 October 2026, accepted at NeurIPS 2026
- [Shopify/treewalker](https://github.com/Shopify/treewalker), GitHub repository and README, MIT licence
- [treewalker, tag neurips2026-final](https://github.com/Shopify/treewalker/tree/neurips2026-final), the paper's code, measurements and figure code
- [lleaves](https://github.com/siboehm/lleaves), GitHub repository
- [TL2cgen documentation](https://tl2cgen.readthedocs.io/en/latest/)

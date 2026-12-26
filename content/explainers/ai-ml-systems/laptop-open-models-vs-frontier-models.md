---
# Skeleton from Lead uz3mhpsk (epoch.ai), picked 2026-12-26.
# Written to docs/editorial/comparison-writing-guide.md. published and
# reviewed are the pick time in India (make daily may move them to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "Local open-weight vs frontier models for coding agents: lag by task"
description: "Laptop-sized open models trail frontier models by 5 to 7 months on agentic coding and 28 on factual recall: which agent work can move to a laptop."
kind: comparison
vertical: ai-ml-systems
tags: ["open-weight-models", "local-inference", "coding-agents", "quantization", "llm-benchmarks"]
published: "2026-12-26T23:25:15+05:30"
verified: 2026-12-27
reviewed: "2026-12-27T00:14:44+05:30"
author: mira-vance
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: option-a-vs-option-b.png
# hero_alt: "What the image shows"
# Optional: related Explainer slugs and extra sources (title + url).
related: [suffix-decoding]
---

On 18 December 2026 Meta released Muse Glimmer 1.5, a 30-billion-parameter open-weight model that fits on a 48 GB MacBook Pro. Epoch AI [scores it at 156.3](https://epoch.ai/data-insights/laptop-open-models-eci-gap) on the Epoch Capabilities Index (ECI), one scale built from many benchmarks. GPT-Ada, released three days later, set the frontier record at 177.4. On Epoch's data as of 21 December 2026, laptop-sized open models reach the frontier's level 11.2 months later on average. On single benchmarks the lag is 5 to 7 months for agentic coding and physics reasoning, and about 28 months for factual recall. Both are reasonable places to run a coding agent. So which work can move to the laptop, and which still needs the frontier model?

## TL;DR

- **A laptop-sized open model** is an open-weight model under 40 billion parameters, small enough to fit on a 48 GB MacBook Pro. The best, Muse Glimmer 1.5, [scores 156.3 on the ECI](https://epoch.ai/data-insights/laptop-open-models-eci-gap).
- **A frontier model** is whichever model holds the ECI record, called through a provider's API. On 21 December 2026 that is GPT-Ada at 177.4, a limited-access model.
- They differ most by task. Laptop-sized open models are [5.0 to 6.7 months behind](https://epoch.ai/data-insights/laptop-open-models-eci-gap) on Terminal-Bench 4.1, FrontierCode 2.0 and CritPt v2 (two of those figures are lower bounds), and 28.5 months behind on SimpleQA Verified.
- On the laptop, generation ran at 38.3 to 157.4 tokens per second on one M5 Pro task, and 4-bit weights cost 0.5 to 1.6 ECI points.
- We infer: move bounded coding and reasoning tasks to the laptop. Keep the hardest long-running work, and anything that leans on recalled facts, on the frontier model or behind retrieval.

## One coding-agent task, on the laptop and through a provider

Both options do one job for a coding agent, a program that works through a coding task in steps by calling a model and tools. They take the task and its context and return the next tokens, which the agent turns into an edit or a tool call. They differ in where the weights sit and who runs them.

The diagram follows one task down both paths. On the laptop, the agent calls a local inference engine. The engine holds the model's weights in the Mac's [unified memory](https://www.apple.com/macbook-pro/specs/), Apple's term, and generates tokens there. Epoch ran [a coding agent task of about an hour](https://epoch.ai/data-insights/laptop-open-models-eci-gap) this way on a 48 GB MacBook Pro (M5 Pro), each model in its own OhMyPi session, at 38.3 to 157.4 tokens per second. All three models it tried completed the coding portion within the hour; Epoch does not say how good the results were. Through a provider, the agent sends the same context to a hosted endpoint. The provider's servers run the model and return the tokens over the network.

```mermaid
%% title: One coding-agent task through a laptop-sized open model and through a hosted frontier model
flowchart LR
  subgraph L["Laptop-sized open model: 48 GB MacBook Pro (M5 Pro)"]
    L1["Coding agent sends task and context"] --> L2["Local inference engine: Splash or muse-inference"]
    L2 --> L3["Quantized or native weights, under 40B parameters, in unified memory"]
    L3 --> L4["Tokens generated on the laptop: 38.3 to 157.4 per second"]
    L4 --> L5["Agent applies the edit or tool call"]
  end
  subgraph F["Frontier model: a provider's hosted endpoint"]
    F1["Coding agent sends task and context"] --> F2["API request to the provider"]
    F2 --> F3["Provider's servers run the model"]
    F3 --> F4["Tokens returned over the network"]
    F4 --> F5["Agent applies the edit or tool call"]
  end
```

## Laptop-sized open models: capability you run yourself

A laptop-sized open model is optimising for running on your own machine; it pays in capability, which arrives months after the frontier has it. Meta introduced Muse Glimmer in August 2026, at 30 billion parameters and under an Apache 2.0 licence, as ["optimized for always-on local agent workflows"](https://research.meta.ai/blog/introducing-muse-glimmer-open-agentic-model).

Epoch draws the class as downloadable open-weight models ["defined as under 40 billion parameters"](https://epoch.ai/data-insights/laptop-open-models-eci-gap), small enough to fit on a 48GB MacBook Pro. We use Epoch's phrase, laptop-sized open models, for what the title calls local models. Its table lists twelve record-setters since April 2024, from phi-3-small at 116.1 to Muse Glimmer 1.5 at 156.3.

Quantization makes the fit possible. It stores each weight in fewer bits, which [cuts memory and speeds up decoding](https://blog.google/innovation-and-ai/technology/developers-tools/quantization-aware-training-gemma-4/). Meta's figures for Muse Glimmer show the scale: [over 55 GB at full precision, under 20 GB at approximately 4-bit precision](https://research.meta.ai/blog/introducing-muse-glimmer-open-agentic-model). Apple sells the M5 Pro MacBook Pro with [24GB, 48GB or 64GB of unified memory](https://www.apple.com/macbook-pro/specs/). Epoch priced the 48 GB configuration at [$3,299 as of 21 December 2026](https://epoch.ai/data-insights/laptop-open-models-eci-gap), and on it confirmed at least 256,000 tokens of usable context for Muse Glimmer 1.5, Inkling 2 Mini and Qwen4 35B-A3B.

A second technique raises generation speed. The August release ships with a small drafter model that proposes blocks of tokens for the main model to verify in parallel: speculative decoding, which our [suffix decoding Explainer](/ai-ml-systems/suffix-decoding/) walks through. Meta's chart shows [1.8 times the decode speed](https://research.meta.ai/blog/introducing-muse-glimmer-open-agentic-model#faster-generation-through-speculative-decoding) with it on an M5 Max.

## Frontier models: the highest score, run by a provider

A frontier model is optimising for the highest capability available; it pays in dependence on a provider and a price for every token. Anthropic's guidance on choosing a model states the aim: ["Use Claude Fable 5.2 for demanding reasoning and long-horizon agentic work"](https://platform.claude.com/docs/en/about-claude/models/overview).

Epoch's frontier is the record-setting model of any kind on the ECI, whoever makes it. [Its table](https://epoch.ai/data-insights/laptop-open-models-eci-gap) lists 24 since January 2024, from GPT-4 Turbo at 125.0 to GPT-Ada at 177.4 on 21 December 2026. Access is not guaranteed: "The frontier includes limited-access models, such as GPT-Ada". Leaving GPT-Ada out moves the average lag from 11.2 to 11.1 months.

Claude Fable 5.2 [set the record at 172.1](https://epoch.ai/data-insights/laptop-open-models-eci-gap) on 9 November 2026, and its documentation shows what the hosted path offers. Anthropic lists [a context window of 1M tokens and a maximum output of 128K tokens](https://platform.claude.com/docs/en/about-claude/models/overview#latest-models-comparison), at [$8 per million input tokens and $40 per million output tokens](https://platform.claude.com/docs/en/about-claude/pricing#model-pricing). Its models overview also gives model IDs for the Claude API, Amazon Bedrock, Google Cloud and Microsoft Foundry. The hardware is the provider's: you buy tokens, not a machine.

## Overall, laptop-sized open models trail by 11.2 months, and the gap is widening

Laptop-sized open models take 11.2 months on average to reach the frontier's level on the ECI, with a 90% confidence interval of 9.8 to 12.2 months, on [Epoch's data as of 21 December 2026](https://epoch.ai/data-insights/laptop-open-models-eci-gap). The average hides a trend. The gap was 6.3 months in January 2024 and is 16.2 months in December 2026.

The ECI ["combines scores from many different AI benchmarks into a single 'general capability' scale"](https://epoch.ai/benchmarks/eci). Epoch anchors it so that Claude 3.5 Sonnet is 130 and GPT-5 is 150, and warns that "Absolute ECI values are meaningless by themselves". Read differences and dates, not levels.

Epoch does not match model to model. It [fits a linear trend](https://epoch.ai/data-insights/laptop-open-models-eci-gap) through each class's record-setting models since January 2024. For each day it then takes how much later the under-40-billion trend reaches the frontier trend's level. The under-40-billion trend gains about 13.5 ECI points a year (90% CI 10.9 to 14.9). The frontier trend gains 17.2 (90% CI 16.6 to 17.8). The slower line falls further behind each year, which is why the gap widens.

One pair of records shows the scale. Muse Glimmer 1.5 reached 156.3 on 18 December 2026. The first frontier record above that was GPT-5.2 Pro's 157.2, on 11 December 2025: twelve months earlier, by our reading of [Epoch's tables](https://epoch.ai/data-insights/laptop-open-models-eci-gap). Today's record, 177.4, is 21.1 points higher.

The figure covers only models under 40 billion parameters; it says nothing about larger open-weight models. ECI scores also [may shift slightly](https://epoch.ai/benchmarks/eci) as Epoch re-estimates them.

## On coding and physics, the best laptop-sized model is five to seven months behind

Muse Glimmer 1.5 is the best laptop-sized open model on both agentic coding benchmarks Epoch tracks, and it holds the class's ECI record. It runs [6.4 months behind the frontier on Terminal-Bench 4.1 and at least 5.0 months behind on FrontierCode 2.0](https://epoch.ai/data-insights/laptop-open-models-eci-gap), as of 21 December 2026. Epoch's own laptop run used Meta's INT4 (4-bit integer) weights.

Epoch counts a frontier model as matched when the best laptop-sized model [matches or exceeds its score](https://epoch.ai/data-insights/laptop-open-models-eci-gap). On Terminal-Bench 4.1 the matched model is Claude Opus 4.8, from May 2026. On FrontierCode 2.0 it is GPT-5.6 Terra, from July 2026. The lag runs from the last day a matched model was still the best available to 21 December 2026.

Two of the figures are lower bounds. Several frontier models have no published FrontierCode 2.0 or CritPt v2 score, so the matched model is, in [Epoch's words](https://epoch.ai/data-insights/laptop-open-models-eci-gap), "the best one tested at that date, and the lag is a lower bound". An untested model may have reached the score sooner.

[CritPt v2](https://epoch.ai/benchmarks/critpt-v2) tests research-level physics problems. On it Qwen4 35B-A3B matches GPT-5, from August 2025, for a lag of at least 6.7 months. As of 22 December 2026, a day after the snapshot, Muse Glimmer 1.5 [had outscored Qwen4 35B-A3B](https://epoch.ai/data-insights/laptop-open-models-eci-gap) there, at 62.0%. Epoch computes no lag from it: the matching period has no published frontier scores.

The coding scores come from [Artificial Analysis leaderboards](https://epoch.ai/data-insights/laptop-open-models-eci-gap), which Epoch notes may test under different conditions or use undisclosed weight files.

## Factual recall follows parameter count, so it lags by 28 months

Small open models score low on SimpleQA Verified, where factual recall tracks how many parameters a model has, not how recently it was released. Across 29 open-weight models, [Epoch's regression](https://epoch.ai/data-insights/laptop-open-models-eci-gap) finds that the log of total parameters explains about 73% of the variance in score (r = 0.86, R² = 0.73). Release date explains about 2% (r = -0.13, R² = 0.02).

[SimpleQA Verified](https://epoch.ai/benchmarks/simple-qa-verified) is a set of 1,000 factual questions, created by Google and posed with no answer options. The best laptop-sized model on it, Qwen4 35B-A3B, [scores 12.9%](https://epoch.ai/data-insights/laptop-open-models-eci-gap). That is just above the 12.6% of Claude 3 Opus, from February 2024, and well below the 26.0% that Epoch dates to GPT-4o in August 2024. So the lag is 28.5 months, against 5 to 7 on the other three benchmarks.

Epoch reports the correlation and offers no mechanism. We infer two things it does not test. First, a newer model of the same size is unlikely to close this gap, because release date explains almost none of the scores. Second, the fix sits outside the weights: let the agent look a fact up, through search or retrieval, instead of recalling it.

A low recall score is not a low reasoning score. The same Qwen4 35B-A3B led the laptop-sized models on CritPt v2 on the snapshot date.

## Local generation ran at 38 to 157 tokens per second on one task

On one 48 GB MacBook Pro (M5 Pro), [Epoch measured](https://epoch.ai/data-insights/laptop-open-models-eci-gap) 38.3 to 157.4 tokens per second (tok/s) of generation across three models on one coding task.

| Model and weights | Inference engine | Generation speed | Wall clock | Generated tokens |
|---|---|---|---|---|
| Qwen4 35B QAT (quantization-aware training), third-party build | Splash 1.8.2 | 157.4 tok/s | 3m 56s | 33,531 |
| Inkling 2 Mini, native weights | Splash 1.8.2 | 71.9 tok/s | 16m 16s | 60,417 |
| Muse Glimmer 1.5 INT4 | muse-inference | 38.3 tok/s | 6m 40s | 15,024 |

Tokens per second is not time to finish. By our reading of the table, the slowest generator, Muse Glimmer 1.5, finished second because it wrote the fewest tokens: 15,024 against Inkling 2 Mini's 60,417. [Epoch's caveat](https://epoch.ai/data-insights/laptop-open-models-eci-gap) covers every row: "These measurements come from a single task and are not representative of every workload." The fastest row is "a third-party QAT build optimized for Splash, for speed benchmarking only", and Epoch reports no ECI for third-party quantizations.

For the hosted path, Anthropic's [models overview](https://platform.claude.com/docs/en/about-claude/models/overview#latest-models-comparison) gives no tokens-per-second figure: it rates Claude Fable 5.2's comparative latency "Moderate". You can buy speed, though. Anthropic's [fast mode](https://platform.claude.com/docs/en/about-claude/pricing#fast-mode-pricing) offers up to 2.5 times the output tokens per second for Claude Fable 5.2, at $16 and $80 per million input and output tokens.

## 4-bit weights cost little on the three comparisons Epoch ran

On Epoch's evidence, 4-bit weights lower benchmark scores by little or nothing. [Gemma 4 31B IT scores 145.9 on the ECI at full precision and 145.4](https://epoch.ai/data-insights/laptop-open-models-eci-gap) with Google's 4-bit weights. Muse Glimmer 1.5 scores 156.3 against 154.7 with Meta's INT4 weights, "a 1.6-point gap that is within the uncertainty of the two scores".

Google and Meta made theirs differently. Google used quantization-aware training (QAT), which ["integrates the quantization process directly into training"](https://blog.google/innovation-and-ai/technology/developers-tools/quantization-aware-training-gemma-4/) instead of quantizing the model after training, the approach called post-training quantization (PTQ). Meta's INT4 weights came from [quantization-aware distillation](https://epoch.ai/data-insights/laptop-open-models-eci-gap), Epoch says.

Epoch's third comparison is a PTQ build: the llama.cpp team's 4-bit build of Qwen3.8 27B, in llama.cpp's GGUF file format, against FP16 (16-bit floating point) weights. The 4-bit build scored higher on GPQA Diamond (91.9% against 89.2%) and Mock AIME (97.8% against 88.3%), lower on SimpleQA Verified (7.7% against 9.7%) and Chess Puzzles (15.0% against 18.0%), and the same on Mystery Game (17.0%). [Epoch's reading](https://epoch.ai/data-insights/laptop-open-models-eci-gap) is that it "shows no consistent penalty across the five sampled benchmarks".

Three comparisons are few, and [Epoch has no data](https://epoch.ai/data-insights/laptop-open-models-eci-gap) on other precisions. Its ECI scores are for full-precision weights, which it treats as the ceiling for a quantized build. We infer that your real gap is the measured lag plus whatever your own build loses. On the hosted path, we infer, the question does not arise: you call the model the provider serves.

## A laptop-sized model at Claude Fable 5's level is forecast for mid-2027

Epoch's forecast is the middle of 2027, with a 90% confidence interval of May to November 2027. In [its words](https://epoch.ai/data-insights/laptop-open-models-eci-gap), "we could see capabilities matching Claude Fable 5 in a laptop-sized open model around the middle of 2027", if the trend holds.

Muse Glimmer 1.5 stands at 156.3. Claude Fable 5 [set the frontier record at 163.6](https://epoch.ai/data-insights/laptop-open-models-eci-gap) on 9 June 2026, 7.3 points higher. At about 13.5 points a year, the under-40-billion trend covers 7.3 points in about six and a half months. That gives early July 2027 by our arithmetic, inside Epoch's interval.

The forecast rests on [assumptions Epoch states](https://epoch.ai/data-insights/laptop-open-models-eci-gap). It does not extrapolate the compute small models will need, and it assumes the same hardware will still run a model under 40 billion parameters in mid-2027. Epoch adds that changes in model sizes or laptop hardware could bring capability to some hardware sooner than others.

Matching Claude Fable 5 is not matching the frontier. The frontier trend [stood at 173.9](https://epoch.ai/data-insights/laptop-open-models-eci-gap) on 21 December 2026 and gains 17.2 points a year. By mid-2027 that puts the trend near 183, by our arithmetic: about 19 points above Claude Fable 5.

## Trade-offs

Each cell summarises a section above, where its source is linked. Epoch's figures are [as of 21 December 2026](https://epoch.ai/data-insights/laptop-open-models-eci-gap) unless a cell says otherwise.

| Question | Laptop-sized open model (under 40B, 48 GB Mac) | Frontier model (hosted) | Gap |
|---|---|---|---|
| Optimises for | Running on your own machine | Highest capability available | Capability for independence |
| Overall capability (ECI) | 156.3, Muse Glimmer 1.5 | 177.4, GPT-Ada, limited access | 11.2 months average (90% CI 9.8 to 12.2); 16.2 in December 2026 |
| Agentic coding (Terminal-Bench 4.1; FrontierCode 2.0) | Muse Glimmer 1.5 leads on both | Matched by Claude Opus 4.8 (May 2026); GPT-5.6 Terra (July 2026) | 6.4 months; 5.0 months (lower bound) |
| STEM reasoning (CritPt v2) | Qwen4 35B-A3B | Matched by GPT-5 (August 2025) | 6.7 months (lower bound) |
| Offline factual recall (SimpleQA Verified) | 12.9%, Qwen4 35B-A3B | 12.6%, Claude 3 Opus, February 2024 | 28.5 months |
| Generation speed | 38.3 to 157.4 tok/s, one task | No tokens-per-second figure; fast mode up to 2.5 times (Claude Fable 5.2) | No like-for-like figure |
| Cost of 4-bit weights (ECI) | 145.9 to 145.4 (Gemma 4 31B IT); 156.3 to 154.7 (Muse Glimmer 1.5) | Not a choice you make | 0.5 and 1.6 points |
| Usable context | At least 256,000 tokens | 1M tokens (Claude Fable 5.2) | About a quarter |
| Hardware and price | $3,299 MacBook Pro | $8 input, $40 output per million tokens (Claude Fable 5.2) | One purchase or a price per token |
| Reaching Claude Fable 5 (ECI 163.6) | Mid-2027 forecast (90% CI May to November 2027) | 9 June 2026 | About a year |

## Which to reach for, and when

Everything in this section is our inference from the figures above; Epoch makes no recommendation.

**Reach for a laptop-sized open model when** the work is bounded coding or reasoning that a frontier model of mid-2026 could do, and its context fits in 256,000 tokens. Agents then run "without connecting to an API provider", in [Epoch's words](https://epoch.ai/data-insights/laptop-open-models-eci-gap). Start with Muse Glimmer 1.5 at 4-bit, and time the whole task, not the tokens per second. You have outgrown it when tasks fail that a frontier model completes, or when answers rest on facts the model must recall.

**Reach for a frontier model when** the task is the hardest you have, runs long, needs up to 1M tokens of context, or depends on recalled knowledge with no retrieval behind it. On cost, $3,299 buys about 82 million output tokens from Claude Fable 5.2 at $40 per million, before any input tokens: our estimate, not Epoch's. You have outgrown it when most calls are routine edits a laptop-sized model completes, or when limited access keeps the newest model out of reach.

Having both changes the question from which model to which step. An agent can send routine steps to the laptop and escalate the rest. Our [Copilot Fusion Brief](/briefs/github-copilot-fusion-model-routing/) describes that cascade, where the stronger model runs only when a judge rejects a draft. Epoch's task-level lags show where to split the work today: coding and reasoning steps on one side, recall and the hardest work on the other.

## Sources

- Avery Yen, [Frontier AI performance arrives in laptop-sized open models approximately 11 months later](https://epoch.ai/data-insights/laptop-open-models-eci-gap), Epoch AI, 22 December 2026 (CC BY 4.0): summary, record and trend tables, Data, Analysis, Assumptions and limitations.
- Epoch AI, [Epoch Capabilities Index](https://epoch.ai/benchmarks/eci): definition, scale anchors and caveats.
- Epoch AI, [SimpleQA Verified](https://epoch.ai/benchmarks/simple-qa-verified) and [CritPt v2](https://epoch.ai/benchmarks/critpt-v2): benchmark descriptions.
- Meta, [Introducing Muse Glimmer: An Open Agentic Model That Runs on Your Device](https://research.meta.ai/blog/introducing-muse-glimmer-open-agentic-model), 10 August 2026: Optimized for Local Deployments, Fitting the Model on Your Device, Faster Generation Through Speculative Decoding.
- Olivier Lacombe and Omar Sanseviero, [Gemma 4 QAT models: Optimizing model compression for mobile and laptop efficiency](https://blog.google/innovation-and-ai/technology/developers-tools/quantization-aware-training-gemma-4/), Google, 5 June 2026: Keeping model quality while making them smaller.
- Anthropic, Claude Platform documentation: [Models overview](https://platform.claude.com/docs/en/about-claude/models/overview) (Latest models) and [Pricing](https://platform.claude.com/docs/en/about-claude/pricing) (Model pricing, Fast mode pricing).
- Apple, [MacBook Pro Technical Specifications](https://www.apple.com/macbook-pro/specs/): Memory.

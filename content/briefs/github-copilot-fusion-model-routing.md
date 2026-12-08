---
# From Lead cjppamsp (GitHub Engineering), picked 2026-12-08.
# Drafted per docs/editorial/brief-writing-guide.md. published is the pick time in India
# (make daily may move it to a Gap Day); make release keeps it (ADR-0012).
# verified: is the Author's alone (ADR-0007).
title: "Copilot Fusion's routing: a judge decides when the big model runs"
description: "GitHub's Copilot Fusion routes each turn by a versioned table. In a cascade, an efficient model drafts and a stronger one runs only if a judge rejects it."
tags: [llm, ai-agents, model-routing, github]
published: "2026-12-08T09:57:43+05:30"
verified: 2026-12-08
author: selin-ardent
source_url: "https://blog.github.com/ai-and-ml/copilot-fusion-1-among-coding-agents-at-one-third-the-cost/"
explainers: [github-copilot-code-review-ensemble, meta-thin-orchestrator]
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: event-name.png
# hero_alt: "What the image shows"
# Optional: related Explainer slugs and extra sources (title + url).
# related: [metastable-failures]
# sources: [{title: "The page's title", url: "https://example.com/page"}]
---

## What happened

On 7 December 2026, GitHub [made Copilot Fusion generally available](https://blog.github.com/ai-and-ml/copilot-fusion-1-among-coding-agents-at-one-third-the-cost/). A [versioned decision table](https://blog.github.com/ai-and-ml/copilot-fusion-1-among-coding-agents-at-one-third-the-cost/) picks each turn's plan from three patterns. Single uses one model. In a cascade, an efficient model drafts and a [read-only judge scores it from 1 to 5](https://blog.github.com/ai-and-ml/copilot-fusion-1-among-coding-agents-at-one-third-the-cost/); below 3, a stronger model repairs it. Critique adds up to three critics [from a different model family](https://blog.github.com/ai-and-ml/copilot-fusion-1-among-coding-agents-at-one-third-the-cost/). GitHub [reports](https://blog.github.com/ai-and-ml/copilot-fusion-1-among-coding-agents-at-one-third-the-cost/) Fusion Max ranks first of 17 agents on the [Artificial Analysis Coding Agent Index](https://artificialanalysis.ai/agents/coding-agents?routers=true) v2.1. It [costs $4.13 per task](https://blog.github.com/ai-and-ml/copilot-fusion-1-among-coding-agents-at-one-third-the-cost/), against $12.61 for Claude Code with Claude Opus 5.5 (max), on 4 December data. On Terminal-Bench 4.1, GitHub [reports](https://blog.github.com/ai-and-ml/copilot-fusion-1-among-coding-agents-at-one-third-the-cost/) a 71.2% resolution rate, 5.4 points ahead of Claude Code.

## Why it matters

Fusion makes the stronger model a fallback, not the default. In a cascade, it runs only when the judge rejects the efficient model's draft, and GitHub says [most turns run as Single](https://blog.github.com/ai-and-ml/copilot-fusion-1-among-coding-agents-at-one-third-the-cost/). We infer the costly call becomes the exception; GitHub publishes no escalation rate.

Critique fixes a different fault. GitHub's code review team found [each model has its own blind spots](https://blog.github.com/ai-and-ml/github-copilot/more-agents-fewer-blind-spots-inside-github-copilot-code-review/), so [mixing models catches what repeating one misses](github-copilot-code-review-ensemble). We infer Fusion takes critics from another family for that reason; its post does not say why.

The table is [data, not code](https://blog.github.com/ai-and-ml/copilot-fusion-1-among-coding-agents-at-one-third-the-cost/): policy rolls back without a code change. Meta's [thin orchestrator](meta-thin-orchestrator) also routes by fixed rules. If every step goes to your largest model, try a cheaper model's draft with a scored, read-only check, and log its escalation rate.

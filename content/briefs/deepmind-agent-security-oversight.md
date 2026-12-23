---
# From Lead 2dyxqur5 (Google DeepMind blog), picked 2026-12-23.
# published is the pick time in India (make daily may move it to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "DeepMind's agent security oversight: check actions, not the model"
description: "Google DeepMind now checks AI agent actions before they run, mostly in code, with an LLM judge for targeted tasks. The guard sits outside the model."
tags: [prompt-injection, ai-agents, security, google]
published: "2026-12-23T10:03:25+05:30"
verified: 2026-12-23
author: selin-ardent
source_url: "https://deepmind.google/blog/bringing-real-time-security-oversight-to-ai-agents/"
explainers: [prompt-injection, netflix-ai-agent-sandbox]
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: event-name.png
# hero_alt: "What the image shows"
# Optional: related Explainer slugs and extra sources (title + url).
# related: [metastable-failures]
# sources: [{title: "The page's title", url: "https://example.com/page"}]
---

## What happened

On 21 December 2026, Google DeepMind [described a security oversight agent](https://deepmind.google/blog/bringing-real-time-security-oversight-to-ai-agents/) that checks AI agent actions before they run, to resist prompt injection. Code [makes most decisions](https://deepmind.google/blog/bringing-real-time-security-oversight-to-ai-agents/); an LLM judge takes targeted tasks. It is [rolling out](https://deepmind.google/blog/bringing-real-time-security-oversight-to-ai-agents/) to Google Antigravity's Auto mode and Gemini app code execution. Auto mode [runs safe, reversible commands unprompted](https://antigravity.google/docs/cli/modes/#automatically-evaluate-commands-with-auto-mode) and asks before high-risk ones.

## Why it matters

We infer an LLM judge alone cannot reliably stop prompt injection: it reads the attacker's text. DeepMind says standalone AI monitors can ["get misled by hidden instructions"](https://deepmind.google/blog/bringing-real-time-security-oversight-to-ai-agents/).

| Stage | What it does | What injected text can change (we infer) |
|---|---|---|
| Proposed action | [Inspected before it runs](https://deepmind.google/blog/bringing-real-time-security-oversight-to-ai-agents/) | The proposal |
| Deterministic checks | [Code makes most decisions](https://deepmind.google/blog/bringing-real-time-security-oversight-to-ai-agents/) | Not the rule, only its input |
| LLM-as-judge | [Targeted tasks](https://deepmind.google/blog/bringing-real-time-security-oversight-to-ai-agents/) | Its answer, if it sees the text |
| State tracking (continuous) | Session file and data origins, to [help catch multi-step attacks](https://deepmind.google/blog/bringing-real-time-security-oversight-to-ai-agents/) | Not that record |
| Verdict | [Allow, Ask or Deny](https://deepmind.google/blog/bringing-real-time-security-oversight-to-ai-agents/) | Only via earlier stages |
| Early results | [4x fewer successful attacks](https://deepmind.google/blog/bringing-real-time-security-oversight-to-ai-agents/) than a purely AI-based monitor; with existing safeguards, [nearly 3x fewer successful injections](https://deepmind.google/blog/bringing-real-time-security-oversight-to-ai-agents/) than those alone (Gray Swan AI); [nearly 99%](https://deepmind.google/blog/bringing-real-time-security-oversight-to-ai-agents/) of live internal actions pass without interruption | — |

We infer the lesson [prompt injection](prompt-injection) teaches: a model that has read injected text cannot be trusted to refuse it. So the check belongs on the action, outside the model. [Netflix's agent sandbox](netflix-ai-agent-sandbox) draws that line at the operating system. If a model is your agent's only guard, move irreversible actions behind a check in code.

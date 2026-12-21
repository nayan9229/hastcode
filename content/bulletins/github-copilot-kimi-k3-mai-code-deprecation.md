---
# Skeleton from Lead kf5zfi6a (GitHub Changelog), picked 2026-12-21.
# published is the pick time in India; lead_published is the Lead's date,
# at most 72 hours before published. A Bulletin is never moved to a Gap
# Day (ADR-0015). Keep draft: true while bulletins_enabled is off.
# verified: is the Author's alone (ADR-0007).
title: "GitHub Copilot deprecates Kimi K3 and MAI-Code-1.1-Flash on Dec 18"
description: "Both models left every Copilot experience on 18 December 2026. Move pinned workflows; Business and Enterprise admins may need to enable alternatives."
tags: ["cloud-and-developer-tools", "github-copilot", "deprecations", "ai-models"]
published: "2026-12-21T10:13:28+05:30"
verified: 2026-12-21
lead_published: "2026-12-19T00:48:01+05:30"
author: tomas-eklund
source_url: "https://blog.github.com/changelog/2026-12-18-github-copilot-models-deprecated-on-december-18-2026/"
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: event-name.png
# hero_alt: "What the image shows"
---

## What changed

GitHub [deprecated Kimi K3 and MAI-Code-1.1-Flash on 18 December 2026](https://blog.github.com/changelog/2026-12-18-github-copilot-models-deprecated-on-december-18-2026/) in every GitHub Copilot experience: Copilot Chat, inline edits, ask and agent modes, and code completions. GitHub first [announced the deprecations](https://blog.github.com/changelog/2026-12-18-github-copilot-models-deprecated-on-december-18-2026/) on 13 and 17 November 2026. Kimi K3's date was [later moved to 18 December](https://blog.github.com/changelog/2026-12-18-github-copilot-models-deprecated-on-december-18-2026/), so both models share one final date.

| Deprecated model | Deprecated on | Suggested alternative |
|---|---|---|
| [Kimi K3](https://blog.github.com/changelog/2026-12-18-github-copilot-models-deprecated-on-december-18-2026/) | 2026-12-18 | Kimi K3.1 Pro |
| [MAI-Code-1.1-Flash](https://blog.github.com/changelog/2026-12-18-github-copilot-models-deprecated-on-december-18-2026/) | 2026-12-18 | MAI Code 2 Flash |

## Who is affected and what to do

Workflows and integrations pinned to either model need [moving to a supported model](https://blog.github.com/changelog/2026-12-18-github-copilot-models-deprecated-on-december-18-2026/), such as the alternative in the table. Copilot Business and Enterprise administrators may need to enable Kimi K3.1 Pro or MAI Code 2 Flash in the [Copilot model policies](https://blog.github.com/changelog/2026-12-18-github-copilot-models-deprecated-on-december-18-2026/). Once enabled, a model appears in the Copilot Chat model selector in VS Code and on github.com. [Nothing needs doing](https://blog.github.com/changelog/2026-12-18-github-copilot-models-deprecated-on-december-18-2026/) to remove the deprecated models. We infer that Copilot users who never selected either model can ignore this.

## Why it matters

A pinned model name is a dependency with an end date, like a runtime version. Kimi K3's date moved after it was first announced, so the latest changelog entry, not the first notice, sets the deadline. On Business and Enterprise plans, the alternative may stay unavailable until an administrator enables it. Check the model policy first, then switch the pinned workflows. This week, search your workflow and integration settings for both model names.

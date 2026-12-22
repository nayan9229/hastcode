---
# Skeleton from Lead fgfwnica (Cloudflare blog), picked 2026-12-22.
# published is the pick time in India; lead_published is the Lead's date,
# at most 72 hours before published. A Bulletin is never moved to a Gap
# Day (ADR-0015). Keep draft: true while bulletins_enabled is off.
# verified: is the Author's alone (ADR-0007).
title: "Cloudflare global rate limiting: one count across data centers"
description: "Cloudflare rate limiting rules can now count across data centers, in early access. ip.src rules are excluded, and spikes can overshoot the limit."
tags: ["cloud-and-developer-tools", "cloudflare", "rate-limiting", "waf"]
published: "2026-12-22T09:58:50+05:30"
verified: 2026-12-22
lead_published: "2026-12-21T19:30:00+05:30"
author: tomas-eklund
source_url: "https://blog.cloudflare.com/global-rate-limiting/"
# Optional: the slug of every Explainer the body links, and no other.
# explainers: [raft-leader-election]
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: event-name.png
# hero_alt: "What the image shows"
---

## What changed

Cloudflare's global rate limiting, [announced on 21 December 2026 at 14:00 UTC](https://blog.cloudflare.com/global-rate-limiting/), lets one Advanced Rate Limiting rule count requests across all data centers, not per data center. It is in [early access](https://blog.cloudflare.com/global-rate-limiting/). Each data center counts a request at once and [syncs deltas in the background](https://blog.cloudflare.com/global-rate-limiting/) through three tiers: proxy process, data center, region.

## Who is affected and what to do

| Limit | Value | Scope |
|---|---|---|
| [Opt-in](https://blog.cloudflare.com/global-rate-limiting/) | Tick *Use global rate limiting*, or drop `cf.colo.id` from `characteristics` | Per rule |
| [Excluded](https://blog.cloudflare.com/global-rate-limiting/) | `ip.src`, `cf.unique_visitor_id` | Per rule |
| [Counting](https://blog.cloudflare.com/global-rate-limiting/) | Asynchronous, sliding window | All data centers |
| [Promotion](https://blog.cloudflare.com/global-rate-limiting/) | Key hash seen in a second data center | Per counter key |
| [Fallback](https://blog.cloudflare.com/global-rate-limiting/) | The data center's own threshold | When sync lags or fails |
| [Overshoot](https://blog.cloudflare.com/global-rate-limiting/) | In sharp spikes; no bound stated | Global count |

We infer Advanced Rate Limiting customers whose rules count on non-IP fields, such as [an API key](https://blog.cloudflare.com/global-rate-limiting/), gain most: ask the account team, then opt in per rule. Rules on `ip.src` can ignore this: the post says [IP traffic usually stays in one data center](https://blog.cloudflare.com/global-rate-limiting/).

## Why it matters

Overshoot is the cost. We infer the global count is eventually consistent: in [sharp spikes](https://blog.cloudflare.com/global-rate-limiting/), extra requests pass before every data center sees the limit. Before, a limit of 10 requests per 10 seconds let [12 requests reach the origin](https://blog.cloudflare.com/global-rate-limiting/) from two data centers. Treat the global limit as a soft ceiling, and keep a hard quota at the origin. This week, list your rules that still carry `cf.colo.id`: we infer they still count per data center.

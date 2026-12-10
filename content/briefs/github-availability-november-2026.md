---
# From Lead o7huvo2u (GitHub Engineering), picked 2026-12-10.
# published is the pick time in India (make daily may move it to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "GitHub's proxy outage: a pool that waits instead of failing fast"
description: "A write pause drained a GitHub database proxy's pool, and held requests kept it overloaded. Refuse early, or a short stall outlives its trigger."
tags: [incidents, connection-pooling, retries, github]
published: "2026-12-10T22:04:59+05:30"
verified: 2026-12-10
author: selin-ardent
source_url: "https://blog.github.com/news-insights/company-news/github-availability-report-november-2026/"
explainers: [metastable-failures]
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: event-name.png
# hero_alt: "What the image shows"
# Optional: related Explainer slugs and extra sources (title + url).
# related: [metastable-failures]
# sources: [{title: "The page's title", url: "https://example.com/page"}]
---

## What happened

On 25 November at 15:55 UTC, a database proxy overload failed 3.92% of GitHub.com requests, peaking at 17.3%, GitHub's [November availability report](https://blog.github.com/news-insights/company-news/github-availability-report-november-2026/) says. Writes paused while the database [started a new change log file](https://blog.github.com/news-insights/company-news/github-availability-report-november-2026/). In-flight writes kept their connections, and the proxy exhausted its shared pool of connections. GitHub writes: ["Instead of failing new requests fast, the proxy held each one to wait for a connection"](https://blog.github.com/news-insights/company-news/github-availability-report-november-2026/).

## Why it matters

The write pause was only the trigger. The proxy's choice to wait, not refuse, kept the outage going. Tracking the held requests [saturated its CPU](https://blog.github.com/news-insights/company-news/github-availability-report-november-2026/), which slowed the connection releases that would have cleared them. So the proxy [stayed overloaded after writes resumed](https://blog.github.com/news-insights/company-news/github-availability-report-november-2026/), until GitHub failed the database over. We infer this is a [metastable failure](/distributed-systems/metastable-failures/): the trigger ended, but the overload sustained itself. The report does not use that term.

We infer that on 9 November, GitHub Actions ran a similar loop from the client side. Its services [kept retrying after rate-limit responses instead of backing off](https://blog.github.com/news-insights/company-news/github-availability-report-november-2026/), and the retries drew more rejections. GitHub's fixes target both loops: proxies now [hold new requests for less time](https://blog.github.com/news-insights/company-news/github-availability-report-november-2026/), and Actions services will [back off on rate-limit errors](https://blog.github.com/news-insights/company-news/github-availability-report-november-2026/).

Any connection pool with a long wait for a free connection shares this shape, and so does any retry policy that ignores rate-limit responses. This week, check how long your pools let a request wait, and confirm your clients back off on a rate-limit response.

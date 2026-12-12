---
# Skeleton from Lead o26lz4yw (GitHub status), picked 2026-12-12.
# Drafted per docs/editorial/brief-writing-guide.md. published is the pick time in India (make daily may move it to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "GitHub's database failover: recovery work as the overload"
description: "On 10 December, slow disks, reconnecting workers and a deploy backed up a GitHub database proxy. Recovery work can be the load that blocks recovery."
tags: [incidents, connection-pooling, databases, github]
published: "2026-12-12T21:25:38+05:30"
verified: 2026-12-12
author: selin-ardent
source_url: "https://www.githubstatus.com/incidents/07jlls0lbzmr"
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

On 10 December, a proxy that manages connections for one GitHub database cluster [backed up](https://www.githubstatus.com/incidents/07jlls0lbzmr). From 17:04 to 17:17 UTC, nearly all attempts to submit pull request reviews and comments failed. Repeated redeploys of a tooling update [briefly slowed the disks](https://www.githubstatus.com/incidents/07jlls0lbzmr) of database servers in one cloud region. Meanwhile, workers that hit a request timeout restarted and reconnected, and a routine deployment [added more connections](https://www.githubstatus.com/incidents/07jlls0lbzmr). The proxy backed up three times in five minutes and recovered only the first two; GitHub [failed over the database cluster](https://www.githubstatus.com/incidents/07jlls0lbzmr) at 17:17 UTC.

## Why it matters

Each disk slowdown was brief, but the proxy was also [taking far more new connections than usual](https://www.githubstatus.com/incidents/07jlls0lbzmr). A restarted worker opens new connections, and so does each instance a deployment or autoscaler starts. We infer that this recovery traffic, not the disk slowdown alone, kept the proxy from recovering the third time. The report lists the events together but does not rank them.

That is the loop behind [metastable failures](metastable-failures): the work a system does to recover becomes the load that stops it recovering. GitHub's follow-up points the same way: it will [review how deployments and autoscaling add database connections during recovery](https://www.githubstatus.com/incidents/07jlls0lbzmr).

Any tier that holds connections to a shared database has this shape. Timeouts that restart workers, rolling deploys and autoscalers all add connections at the moment the database is slowest. Check what caps new connections per second at your proxy or pool, and whether deploys and scale-ups pause while a database is degraded.

---
# From Lead 4b43kjyd (IETF Last Call), picked 2026-12-26.
# published is the pick time in India (make daily may move it to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "IETF's RPKI-to-Router version 2: ASPA waits on its slowest hop"
description: "Version 2 of the RPKI-to-Router protocol adds the ASPA PDU; its IETF Last Call ends 7 January 2027. Until both ends upgrade, RTR carries no ASPA."
tags: [rpki, bgp, aspa, routing-security]
published: "2026-12-26T23:18:53+05:30"
verified: 2026-12-27
author: selin-ardent
source_url: "https://datatracker.ietf.org/doc/draft-ietf-sidrops-8210bis/"
explainers: [aspa-bgp-route-leaks]
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: event-name.png
# hero_alt: "What the image shows"
# Optional: related Explainer slugs and extra sources (title + url).
# related: [metastable-failures]
sources: [{title: "The Resource Public Key Infrastructure (RPKI) to Router Protocol, Version 2 (draft-ietf-sidrops-8210bis-32)", url: "https://www.ietf.org/archive/id/draft-ietf-sidrops-8210bis-32.html"}, {title: "RFC 8210: The Resource Public Key Infrastructure (RPKI) to Router Protocol, Version 1", url: "https://www.rfc-editor.org/rfc/rfc8210.html"}]
---

## What happened

On 24 December 2026, the IESG [issued an IETF Last Call](https://datatracker.ietf.org/doc/draft-ietf-sidrops-8210bis/history/) on version 2 of the RPKI-to-Router protocol (RTR), [draft-ietf-sidrops-8210bis-32](https://www.ietf.org/archive/id/draft-ietf-sidrops-8210bis-32.html). Comments are due [by 7 January 2027](https://datatracker.ietf.org/doc/draft-ietf-sidrops-8210bis/). Routers [fetch RPKI data from a local cache](https://www.ietf.org/archive/id/draft-ietf-sidrops-8210bis-32.html#section-3) over RTR. Version 2 [adds an ASPA protocol data unit (PDU)](https://www.ietf.org/archive/id/draft-ietf-sidrops-8210bis-32.html#section-1.2) and [requires caches to send payload PDUs in a set order](https://www.ietf.org/archive/id/draft-ietf-sidrops-8210bis-32.html#section-12.2). A fatal error now [flushes everything a router learned from that cache](https://www.ietf.org/archive/id/draft-ietf-sidrops-8210bis-32.html#section-13).

## Why it matters

We infer the cause: a route-security check deploys only as fast as its slowest hop, and RTR carries [ASPA](aspa-bgp-route-leaks), the signed provider lists networks already publish, only at version 2. PDU type 11 is [reserved in versions 0 and 1](https://www.ietf.org/archive/id/draft-ietf-sidrops-8210bis-32.html#section-16).

| Rule | RFC 8210 (version 1) | 8210bis-32 (version 2) |
|---|---|---|
| ASPA PDU | [None](https://www.rfc-editor.org/rfc/rfc8210.html#section-14) | [Type 11](https://www.ietf.org/archive/id/draft-ietf-sidrops-8210bis-32.html#section-5.12) |
| Fatal error | [Drops the session](https://www.rfc-editor.org/rfc/rfc8210.html#section-12) | [Also flushes that cache's data](https://www.ietf.org/archive/id/draft-ietf-sidrops-8210bis-32.html#section-13) |
| Error Code 4 (Unsupported Protocol Version) | [Fatal](https://www.rfc-editor.org/rfc/rfc8210.html#section-12) | [Not fatal](https://www.ietf.org/archive/id/draft-ietf-sidrops-8210bis-32.html#section-13) |
| Maximum PDU size | [None stated](https://www.rfc-editor.org/rfc/rfc8210.html#section-5.1) | [65,535 octets](https://www.ietf.org/archive/id/draft-ietf-sidrops-8210bis-32.html#section-5.1) |

Mixed versions interoperate by downgrade: a cache that supports a router's lower version [must establish the session at it](https://www.ietf.org/archive/id/draft-ietf-sidrops-8210bis-32.html#section-7), without the new features. We infer that pair connects cleanly and carries no ASPA.

We infer a router with one cache now has a single point of failure: one fatal error, such as an [Ordering Error](https://www.ietf.org/archive/id/draft-ietf-sidrops-8210bis-32.html#section-13), flushes all its RPKI data. This week, check which RTR version each router and cache negotiates, and configure a second cache.

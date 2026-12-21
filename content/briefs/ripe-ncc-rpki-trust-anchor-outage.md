---
# From Lead adoq2n7k (Cloudflare blog), picked 2026-12-19.
# published is the pick time in India (make daily may move it to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "RIPE NCC's RPKI trust anchor outage: the root had no fallback"
description: "A not-yet-valid RIPE NCC root certificate broke Routinator's RPKI validation on 18 November 2026; a root needs a keep-the-cached-copy rule."
tags: [rpki, bgp, routing-security, incidents]
published: "2026-12-19T21:34:13+05:30"
verified: 2026-12-21
author: selin-ardent
source_url: "https://blog.cloudflare.com/bgp-during-rpki-outage/"
explainers: [rpki-trust-anchor-tiebreaking]
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: event-name.png
# hero_alt: "What the image shows"
# Optional: related Explainer slugs and extra sources (title + url).
# related: [metastable-failures]
sources: [{title: "RFC 10097: Tiebreaking RPKI Trust Anchors", url: "https://www.rfc-editor.org/rfc/rfc10097.html"}]
---

## What happened

On 18 November 2026, a renewed RIPE NCC RPKI trust anchor (TA) certificate [entered publication at 14:10:02 UTC](https://blog.cloudflare.com/bgp-during-rpki-outage/) but was [valid only from 14:25:43 UTC](https://blog.cloudflare.com/bgp-during-rpki-outage/). Routinator, the most used validator (relying party, RP), [had not yet implemented RFC 10097](https://blog.cloudflare.com/bgp-during-rpki-outage/). [RPKI validation broke for many networks running it](https://blog.cloudflare.com/bgp-during-rpki-outage/). rpki-client [had been patched since 9.1](https://blog.cloudflare.com/bgp-during-rpki-outage/), from June 2024.

## Why it matters

An RP that cannot fall back to a cached root loses everything beneath it. The TA certificate was, the authors write, ["the only object in RPKI for which no such behavior was defined"](https://blog.cloudflare.com/bgp-during-rpki-outage/). [RFC 10097 section 2](https://www.rfc-editor.org/rfc/rfc10097.html#section-2) [closes that gap](https://blog.cloudflare.com/bgp-during-rpki-outage/) with [trust anchor tiebreaking](/apis-networking/rpki-trust-anchor-tiebreaking/): the RP keeps its cached TA when a fetched one is not current.

| RP | TA certificate | Origins under RIPE TA | Invalid prefix | Valid prefix |
|---|---|---|---|---|
| RFC 10097 (rpki-client 9.1+) | [Cached one kept](https://www.rfc-editor.org/rfc/rfc10097.html#section-2) | Kept | Rejected | Valid |
| Routinator | [None valid](https://blog.cloudflare.com/bgp-during-rpki-outage/) | [All gone](https://blog.cloudflare.com/bgp-during-rpki-outage/) | [NotFound, accepted](https://blog.cloudflare.com/bgp-during-rpki-outage/) | [NotFound; at most 85 invisible](https://blog.cloudflare.com/bgp-during-rpki-outage/) |

[Cloudflare and RIPE NCC authors report](https://blog.cloudflare.com/bgp-during-rpki-outage/) Routinator's row; we infer the first from section 2. Any client trusting every fresh fetch of its root shares this flaw.

Origin validation failed open, as designed: [thousands of extra Invalid prefixes](https://blog.cloudflare.com/bgp-during-rpki-outage/) became visible at RIPE RIS. Accept NotFound anyway: the authors call rejecting it [risky and not recommended](https://blog.cloudflare.com/bgp-during-rpki-outage/). The 85 lost prefixes were [filtered by upstreams that reject it](https://blog.cloudflare.com/bgp-during-rpki-outage/). Keep RPKI state out of communities sent to eBGP neighbours, following [RFC 10102 (BCP 250)](https://blog.cloudflare.com/bgp-during-rpki-outage/). This week, check your RP against RFC 10097 and remove any import rule rejecting NotFound.

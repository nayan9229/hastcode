---
# Drafted from Lead htngt4fs (Fastly blog), picked 2026-12-08, under
# docs/editorial/concept-writing-guide.md. published and reviewed are the
# pick time in India (make daily may move them to a Gap Day); make release
# keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "Surrogate keys: purging a CDN cache by group, not by URL"
description: "A surrogate key tags cached responses with labels such as a product ID, so one purge call clears that group instead of the whole cache."
kind: concept
vertical: apis-networking
tags: ["surrogate-keys", "cdn", "cache-invalidation", "fastly", "http-caching"]
published: "2026-12-05T09:57:44+05:30"
verified: 2026-12-08
reviewed: "2026-12-08T11:33:25+05:30"
author: callum-rook
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: concept-name.png
# hero_alt: "What the image shows"
related: [metastable-failures]
---

A deploy goes out, and one in every thousand responses comes back as invalid JSON. That is the imagined scenario Thom Shutt opens with in a [Fastly post of 3 December 2026](https://www.fastly.com/blog/harnessing-power-of-surrogate-keys-development-workflows/). The team rolls back. The bad responses are not gone, though: they sit in a cache tuned to a ["99%+ cache hit ratio"](https://www.fastly.com/blog/harnessing-power-of-surrogate-keys-development-workflows/), and they will keep being served until they expire. Purging everything would send traffic for a cache that [may hold terabytes](https://www.fastly.com/blog/harnessing-power-of-surrogate-keys-development-workflows/) straight to the origin. Purging URL by URL means knowing every URL the bad build touched. The post's answer is one header on each response, with a value like `git-sha-a401338d245961323815e32c94b9ca831c21e07b`, and one purge call that names it. We follow that header from the origin through the edge to the purge, and count what each step costs.

## TL;DR

- A **surrogate key** is a label an origin or edge attaches to a cached response. The cache [indexes the response under that key](https://www.fastly.com/documentation/reference/http/http-headers/Surrogate-Key/), so one purge can target every response carrying it.
- The origin sends a space-separated list in a `Surrogate-Key` header. The edge [strips the header](https://www.fastly.com/documentation/reference/http/http-headers/Surrogate-Key/) before the client sees it, and a purge by key [makes every tagged object inaccessible to new requests](https://www.fastly.com/documentation/reference/api/purging/).
- One key replaces many calls: Fastly's example swaps [five URL purges for one](https://www.fastly.com/blog/harnessing-power-of-surrogate-keys-development-workflows/). Purge-all, the alternative, [may slow the site while the cache rebuilds](https://www.fastly.com/documentation/guides/full-site-delivery/purging/purging-with-surrogate-keys/).
- To use it: tag at the origin or in VCL, keep the header under [16,384 bytes](https://www.fastly.com/documentation/reference/http/http-headers/Surrogate-Key/), and soft-purge when freshness can wait. The cost is key design in every service and a [rate limit](https://www.fastly.com/documentation/guides/full-site-delivery/purging/getting-started-with-purging/) that counts every key.

## A surrogate key is a label the cache indexes, not a URL

Fastly's reference defines the header by what the cache does with it. Setting it ["tells Fastly to index that response against the specified key (or keys)"](https://www.fastly.com/documentation/reference/http/http-headers/Surrogate-Key/). Its guide puts the purpose plainly: surrogate keys are ["unique identifiers that you assign to groups of content"](https://www.fastly.com/documentation/guides/full-site-delivery/purging/working-with-surrogate-keys/).

In our words: a URL names one object. A surrogate key names a group of objects that change together. One response can carry many keys, and one key can sit on many responses. A product page, its pricing API response and its images can all carry `product-62952`. The same page can also carry the deploy's git SHA and a language key.

A few terms. To **purge** is to invalidate cached objects, so they [won't be used to satisfy requests](https://www.fastly.com/documentation/guides/full-site-delivery/purging/getting-started-with-purging/). The **origin** is your own server behind the cache. The **edge** is the CDN cache that answers clients.

Some things do not count. A key is [case-sensitive](https://www.fastly.com/documentation/guides/full-site-delivery/purging/working-with-surrogate-keys/), so `Product-62952` is a different group. A key may not contain spaces, because [spaces separate keys](https://www.fastly.com/documentation/guides/full-site-delivery/purging/working-with-surrogate-keys/). And a key does nothing at request time. Fastly's docs describe keys only as an index for purging. We infer they play no part in choosing which object answers a request.

## One product page, tagged at the origin and purged in one call

```mermaid
%% title: One response tagged at the origin, then purged by key in one call
sequenceDiagram
  participant C as Client (your network)
  participant E as Edge (Fastly cache)
  participant O as Origin (your app)
  participant D as Deploy job (your CI)
  participant P as Purge API (Fastly)
  C->>E: 1. GET /shop/product/62952
  E->>O: 2. GET /shop/product/62952 (cache miss)
  O->>E: 3. 200 with Cache-Control and Surrogate-Key headers
  Note over E: Index the object under each key, then strip Surrogate-Key
  E->>C: 4. 200, no Surrogate-Key header
  D->>P: 5. POST /service/SERVICE_ID/purge/product-62952
  P->>E: 6. Invalidate every object indexed under product-62952
  C->>E: 7. GET /shop/product/62952
  alt Hard purge
    E->>O: 8. Cache miss, fetch a fresh copy
  else Soft purge (Fastly-Soft-Purge set)
    E->>C: 8. Stale copy, within the stale window
    E->>O: 9. Fetch a fresh copy
  end
```

Walk it with the Lead's [combined example](https://www.fastly.com/blog/harnessing-power-of-surrogate-keys-development-workflows/). At steps 1 and 2 the client asks for a product page, and the edge misses. At step 3 the origin answers with these two headers:

```http
Cache-Control: max-age=86400
Surrogate-Key: product-62952 git-sha-a243ds2 random-12 type-product-metadata language-es
```

`max-age=86400` lets the edge keep the page for 86,400 seconds, one day. The second line carries five keys: the product, the build, a rollout bucket, a content type and a language. The edge files the object under all five. Before step 4 it [removes the `Surrogate-Key` header](https://www.fastly.com/documentation/guides/full-site-delivery/purging/working-with-surrogate-keys/), so the client never sees your keys. Send a `Fastly-Debug` request header to keep it visible.

At step 5 a job calls [`POST /service/{service_id}/purge/{surrogate_key}`](https://www.fastly.com/documentation/reference/api/purging/#purge-tag). The objects become [immediately inaccessible to new requests](https://www.fastly.com/documentation/reference/api/purging/). Fastly's docs do not say how the purge reaches each cache node, so step 6 is our simplification.

At steps 7 and 8 the next request misses and goes to the origin. That miss is the price of every purge. With a [soft purge](https://www.fastly.com/documentation/reference/api/purging/), the edge may [serve the pre-purge copy](https://www.fastly.com/documentation/guides/full-site-delivery/purging/purging-with-surrogate-keys/) under your stale settings while it fetches.

## Fastly, Cloudflare, Akamai and Varnish all tag responses

The idea travels under different header names. The limits differ more than the names.

| Cache | Origin header | Separator | Limit on tags | Purge that keeps a stale copy |
|---|---|---|---|---|
| Fastly | [`Surrogate-Key`](https://www.fastly.com/documentation/reference/http/http-headers/Surrogate-Key/) | space | 1,024 bytes a key, 16,384 bytes a header | [`Fastly-Soft-Purge: 1`](https://www.fastly.com/documentation/reference/api/purging/) |
| Cloudflare | [`Cache-Tag`](https://developers.cloudflare.com/cache/how-to/purge-cache/purge-by-tags/) | comma | 16 KB a header, "approximately 1,000 unique tags" | none on the page; a purge sets [`MISS`](https://developers.cloudflare.com/cache/how-to/purge-cache/purge-by-tags/) |
| Akamai | [`Edge-Cache-Tag`](https://techdocs.akamai.com/purge-cache/docs/assign-cache-tags) | comma | 128 characters a tag, 128 tags an object | [Invalidate](https://techdocs.akamai.com/purge-cache/docs/purge-methods), which, when configured, can serve stale if the origin is unreachable |
| Varnish xkey | [`xkey`](https://github.com/varnish/varnish-modules/blob/master/src/vmod_xkey.vcc) | spaces or commas | none stated | [`xkey.softpurge`](https://github.com/varnish/varnish-modules/blob/master/src/vmod_xkey.vcc) |

All three CDNs hide the header from clients. Fastly [strips it](https://www.fastly.com/documentation/reference/http/http-headers/Surrogate-Key/), and Cloudflare [removes it](https://developers.cloudflare.com/cache/how-to/purge-cache/purge-by-tags/) before the visitor or a Worker sees it. Akamai's end users ["never receive"](https://techdocs.akamai.com/purge-cache/docs/assign-cache-tags) it by default. Akamai respects [only the first header](https://techdocs.akamai.com/purge-cache/docs/assign-cache-tags) when an object has several; Cloudflare [accepts more than one](https://developers.cloudflare.com/cache/how-to/purge-cache/purge-by-tags/).

Varnish is the self-hosted case. Its xkey module purges from VCL on a `PURGE` request, and its soft purge [keeps the object for grace mode and conditional requests](https://github.com/varnish/varnish-modules/blob/master/src/vmod_xkey.vcc). The module is now [in maintenance mode](https://github.com/varnish/varnish-modules/blob/master/src/vmod_xkey.vcc); its authors point to yKey in Varnish Enterprise.

## Why a URL purge stops being enough

Two forces push a team toward keys. Both come from a cache that is working well.

The first is a high hit ratio. At the Lead's [99%+](https://www.fastly.com/blog/harnessing-power-of-surrogate-keys-development-workflows/), almost nothing reaches the origin, so a bad object lives until its TTL ends. With `max-age=86400`, that is up to a day.

The second is how many URLs one fact touches. Fastly's product example needs [five purges](https://www.fastly.com/blog/harnessing-power-of-surrogate-keys-development-workflows/): two images, the product API and two country pricing APIs. Each new page that shows the product adds a URL someone must remember.

The other uses in the Lead follow the same shape. A deploy job bakes the [git SHA into each service](https://www.fastly.com/blog/harnessing-power-of-surrogate-keys-development-workflows/) and purges that SHA after a rollback. A site that hosts user posts tags each one with its author's user ID, so a [Right To Be Forgotten](https://www.fastly.com/blog/harnessing-power-of-surrogate-keys-development-workflows/) request becomes one purge. In each case the thing that changed is an entity, not a URL.

Fastly counts purges by key, not by object. Key and URL purges are limited to [an average of 100,000 per hour, per customer](https://www.fastly.com/documentation/guides/full-site-delivery/purging/getting-started-with-purging/), and ["each key targeted counts as one purge"](https://www.fastly.com/documentation/guides/full-site-delivery/purging/getting-started-with-purging/) however many objects carry it. Five URL purges become one.

## Purge-all sends every miss to the origin at once

Purge-all is the blunt alternative. On Fastly it is always a hard purge: it ["cannot be done in soft mode"](https://www.fastly.com/documentation/reference/api/purging/) and invalidates everything at once. Fastly's own guide warns it [may increase load time while the cache rebuilds](https://www.fastly.com/documentation/guides/full-site-delivery/purging/purging-with-surrogate-keys/), and suggests keys if you purge all more than weekly.

Put numbers on it. At a 99% hit ratio, the origin serves 1 request in 100. Right after purge-all, every first request for every object misses. By our arithmetic the origin's request rate can briefly approach 100 times its normal level. The Lead calls that an ["unsustainably large traffic spike"](https://www.fastly.com/blog/harnessing-power-of-surrogate-keys-development-workflows/).

**Request collapsing** softens one part of this. Fastly combines [concurrent misses for the same object](https://www.fastly.com/documentation/guides/concepts/edge-state/cache/request-collapsing/) into one origin request. Its worked example: an object requested 50 times a second with a 500 ms fetch would put [25 concurrent requests on the origin](https://www.fastly.com/documentation/guides/concepts/edge-state/cache/request-collapsing/) without collapsing. With it, one.

Collapsing works per object, though. We infer it cannot help when a purge-all empties thousands of distinct objects at once: each still needs its own fetch. If the origin slows under that load, requests can time out before the cache refills. Our explainer on [metastable failures](/distributed-systems/metastable-failures/) shows how that loop can hold a system down; its cache example is this one.

## Practice one: name keys after what changes together

Start from the entity, not the page. The Lead's keys each answer one question someone will ask later: which product, which build, which user, which language. A purge then names the fact that changed.

The cost lands in the services. Tagging at the origin means [code changes in each service](https://www.fastly.com/blog/harnessing-power-of-surrogate-keys-development-workflows/) that renders a response. We infer that is unavoidable: only the service knows which entities it used.

Rollout buckets are the subtle key. The Lead adds a [random number from 1 to 100](https://www.fastly.com/blog/harnessing-power-of-surrogate-keys-development-workflows/) to each response, then purges buckets in steps to roll out a change while watching it. The bucket is drawn when the edge fetches the object. We infer it splits cached objects, not users: purging buckets 1 to 10 refreshes about a tenth of objects, and every user who requests one gets the new version.

Batch the steps. One API call purges [up to 256 keys](https://www.fastly.com/documentation/reference/api/purging/), but each key still counts against the hourly limit. Ten buckets cost ten purges.

Purge by key leaves no trail of its own: Fastly states ["Surrogate key purges are not logged"](https://www.fastly.com/documentation/guides/full-site-delivery/purging/working-with-surrogate-keys/). We infer your purge job should log which keys it sent, and why.

## Practice two: tag at the edge when services cannot change

When many services need the pattern and changing each is [infeasible](https://www.fastly.com/blog/harnessing-power-of-surrogate-keys-development-workflows/), the edge can add keys itself, [on cache miss](https://www.fastly.com/blog/harnessing-power-of-surrogate-keys-development-workflows/). In Fastly VCL, one line in the `vcl_fetch` subroutine [sets `beresp.http.Surrogate-Key`](https://www.fastly.com/documentation/reference/http/http-headers/Surrogate-Key/) to a list of keys. The Lead builds its rollout bucket this way, joining `random-percentage-` to [`randomint(1, 100)`](https://www.fastly.com/blog/harnessing-power-of-surrogate-keys-development-workflows/). Without VCL, a [header of type Cache](https://www.fastly.com/documentation/guides/full-site-delivery/purging/working-with-surrogate-keys/), created in the control panel, sets `http.Surrogate-Key` too.

The edge sees less than the origin. It has the request, the response headers and the URL. We infer it cannot tag what only the page's code knows, such as which ten products a listing page shows. Edge tags suit keys that the path or a header already reveals: a language prefix, a content type, a bucket. Entity keys still need the origin.

## Practice three: stay under 16,384 bytes, broad keys first

Fastly caps each key at [1,024 bytes](https://www.fastly.com/documentation/reference/http/http-headers/Surrogate-Key/) and the whole header at [16,384 bytes](https://www.fastly.com/documentation/reference/http/http-headers/Surrogate-Key/). Past the limit, keys are dropped. The key being parsed when the limit hits, and ["all keys following it within the same header will be ignored"](https://www.fastly.com/documentation/reference/http/http-headers/Surrogate-Key/).

The limit bites on pages that list many entities. A key like `product-62952` is 13 bytes, 14 with its separating space. By our arithmetic, about 1,170 such keys fill the header. Cloudflare's 16 KB holds ["approximately 1,000 unique tags"](https://developers.cloudflare.com/cache/how-to/purge-cache/purge-by-tags/); Akamai stops at [128 tags](https://techdocs.akamai.com/purge-cache/docs/assign-cache-tags).

We infer a dropped key fails silently. The object stays cached, and the purge that should have cleared it misses it. With `max-age=86400`, the stale copy can live a day.

We infer an ordering rule from the truncation behaviour. Put the few broad keys first: the git SHA, the type, the language. Then the long tail of entity keys. A truncation then loses a product key, never the build key you need for a rollback. Fastly collapses [duplicate keys](https://www.fastly.com/documentation/guides/full-site-delivery/purging/working-with-surrogate-keys/) into one. We infer a duplicate still spends header bytes, so deduplicate before you join.

## Practice four: soft-purge when freshness can wait

A soft purge [marks the object as stale](https://www.fastly.com/documentation/reference/api/purging/) instead of making it inaccessible. Send `Fastly-Soft-Purge: 1` with a key purge. Fastly offers it ["to protect backend servers from being overloaded by an inrush of traffic following a purge"](https://www.fastly.com/documentation/reference/api/purging/). A stale object also allows conditional revalidation, which can [reduce backend load](https://www.fastly.com/documentation/reference/api/purging/).

It pairs with `stale-while-revalidate`, which lets a cache serve a stale response for a set number of seconds while it [fetches a new one in the background](https://www.fastly.com/documentation/guides/concepts/edge-state/cache/stale/). In Fastly's example, `max-age=300, stale-while-revalidate=60` gives five minutes fresh and [up to another 60 seconds](https://www.fastly.com/documentation/guides/concepts/edge-state/cache/stale/) stale. On a shield POP, a soft purge marks the entry stale but [keeps serving it](https://www.fastly.com/documentation/guides/concepts/edge-state/cache/stale/) while fetching a fresh copy.

Purge-all has no soft mode, so Fastly suggests a workaround: put a constant key such as [`all`](https://www.fastly.com/documentation/reference/api/purging/) on every object, and soft-purge that key.

The cost is the stale window. Some users see the pre-purge copy for its length. We infer a soft purge suits a price change, not the hook's invalid JSON or a Right To Be Forgotten request. There the old copy must stop, and a hard purge is the honest tool.

## Not the cache key, and not Surrogate-Control

The **cache key** decides which stored object answers a request. A surrogate key only groups stored objects for invalidation. Adding `language-es` as a surrogate key does not make the edge store a Spanish variant. We infer this from Fastly's docs, which describe keys only as a purge index.

`Surrogate-Control` shares the prefix and nothing else. It sets how long the edge keeps a response, and Fastly [prefers it over `Cache-Control`](https://www.fastly.com/documentation/reference/http/http-headers/Surrogate-Control/) when both exist. One header says how long; the other says which group to drop early.

Versioned URLs, such as a build hash in an asset's file name, avoid purges altogether: a new build means a new URL. That needs every page that links the asset to change, which is the URL problem again. Choosing between the two deserves its own Comparison.

## What tagging makes possible

You can measure where you stand today. Request a page with a [`Fastly-Debug: 1`](https://www.fastly.com/documentation/reference/http/http-headers/Surrogate-Key/) header and read its `Surrogate-Key` line: count the keys and the bytes, and check that the build key comes first. Then count last month's purge-alls against Fastly's [weekly line](https://www.fastly.com/documentation/guides/full-site-delivery/purging/purging-with-surrogate-keys/).

Then tag one thing: the git SHA, on every response, before the next deploy. It costs one header per service. The next bad build becomes one call to [the purge API](https://www.fastly.com/documentation/reference/api/purging/#purge-tag) instead of a choice between a stale cache and a cold one.

That is what could go right. A cache at 99% hits stops being something you fear touching. You can roll a change out ten buckets at a time and drop one user's content on request. You can undo a deploy in the cache as cleanly as in the code. And the origin keeps serving only the misses it was built for.

## Sources

- Thom Shutt, ["Harnessing the Power of Surrogate Keys in Your Development Workflows"](https://www.fastly.com/blog/harnessing-power-of-surrogate-keys-development-workflows/), Fastly blog, 3 December 2026.
- Fastly, ["Surrogate-Key"](https://www.fastly.com/documentation/reference/http/http-headers/Surrogate-Key/), HTTP header reference.
- Fastly, ["Working with surrogate keys"](https://www.fastly.com/documentation/guides/full-site-delivery/purging/working-with-surrogate-keys/), documentation guide.
- Fastly, ["Purging with surrogate keys"](https://www.fastly.com/documentation/guides/full-site-delivery/purging/purging-with-surrogate-keys/), documentation guide.
- Fastly, ["Getting started with purging"](https://www.fastly.com/documentation/guides/full-site-delivery/purging/getting-started-with-purging/), documentation guide.
- Fastly, ["Purging"](https://www.fastly.com/documentation/reference/api/purging/), API reference.
- Fastly, ["Request collapsing"](https://www.fastly.com/documentation/guides/concepts/edge-state/cache/request-collapsing/), documentation concepts.
- Fastly, ["Lifetime and revalidation"](https://www.fastly.com/documentation/guides/concepts/edge-state/cache/stale/), documentation concepts.
- Fastly, ["Surrogate-Control"](https://www.fastly.com/documentation/reference/http/http-headers/Surrogate-Control/), HTTP header reference.
- Cloudflare, ["Purge cache by cache-tags"](https://developers.cloudflare.com/cache/how-to/purge-cache/purge-by-tags/), Cloudflare Docs.
- Akamai, ["Assign cache tags"](https://techdocs.akamai.com/purge-cache/docs/assign-cache-tags) and ["Purge methods"](https://techdocs.akamai.com/purge-cache/docs/purge-methods), Akamai TechDocs.
- Varnish Software, [`vmod_xkey.vcc`](https://github.com/varnish/varnish-modules/blob/master/src/vmod_xkey.vcc), varnish-modules.

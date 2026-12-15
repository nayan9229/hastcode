---
# Skeleton from Lead ms3lgdpa (Cloudflare blog), picked 2026-12-15.
# Drafted to docs/editorial/case-study-writing-guide.md. published and reviewed are the pick time in India (make daily may move them to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "Cloudflare post-quantum origin TLS: how each hop upgrades"
description: "Cloudflare picks each zone's origin key share from a monthly scan and can require post-quantum TLS, at the price of 525 errors for classical origins."
kind: case-study
vertical: apis-networking
tags: ["post-quantum", "tls", "ml-kem", "ml-dsa", "cloudflare"]
published: "2026-12-14T22:48:02+05:30"
verified: 2026-12-15
reviewer: johan-s
reviewed: "2026-12-15T23:08:15+05:30"
author: callum-rook
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: system-name.png
# hero_alt: "What the image shows"
related: [hybrid-post-quantum-key-exchange, http-connection-reuse]
---

A request to a site behind Cloudflare rides on [two separate TLS connections](https://blog.cloudflare.com/pq-your-domain/), and in December 2026 they are not equally safe. [Over 70% of browser traffic](https://blog.cloudflare.com/pq-your-domain/) reaching Cloudflare uses the post-quantum key agreement X25519MLKEM768. On the hop to customer origins, [more than 30% of traffic](https://blog.cloudflare.com/pq-your-domain/) does. Cloudflare closes that gap with a monthly scan, an enforcement mode, Cloudflare Tunnel and ML-DSA certificates. We follow one request hop by hop, and mark what is post-quantum, what stays classical and what fails.

## TL;DR

- Cloudflare's [post of 11 December 2026](https://blog.cloudflare.com/pq-your-domain/) moves both TLS hops of a proxied request to post-quantum cryptography: key agreement first, authentication where both ends can be controlled.
- The origin hop lags because the origin is the server there, and it decides. If it lacks TLS 1.3 with X25519MLKEM768, Cloudflare ["can't upgrade it for you"](https://blog.cloudflare.com/pq-your-domain/).
- The path: visitors get X25519MLKEM768 by default. [Automatic key exchange](https://developers.cloudflare.com/ssl/origin-configuration/automatic-key-exchange/) picks each zone's origin key share from a monthly scan, and Post-quantum hybrid mode enforces it. Private ML-DSA certificates authenticate both ends, and Tunnel covers an origin that cannot upgrade.
- The price: enforcement turns a classical TLS 1.3 origin into a [525 error](https://developers.cloudflare.com/support/troubleshooting/http-status-codes/cloudflare-5xx-errors/error-525/#key-exchange-compliance-requirements), and the certificates browsers see move to P-384, which Cloudflare says ["are not post-quantum"](https://blog.cloudflare.com/pq-your-domain/).

## One request, two routes to the origin

The diagram is ours, redrawn from the text of Cloudflare's post and documentation; Cloudflare's own figures are in [the original](https://blog.cloudflare.com/pq-your-domain/). Each hop has two jobs. Key agreement keeps traffic private; a signature on a certificate proves who is at each end. The post says [both must move](https://blog.cloudflare.com/pq-your-domain/) to post-quantum, while the symmetric cipher that carries the bytes afterwards ["is already PQ"](https://blog.cloudflare.com/pq-your-domain/).

```mermaid
%% title: One request to a Cloudflare-proxied site, hop by hop, with key agreement, signature and failure mode (redrawn from Cloudflare's description)
sequenceDiagram
  participant V as Visitor (browser)
  participant E as Edge (Cloudflare)
  participant C as cloudflared (your network)
  participant O as Origin (your server)
  V->>E: 1. ClientHello with an X25519MLKEM768 key share
  E->>V: 2. ServerHello and an ECDSA certificate, P-384 chain by 15 Jan 2027
  Note over V,E: Key agreement post-quantum. Signature classical. TLS 1.2 clients stay classical.
  alt Direct connection
    E->>O: 3. ClientHello with the zone's preferred key share
    O->>E: 4. ServerHello and the origin certificate, ML-DSA if you run a private CA
    E->>O: 5. ML-DSA client certificate (Authenticated Origin Pulls)
    Note over E,O: Post-quantum hybrid mode and a classical-only TLS 1.3 origin give a 525
  else Through Cloudflare Tunnel
    C->>E: 6. Outbound tunnel connection with X25519MLKEM768
    E->>C: 7. The request, inside the tunnel
    C->>O: 8. The last leg, on the origin's own terms
    Note over C,O: Classical unless the origin itself is post-quantum
  end
```

Steps 1 and 2 are the visitor hop. Steps 3 to 5 are a direct origin connection: the key share, the enforcement and the certificates each get a section. Steps 6 to 8 are Tunnel. The dated table follows.

## Why the origin hop lags the visitor hop

The visitor hop moved early because Cloudflare is the server there. Since October 2022, every site Cloudflare serves over TLS 1.3 [supports hybrid key agreement](https://developers.cloudflare.com/ssl/post-quantum-cryptography/#three-connections-in-the-life-of-a-request), so a post-quantum browser gets it with no change from the site owner.

On the origin hop the roles flip. Cloudflare is the client, and the origin [decides whether post-quantum is negotiated](https://blog.cloudflare.com/pq-your-domain/). Cloudflare has [supported post-quantum key agreement and certificates on that connection since June 2026](https://blog.cloudflare.com/pq-your-domain/). Its measurements still show that most origin-bound traffic does not support post-quantum key agreement, and fewer origins support post-quantum signatures.

The pressure arrived in December. On 2 December 2026 the US government [called on organisations](https://blog.cloudflare.com/pq-your-domain/) to "expeditiously upgrade" to post-quantum cryptography, after newly disclosed weaknesses in classical cryptography. Chrome, Apple, Edge and Windows have set [2027 dates to stop trusting P-256 certificate authority keys](https://blog.cloudflare.com/pq-your-domain/). Cloudflare's documentation states the company target: ["targeting 2027 to be fully post-quantum secure across its entire product suite"](https://developers.cloudflare.com/ssl/post-quantum-cryptography/).

## Four ways to make the origin hop post-quantum

We group [the post's options](https://blog.cloudflare.com/pq-your-domain/#your-to-do-list-and-the-dates) into four routes, sorted by what you control.

- **Upgrade the origin.** TLS 1.3 with X25519MLKEM768 is, for many origins, ["one software update away"](https://blog.cloudflare.com/pq-your-domain/). Automatic key exchange then finds it with no setting to change. This gives a preference, not a guarantee.
- **Enforce it.** The Post-quantum hybrid compliance requirement makes Cloudflare [offer only hybrid groups](https://developers.cloudflare.com/ssl/post-quantum-cryptography/pqc-to-origin/). This gives a guarantee on TLS 1.3, and fails closed.
- **Authenticate with a private CA.** No browser or operating system root store [trusts a public post-quantum CA yet](https://blog.cloudflare.com/pq-your-domain/). You control both ends of the origin hop, so your own ML-DSA certificate authority works today.
- **Tunnel around it.** For an origin that cannot easily be updated, [Cloudflare Tunnel](https://blog.cloudflare.com/pq-your-domain/) carries the request over a post-quantum connection that cloudflared opens.

The deciding fact is who runs the TLS library. Cloudflare can choose what it offers; only the origin can choose what it accepts. Every route either changes the origin's stack or moves the TLS endpoint next to it.

## Step 1: the visitor hop is post-quantum for key agreement only

At steps 1 and 2 the key agreement is post-quantum and the signature is not. X25519MLKEM768 is a hybrid: it runs classical X25519 and the post-quantum ML-KEM side by side, as [our explainer on hybrid key exchange](/apis-networking/hybrid-post-quantum-key-exchange/) walks through. Cloudflare calls it ["the only recommended algorithm"](https://blog.cloudflare.com/pq-your-domain/) for post-quantum encryption with TLS 1.3. Its TLS identifier is [`0x11ec`](https://developers.cloudflare.com/ssl/post-quantum-cryptography/#hybrid-key-agreement).

It needs TLS 1.3 at both ends. A client on TLS 1.2 still connects, but classically. A post-quantum client is safe from downgrade attacks, the post says, because TLS 1.3 [stops an attacker forcing a non-PQ algorithm](https://blog.cloudflare.com/pq-your-domain/). You can set a [minimum TLS version of 1.3](https://blog.cloudflare.com/pq-your-domain/) to refuse legacy clients. A stricter setting that refuses clients without post-quantum key agreement was due [before the end of December](https://blog.cloudflare.com/pq-your-domain/).

Authentication on this hop stays classical. Today, ["no operating system or browser supports public PQ certificates"](https://blog.cloudflare.com/pq-your-domain/). So Cloudflare is reissuing [over a hundred million certificates](https://blog.cloudflare.com/pq-your-domain/) it manages onto chains that use only P-384 CA keys, with P-384 leaf keys, by 15 January 2027. A larger elliptic curve buys margin. It is not post-quantum, and Cloudflare says so plainly. Its post-quantum certificate system for the public web is planned for [early 2027](https://blog.cloudflare.com/pq-your-domain/).

## Step 2: a monthly scan picks the key share for the origin

Automatic key exchange scans each origin about once a month and picks one key share for the whole zone. The docs give the rule. Cloudflare ranks each hostname's supported groups, weights them by the last 24 hours of traffic, and drops groups that fail the zone's compliance setting. Then ["the remaining group with the most traffic wins"](https://developers.cloudflare.com/ssl/origin-configuration/automatic-key-exchange/). It is [on for every zone on every plan](https://blog.cloudflare.com/pq-your-domain/).

The scan [tests TLS 1.3 handshakes only](https://developers.cloudflare.com/ssl/origin-configuration/automatic-key-exchange/), and does not check the origin certificate's validity. When X25519MLKEM768 wins, Cloudflare sends that share in the first ClientHello at step 3, with ["no extra round trip and no setting to change"](https://blog.cloudflare.com/pq-your-domain/). Cloudflare says this covers [more than 45 billion origin connections a day](https://blog.cloudflare.com/pq-your-domain/).

Cloudflare still [advertises the other allowed groups](https://developers.cloudflare.com/ssl/post-quantum-cryptography/pqc-to-origin/#post-quantum-key-agreement). An origin that wants a different one answers with a HelloRetryRequest, which costs one round trip: 20 ms at a 20 ms RTT (our number). A new preference rolls out to [1%, then usually 10%, 25%, 50%, 75% and 100%](https://developers.cloudflare.com/ssl/origin-configuration/automatic-key-exchange/) of connections. A significant rise in retries rolls it back.

Two caveats. Enterprise zones [offer only classical groups](https://developers.cloudflare.com/ssl/origin-configuration/automatic-key-exchange/) until a preference is saved; Free, Pro and Business zones also offer X25519MLKEM768. And the zone has one preference, so a hybrid-capable origin [can still receive a classical share first](https://developers.cloudflare.com/ssl/post-quantum-cryptography/pqc-to-origin/).

## Step 3: Post-quantum hybrid mode makes a classical origin fail with 525

Turn on the Post-quantum hybrid compliance requirement, and a TLS 1.3 origin without a hybrid group gets a [525 error instead of a classical connection](https://blog.cloudflare.com/pq-your-domain/). So does any `fetch()` from a Worker on that zone. The setting [lives under SSL/TLS, Overview](https://blog.cloudflare.com/pq-your-domain/), Configure, then "Origin connection & post-quantum encryption".

The 525 page states the rule: ["A TLS 1.3 handshake fails if the server supports none of the groups that Cloudflare offers."](https://developers.cloudflare.com/support/troubleshooting/http-status-codes/cloudflare-5xx-errors/error-525/#key-exchange-compliance-requirements) The mode works [even with Automatic key exchange off](https://developers.cloudflare.com/ssl/post-quantum-cryptography/pqc-to-origin/), and does not require post-quantum signatures.

Test before you switch. [The post gives this check](https://blog.cloudflare.com/pq-your-domain/), run against the origin and every TLS terminator in front of it:

```sh
openssl s_client -connect origin.example.com:443 -groups X25519MLKEM768 -brief
```

Success prints `Negotiated TLS1.3 group: X25519MLKEM768`. [OpenSSL 3.5 and later](https://blog.cloudflare.com/pq-your-domain/) enable the group by default. The [support list](https://developers.cloudflare.com/ssl/post-quantum-cryptography/pqc-support/) also names Go 1.24+, Node.js 24.5.0+, Caddy 2.10.0+ and Traefik 3.4.2+ as turning it on by default.

The Source does not say what the mode does to a TLS 1.2 origin. The docs advise configuring the origin to [accept only TLS 1.3 and hybrid groups](https://developers.cloudflare.com/ssl/post-quantum-cryptography/pqc-to-origin/) to require hybrid on every connection. We infer from that advice that a TLS 1.2 handshake is not covered by the mode.

## Step 4: ML-DSA certificates authenticate both ends of the origin hop

Steps 4 and 5 can be post-quantum today, with your own ML-DSA certificate authority. ML-DSA is the post-quantum signature algorithm Cloudflare supports, in [three sizes, ML-DSA-44, -65 and -87](https://developers.cloudflare.com/ssl/post-quantum-cryptography/pqc-support/). Two origin features have [accepted ML-DSA certificates since June 2026](https://blog.cloudflare.com/pq-your-domain/).

- **Custom Origin Trust Store**, part of Advanced Certificate Manager, needs Full (strict) mode. Upload your ML-DSA CA, and Cloudflare accepts only origin certificates that chain to it: ["Your origin proves itself to Cloudflare."](https://blog.cloudflare.com/pq-your-domain/)
- **Authenticated Origin Pulls**, free on every plan, takes an ML-DSA client certificate per zone or hostname. Cloudflare presents it on every connection: ["Cloudflare proves itself to your origin."](https://blog.cloudflare.com/pq-your-domain/)

The origin needs [TLS 1.3 and an ML-DSA-capable TLS library, such as OpenSSL 3.5.0 or later](https://developers.cloudflare.com/ssl/post-quantum-cryptography/pqc-to-origin/#post-quantum-signatures). Private keys must use seed-only encoding; the upload endpoints reject the expanded form. With the docs' example certificates, a good verification prints `Signature type: mldsa44`.

The downgrade risk sits in configuration. The origin [must reject classical client certificates](https://developers.cloudflare.com/ssl/post-quantum-cryptography/pqc-to-origin/#post-quantum-signatures). We infer that otherwise a classical certificate still passes, and the ML-DSA one adds nothing. Uploading a trust store CA [replaces the zone's default publicly trusted CAs](https://developers.cloudflare.com/ssl/post-quantum-cryptography/pqc-to-origin/#post-quantum-signatures), so upload only ML-DSA CAs. With X25519MLKEM768 as well, the hop is, in Cloudflare's words, ["encrypted, and authenticated in both directions"](https://blog.cloudflare.com/pq-your-domain/).

Without a private CA, wait for Origin CA. It issues classical certificates today and [ML-DSA ones from January 2027](https://blog.cloudflare.com/pq-your-domain/).

## Step 5: Tunnel covers an origin that cannot upgrade

At step 6, cloudflared opens an outbound connection to Cloudflare that [already uses X25519MLKEM768](https://blog.cloudflare.com/pq-your-domain/), with no change to the origin. Everything is post-quantum except step 8, the leg from cloudflared to the origin. Cloudflare's advice is to run cloudflared close to the origin, or on it.

Two details sit in the run parameters. By default the tunnel [falls back to non-PQ key agreement](https://developers.cloudflare.com/cloudflare-one/networks/connectors/cloudflare-tunnel/configure-tunnels/run-parameters/#post-quantum) "if there are issues connecting". The `--post-quantum` flag removes that fallback. From cloudflared 2026.5.0 it works over both `quic` and `http2`; earlier versions supported it only over `quic`.

Tunnel also sits outside the other origin controls. The Automatic key exchange preference [does not apply to it](https://developers.cloudflare.com/ssl/origin-configuration/automatic-key-exchange/), and Authenticated Origin Pulls [has no effect on Tunnel hostnames](https://developers.cloudflare.com/cloudflare-one/networks/connectors/cloudflare-tunnel/#outbound-only-connections), which authenticate with the tunnel's connector credentials. Those credentials are classical: post-quantum signatures are [not yet used for authentication on this path](https://developers.cloudflare.com/ssl/post-quantum-cryptography/pqc-to-origin/).

That changes in 2027. Cloudflare's internal CA [already issues ML-DSA certificates](https://blog.cloudflare.com/pq-your-domain/), and its trust anchor will ship inside cloudflared, so no root store is needed. A configuration flag arrives in January 2027, and the setting becomes the default in February; we infer 2027, as the post gives no year.

## The 2027 dates, hop by hop

The three 2027 deadlines in Cloudflare's list all fall on the visitor hop's certificates. The origin hop's 2027 dates are new options, not deadlines. Every row comes from [Cloudflare's to-do list and dates](https://blog.cloudflare.com/pq-your-domain/#your-to-do-list-and-the-dates) and the sections above it.

| Date | Hop | What changes | Post-quantum? |
|---|---|---|---|
| 15 Jan 2027 | Visitor | Every certificate Cloudflare manages is on a P-384 chain | No: a larger classical curve |
| January 2027 | Origin, direct | Origin CA issues private ML-DSA certificates | Yes, authentication |
| January 2027 | Origin, Tunnel | Post-quantum certificates in Tunnel, behind a configuration flag | Yes, authentication |
| February 2027 (year inferred) | Origin, Tunnel | The Tunnel setting becomes the default | Yes, authentication |
| 23 Feb 2027 | Visitor | Windows stops trusting P-256 CA certificates; self-managed chains must be reissued | No |
| By March 2027 | Origin, direct | Cloudflare announces an on-demand scanner, so an upgraded origin need not wait a month | Key agreement |
| 15 Mar 2027 | Visitor | Chrome, Apple and Edge reject chains with a P-256 CA key | No |

## What it costs

Each step has its price.

- **Bigger hellos.** An X25519 ClientHello almost always fits one packet; with ML-KEM it is [typically split across two](https://developers.cloudflare.com/ssl/post-quantum-cryptography/pqc-to-origin/#post-quantum-key-agreement). RFC 8446 allows that, but origins and middleboxes can mishandle it. The post also asks you to [check load balancers, WAF appliances and other middleboxes](https://blog.cloudflare.com/pq-your-domain/).
- **A month of lag.** An origin you upgrade today waits for its next scan, unless you enforce the mode.
- **Fail-closed enforcement.** Post-quantum hybrid mode trades a classical fallback for a 525.
- **Slower signing on the visitor hop.** P-384 makes ECDSA signing [substantially more expensive](https://blog.cloudflare.com/pq-your-domain/). Cloudflare wrote x86-64 and Arm64 assembly for BoringSSL that made P-384 signing 14 times faster than BoringSSL's generic code, in BoringSSL's benchmarks; the change is under upstream review.
- **A narrower trust store.** An ML-DSA trust store CA replaces the public CAs for the zone.
- **One classical leg.** Tunnel's last leg is only as strong as the origin.

## The evidence, and what the Source leaves out

Cloudflare publishes four numbers. Over 70% of browser traffic and more than 30% of origin traffic use post-quantum encryption. Automatic key exchange covers more than 45 billion origin connections a day, and over a hundred million certificates are being reissued. All four are [from the 11 December post](https://blog.cloudflare.com/pq-your-domain/), and the post cites [Cloudflare Radar](https://radar.cloudflare.com/post-quantum) for the first two.

The post does not say how the 30% and the 45 billion relate. It also does not say how many origins now present ML-DSA certificates, how often the 525 path fires, or what the split ClientHello costs in failed handshakes. Two features were due after the post. One exposes the visitor connection's key exchange group, due [the week of 13 December 2026](https://blog.cloudflare.com/pq-your-domain/); it reached [Rulesets on 11 December](https://developers.cloudflare.com/changelog/post/2026-12-11-tls-client-key-exchange-group/) and [Workers on 15 December](https://developers.cloudflare.com/changelog/post/2026-12-15-tls-client-key-exchange-group/). The other, the visitor-side setting that refuses non-post-quantum clients, had no Changelog entry we could find by 15 December.

## What an upgraded origin makes possible

Today most of the work is one origin change and one check. Run the OpenSSL test against every TLS terminator. Read the [`OriginTLSKeyExchangeGroup` log field](https://developers.cloudflare.com/ssl/post-quantum-cryptography/pqc-to-origin/) to see what each connection negotiated. Then decide between a preference and a guarantee.

The design is worth copying beyond Cloudflare. The client learns what the server supports, leads with the best share it found, and keeps a fallback, until the operator opts into failing closed. Your own service mesh or API gateway can follow the same order: measure, prefer, then enforce.

What could go right is an origin hop that is post-quantum end to end in 2027: X25519MLKEM768 for privacy, ML-DSA in both directions, and a Tunnel for what cannot move. The cost is a month of lag, a stricter failure mode and a private CA to run. The visitor hop's certificates stay classical until browsers trust a post-quantum CA.

## Sources

- [Ahead of the deadline: How Cloudflare is upgrading your domain's cryptography](https://blog.cloudflare.com/pq-your-domain/), Sharon Goldberg and Alex Krivit, Cloudflare blog, 11 December 2026
- [Post-quantum cryptography (PQC)](https://developers.cloudflare.com/ssl/post-quantum-cryptography/), Cloudflare SSL/TLS docs
- [Post-quantum between Cloudflare and origin servers](https://developers.cloudflare.com/ssl/post-quantum-cryptography/pqc-to-origin/), Cloudflare SSL/TLS docs
- [Automatic key exchange to origins](https://developers.cloudflare.com/ssl/origin-configuration/automatic-key-exchange/), Cloudflare SSL/TLS docs
- [PQC support](https://developers.cloudflare.com/ssl/post-quantum-cryptography/pqc-support/), Cloudflare SSL/TLS docs
- [Error 525](https://developers.cloudflare.com/support/troubleshooting/http-status-codes/cloudflare-5xx-errors/error-525/), Cloudflare support docs
- [Cloudflare Tunnel](https://developers.cloudflare.com/cloudflare-one/networks/connectors/cloudflare-tunnel/), Cloudflare One docs
- [Tunnel run parameters](https://developers.cloudflare.com/cloudflare-one/networks/connectors/cloudflare-tunnel/configure-tunnels/run-parameters/), Cloudflare One docs
- [Post-quantum adoption](https://radar.cloudflare.com/post-quantum), Cloudflare Radar
- [Client TLS key exchange group now available in Rulesets](https://developers.cloudflare.com/changelog/post/2026-12-11-tls-client-key-exchange-group/), Cloudflare Changelog, 11 December 2026
- [Detect post-quantum TLS connections in Workers](https://developers.cloudflare.com/changelog/post/2026-12-15-tls-client-key-exchange-group/), Cloudflare Changelog, 15 December 2026

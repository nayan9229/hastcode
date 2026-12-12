---
# Skeleton from Lead tdjgmr66 (Fly.io blog), picked 2026-12-12.
# Drafted to docs/editorial/concept-writing-guide.md. published and reviewed are the pick time in India (make daily may move them to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "Hybrid post-quantum key exchange: two secrets, one session key"
description: "Hybrid key exchange runs X25519 and ML-KEM side by side, so recorded traffic stays safe unless both break. The cost: bigger handshakes."
kind: concept
vertical: apis-networking
tags: ["post-quantum", "tls", "ml-kem", "key-exchange", "wireguard"]
published: "2026-12-12T21:25:38+05:30"
verified: 2026-12-12
reviewed: "2026-12-12T21:46:44+05:30"
author: callum-rook
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: concept-name.png
# hero_alt: "What the image shows"
related: [http-connection-reuse, fly-io-6pn-routing]
---

On 7 December, Fly.io [turned on post-quantum key exchange](https://fly.io/blog/post-quantum-blue-collar-security/) in two places: TLS at its edge, and the traffic its proxies pass to each other between regions. From that day, a new connection between two of those proxies opens differently. The key share in its opening message goes ["from 32 bytes to about 1,200 each way"](https://fly.io/blog/post-quantum-blue-collar-security/), so the message no longer fits in one packet. Between proxies, Fly.io says, that costs [one extra round trip on a new connection](https://fly.io/blog/post-quantum-blue-collar-security/). We follow that one handshake hop by hop: what the larger share carries, and how two secrets become one key. Then we count what the bytes cost, and why key exchange moved before certificates.

## TL;DR

- **Hybrid key exchange** runs a classical exchange (X25519) and a post-quantum one (ML-KEM) in the same handshake, and [derives the session key from both](https://fly.io/blog/post-quantum-blue-collar-security/). It stays secure [as long as at least one of the two remains secure](https://www.rfc-editor.org/rfc/rfc10024.html#section-3).
- In TLS 1.3 the X25519 hybrid group is **X25519MLKEM768**. The client sends a [1,216-byte key share](https://www.rfc-editor.org/rfc/rfc10024.html#section-4.1) and the server a [1,120-byte one](https://www.rfc-editor.org/rfc/rfc10024.html#section-4.2). Both sides [concatenate the two shared secrets](https://www.rfc-editor.org/rfc/rfc10024.html#section-4.3) into the key schedule.
- Key exchange moves first because recorded traffic can be [decrypted later](https://www.rfc-editor.org/rfc/rfc9954.html#section-1.2), while [session authentication cannot be retroactively broken](https://www.rfc-editor.org/rfc/rfc9954.html#section-1.3). Certificates wait for post-quantum certificates, which [no public CA issues yet](https://planetscale.com/blog/retiring-p-256-post-quantum-tls#post-quantum).
- The cost lands on new connections: a ClientHello [split into two packets](https://blog.google/chromium/advancing-our-amazing-bet-on-asymmetric/) in Chrome's rollout, and Fly.io pays [one extra round trip](https://fly.io/blog/post-quantum-blue-collar-security/) per new proxy connection. Pooled connections [won't notice](https://fly.io/blog/post-quantum-blue-collar-security/).
- To adopt it, take the runtime default ([Go 1.24 enables it](https://go.dev/doc/go1.24#cryptotlspkgcryptotls)) and add a crypto backend where a library lacks ML-KEM. Where a protocol such as WireGuard has no hybrid handshake, use a [pre-shared key](https://www.wireguard.com/protocol/).

## Hybrid key exchange derives one key from two exchanges

A **key exchange** lets two parties agree on a secret over a network anyone can watch. **X25519** is the classical one here: each side sends a [32-byte share](https://www.rfc-editor.org/rfc/rfc10024.html#section-4.1). **ML-KEM** is a post-quantum key encapsulation mechanism (KEM), [formerly known as Kyber and specified in FIPS 203](https://go.dev/doc/go1.24#crypto-mlkem). With a KEM, the client sends an **encapsulation key**. The server encapsulates a secret to that key and [returns a ciphertext](https://www.rfc-editor.org/rfc/rfc10024.html#section-4.2).

A **hybrid** runs both at once. RFC 10024 takes its definition from the IETF's hybrid framework. It combines the outputs ["to provide security as long as at least one of the component algorithms remains secure, even if the others are compromised"](https://www.rfc-editor.org/rfc/rfc10024.html#section-3). Fly.io puts it more briefly: ["Breaking one gets you nowhere, because you need both."](https://fly.io/blog/post-quantum-blue-collar-security/)

That is the whole promise. A large quantum computer could [work out a classical key](https://fly.io/blog/post-quantum-blue-collar-security/) from the public values, but would still face ML-KEM. An attacker who finds a flaw in ML-KEM still faces X25519.

Two things do not count. A post-quantum certificate is a separate migration: the hybrid protects secrecy, and the [authentication side is out of scope](https://www.rfc-editor.org/rfc/rfc9954.html#section-1.3) for the TLS design. And WireGuard's pre-shared key, covered below, adds a symmetric secret rather than a second public-key exchange.

## Steps 1 and 2: the ClientHello carries two keys and splits in two

```mermaid
%% title: One new TLS 1.3 connection with X25519MLKEM768, from the client's first message to its first request
sequenceDiagram
  participant C as Client (proxy, region 1)
  participant P as Path (network and middleboxes)
  participant S as Server (proxy, region 2)
  C->>P: 1. ClientHello, key share 1,216 bytes
  Note over C,P: More than one packet
  P->>S: 2. ClientHello arrives in two packets
  S->>C: 3. ServerHello, key share 1,120 bytes
  Note over C,S: 4. Each side joins two secrets: 64 bytes into the key schedule
  S->>C: 5. Certificate, CertificateVerify, Finished
  Note over S: Certificate signature: classical, unchanged
  C->>S: 6. Finished, then the first request
  alt Path mishandles the split ClientHello
    P--xC: 7. No ServerHello: the handshake times out
  end
```

The diagram uses X25519MLKEM768, the group [Go enables by default](https://go.dev/doc/go1.24#cryptotlspkgcryptotls). Fly.io's post names ML-KEM but not the group. Its "32 bytes to about 1,200" matches this group's sizes, so we infer the same shape.

At step 1, the client offers group `0x11EC`, [registered for X25519MLKEM768](https://www.rfc-editor.org/rfc/rfc10024.html#section-7.1). Its key share is [the ML-KEM-768 encapsulation key followed by the X25519 share](https://www.rfc-editor.org/rfc/rfc10024.html#section-4.1). Laid out from RFC 10024, not captured:

```text
KeyShareEntry (in ClientHello)
  group         0x11EC  X25519MLKEM768
  key_exchange  1,216 bytes
    bytes 0-1183     ML-KEM-768 encapsulation key (1,184 bytes)
    bytes 1184-1215  X25519 ephemeral share (32 bytes)
```

The order looks backwards next to the group's name. RFC 10024 notes the share order ["has been reversed. This is due to historical reasons."](https://www.rfc-editor.org/rfc/rfc10024.html#section-4.1)

At step 2, the larger message reaches the server in two pieces. The hybrid framework expects this: ML-KEM fits TLS's limits, ["although this may result in ClientHello messages larger than a single packet"](https://www.rfc-editor.org/rfc/rfc9954.html#section-4).

## Steps 3 to 6: two secrets become one handshake secret

At step 3, the server answers with its own share: [the ML-KEM ciphertext, then its X25519 share](https://www.rfc-editor.org/rfc/rfc10024.html#section-4.2), 1,120 bytes in all (1,088 plus 32). The server must first [check the client's encapsulation key](https://www.rfc-editor.org/rfc/rfc10024.html#section-4.2) as FIPS 203 requires, and abort with `illegal_parameter` if it fails.

At step 4, each side now holds two 32-byte secrets. The shared secret is ["the concatenation of the ML-KEM shared secret and the X25519 shared secret"](https://www.rfc-editor.org/rfc/rfc10024.html#section-4.3): 64 bytes. ML-KEM comes first so that the first secret comes from a [FIPS-approved scheme](https://www.rfc-editor.org/rfc/rfc10024.html#section-5).

Those 64 bytes go where the classical secret used to go. The framework inserts them into the TLS 1.3 key schedule ["in place of the (EC)DHE shared secret"](https://www.rfc-editor.org/rfc/rfc9954.html#section-3.3). Every key after that, including the one for the first request, depends on both secrets.

At step 5, the server proves its identity with its certificate, as before. Nothing in the hybrid changes that signature. At step 6, the client finishes and sends its request.

## The bill: two packets, and a round trip on new connections

The round-trip ledger for one new connection, before and after:

| What crosses the wire | X25519 alone | X25519MLKEM768 | At a 100 ms RTT (our number) |
|---|---|---|---|
| Client key share | [32 bytes](https://www.rfc-editor.org/rfc/rfc10024.html#section-4.1) | [1,216 bytes](https://www.rfc-editor.org/rfc/rfc10024.html#section-4.1) | |
| Server key share | [32 bytes](https://www.rfc-editor.org/rfc/rfc10024.html#section-4.2) | [1,120 bytes](https://www.rfc-editor.org/rfc/rfc10024.html#section-4.2) | |
| Extra round trips, new Fly.io proxy connection | 0 | [1](https://fly.io/blog/post-quantum-blue-collar-security/) | +100 ms |
| Extra round trips, pooled or long-lived connection | 0 | [0](https://fly.io/blog/post-quantum-blue-collar-security/) | 0 ms |

The design goal was no extra round trip. The hybrid framework says negotiating it ["should not lead to extra round trips"](https://www.rfc-editor.org/rfc/rfc9954.html#section-1.4). Fly.io ties its one to the opening message [no longer fitting in one packet](https://fly.io/blog/post-quantum-blue-collar-security/), and says no more about the mechanism.

Chrome reported the packet split's cost in May 2024, with ML-KEM's draft predecessor, Kyber. A Kyber exchange was [about 1 KB per peer against 32 bytes](https://blog.google/chromium/advancing-our-amazing-bet-on-asymmetric/), and the split ClientHello gave ["a 4% median latency increase"](https://blog.google/chromium/advancing-our-amazing-bet-on-asymmetric/) to TLS handshakes in Chrome on desktop.

Who pays depends on how often you open connections. In Fly.io's words, ["Anything long-lived or pooled, which is most HTTP, won't notice."](https://fly.io/blog/post-quantum-blue-collar-security/) Workloads with many short connections feel it most. The fix is the old one: [reuse connections](/apis-networking/http-connection-reuse/), so the handshake is rare.

## The failure branch: a path that cannot handle a large hello

Step 7 is the case to plan for. Chrome's rollout [revealed "a number of previously-existing bugs"](https://blog.google/chromium/advancing-our-amazing-bet-on-asymmetric/) in several TLS middlebox products. Go 1.24 names the server-side version: servers that do not handle large records correctly, [causing a timeout during the handshake](https://go.dev/doc/go1.24#cryptotlspkgcryptotls).

From the client, this looks like a connection that opens and then goes silent. The ClientHello left, and no ServerHello came back. No request data was sent yet. We infer that a retry without the hybrid group is safe for the request, but gives up the protection for that connection.

Go's escape hatch is a setting: [`GODEBUG` `tlsmlkem=0` reverts the default](https://go.dev/doc/go1.24#cryptotlspkgcryptotls). Chrome offered enterprises a [temporary policy to opt out](https://blog.google/chromium/advancing-our-amazing-bet-on-asymmetric/). Chrome's is temporary, a stopgap while the broken box gets fixed.

Fly.io names the same risk: some old middleboxes [mishandle a split opening message](https://fly.io/blog/post-quantum-blue-collar-security/), as Chrome found. On its own traffic it reports ["seen nothing so far"](https://fly.io/blog/post-quantum-blue-collar-security/).

## Key exchange moves first because traffic can be recorded now

The threat has a name. The hybrid framework calls it ["retroactive decryption"](https://www.rfc-editor.org/rfc/rfc9954.html#section-1.2), also known as harvest-now-decrypt-later. An adversary who passively recorded handshakes and encrypted traffic can decrypt them later, once a quantum computer or some other cryptanalytic breakthrough arrives.

No such machine exists today, Fly.io notes, but an observer on the path can [record traffic now and keep it](https://fly.io/blog/post-quantum-blue-collar-security/). The protection must be in place before the recording. In Fly.io's words: ["You cannot un-record traffic."](https://fly.io/blog/post-quantum-blue-collar-security/) It names large states, with access to undersea cables and major interconnects, as the [most likely first attackers](https://fly.io/blog/post-quantum-blue-collar-security/).

Authentication has no such deadline. RFC 9954 gives the reason: ["session authentication cannot be retroactively broken."](https://www.rfc-editor.org/rfc/rfc9954.html#section-1.3) Breaking a certificate key lets an attacker [impersonate a server](https://planetscale.com/blog/retiring-p-256-post-quantum-tls#our-view-of-the-threat) from then on, while past traffic stays secure. Chrome's team drew the same line: ["migrating authentication is less urgent than key exchange."](https://blog.google/chromium/advancing-our-amazing-bet-on-asymmetric/)

PlanetScale's 10 December plan follows that order, [key exchange before certificates](https://planetscale.com/blog/retiring-p-256-post-quantum-tls#retiring-p-256). Its database certificates move from P-256 to P-384 keys ["until post-quantum certificates are available"](https://planetscale.com/blog/retiring-p-256-post-quantum-tls#database-endpoint-certificates). It expects new certificate formats, most likely Merkle Tree Certificates, in [early 2027, with no firm date](https://planetscale.com/blog/retiring-p-256-post-quantum-tls#post-quantum).

## Why the classical half stays

Dropping X25519 would save 32 bytes each way. Fly.io calls the question of keeping it ["a live argument"](https://fly.io/blog/post-quantum-blue-collar-security/), and its post gives three reasons the hedge still earns its place.

New math can fail fast. In 2022 SIKE, a candidate built on different math from ML-KEM, was [broken on a laptop in about an hour](https://fly.io/blog/post-quantum-blue-collar-security/), after years of NIST review.

The math under ML-KEM is still being studied. On 30 November, Anthropic published four papers describing [a quantum attack on lattice math](https://fly.io/blog/post-quantum-blue-collar-security/), the kind ML-KEM relies on. Fly.io reports that [nobody who has assessed it](https://fly.io/blog/post-quantum-blue-collar-security/) thinks it is practical against the real algorithm today.

Implementations fail too. In 2023 KyberSlash was a bug in which several libraries [leaked the secret key through small timing differences](https://fly.io/blog/post-quantum-blue-collar-security/). RFC 10024 also encourages implementers to use implementations [resistant to side-channel attacks](https://www.rfc-editor.org/rfc/rfc10024.html#section-6).

We infer the shape of the bet. The hybrid costs 32 bytes per side over ML-KEM alone, and buys cover against a broken algorithm, a broken library, or both.

## Practice one: take the runtime default, and do not pin

Fly.io had [not planned post-quantum work for 2026](https://fly.io/blog/post-quantum-blue-collar-security/). NIST's statement on 3 December suggested to ["accelerate what you already planned"](https://fly.io/blog/post-quantum-blue-collar-security/), and the changes shipped by 7 December.

Most of it came free. Go 1.24, released in February 2025, made X25519MLKEM768 ["enabled by default when Config.CurvePreferences is nil"](https://go.dev/doc/go1.24#cryptotlspkgcryptotls). At Fly.io, `flyctl`, API clients, internal Go services, WireGuard-over-WebSockets and `fly ssh` [picked it up through routine upgrades](https://fly.io/blog/post-quantum-blue-collar-security/).

PlanetScale saw the same on its database endpoints, which have offered the hybrid [since September 2026](https://planetscale.com/blog/retiring-p-256-post-quantum-tls#what-is-in-place). Go 1.24 and later [negotiate it automatically](https://planetscale.com/blog/retiring-p-256-post-quantum-tls#what-is-in-place), and libpq does on [OpenSSL 3.5 or later](https://planetscale.com/blog/retiring-p-256-post-quantum-tls#postgres-key-exchange).

The other half of the practice is not to freeze what you have. PlanetScale's advice: ["Do not pin keys or CAs. Use your system's root certificate store."](https://planetscale.com/blog/retiring-p-256-post-quantum-tls#what-customers-need-to-do) It [re-keys certificates on renewal](https://planetscale.com/blog/retiring-p-256-post-quantum-tls#what-customers-need-to-do) without advance notice. We infer the same of a hand-written `CurvePreferences` list: once set, [only its contents count](https://go.dev/doc/go1.24#cryptotlspkgcryptotls), so it stays on the curves of the day it was written.

The cost: defaults move only as fast as your slowest client. libmysqlclient 8.0.34 through 9.1 offers [only P-256, P-384 and P-521](https://planetscale.com/blog/retiring-p-256-post-quantum-tls#mysql-key-exchange), and [a newer OpenSSL alone](https://planetscale.com/blog/retiring-p-256-post-quantum-tls#what-customers-need-to-do) does not change that.

## Practice two: add a second backend where a library lacks ML-KEM

Fly.io's proxy is written in Rust, and it did not get the default for free. The crypto backend behind its TLS library had no ML-KEM, so the team [added "a second backend for that one algorithm"](https://fly.io/blog/post-quantum-blue-collar-security/). The post does not name the TLS library or either backend.

This is the narrow path when a stack lags: keep the TLS library, and plug in an implementation of the missing algorithm. That let the traffic the proxy routes between regions go [post-quantum on 7 December](https://fly.io/blog/post-quantum-blue-collar-security/).

The cost is a second cryptographic dependency to watch. We infer that it doubles the places a KyberSlash-style timing bug could live, and that it needs its own upgrade path. Fly.io's broader advice fits here: know what you run, keep it current, and be able to [swap parts quickly](https://fly.io/blog/post-quantum-blue-collar-security/).

## Practice three: a pre-shared key where the handshake has no hybrid

Some hops are not TLS. Fly.io's WireGuard mesh, which carries [direct private-network traffic between hosts](https://fly.io/blog/post-quantum-blue-collar-security/), is not migrated yet. Its routing is covered in [how 6PN replaced a fleet-wide phonebook](/apis-networking/fly-io-6pn-routing/). Fly.io gives the reason plainly: ["WireGuard has no post-quantum handshake by design."](https://fly.io/blog/post-quantum-blue-collar-security/)

WireGuard's own answer is a symmetric secret. Its protocol page describes ["an optional pre-shared key that is mixed into the public key cryptography"](https://www.wireguard.com/protocol/), offered "for, say, post-quantum resistance". When no key is configured, the value is [an all-zero string of 32 bytes](https://www.wireguard.com/protocol/). Fly.io says it [plans to use that key](https://fly.io/blog/post-quantum-blue-collar-security/), and gives no date.

The cost is distribution. Tunnels that `flyctl` manages, `fly ssh` and `fly proxy`, [can get the pre-shared key from Fly.io](https://fly.io/blog/post-quantum-blue-collar-security/). A config exported by hand into your own WireGuard client will need recreating. We infer that the protection then rests on the channel that delivered the key, since a quantum attacker who recorded that delivery could recover it.

## What hybrid key exchange is not

It is not post-quantum authentication. After the migration, PlanetScale's database certificates still use [P-256 keys, moving to P-384](https://planetscale.com/blog/retiring-p-256-post-quantum-tls#database-endpoint-certificates). The hybrid protects what a recording reveals, not who you are talking to.

It is not needed where no public-key encryption runs. Fly.io's auth tokens have [nothing to migrate](https://fly.io/blog/post-quantum-blue-collar-security/): Macaroons do not use public-key encryption.

It is not a defence against today's attacker. Fly.io's post turns from lattices to [updating dependencies, scanning and config](https://fly.io/blog/post-quantum-blue-collar-security/). Its line: ["You don't need a quantum computer to break open an unpatched box."](https://fly.io/blog/post-quantum-blue-collar-security/) We infer the boundary: the hybrid closes a future gap in recorded traffic, and leaves every present-day gap where it was.

## What understanding the hybrid makes possible

You can now map your own hops the way Fly.io did. Its post lists each path with its status. `flyctl` to the API and inter-region proxy traffic are [post-quantum as of 7 December](https://fly.io/blog/post-quantum-blue-collar-security/). Managed Postgres is covered at the proxy, with [one internal hop behind it](https://fly.io/blog/post-quantum-blue-collar-security/) on the WireGuard mesh. Write the same list for your system: every hop, its protocol, its library and version.

You can price the change before you ship it. Count new connections per second on each hop, and multiply by one round trip where your path pays one. Pooled hops cost close to nothing. Short-lived ones tell you where to add [connection reuse](/apis-networking/http-connection-reuse/) first.

You can also check the defaults: Go 1.24 or later with `CurvePreferences` left nil, OpenSSL 3.5 or later under libpq, and no pinned keys.

The hopeful part is how little of this was a project. Fly.io turned on both places four days after NIST's statement, and its Go tools got the hybrid through routine upgrades. A system that stays current gets the hybrid by default, and the traffic recorded from then on stays private even if one of its two algorithms breaks.

## Sources

- Fly.io, ["Blue Collar Security in the Quantum Age"](https://fly.io/blog/post-quantum-blue-collar-security/), Fly.io blog, December 2026.
- K. Kwiatkowski, P. Kampanakis, B. E. Westerbaan, D. Stebila, [RFC 10024: "Post-Quantum Traditional (PQ/T) Hybrid Key Agreement Mechanisms for TLS 1.3"](https://www.rfc-editor.org/rfc/rfc10024.html), IETF, August 2026.
- D. Stebila, S. Fluhrer, S. Gueron, [RFC 9954: "Hybrid Key Exchange in TLS 1.3"](https://www.rfc-editor.org/rfc/rfc9954.html), IETF, July 2026.
- Travis Cole and Nick Van Wiggeren, ["Retiring P-256 and moving to post-quantum TLS"](https://planetscale.com/blog/retiring-p-256-post-quantum-tls), PlanetScale blog, 10 December 2026.
- The Go team, ["Go 1.24 Release Notes"](https://go.dev/doc/go1.24), February 2025.
- WireGuard, ["Protocol & Cryptography"](https://www.wireguard.com/protocol/).
- David Adrian, Bob Beck, David Benjamin, Devon O'Brien, ["Advancing Our Amazing Bet on Asymmetric Cryptography"](https://blog.google/chromium/advancing-our-amazing-bet-on-asymmetric/), Chromium blog, 23 May 2024.

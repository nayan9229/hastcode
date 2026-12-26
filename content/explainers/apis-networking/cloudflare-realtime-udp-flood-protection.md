---
# Skeleton from Lead smg27zyt (Cloudflare blog), picked 2026-12-26.
# Follows docs/editorial/case-study-writing-guide.md; no author notes
# are left. published and reviewed are the pick time in India (make daily may move them to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "Cloudflare Realtime UDP flood protection: an eBPF socket filter"
description: "Cloudflare Realtime filters STUN and TURN packets at the socket, not in XDP: each drop costs more, but other edge traffic pays no added latency."
kind: case-study
vertical: apis-networking
tags: ["ebpf", "ddos", "webrtc", "turn", "cloudflare"]
published: "2026-12-25T23:18:55+05:30"
verified: 2026-12-27
reviewed: "2026-12-27T00:14:44+05:30"
author: callum-rook
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: system-name.png
# hero_alt: "What the image shows"
related: [fly-io-6pn-routing]
---

In 2025 a UDP flood throttled video communication on Cloudflare's TURN service, and [the limit that dropped the packets was Cloudflare's own](https://blog.cloudflare.com/dos-protection-stun-turn/): one packet budget per UDP service, shared by every source. Cloudflare Realtime's fix, [published on 22 December 2026](https://blog.cloudflare.com/dos-protection-stun-turn/), is an eBPF program, code that runs inside the Linux kernel, on the service's socket. It drops packets that are not STUN or TURN and checks TURN media against known allocations, and a rate limit per end user came with it. We follow two packets from the anycast edge to the server and mark every drop point.

## TL;DR

- Cloudflare Realtime guards `stun.cloudflare.com` and `turn.cloudflare.com` with [an eBPF socket filter](https://blog.cloudflare.com/dos-protection-stun-turn/): a kernel program that drops invalid UDP packets after Linux routing and before the userspace server sees them.
- It exists because a generic protection on the edge [limited the packets a UDP service could answer each second, with one budget for every source](https://blog.cloudflare.com/dos-protection-stun-turn/). In 2025 a flood spent that budget and the limit throttled video over TURN.
- Three checks do the work: [message structure against RFC 8489](https://blog.cloudflare.com/dos-protection-stun-turn/), a lookup of each TURN media packet's allocation in an eBPF map that the server updates, and a rate limit per end user. We infer the limiter runs in the same filter.
- The price: a socket filter drops far fewer packets per CPU than XDP, the hook in the network driver. Cloudflare's 2018 test measured [roughly 512,000 against 10 million a second](https://blog.cloudflare.com/how-to-drop-10-million-packets). Allocation state also lives in two places, and the post gives no latency or CPU figures for the filter.

## Two packets, four shared hops, three checks

The diagram is ours, redrawn from the text of Cloudflare's posts; Cloudflare's own figures are in [the original](https://blog.cloudflare.com/dos-protection-stun-turn/). It follows two packets. A STUN binding request asks the server [which public IP address and port the client appears from](https://blog.cloudflare.com/dos-protection-stun-turn/): one round trip, a request and a response. A TURN media packet uses an allocation, [a relayed address the server leases to an authenticated client](https://blog.cloudflare.com/dos-protection-stun-turn/) when two peers cannot connect directly.

```mermaid
%% title: One STUN binding request and one TURN media packet from the anycast edge to the server, with each drop point (redrawn from Cloudflare's description)
sequenceDiagram
  participant P as Source (internet)
  participant E as Edge (anycast data center)
  participant U as Unimog (XDP, every server)
  participant K as Routing and tubular (kernel)
  participant F as Socket filter (eBPF)
  participant S as STUN/TURN server (userspace)
  P->>E: 1. UDP datagram to port 3478
  E->>U: 2. Closest data center
  U->>K: 3. One server for this source
  K->>F: 4. The service's socket
  Note over F: 5. Not shaped like STUN or TURN: drop
  alt STUN binding request
    Note over F: 6a. End user over its rate limit: drop
    F->>S: 7a. Binding request
    S->>P: 8a. Binding response, 1.5 times the request
  else TURN media packet
    S->>F: 6b. Earlier: allocation written to the eBPF map
    Note over F: 7b. No allocation in the map: drop
    F->>S: 8b. Media packet, relayed to the peer
  end
  Note over E,S: Outbound, the generic per-service packet limit (since raised)
```

Both packets share steps 1 to 4. Steps 5 to 8 are the three checks. The post does not say where the rate limiter runs, or in what order the checks run. We infer the limiter sits in the filter (step 6a) and that structure comes first, because the other two need a parsed message.

## The 2025 root cause was the edge's own packet limit

The TURN servers were not the cause. Cloudflare writes that the root cause ["was not from our media services themselves, but the architecture of our edge servers"](https://blog.cloudflare.com/dos-protection-stun-turn/). Later it is blunter: the incident ["was caused by a shared DoS-protection limit on the egress path"](https://blog.cloudflare.com/dos-protection-stun-turn/). A traffic spike exceeded the limit, and the limit dropped Realtime's outbound packets.

Customers saw throttling. Video communication through TURN behaved [as if their connections were hitting a network throughput threshold](https://blog.cloudflare.com/dos-protection-stun-turn/).

[Every Cloudflare edge service sits under](https://blog.cloudflare.com/dos-protection-stun-turn/) a DoS protection called the denial of service daemon, DoSD. The system it powers [runs on every server in every edge data center](https://blog.cloudflare.com/deep-dive-cloudflare-autonomous-edge-ddos-protection/), analyses packets and pushes mitigation rules. UDP services such as STUN and TURN, the new post goes on, have a generic protection that [caps the packets per second the service can answer](https://blog.cloudflare.com/dos-protection-stun-turn/). Past that, it drops egress (outbound) packets. The post sets the two side by side without linking them; we infer the generic limit is DoSD's.

The post's text gives the year and little else: no month, duration or packet rate. It shows one chart from the incident. Cloudflare's [2021 description of DoSD](https://blog.cloudflare.com/deep-dive-cloudflare-autonomous-edge-ddos-protection/) does not cover this per-service limit.

## One budget for every source lets one source spend it

The limit counted the service, not the source. In Cloudflare's words, ["the rate limit budget is shared by every source"](https://blog.cloudflare.com/dos-protection-stun-turn/), so a single end user with enough power can reach the limit alone. We infer the limit then cannot tell a flood's responses from a call's media, because the budget records no source.

Take a budget of 100,000 packets a second and a caller who sends 50 (both numbers ours; Cloudflare publishes none). A flood that draws 100,000 responses a second fills the budget. The caller's 50 packets now compete for the same slots.

Cloudflare [raised the generic UDP limit](https://blog.cloudflare.com/dos-protection-stun-turn/), leaving more headroom for legitimate traffic. In our view a larger shared budget is still shared: a larger flood spends it. The post concludes that Realtime ["needed a smarter, protocol-specific protection"](https://blog.cloudflare.com/dos-protection-stun-turn/).

TURN's documented limits show the right key. As of December 2026 [they apply](https://developers.cloudflare.com/realtime/turn/#limits) "to each TURN allocation independently", with a packet-rate limit of 5,000 to 10,000 a second. The post does not say whether these are the limiter it added.

## A binding response is 1.5 times its request, which is why the limit exists

Cloudflare puts STUN's amplification factor at 1.5: a binding response ["is 50% bigger than the request"](https://blog.cloudflare.com/dos-protection-stun-turn/). The public STUN server [can be used by anyone, without authentication](https://blog.cloudflare.com/dos-protection-stun-turn/). An attacker who spoofs a victim's IP address has the larger response sent to the victim.

RFC 8489 describes the same attack: a rogue client using a STUN server ["as a reflector"](https://www.rfc-editor.org/rfc/rfc8489.html#section-16.1.2). It notes that the server sends one packet for each packet it receives, and that the data grows a little because responses are typically larger than requests.

The RFC's field sizes give a figure close to Cloudflare's. A Binding request [needs no attributes](https://www.rfc-editor.org/rfc/rfc8489.html#section-6.1), so it can be the bare [20-byte header](https://www.rfc-editor.org/rfc/rfc8489.html#section-5). A success response [adds an XOR-MAPPED-ADDRESS attribute](https://www.rfc-editor.org/rfc/rfc8489.html#section-6.3.1.1): a [4-byte attribute header](https://www.rfc-editor.org/rfc/rfc8489.html#section-14) and, for IPv4, an 8-byte value (sections [14.1](https://www.rfc-editor.org/rfc/rfc8489.html#section-14.1) and [14.2](https://www.rfc-editor.org/rfc/rfc8489.html#section-14.2)). That is 32 bytes against 20, or 1.6 times, before UDP and IP headers. The arithmetic is ours, summed from the RFC's field widths; the post does not show the packet sizes behind its 1.5.

Amplification is why the limit exists. Cloudflare's DoS team [built the threshold to mitigate it](https://blog.cloudflare.com/dos-protection-stun-turn/): without such protection, attackers could use Cloudflare's infrastructure to attack other servers. The post says the limit was raised and never says it was removed, so we infer it stays, with the new filter working ahead of it.

## Why the filter runs at the socket and not in XDP

XDP runs before Linux routing, so a filter there would run on every packet that crosses the network interface, whatever service it is for. The post says XDP ["would be the perfect hook for the job"](https://blog.cloudflare.com/dos-protection-stun-turn/): Cloudflare's hardware supports it, and it performs best of eBPF's packet filtering techniques. Then it rejects XDP. The filter would add latency to all traffic bound for Cloudflare's edge, ["on the order of nanoseconds, but nanoseconds matter at this level"](https://blog.cloudflare.com/dos-protection-stun-turn/).

eBPF [runs sandboxed programs inside the kernel](https://ebpf.io/what-is-ebpf/). XDP (eXpress Data Path) runs them [in the network driver, before the kernel allocates the packet's buffer](https://blog.cloudflare.com/how-to-drop-10-million-packets).

Three options appear in the post:

- **Raise the generic limit.** Done, but it is still one shared budget.
- **Filter in XDP.** The best performance, and every packet of every service would pay for it.
- **Filter at the socket.** A hook [called after Linux routing, at the socket level](https://blog.cloudflare.com/dos-protection-stun-turn/), which the post calls its only choice at that point. We infer it runs only for packets already routed to the STUN or TURN socket.

It names no other hook.

XDP is already busy on this path. Unimog [forwards packets from XDP](https://blog.cloudflare.com/unimog-cloudflares-edge-load-balancer/), and Cloudflare's attack mitigation [runs before it, in a chain of XDP programs run for each packet](https://blog.cloudflare.com/unimog-cloudflares-edge-load-balancer/). We infer that this is the objection: the chain belongs to every product on the server, and a parser for one product's protocol would cost them all.

## Steps 1 to 4: anycast, Unimog and routing carry the packet to a socket

Four hops bring the packet to a socket, and none of them reads STUN or TURN.

At step 1 the source addresses UDP port 3478. TURN also [listens on port 443](https://blog.cloudflare.com/dos-protection-stun-turn/), which firewalls rarely block. At step 2 anycast, one address announced from many places, [routes the packet to the closest Cloudflare data center](https://blog.cloudflare.com/dos-protection-stun-turn/).

At step 3 the data center's router can send the packet to any server, and Unimog takes over. Unimog is Cloudflare's [layer 4 load balancer, an XDP program on every server](https://blog.cloudflare.com/unimog-cloudflares-edge-load-balancer/). It [hashes the packet's 4-tuple](https://blog.cloudflare.com/unimog-cloudflares-edge-load-balancer/) (both addresses and both ports), picks a server from a shared forwarding table and forwards the packet there. STUN and TURN carry no connection ID, so Unimog [keeps one client's requests on the same server](https://blog.cloudflare.com/webrtc-turn-using-anycast/). That server's TURN process holds the allocation [in its memory](https://blog.cloudflare.com/dos-protection-stun-turn/).

At step 4 [Linux routes the packet to the correct socket](https://blog.cloudflare.com/dos-protection-stun-turn/), which the post calls a tubular socket. Tubular is Cloudflare's tooling for the kernel's `sk_lookup` hook: it [binds a protocol, prefix and port to a socket](https://blog.cloudflare.com/tubular-fixing-the-socket-api-with-ebpf/).

The post does not say how tubular's hook and the socket filter are ordered. The kernel runs `sk_lookup` [when the transport layer needs to find a socket for an incoming packet](https://docs.kernel.org/bpf/prog_sk_lookup.html#hooks). A socket filter needs that socket first, so we infer the filter runs after it.

## Check one: the packet must be shaped like STUN or TURN

The filter is an eBPF program on the socket-filter hook, and one of its tests is structural: inside the kernel, it drops any packet that does not follow the structure of a STUN or TURN message. The hook runs ["right after Linux routes a packet to a socket, just before the packet reaches userspace"](https://blog.cloudflare.com/dos-protection-stun-turn/). A userspace program [attaches a socket filter to a socket](https://docs.kernel.org/networking/filter.html), so the filter sees only that socket's packets.

This check stops the noise. Scanners find the open ports and send traffic that is [neither valid STUN nor valid TURN](https://blog.cloudflare.com/dos-protection-stun-turn/), and attackers flood the same ports with random UDP.

STUN is the simple case, because it is stateless: the packet's structure [has to follow RFC 8489](https://blog.cloudflare.com/dos-protection-stun-turn/). The post shows the message structure in a figure, and its text names no fields. The RFC offers a filter three fixed points in the [20-byte header](https://www.rfc-editor.org/rfc/rfc8489.html#section-5):

| Header field | Rule in RFC 8489, section 5 |
|---|---|
| First 2 bits | MUST be zero |
| Message length | Counts the bytes after the header; its last 2 bits are always zero |
| `Magic Cookie`, 32 bits | MUST be `0x2112A442` |

The RFC notes that [each of the three helps to tell STUN from other protocols](https://www.rfc-editor.org/rfc/rfc8489.html#section-5). Every TURN message except ChannelData [is STUN-formatted](https://www.rfc-editor.org/rfc/rfc8656.html#section-5), so the same header covers TURN's requests. We infer the filter tests some of these fields; the post's text does not say which. A random payload matches the 32-bit cookie about once in 4.3 billion tries (our arithmetic).

## Check two: a TURN media packet must match an allocation in an eBPF map

The TURN server copies its allocations into an eBPF map, and the filter reads it. [Each time an allocation is created, updated or deleted](https://blog.cloudflare.com/dos-protection-stun-turn/), userspace replicates that state to the map. For each media packet the filter looks up the targeted allocation and, if none exists, drops the packet.

Structure cannot do this job. TURN is stateful: an allocation is [a relayed transport address granted through an Allocate request](https://www.rfc-editor.org/rfc/rfc8656.html#section-2), and it lasts [10 minutes by default](https://www.rfc-editor.org/rfc/rfc8656.html#section-3.2) unless the client refreshes it. A well-formed packet for an allocation that never existed looks the same as a real one.

A BPF map is [storage shared between the kernel and userspace](https://docs.kernel.org/bpf/maps.html): userspace reaches it [through the `bpf` syscall, and a BPF program through helper functions](https://docs.kernel.org/bpf/maps.html).

The specification already asks for this decision. TURN gives a client [two mechanisms for application data](https://www.rfc-editor.org/rfc/rfc8656.html#section-3.4): Send indications, and channels, whose packets are [ChannelData messages](https://www.rfc-editor.org/rfc/rfc8656.html#section-3.5). A server [silently ignores either when its 5-tuple matches no allocation](https://www.rfc-editor.org/rfc/rfc8656.html#section-5). We infer the filter makes the same decision earlier, before the packet wakes the server.

The post does not publish the map's key, type or size. The RFC says the 5-tuple (client address and port, server address and port, transport protocol) ["uniquely identifies the Allocation on the server"](https://www.rfc-editor.org/rfc/rfc8656.html#section-2), so we infer the key is built from it.

The cold path is also unstated. An Allocate request has no allocation yet, and [the RFC exempts it](https://www.rfc-editor.org/rfc/rfc8656.html#section-5) from the rule above. We infer it passes as a request, under the other two checks.

## Check three: a rate limit per end user, and the three side by side

Cloudflare ["added a per-end user rate limiter on every STUN/TURN request"](https://blog.cloudflare.com/dos-protection-stun-turn/). We infer it answers 2025 directly: a source now exhausts its own allowance before it can exhaust the service's.

The post gives no key, window or threshold, and does not say where the limiter runs. Its opening describes the whole design as a network filter that ["drops traffic from very high-rate sources"](https://blog.cloudflare.com/dos-protection-stun-turn/), so we infer the limiter sits in the same eBPF program.

We infer one more benefit if the limiter keys on the source address. Spoofed requests all carry the victim's address, so a limit per source is a limit per victim.

| Check | Where it runs | What it stops | State it needs |
|---|---|---|---|
| Message structure | eBPF socket filter: after routing, before userspace | Scanner traffic and random UDP that is neither STUN nor TURN | None: fixed header fields |
| Allocation lookup | The same filter, reading an eBPF map | TURN media aimed at an allocation that does not exist | One entry per allocation, written by the TURN server on create, update and delete |
| Rate limit per end user | Not stated; we infer the same filter | One source spending the budget every user shares | A count per end user; key and threshold unpublished |

We infer the generic limit still stands behind all three. The checks cut what reaches it: Cloudflare expects them to [reduce the load on the egress path](https://blog.cloudflare.com/dos-protection-stun-turn/).

## What it costs: a slower drop, and state kept twice

The first cost is the price of each drop. In [Cloudflare's 2018 benchmark](https://blog.cloudflare.com/how-to-drop-10-million-packets), kernel 4.14 with one CPU under a flood of tiny UDP packets, a BPF filter on a socket dropped roughly 512,000 packets a second. XDP dropped 10 million, about twenty times as many (our arithmetic). The socket filter beat dropping in the application, at 175,000, or 333,000 with connection tracking off, because it [saves the CPU needed to wake the userspace application](https://blog.cloudflare.com/how-to-drop-10-million-packets). These eight-year-old numbers are not Realtime's; they show only the order of the hooks.

We infer the socket filter is not the defence against raw volume. The XDP chain and the generic limit keep that job.

The second cost is state in two places. The server's memory and the eBPF map must agree, and the post is silent on lag and failed writes. We infer the two errors differ: a stale entry admits a packet the server will ignore, while a missing entry drops a paying user's media. Our [Fly.io 6PN case study](/apis-networking/fly-io-6pn-routing/) follows a team that removed a BPF map fed from userspace after hosts drifted apart.

The third is what still passes. Well-formed binding requests from many spoofed sources pass the structure check, and each stays under its own limit. We infer they still draw on the shared budget; the post does not discuss them.

The last is the failure signal. The [TURN documentation](https://developers.cloudflare.com/realtime/turn/#limits) says only that hitting its limits "will result in packet drops". Neither source describes an error for the client.

## The evidence: one 72-hour burst, and no latency numbers for the filter

The evidence is one event. The post reports that `stun.cloudflare.com` received ["hundreds of thousands of invalid packets over a 72-hour period"](https://blog.cloudflare.com/dos-protection-stun-turn/) between 18 and 21 November 2026, against a usual "around 20,000 invalid packets per second". Cloudflare's dashboards of UDP DoS detections still showed some spikes, but ["nothing comparable to what happened during the 2025 incident"](https://blog.cloudflare.com/dos-protection-stun-turn/).

The first figure needs care. As printed it is a total, and three days at the usual rate is far larger: 20,000 a second for 259,200 seconds is about 5.2 billion packets (our arithmetic). The post does not reconcile the two.

The gaps are wide. The post says the filter [adds no latency for other users](https://blog.cloudflare.com/dos-protection-stun-turn/) and publishes no measurement of it. Its text gives no CPU cost, no count of drops per check, no rate-limit threshold and no 2025 figures: the comparison with 2025 rests on dashboard charts. It does not say that calls were unaffected in November. From the charts it concludes that the protection ["truly relieves some pressure on the egress path"](https://blog.cloudflare.com/dos-protection-stun-turn/). Of the limiter and the noise filter it says only that they ["should reduce the load on the egress path"](https://blog.cloudflare.com/dos-protection-stun-turn/).

## What a filter on your own socket makes possible

The filter now fronts both services, including a TURN service that [relays traffic for many millions of concurrent users](https://blog.cloudflare.com/dos-protection-stun-turn/). The post names no next step.

The lesson reaches any team that runs a UDP service behind a shared limit. Ask what your limit is keyed on. A limit per service protects the internet from your service, and your service from a flood. It does not protect your users from each other. That takes a key per source, or per session.

A socket filter is a low-risk place to put that key. It attaches to your own socket, so no other tenant of the machine pays for it, and it drops a packet before your process wakes. When the check needs state, copy the minimum into a map and decide in advance which way a stale entry fails.

What could go right: the shared budget becomes a last resort that is rarely reached, because each protocol's own filter has already dropped what does not belong. Measure how often yours is reached today, and by how many sources.

## Sources

- [How we built UDP flood protection for Cloudflare Realtime](https://blog.cloudflare.com/dos-protection-stun-turn/), Cloudflare blog, 22 December 2026
- [TURN and anycast: making peer connections work globally](https://blog.cloudflare.com/webrtc-turn-using-anycast/), Renan Dincer, Cloudflare blog, 25 September 2024
- [Unimog - Cloudflare's edge load balancer](https://blog.cloudflare.com/unimog-cloudflares-edge-load-balancer/), Cloudflare blog, 9 September 2020
- [Production ready eBPF, or how we fixed the BSD socket API](https://blog.cloudflare.com/tubular-fixing-the-socket-api-with-ebpf/), Cloudflare blog, 17 February 2022
- [How to drop 10 million packets per second](https://blog.cloudflare.com/how-to-drop-10-million-packets), Marek Majkowski, Cloudflare blog, 6 July 2018
- [A deep-dive into Cloudflare's autonomous edge DDoS protection](https://blog.cloudflare.com/deep-dive-cloudflare-autonomous-edge-ddos-protection/), Omer Yoachimik, Cloudflare blog, 18 March 2021
- [TURN Service](https://developers.cloudflare.com/realtime/turn/), Cloudflare Docs
- [RFC 8489: Session Traversal Utilities for NAT (STUN)](https://www.rfc-editor.org/rfc/rfc8489.html)
- [RFC 8656: Traversal Using Relays around NAT (TURN)](https://www.rfc-editor.org/rfc/rfc8656.html)
- [Linux kernel documentation: Linux Socket Filtering aka Berkeley Packet Filter (BPF)](https://docs.kernel.org/networking/filter.html)
- [Linux kernel documentation: BPF maps](https://docs.kernel.org/bpf/maps.html)
- [Linux kernel documentation: BPF sk_lookup program](https://docs.kernel.org/bpf/prog_sk_lookup.html)
- [What is eBPF?](https://ebpf.io/what-is-ebpf/), ebpf.io

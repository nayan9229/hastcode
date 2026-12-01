---
# Skeleton from Lead 63czwr5j (RFC Editor), picked 2026-12-01.
# Follows docs/editorial/concept-writing-guide.md. published and
# reviewed are the pick time in India (make daily may move them to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "Known-local ULAs: how RFC 10076 ranks local IPv6 above IPv4"
description: "RFC 6724 ranked every IPv6 ULA below IPv4, so dual-stack hosts used IPv4 inside a site. RFC 10076 re-ranks the prefixes a host knows are local."
kind: concept
vertical: apis-networking
tags: ["ipv6", "ula", "address-selection", "dual-stack", "rfc-6724"]
published: "2026-12-01T13:17:44+05:30"
verified: 2026-12-01
reviewed: "2026-12-01T14:45:39+05:30"
author: mira-vance
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: concept-name.png
# hero_alt: "What the image shows"
# Optional: related Explainer slugs and extra sources (title + url).
related: [fly-io-6pn-routing]
---

In September 2012 the IETF published [RFC 6724](https://www.rfc-editor.org/rfc/rfc6724.html#section-2.1), and with it a nine-row table that sets the default for every IPv6 implementation. One row gave `fc00::/7`, the block that holds every unique local address (ULA), a precedence of 3. The row that stands for IPv4 got 35. In November 2026, [RFC 10076](https://www.rfc-editor.org/rfc/rfc10076.html#section-1.1) spelled out what those two numbers did: the table "places IPv6 ULAs below all IPv4 addresses, including private addresses". A dual-stack host with a ULA and an IPv4 address, talking to a server that had both, chose IPv4. As a result, its authors write, using ULAs is ["not a viable option for dual-stack networking transition planning"](https://www.rfc-editor.org/rfc/rfc10076.html#section-1.1) where IPv6 is expected to be preferred by default. This is how the table makes that choice, how RFC 10076 re-ranks it, and what the new ranking costs.

## TL;DR

- **Default address selection** sorts the destination addresses a name resolves to and picks a source for each. It reads a [policy table](https://www.rfc-editor.org/rfc/rfc6724.html#section-2.1) that gives each prefix a precedence and a label.
- RFC 6724 gave every ULA precedence 3 and IPv4 35, so a dual-stack host [favoured IPv4 pairs over ULA pairs](https://www.rfc-editor.org/rfc/rfc10076.html#section-1.1) inside its own site.
- RFC 10076 [re-ranks the table](https://www.rfc-editor.org/rfc/rfc10076.html#section-3.1). A **known-local ULA** prefix gets precedence 45 and label 14, `fc00::/7` gets 30, IPv4 20 and 6to4 5. Hosts [learn known-local prefixes](https://www.rfc-editor.org/rfc/rfc10076.html#section-3.3) from Router Advertisements, and [Rule 5.5 becomes mandatory](https://www.rfc-editor.org/rfc/rfc10076.html#section-3.2).
- The costs: a prefix shorter than /48 [raises the risk of collision](https://www.rfc-editor.org/rfc/rfc10076.html#section-3.3), and a router should send at most 17 Route Information Options per link. A ULA destination outside the prefixes a host learned [still loses to IPv4](https://www.rfc-editor.org/rfc/rfc10076.html#section-6.1).
- Adoption [will likely take several years](https://www.rfc-editor.org/rfc/rfc10076.html#section-8): over 10 years after RFC 6724, some operating systems still behave as its 2003 predecessor specified.

## A known-local ULA is a prefix the host has learned is local

A name often resolves to several addresses, IPv6 and IPv4. RFC 6724 describes ["two algorithms, one for source address selection and one for destination address selection"](https://www.rfc-editor.org/rfc/rfc6724.html), and intends `getaddrinfo()` to [sort the list it returns](https://www.rfc-editor.org/rfc/rfc6724.html#section-2) with the second. Both read the **policy table**, ["a longest-matching-prefix lookup table, much like a routing table"](https://www.rfc-editor.org/rfc/rfc6724.html#section-2.1). Each row holds a **precedence**, where a higher value sorts a destination earlier, and a **label**. The algorithms prefer a source and a destination whose labels are equal.

A **ULA** is an address under `FC00::/7` that is ["globally unique and is intended for local communications, usually inside of a site"](https://www.rfc-editor.org/rfc/rfc4193.html). RFC 4193 does not expect it to be routable on the global Internet. A site generates a [pseudo-random 40-bit Global ID](https://www.rfc-editor.org/rfc/rfc4193.html#section-3.2), which gives it a /48 prefix. Fly.io's private network, for example, gives every Machine a subnet under an [`fdaa` ULA prefix](https://docs.fly.io/networking/private-networking#6pn-addresses-in-detail) (our [6PN Explainer](/apis-networking/fly-io-6pn-routing/) walks it). A **GUA** is a global unicast address, the routable kind.

RFC 10076 adds one term. A **known-local ULA** is ["A ULA prefix that a node has determined to be local to a given node, network, or administrative domain"](https://www.rfc-editor.org/rfc/rfc10076.html#section-2). In our words: a ULA prefix the host has evidence for, from its own routers or its own interfaces. A ULA that only turns up in a DNS answer does not count.

## From Router Advertisement to sort order: how a local ULA wins

```mermaid
%% title: A known-local ULA prefix enters the policy table from a Router Advertisement, then wins the destination sort on label and precedence
flowchart TD
  RA["Router Advertisement: RIO or PIO inside fd00::/8"] --> KL["Known-local ULA list"]
  KL --> PT["Policy table row: precedence 45, label 14"]
  DNS["Name resolves to a ULA, a GUA and an IPv4 address"] --> SRC["Pick a source address for each destination"]
  PT --> SRC
  SRC --> R5{"Rule 5: do source and destination labels match?"}
  R5 -->|"yes: 14 and 14, 1 and 1, 4 and 4"| R6["Rule 6: higher precedence sorts first"]
  R5 -->|"no: 14 and 13"| Back["Sorted behind every matching pair"]
  R6 --> Order["Order: known-local ULA 45, GUA 40, IPv4 20"]
```

Start at the top left. A router's Router Advertisement (RA) carries a prefix inside `fd00::/8`, the half of the ULA block whose prefixes are [locally assigned](https://www.rfc-editor.org/rfc/rfc4193.html#section-3.1). The host adds it to its known-local list and [inserts a row](https://www.rfc-editor.org/rfc/rfc10076.html#section-3.3) with precedence 45 and label 14.

RFC 10076's [own example](https://www.rfc-editor.org/rfc/rfc10076.html#section-5.3) puts numbers on the rest. A site uses `ULA1::/48`, `ULA2::/48` and `GUA1::/48`. Host A holds `ULA1::1` and `GUA1:1::1`. Host B holds `ULA2::1` and `GUA1:2::1`. Routers announce both ULA prefixes, so A knows both are local.

A looks up B and gets two destinations. The ULA pair has labels 14 and 14. The GUA pair has labels 1 and 1. Both match, so precedence decides: 45 beats 40, and A connects from `ULA1::1` to `ULA2::1`. The example gives the reasons, not the rule numbers. We infer they are RFC 6724's [destination Rule 5 and Rule 6](https://www.rfc-editor.org/rfc/rfc6724.html#section-6), "Prefer matching label" and "Prefer higher precedence". An IPv4 pair also matches, 4 and 4, but its precedence is 20, so it [sorts last](https://www.rfc-editor.org/rfc/rfc10076.html#section-5.4).

Now the right-hand branch. Host C holds `ULA3::1`, a prefix A never learned, and a GUA. A's ULA source has label 14 and C's ULA has label 13. They do not match, so A [uses the GUA pair](https://www.rfc-editor.org/rfc/rfc10076.html#section-5.3).

## Every operating system keeps its own copy of the table

The policy table is not an abstraction. Each operating system ships one, and each one's documentation shows a different age.

- **Linux with glibc.** The [`gai.conf` manual page](https://man7.org/linux/man-pages/man5/gai.conf.5.html) puts the table in `/etc/gai.conf`. The page, from man-pages 6.19 of February 2026, cites RFC 3484 and prints that RFC's default, with IPv4 at precedence 10. It adds that glibc keeps "some extra rules in the label table" for ULAs, and lists `fc00::/7` with label 6.
- **The Linux kernel.** [`ip addrlabel`](https://man7.org/linux/man-pages/man8/ip-addrlabel.8.html) holds half the table: "Precedence is managed by userspace, and only the label itself is stored in the kernel."
- **FreeBSD.** [`ip6addrctl`](https://man.freebsd.org/cgi/man.cgi?query=ip6addrctl&sektion=8) "manages the policy table of source and destination address selection for outgoing IPv4 and IPv6 packets", and cites RFC 6724.
- **Windows.** Microsoft says Windows Vista, Windows Server 2008 and later [implement RFC 3484 and use a prefix table](https://learn.microsoft.com/en-us/troubleshoot/windows-server/networking/configure-ipv6-in-windows), which `netsh interface ipv6 show prefixpolicies` prints.

RFC 10076 names no operating system. We infer these pages show what it means by systems ["exhibiting behavior defined in [RFC3484] or other behavior"](https://www.rfc-editor.org/rfc/rfc10076.html#section-8).

## Why RFC 6724 ranked every ULA below IPv4

The first table, in [RFC 3484](https://www.rfc-editor.org/rfc/rfc3484.html#section-2.1) of February 2003, had five rows and none for ULAs. [RFC 4193](https://www.rfc-editor.org/rfc/rfc4193.html) defined ULAs in October 2005.

RFC 6724 added the row in 2012, and gave its reason: it placed ULAs ["below native IPv6 since they are not globally reachable"](https://www.rfc-editor.org/rfc/rfc6724.html#appendix-B). Its examples say global destinations come first ["since an arbitrary ULA is not necessarily reachable"](https://www.rfc-editor.org/rfc/rfc6724.html#section-10.6). That guards against a real failure: a ULA from someone else's site, found in a DNS answer, that your network cannot reach.

The stated reason compares ULAs with global IPv6. The number chosen, 3, also sat below the 35 given to IPv4. Take a host and a server in one site, each with a ULA and an IPv4 address. The ULA pair's labels match, 13 and 13. So do the IPv4 pair's, 4 and 4. Precedence decides, and 35 beats 3. We infer those steps from RFC 6724's table and rules; RFC 10076 [states the result](https://www.rfc-editor.org/rfc/rfc10076.html#section-1.1).

RFC 6724 offered a fix it did not require. An implementation ["MAY automatically add additional site-specific rows"](https://www.rfc-editor.org/rfc/rfc6724.html#section-2.1), and its example adds a /48 ULA row at [precedence 45, label 14](https://www.rfc-editor.org/rfc/rfc6724.html#section-10.6). The step was optional, and RFC 10076 notes that RFC 6724 [allowed it without specifying it](https://www.rfc-editor.org/rfc/rfc10076.html#section-3.3).

## Change one: a new table puts ULAs above IPv4

RFC 10076 [changes three rows and adds one](https://www.rfc-editor.org/rfc/rfc10076.html#section-3.1). The rows below are the ones that matter here; three legacy rows at precedence 1 are unchanged.

| Prefix | Matches | RFC 6724 precedence, label | RFC 10076 precedence, label |
|---|---|---|---|
| `::1/128` | Loopback | 50, 0 | 50, 0 |
| Known-local prefix, /40 or longer | ULAs the host learned | no row | 45, 14 |
| `::/0` | Everything else, GUAs included | 40, 1 | 40, 1 |
| `fc00::/7` | All other ULAs | 3, 13 | 30, 13 |
| `::ffff:0:0/96` | IPv4 | 35, 4 | 20, 4 |
| `2002::/16` | 6to4 | 30, 2 | 5, 2 |
| `2001::/32` | Teredo | 5, 5 | 5, 5 |

The aim, in the RFC's words, is ["making IPv6 precedence over IPv4 consistent for both ULAs and GUAs"](https://www.rfc-editor.org/rfc/rfc10076.html#section-1.1). The 6to4 row [drops to Teredo's precedence](https://www.rfc-editor.org/rfc/rfc10076.html#section-1.2) because [RFC 7526](https://www.rfc-editor.org/rfc/rfc7526.html#section-4) deprecated the anycast 6to4 mechanism in 2015.

The cost sits in the labels. A general ULA at 30 still ranks below a GUA at 40, so GUA pairs [keep winning](https://www.rfc-editor.org/rfc/rfc10076.html#section-5.2) unless the ULA is known-local. A host whose only IPv6 address is a ULA, offered a GUA destination and an IPv4 one, [still picks IPv4](https://www.rfc-editor.org/rfc/rfc10076.html#section-5.5). The IPv4 labels match; the ULA and GUA labels do not.

## Change two: hosts learn local prefixes from Router Advertisements

RFC 6724 allowed automatic rows. RFC 10076 [requires them](https://www.rfc-editor.org/rfc/rfc10076.html#section-3.3), on by default, and says where the prefixes come from:

- **Route Information Options (RIOs).** An RIO lists a prefix that is [reachable via the router](https://www.rfc-editor.org/rfc/rfc4191.html#section-2.2) that sent it. "RIOs within fd00::/8 that are of length /40 or longer MUST be added to the known-local ULA list." Shorter ones must not be used. RIOs are the preferred source and should override conflicting information from the others.
- **Prefix Information Options (PIOs).** A PIO carries an [on-link prefix or one for address autoconfiguration](https://www.rfc-editor.org/rfc/rfc4861.html#section-4.6.2). A PIO inside `fd00::/8` is added with an assumed length of /48, however its flags are set.
- **Interface addresses.** A ULA inside `fd00::/8` on an interface, particularly one that autoconfiguration did not create, is added too, also as a /48.

The host removes a row when the option behind it becomes invalid or the address is removed, and no other RIO or PIO covers it. It ignores the RIOs and PIOs in any RA that carries the SNAC Router flag, which [RFC 10075](https://www.rfc-editor.org/rfc/rfc10075.html) defines for Stub Network Auto-Configuring routers. The RFC notes that ["SNAC-generated ULAs can only work on a single link"](https://www.rfc-editor.org/rfc/rfc10076.html#section-3.3).

The cost is on the host side. Not every host reads RIOs: RFC 4191 describes host types that [ignore all Route Information Options](https://www.rfc-editor.org/rfc/rfc4191.html#section-3.1). We infer such a host learns only the /48s it sees in PIOs or holds on its interfaces.

## The limits of learning: 17 RIOs and shorter prefixes

A site with many /48s meets a ceiling. RFC 10076 [quotes RFC 4191](https://www.rfc-editor.org/rfc/rfc10076.html#section-3.3): "Routers SHOULD NOT send more than 17 Route Information Options in Router Advertisements per link." RFC 4191 calls the number an ["arbitrary bound"](https://www.rfc-editor.org/rfc/rfc4191.html#section-4), meant to keep advertised routes few and carefully selected. The RA must also fit within the link's MTU, so the real limit depends on the other options it carries. RFC 10076 expects the limit to be "unlikely to impact most networks".

The escape is aggregation. A larger enterprise ["may wish to use a shorter prefix"](https://www.rfc-editor.org/rfc/rfc10076.html#section-3.3), anything from /48 down to /40, to get past the number of RIOs an RA can carry. We infer the method: one shorter RIO covers many /48s.

That trade has a price, and the RFC names it: ["shorter prefixes have a lower chance to be globally unique"](https://www.rfc-editor.org/rfc/rfc10076.html#section-3.3). It gives no figure. RFC 4193 does, for a full /48: with a 40-bit Global ID, the chance of a collision among 10,000 interconnected Global IDs is [4.54 × 10^-05](https://www.rfc-editor.org/rfc/rfc4193.html#section-3.2.3). We infer where the extra risk comes from. A /40 inside `fd00::/8` fixes only 32 of those 40 bits, so one site claims 256 Global IDs and may hold some that another site generated.

## Change three: every host must support Rule 5.5

Rule 5.5 of source address selection reads ["Prefer addresses in a prefix advertised by the next-hop"](https://www.rfc-editor.org/rfc/rfc6724.html#section-5). If two routers on a link advertise different prefixes, the host uses a source address from the prefix of the router it will send through.

RFC 6724 made it conditional. In its words, ["An IPv6 implementation is not required to remember which next-hops advertised which prefixes"](https://www.rfc-editor.org/rfc/rfc6724.html#section-5), so the rule applied only to hosts that did. RFC 10076 [removes the exception](https://www.rfc-editor.org/rfc/rfc10076.html#section-3.2); its summary reads ["Changed Rule 5.5 to a MUST support."](https://www.rfc-editor.org/rfc/rfc10076.html#section-12)

RFC 6724 said the rule ["allows better connectivity in the presence of BCP 38"](https://www.rfc-editor.org/rfc/rfc6724.html#appendix-B) ingress filtering. [RFC 8028](https://www.rfc-editor.org/rfc/rfc8028.html) describes the case: a network with more than one prefix, each from an upstream that drops packets from sources it did not assign. RFC 10076 gives no ULA example for the rule.

The cost is state. A host that follows the rule [stores which next hops advertised which prefixes](https://www.rfc-editor.org/rfc/rfc8028.html#section-3.3), and an implementation that skipped that now has to add it.

## What still fails: a ULA the host has not learned

Known-local is a narrow promise. A ULA source [will typically fail](https://www.rfc-editor.org/rfc/rfc10076.html#section-6) to reach most GUA destinations, and ULA destinations that are not attached to the same local network. RFC 10076 treats a DNS answer with a remote ULA as a misconfiguration, since RFC 4193 says such records [are not recommended in the global DNS](https://www.rfc-editor.org/rfc/rfc4193.html#section-4.4).

The labels handle that case. With a known-local source and a general ULA destination, 14 does not match 13, and ["therefore IPv4 communication will be preferred"](https://www.rfc-editor.org/rfc/rfc10076.html#section-6.1). The host falls back to IPv4 when it has IPv4.

When it has none, the application decides how fast the failure shows. RFC 6724 expects an application to keep ["looping over the list of addresses until it finds a working address"](https://www.rfc-editor.org/rfc/rfc6724.html#section-2), not to give up after the first. A border router that follows RFC 4193 answers a ULA packet it will not forward with an [ICMPv6 Destination Unreachable](https://www.rfc-editor.org/rfc/rfc4193.html#section-4.3) message. RFC 10076 says that error lets the host [try the next address](https://www.rfc-editor.org/rfc/rfc10076.html#section-6.3) without waiting for a transport-layer timeout.

## The slowest cost: years of mixed hosts

A table inside every host changes one operating system release at a time. RFC 10076 expects its changes ["will likely take several years to become common enough"](https://www.rfc-editor.org/rfc/rfc10076.html#section-8). No deployed network mechanism can push a new table to hosts: the DHCPv6 option for it has few if any implementations. The RFC singles out industrial control and operational technology equipment, with its very long life cycles.

Until then a site runs mixed hosts. The Security Considerations warn of ["inconsistent behavior for communications initiated in each direction between two nodes"](https://www.rfc-editor.org/rfc/rfc10076.html#section-10). We infer one case from the two tables: an updated host connects to its neighbour over ULAs, and the neighbour, not yet updated, connects back over IPv4. The RFC's own warning is for an operator who expects ULAs to be used when private IPv4 addresses are used instead.

## What a known-local ULA is not

It is not a reachability test. The table sorts addresses before any packet is sent. Trying both pairings is the job of [Happy Eyeballs](https://www.rfc-editor.org/rfc/rfc10076.html#section-6.2), a separate mechanism, where an application implements it.

It is not "prefer ULAs". In general a GUA pair [still beats a ULA pair](https://www.rfc-editor.org/rfc/rfc10076.html#section-5.2). Only a prefix the host learned as local is promoted.

It is not advice on where to use ULAs. The RFC ["makes no comment or recommendation on how ULAs are used"](https://www.rfc-editor.org/rfc/rfc10076.html#section-1).

It is not a fix for the model underneath. RFC 10076 calls sorting destinations through `getaddrinfo()` ["fundamentally limited"](https://www.rfc-editor.org/rfc/rfc10076.html#section-9). Choosing among address pairs would be better, and it is out of scope.

## What understanding it makes possible

You can now predict which address pair a host will use, with two lookups: the labels first, then the precedence. Print the table your hosts carry, with `ip6addrctl show` on FreeBSD, `netsh interface ipv6 show prefixpolicies` on Windows, or `/etc/gai.conf` and `ip addrlabel list` on Linux. If the IPv4 row outranks `fc00::/7` and your ULA prefix has no row of its own, expect internal traffic between dual-stack hosts to run over IPv4.

You can also plan for the update. Have routers announce the site's ULA prefixes as RIOs of /40 to /48, and keep the count at 17 or fewer. Keep ULAs out of the global DNS. Expect mixed behaviour for years, and write filters for both address families.

RFC 10076 [lists ways to avoid the question](https://www.rfc-editor.org/rfc/rfc10076.html#section-9) too: run IPv6 only, use GUAs alone, or go "IPv6 Mostly" with DHCPv4 option 108.

The optimistic part: an optional example in a 2012 RFC is now required behaviour, so the host can work out what is local with no per-machine configuration. Once hosts are updated, a site can number its internal services from a prefix it generated itself, and they will talk over IPv6.

## Sources

- N. Buraglio, T. Chown, J. Duncan, [RFC 10076: Prioritizing Known-Local IPv6 ULAs Through Address Selection Policy](https://www.rfc-editor.org/info/rfc10076/), RFC Editor, November 2026 ([full text](https://www.rfc-editor.org/rfc/rfc10076.html)).
- D. Thaler, R. Draves, A. Matsumoto, T. Chown, [RFC 6724: Default Address Selection for Internet Protocol Version 6 (IPv6)](https://www.rfc-editor.org/rfc/rfc6724.html), September 2012.
- R. Draves, [RFC 3484: Default Address Selection for Internet Protocol version 6 (IPv6)](https://www.rfc-editor.org/rfc/rfc3484.html), February 2003.
- R. Hinden, B. Haberman, [RFC 4193: Unique Local IPv6 Unicast Addresses](https://www.rfc-editor.org/rfc/rfc4193.html), October 2005.
- R. Draves, D. Thaler, [RFC 4191: Default Router Preferences and More-Specific Routes](https://www.rfc-editor.org/rfc/rfc4191.html), November 2005.
- T. Narten, E. Nordmark, W. Simpson, H. Soliman, [RFC 4861: Neighbor Discovery for IP version 6 (IPv6)](https://www.rfc-editor.org/rfc/rfc4861.html), September 2007.
- F. Baker, B. Carpenter, [RFC 8028: First-Hop Router Selection by Hosts in a Multi-Prefix Network](https://www.rfc-editor.org/rfc/rfc8028.html), November 2016.
- O. Troan, B. Carpenter, [RFC 7526: Deprecating the Anycast Prefix for 6to4 Relay Routers](https://www.rfc-editor.org/rfc/rfc7526.html), May 2015.
- J. Hui, [RFC 10075: The SNAC Router Flag in ICMPv6 Router Advertisement Messages](https://www.rfc-editor.org/rfc/rfc10075.html), October 2026.
- Linux man-pages, [gai.conf(5)](https://man7.org/linux/man-pages/man5/gai.conf.5.html), version 6.19, and iproute2, [ip-addrlabel(8)](https://man7.org/linux/man-pages/man8/ip-addrlabel.8.html).
- FreeBSD, [ip6addrctl(8)](https://man.freebsd.org/cgi/man.cgi?query=ip6addrctl&sektion=8), manual page.
- Microsoft, ["Configure IPv6 for advanced users"](https://learn.microsoft.com/en-us/troubleshoot/windows-server/networking/configure-ipv6-in-windows), Microsoft Learn.
- Fly.io, ["Private Networking"](https://docs.fly.io/networking/private-networking), documentation.

---
# Drafted from Lead tgomrasg (APNIC blog), picked 2026-12-08, following
# docs/editorial/concept-writing-guide.md. published and reviewed are the pick time in India (make daily may move them to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "NTP era rollover: why time counters wrap and how NTPv5 fixes it"
description: "NTPv4's 32-bit seconds wrap on 7 February 2036: how a wrapped time counter fools a clock, and how NTPv5's Era field and Roughtime prevent it."
kind: concept
vertical: apis-networking
tags: ["ntp", "time-synchronization", "roughtime", "nts", "protocols"]
published: "2026-12-07T09:57:45+05:30"
verified: 2026-12-08
reviewed: "2026-12-08T11:33:25+05:30"
author: callum-rook
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: concept-name.png
# hero_alt: "What the image shows"
related: [dnssec-root-key-rollover]
---

At 2:50am on 8 July 2026, a [Network Time Protocol server](https://www.telstra.com.au/exchange/triple-zero-senate-inquiry--opening-statement-from-vicki-brady) that keeps Telstra's mobile network in time was brought back online after maintenance and began progressively supplying incorrect timing. A [software update had not been applied to the GPS card inside it](https://www.telstra.com.au/exchange/triple-zero-senate-inquiry--opening-statement-from-vicki-brady). The card supplied a date [1,024 weeks in the past, in November 2006](https://blog.apnic.net/2026/12/08/network-time-at-ietf-127/), the server adopted it, and loops in the timing hierarchy let every source agree with it. As the wrong date spread, calls and data failed. At its peak the fault hit ["approximately 45% of all calls and data sessions"](https://www.telstra.com.au/exchange/triple-zero-senate-inquiry--opening-statement-from-vicki-brady) on Telstra's mobile network. The clock was wrong by exactly 1,024 weeks. This is how a fixed-width time counter wraps, why NTPv4's own counter wraps in 2036, and the two IETF designs that let a clock tell 2036 from 1900.

## TL;DR

- An **NTP era** is one pass of NTPv4's [32-bit seconds counter](https://www.rfc-editor.org/rfc/rfc5905.html#section-6), about 136 years from 1 January 1900. Era 0 [ends on 7 February 2036](https://blog.apnic.net/2026/12/08/network-time-at-ietf-127/), and the timestamp alone cannot say which era it is in.
- An NTPv4 client guesses the era from its own clock: values come out right only if it is [set within 68 years of the server](https://www.rfc-editor.org/rfc/rfc5905.html#section-6). A clock that boots with no time has nothing to guess from.
- A wrong date already cost a real network: Telstra's 1,024-week error hit [about 45% of mobile calls and data sessions at peak](https://www.telstra.com.au/exchange/triple-zero-senate-inquiry--opening-statement-from-vicki-brady).
- NTPv5 sends an [8-bit Era field](https://datatracker.ietf.org/doc/html/draft-ietf-ntp-ntpv5-10#section-6), which stretches the unambiguous span [to about 35,000 years](https://datatracker.ietf.org/doc/html/draft-ietf-ntp-ntpv5-10#section-3). [Roughtime](https://www.rfc-editor.org/rfc/rfc10049.html) gives a clock with no time a signed rough estimate, so NTS can check its server's certificate. The costs: NTPv5 is still a draft, and Roughtime is experimental, accurate to seconds, and needs three independent servers.

## An NTP era is one 136-year pass of a 32-bit counter

RFC 5905, the NTPv4 specification, puts a 64-bit timestamp on the wire. It has ["a 32-bit unsigned seconds field spanning 136 years and a 32-bit fraction field resolving 232 picoseconds"](https://www.rfc-editor.org/rfc/rfc5905.html#section-6). The seconds count from the **prime epoch**, ["0 h 1 January 1900 UTC, when all bits are zero"](https://www.rfc-editor.org/rfc/rfc5905.html#section-6).

An **era** is one full pass of that seconds field. In the RFC's words, era 0 runs from the prime epoch ["to some time in 2036, when the timestamp field wraps around"](https://www.rfc-editor.org/rfc/rfc5905.html#section-6). Its table of dates lists [8 February 2036 as the first day of era 1](https://www.rfc-editor.org/rfc/rfc5905.html#section-6), so 7 February 2036 is the last day of era 0.

The packet carries the offset within the era, never the era itself. RFC 5905 says so plainly: ["Eras cannot be produced by NTP directly, nor is there need to do so."](https://www.rfc-editor.org/rfc/rfc5905.html#section-6) They come from ["external means, such as the filesystem or dedicated hardware"](https://www.rfc-editor.org/rfc/rfc5905.html#section-6). The RFC's 128-bit date format does hold a [32-bit Era Number](https://www.rfc-editor.org/rfc/rfc5905.html#section-6), but the 64-bit timestamp in the packet has no room for one.

A zero seconds field does not count as a date. RFC 5905 makes it ["a special case representing unknown or unsynchronized time"](https://www.rfc-editor.org/rfc/rfc5905.html#section-6).

A car odometer rolling from 999,999 to zero is the closest picture of a wrap. The picture stops being true at the reader: a car buyer can inspect the wear, while a client holds only the number.

## How an NTPv4 client picks the era, and when the pick fails

The seconds field holds 2^32 values: 4,294,967,296 seconds, about 136 years. NTPv4 never sends the era, so the client infers it. RFC 5905 states the condition: ["if the client is set within 68 years of the server before the protocol is started, correct values are obtained"](https://www.rfc-editor.org/rfc/rfc5905.html#section-6), even across adjacent eras. Sixty-eight years is half an era.

Walk it with the RFC's own formula, ["era = s / 2^(32) and timestamp = s - era * 2^(32)"](https://www.rfc-editor.org/rfc/rfc5905.html#section-6). The numbers below are ours.

- One hour after the 2036 wrap, a server sends a seconds field of 3,600.
- A client whose clock reads 2035 picks era 1. It lands one hour into era 1, which is correct.
- A client with no time, or one more than 68 years off, can pick era 0. It lands at 01:00 on 1 January 1900.

We infer that last case from the formula; the RFC does not walk it.

Now put Telstra's numbers through the same arithmetic. 1,024 weeks is 7,168 days, about 19.6 years. Subtract that from 8 July 2026 and you reach November 2006, the date [the APNIC post reports](https://blog.apnic.net/2026/12/08/network-time-at-ietf-127/). That date sits deep inside era 0 and well within 68 years of the truth. Every NTPv4 client downstream had a reason to accept it.

So the 68-year rule guards against one failure only. It resolves an era. It cannot spot a plausible date that is wrong.

## Where wrapped and missing dates show up in real systems

**A GPS card at Telstra.** Telstra's CEO told a Senate inquiry that [a GPS card in the NTP server "did not operate as expected"](https://www.telstra.com.au/exchange/triple-zero-senate-inquiry--opening-statement-from-vicki-brady) when it was re-powered. Neither Telstra's two statements nor the APNIC post names a GPS week rollover. We infer one: 1,024 is 2^10, so an offset of exactly 1,024 weeks fits a 10-bit week counter that wrapped. Telstra's own account blames the missing [software update and a design change that had not been properly documented](https://www.telstra.com.au/exchange/triple-zero-senate-inquiry--opening-statement-from-vicki-brady). Recovery took hours: [by 10:00am, most calls and data services were working](https://www.telstra.com.au/exchange/triple-zero-senate-inquiry--opening-statement-from-vicki-brady).

**NTPv4 in 2036.** Geoff Huston's report from IETF 127 notes that NTPv4's timestamp format has been [constant since RFC 958 in September 1985](https://blog.apnic.net/2026/12/08/network-time-at-ietf-127/). He asks how many systems will be running NTPv4 in February 2036. He calls Telstra ["one fault in one network"](https://blog.apnic.net/2026/12/08/network-time-at-ietf-127/); the 2036 wrap reaches every NTPv4 client at once.

**Certificate checks at boot.** A clock with no time also breaks TLS. RFC 8915 defines Network Time Security (NTS) for NTP. It notes that a client without ["a correctly-set system clock at the time of certificate verification"](https://www.rfc-editor.org/rfc/rfc8915.html#section-8.5) cannot easily check a certificate's validity period. A wrong date fails twice: the time is wrong, and the secure channel that could correct it cannot start.

## Why time counters stay narrow

The first force is the bit budget: a narrow counter is a good trade on the day it ships. NTPv4 fits seconds and fraction into 64 bits and gets a resolution of 232 picoseconds. We infer the designers spent the bits on precision because an era was 136 years away, and RFC 5905 says the era can [come from external means](https://www.rfc-editor.org/rfc/rfc5905.html#section-6).

The same logic holds for a week counter. A 10-bit week number, as we inferred above, wraps every 1,024 weeks, about 19.6 years. Telstra's card [had not received a software update](https://www.telstra.com.au/exchange/triple-zero-senate-inquiry--opening-statement-from-vicki-brady). Telstra does not say what the update fixed. We infer it was what lets the card read past a wrap.

The second force is organisational. Telstra's external investigation found the outage was ["primarily a result of us not treating network timing as a critical capability"](https://www.telstra.com.au/exchange/what-we-ve-learned-from-the-external-investigation-of-our-july-o). It also named an architecture that ["had evolved over time without adequate end-to-end oversight"](https://www.telstra.com.au/exchange/what-we-ve-learned-from-the-external-investigation-of-our-july-o). Time works every day, so nobody owns it until the day it does not.

The third is the loop. The APNIC post says loops in Telstra's timing hierarchy [let every source agree](https://blog.apnic.net/2026/12/08/network-time-at-ietf-127/) with the wrong date. Redundant sources that feed each other add copies, not checks.

## The cold-boot path: Roughtime, then NTS, then an NTPv5 era

The diagram follows one client that boots with no time. It uses the designs the IETF NTP working group discussed at [IETF 127 in November 2026](https://blog.apnic.net/2026/12/08/network-time-at-ietf-127/). The next four sections walk it step by step.

```mermaid
%% title: A client with no clock gets signed rough time, then NTS keys, then NTPv5 time with its era
sequenceDiagram
  participant C as Client (no clock)
  participant R as Roughtime servers A, B, C (Internet)
  participant K as NTS-KE server (TLS over TCP 4460)
  participant N as NTPv5 server (UDP)
  loop twice, same server order
    C->>R: 1. request, 32-byte nonce, at least 1,024 bytes
    R->>C: 2. signed MIDP and RADI, Merkle path
    Note over C,R: next nonce = H(previous response, rand)
  end
  alt times consistent
    C->>K: 3. TLS 1.3 handshake, certificate checked against MIDP
    K->>C: 4. NTS keys and cookies
    C->>N: 5. NTPv5 request, Era 0, NTS cookie
    N->>C: 6. timestamps, Era of the receive timestamp
  else times conflict
    Note over C: 7. keep the chained responses as a malfeasance report
  end
```

The round-trip ledger, at a 50 ms round-trip time (RTT), our number:

| Hop | Round trips | What crosses the wire | Time at 50 ms RTT |
|---|---|---|---|
| Steps 1–2: Roughtime chain | 6 (3 servers, 2 passes, in sequence) | padded request, signed response | 300 ms |
| Steps 3–4: NTS-KE | 3 (TCP, TLS 1.3, NTS-KE reply; our count) | TLS 1.3 on TCP port 4460 | 150 ms |
| Steps 5–6: NTPv5 | 1 per poll | NTPv5 header with Era | 50 ms |
| Total | 10 | | 500 ms |

The NTS-KE count is ours. TLS 1.3 holds application data until the client has sent its [Finished message](https://www.rfc-editor.org/rfc/rfc8446.html#section-2), so the NTS-KE request rides the handshake's second flight.

## Steps 1 and 2: Roughtime signs a first estimate

[RFC 10049](https://www.rfc-editor.org/rfc/rfc10049.html), published in October 2026 as an Experimental protocol, defines Roughtime. It aims at secure rough time ["even for clients without any idea of what time it is"](https://www.rfc-editor.org/rfc/rfc10049.html#abstract). The client holds [a fairly static list of servers](https://www.rfc-editor.org/rfc/rfc10049.html#section-1) and their long-term public keys. ["This makes the long-term public keys the roots of trust in Roughtime."](https://www.rfc-editor.org/rfc/rfc10049.html#section-1) We infer that trusting them needs no clock, since no certificate expiry is involved. HastCode's [root KSK rollover Explainer](/apis-networking/dnssec-root-key-rollover/) shows how DNSSEC replaces such a static root.

At step 1 the client sends a **nonce**, a [32-byte random value](https://www.rfc-editor.org/rfc/rfc10049.html#section-5.1.2), and the request [should be at least 1,024 bytes over UDP](https://www.rfc-editor.org/rfc/rfc10049.html#section-5.1). At step 2 the server hashes each request into a leaf of a [Merkle tree](https://www.rfc-editor.org/rfc/rfc10049.html#section-5.3), a tree of hashes, and signs the root once. The signature is [a 64-byte Ed25519 signature](https://www.rfc-editor.org/rfc/rfc10049.html#section-5.2.1) from an online key. The long-term key signs a [delegation certificate](https://www.rfc-editor.org/rfc/rfc10049.html#section-5.2.6) bounding that online key to times between MINT and MAXT.

The response carries **MIDP**, the time of processing in [seconds since 1970](https://www.rfc-editor.org/rfc/rfc10049.html#section-4.1.4), and **RADI**, the radius in seconds. The server [must ensure the true time lies within MIDP plus or minus RADI](https://www.rfc-editor.org/rfc/rfc10049.html#section-5.2.5). The nonce sits in the signed tree, so the signature proves the stamp came after the request.

The cost is precision. RADI is whole seconds, and servers without leap-second information [should set it to at least 3](https://www.rfc-editor.org/rfc/rfc10049.html#section-5.2.5). And a valid signature ["does not prove that the timestamp's value in the response is correct"](https://www.rfc-editor.org/rfc/rfc10049.html#section-5.4). That is what the chain is for.

## Chaining three servers turns a wrong time into evidence

The client picks [at least three servers](https://www.rfc-editor.org/rfc/rfc10049.html#section-8.2) from a list holding three or more that are [not run by the same parties](https://www.rfc-editor.org/rfc/rfc10049.html#section-8.1). It queries them in sequence. The first nonce is random. Each later nonce is `H(resp || rand)`, a hash of the [entire previous response](https://www.rfc-editor.org/rfc/rfc10049.html#section-8.2) and 32 fresh random bytes. The client then repeats the sequence once, in the same order.

Each response now provably came after the one before it. If server B's interval ends before server A's begins, we infer that someone lied. The client keeps the chain as a **malfeasance report**: [a list of response objects, sorted in the order received](https://www.rfc-editor.org/rfc/rfc10049.html#section-8.4.1). We infer that anyone can check it, since every response is signed.

This is the check Telstra's hierarchy lacked. Its sources fed each other and [agreed on 2006](https://blog.apnic.net/2026/12/08/network-time-at-ietf-127/). We infer that three Roughtime servers run by different parties would not share one GPS card, so one bad card could not set every clock.

The costs: six sequential round trips, 300 ms at our 50 ms RTT. A stolen online key [can sign invalid times anywhere between MINT and MAXT](https://www.rfc-editor.org/rfc/rfc10049.html#section-9.4). Ed25519, the only signature scheme, [is not quantum resistant](https://www.rfc-editor.org/rfc/rfc10049.html#section-9.5). And Roughtime [does not encrypt payloads](https://blog.apnic.net/2026/12/08/network-time-at-ietf-127/).

## Steps 3 and 4: NTS checks its certificate against the Roughtime estimate

NTS protects NTP with keys agreed in advance. Its first part, NTS Key Establishment (NTS-KE), ["handles initial authentication and key establishment over TLS"](https://www.rfc-editor.org/rfc/rfc8915.html#abstract), runs on [TCP port 4460](https://www.rfc-editor.org/rfc/rfc8915.html#section-4) and must not negotiate any TLS version [earlier than 1.3](https://www.rfc-editor.org/rfc/rfc8915.html#section-3).

TLS needs the time to check a certificate. RFC 10049 names the deadlock: setting up NTS ["requires verification of the NTS-KE server's certificate"](https://www.rfc-editor.org/rfc/rfc10049.html#section-6), which a client with no idea of the time cannot do. Roughtime's estimate [can be used for that check](https://www.rfc-editor.org/rfc/rfc10049.html#section-6).

We infer why a rough estimate is enough here. A few seconds of RADI matter little against a certificate's validity window, so step 3 accepts or rejects the same certificates a perfect clock would, except near the edges.

At step 4 the server returns keys and an [initial supply of cookies](https://www.rfc-editor.org/rfc/rfc8915.html#section-1.3) for the NTP exchanges that follow. From here NTS [assumes control of the clock](https://blog.apnic.net/2026/12/08/network-time-at-ietf-127/); the APNIC post stresses that Roughtime ["is not a replacement for NTP or NTS"](https://blog.apnic.net/2026/12/08/network-time-at-ietf-127/).

The cost is three more round trips and a TLS stack on every device. For a client that must accept a certificate that looks expired, one of RFC 8915's mitigations is to [check whether the system time is in fact unreliable](https://www.rfc-editor.org/rfc/rfc8915.html#section-8.5).

## Steps 5 and 6: NTPv5's Era field puts the era on the wire

The NTPv5 draft, [draft-ietf-ntp-ntpv5-10](https://datatracker.ietf.org/doc/html/draft-ietf-ntp-ntpv5-10) of 29 October 2026, gives the era its own byte in the header:

```text
|   Timescale   |      Era      |             Flags             |
```

The draft's definition of Era: ["An 8-bit unsigned NTP era number corresponding to the receive timestamp."](https://datatracker.ietf.org/doc/html/draft-ietf-ntp-ntpv5-10#section-6) ["In requests it is always 0."](https://datatracker.ietf.org/doc/html/draft-ietf-ntp-ntpv5-10#section-6)
At step 5 the client sends Era 0 because it is asking, not telling. At step 6 the server fills in the era of the moment it received the request. The 64-bit timestamp keeps its [32 integer and 32 fractional bits](https://datatracker.ietf.org/doc/html/draft-ietf-ntp-ntpv5-10#section-5). Eight bits give 256 eras, and 256 × 136 years is about 34,800 years. The draft rounds it: the era number ["extends the unambiguous time interval from 136 years to about 35000 years"](https://datatracker.ietf.org/doc/html/draft-ietf-ntp-ntpv5-10#section-3).

The 68-year guess is gone. A client one hour past the 2036 wrap reads seconds 3,600 and Era 1, and needs no clock of its own to place it.

The costs: NTPv5 is client-server only. It drops the symmetric, broadcast, control and private modes [for security reasons](https://datatracker.ietf.org/doc/html/draft-ietf-ntp-ntpv5-10#section-3), and it [removes leap-second announcements](https://datatracker.ietf.org/doc/html/draft-ietf-ntp-ntpv5-10#section-3). It is [not yet an IETF standard](https://blog.apnic.net/2026/12/08/network-time-at-ietf-127/), and the Era field helps only where both ends speak NTPv5.

## Era rollover is not a wrong date inside the right era

Telstra's failure looks like the 2036 problem, and the boundary matters. An era rollover is ambiguity: the seconds field is correct, and the reader picks the wrong 136-year window. Telstra's NTP server served a false date, and that date sat inside the right era. We infer that an Era field would not have flagged it, since November 2006 and July 2026 are both era 0.

The defences split along the same line. NTPv5's Era field removes ambiguity. Roughtime's chain across independent servers catches falsehood. A network that wants both needs both.

A leap second is not a rollover either. It is a one-second step in UTC, and NTPv5 [no longer announces it](https://datatracker.ietf.org/doc/html/draft-ietf-ntp-ntpv5-10#section-3). A GPS week wrap and an NTP era wrap are the same kind of fault in different counters; each deserves its own Explainer.

## What understanding era rollover makes possible

You can now ask three sharp questions of any device that sets its clock. Which counter does it read, and how wide is it? Where does it get the era: a file, a real-time clock, or a guess? And what does it do at boot with no time at all?

The APNIC report asks [which client versions and startup states](https://blog.apnic.net/2026/12/08/network-time-at-ietf-127/) should be tested for the NTPv4 wrap. Our suggestion: set a lab server's clock past 7 February 2036 and boot a client with an empty clock beside it. Then watch which era it picks.

Telstra's own fixes are a template for treating time as a critical capability. It [migrated away from its previous NTP servers](https://www.telstra.com.au/exchange/what-we-ve-learned-from-the-external-investigation-of-our-july-o), added monitoring and alarms, and introduced more testing of network changes in lab environments.

Roughtime is ready to try. At IETF 127 an interoperability table covered [seven Roughtime servers and eight Roughtime clients](https://blog.apnic.net/2026/12/08/network-time-at-ietf-127/). NTPv5 is close behind, [ready for Working Group Last Call](https://blog.apnic.net/2026/12/08/network-time-at-ietf-127/). With both in place, a device boots with no clock and proves the time to itself in about half a second, by our ledger. Then it reads an era that will not wrap for 35,000 years.

## Sources

- Geoff Huston, ["Network Time at IETF 127"](https://blog.apnic.net/2026/12/08/network-time-at-ietf-127/), APNIC blog, 8 December 2026.
- Vicki Brady, ["Triple Zero Senate Inquiry, opening statement from Vicki Brady"](https://www.telstra.com.au/exchange/triple-zero-senate-inquiry--opening-statement-from-vicki-brady), Telstra, 17 July 2026 (footnotes updated 30 July and 2 September 2026).
- Vicki Brady, ["What we've learned from the external investigation of our July outage"](https://www.telstra.com.au/exchange/what-we-ve-learned-from-the-external-investigation-of-our-july-o), Telstra, 2 September 2026.
- D. Mills, J. Martin, J. Burbank, W. Kasch, [RFC 5905, "Network Time Protocol Version 4: Protocol and Algorithms Specification"](https://www.rfc-editor.org/rfc/rfc5905.html), IETF, June 2010.
- M. Lichvar, T. Mizrahi, ["Network Time Protocol Version 5", draft-ietf-ntp-ntpv5-10](https://datatracker.ietf.org/doc/html/draft-ietf-ntp-ntpv5-10), IETF Internet-Draft, 29 October 2026.
- W. Ladd, M. Dansarie, [RFC 10049, "Roughtime: A Protocol for Rough Time Synchronization"](https://www.rfc-editor.org/rfc/rfc10049.html), IETF, October 2026.
- D. Franke, D. Sibold, K. Teichel, M. Dansarie, R. Sundblad, [RFC 8915, "Network Time Security for the Network Time Protocol"](https://www.rfc-editor.org/rfc/rfc8915.html), IETF, September 2020.
- E. Rescorla, [RFC 8446, "The Transport Layer Security (TLS) Protocol Version 1.3"](https://www.rfc-editor.org/rfc/rfc8446.html), IETF, August 2018.

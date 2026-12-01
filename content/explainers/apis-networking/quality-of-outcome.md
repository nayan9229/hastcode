---
# Skeleton from Lead sezmec3g (RFC Editor), picked 2026-12-01.
# published and reviewed are the pick time in India (make daily may move them to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "Quality of Outcome: scoring a network against an app's thresholds"
description: "Quality of Outcome (RFC 10084) tells you how close a network is to what one application needs, as one 0 to 100% score set by its worst dimension."
kind: concept
vertical: apis-networking
tags: ["quality-of-outcome", "latency", "packet-loss", "network-measurement", "percentiles"]
published: "2026-11-29T13:17:45+05:30"
verified: 2026-12-01
reviewed: "2026-12-01T14:45:39+05:30"
author: mira-vance
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: concept-name.png
# hero_alt: "What the image shows"
# Optional: related Explainer slugs and extra sources (title + url).
related: [hdr-histograms-tail-latency]
---

In November 2026 the IETF published [RFC 10084](https://www.rfc-editor.org/info/rfc10084/), and its [worked example](https://www.rfc-editor.org/rfc/rfc10084.html#section-3.4) scores a network that looks healthy. The application needs 4 megabits per second (Mbps) of throughput, and the network delivers 28 Mbps, seven times that. Judged on throughput alone, it passes. The RFC gives it 50%. Its 99th-percentile latency is 350 ms, halfway between the 200 ms the application needs to run at its best and the 500 ms at which it becomes unacceptable. Halfway on the worst measure, so 50% overall. This is how Quality of Outcome turns three measurements into one score, how to measure for it, and where the RFC says the score misleads.

## TL;DR

- **Quality of Outcome (QoO)** is a network quality score from RFC 10084: ["a percentage on a linear scale bounded by two application-specific thresholds"](https://www.rfc-editor.org/rfc/rfc10084.html#section-1). Unacceptable performance is 0% and optimal is 100%.
- Latency at each chosen percentile and mean packet loss are each placed between those two thresholds, throughput is pass or fail, and the score is the [minimum of the three](https://www.rfc-editor.org/rfc/rfc10084.html#section-3.3.1).
- It is early. The RFC is [Informational](https://www.rfc-editor.org/rfc/rfc10084.html), not a standard, and its evidence is a [25-participant, ten-day home trial](https://www.rfc-editor.org/rfc/rfc10084.html#appendix-C) and a [simulation study](https://github.com/getCUJO/qoosim).
- What to do: measure the service level the application uses, sample often enough to catch short spikes, and rate-limit active probes. The cost: the score rests on a [linear scale, arbitrarily chosen percentiles and a distribution with no time order](https://www.rfc-editor.org/rfc/rfc10084.html#section-5).

## QoO places a measured network between two application thresholds

The RFC's [terminology](https://www.rfc-editor.org/rfc/rfc10084.html#section-1.2) defines QoO as a framework and metric that evaluates network quality by ["how closely measured network conditions meet"](https://www.rfc-editor.org/rfc/rfc10084.html#section-1.2) an application's network performance requirements. Those requirements are two points, not one.

**Requirements for Optimal Performance (ROP)** are ["The network performance characteristics at which an application achieves optimal performance."](https://www.rfc-editor.org/rfc/rfc10084.html#section-1.2) **Conditions at the Point of Unacceptable Performance (CPUP)** are ["The network performance threshold below which an application fails to provide acceptable user experience."](https://www.rfc-editor.org/rfc/rfc10084.html#section-1.2)

In our words: ROP is where a better network stops helping, and CPUP is where the application stops being usable. QoO says how far between the two a measured network sits.

A [requirement specification](https://www.rfc-editor.org/rfc/rfc10084.html#section-3.2) sets those points in three dimensions. **Latency** is a set of percentile-latency pairs: a 99th percentile of 200 ms means 99% of packets arrive within 200 ms. **Packet loss** is a single ratio, the share of packets lost. **Throughput**, the data delivered per second, is one minimum with no ROP or CPUP.

What does not count: QoO is [Informational](https://www.rfc-editor.org/rfc/rfc10084.html), not an Internet standard. It [does not mandate which percentiles](https://www.rfc-editor.org/rfc/rfc10084.html#section-3.2.1) to use, and it does [not define a standard way](https://www.rfc-editor.org/rfc/rfc10084.html#section-3.2.2) to create a requirement specification. A score also means nothing if requirement and measurement disagree on direction. Both must be [one-way in the same direction, or both two-way](https://www.rfc-editor.org/rfc/rfc10084.html#section-3.3).

## Three components, and the lowest one is the score

```mermaid
%% title: The RFC's worked example: each measurement is placed between its two thresholds, and the lowest component is the score
flowchart LR
  M["Measured: 99th percentile 350 ms, 99.9th 375 ms, loss 2%, 28 Mbps"]
  R["Required: ROP, CPUP, minimum 4 Mbps"]
  M --> L["Latency: 99th gives 0.5, 99.9th gives 0.75, lowest is 50"]
  R --> L
  M --> P["Packet loss: 0.75, so 75"]
  R --> P
  M --> T["Throughput: 28 Mbps is above 4 Mbps, so 100"]
  R --> T
  L --> Q["QoO: minimum of 50, 75 and 100 is 50%"]
  P --> Q
  T --> Q
```

Walk the diagram from the left. Two inputs feed every component: what the network measured, and what the application requires. The numbers are the RFC's example, worked in the next section.

The RFC scores **latency** once per percentile in the specification. [Each percentile](https://www.rfc-editor.org/rfc/rfc10084.html#section-3.3.2) gets the value below, clamped to the range 0 to 1:

```text
1 - (measured - ROP) / (CPUP - ROP)
```

A measurement at ROP gives 1, one at CPUP gives 0, and one halfway gives 0.5. The latency component is the lowest of those values, times 100.

**Packet loss** uses the [same expression once](https://www.rfc-editor.org/rfc/rfc10084.html#section-3.3.3), on the mean packet loss ratio across the whole sample.

**Throughput** is [binary](https://www.rfc-editor.org/rfc/rfc10084.html#section-3.3.4): 100 if measured throughput is at or above the required minimum, 0 if not.

The [overall score](https://www.rfc-editor.org/rfc/rfc10084.html#section-3.3.1) is the minimum of the three. A network that meets every ROP and the throughput minimum scores 100%. One that [fails any CPUP or the throughput minimum](https://www.rfc-editor.org/rfc/rfc10084.html#section-3.3) scores 0%.

The RFC gives its [rationale for a minimum](https://www.rfc-editor.org/rfc/rfc10084.html#section-3): the most degraded dimension is likely to determine the application's perceived quality. In our words, an average would let spare throughput cancel a latency problem.

## The RFC's worked example, one number per box

The [example](https://www.rfc-editor.org/rfc/rfc10084.html#section-3.4) starts from a requirement. The throughput minimum is 4 Mbps. ROP is 200 ms at the 99th percentile, 300 ms at the 99.9th, and 1% packet loss. CPUP is 500 ms, 600 ms and 5% at the same three places.

The measured network has a 99th percentile of 350 ms, a 99.9th of 375 ms, 2% mean packet loss and 28 Mbps of throughput.

- **Latency, 99th percentile:** 1 - (350 - 200) / (500 - 200) = 0.5.
- **Latency, 99.9th percentile:** 1 - (375 - 300) / (600 - 300) = 0.75.
- **Latency component:** the lower value, 0.5, so 50.
- **Packet loss:** 1 - (2 - 1) / (5 - 1) = 0.75, so 75.
- **Throughput:** 28 Mbps is above 4 Mbps, so 100.
- **QoO:** the minimum of 50, 75 and 100, which is 50%.

The RFC reads the result in one sentence. The score implies that ["the latency impact dominates the packet loss and throughput impacts"](https://www.rfc-editor.org/rfc/rfc10084.html#section-3.4), and that the network sits at ["the midway point of the performance range"](https://www.rfc-editor.org/rfc/rfc10084.html#section-3.4).

Two things follow from the arithmetic. First, the score names its own bottleneck: the 99th percentile set it, not the 99.9th. Second, improvements elsewhere do not move it. Cut loss to zero or double the throughput, and the score stays at 50%. Bring the 99th percentile down to 275 ms, and the same formula lifts the latency component to 75, level with loss.

## Where QoO has been tried so far

The evidence is early, and the RFC says so. Its three authors [all list CUJO AI](https://www.rfc-editor.org/rfc/rfc10084.html#appendix-E) as their affiliation.

**A home trial.** [Appendix C](https://www.rfc-editor.org/rfc/rfc10084.html#appendix-C) reports a study of 25 participants: ["Participants used specially equipped routers in their homes for ten days"](https://www.rfc-editor.org/rfc/rfc10084.html#appendix-C). They supplied network performance data and answered surveys before and after. The reported result: ["Participants found QoO scores more intuitive and actionable than existing metrics"](https://www.rfc-editor.org/rfc/rfc10084.html#appendix-C) such as speed tests. The appendix adds its own caution. The study's design ["might have introduced different forms of bias"](https://www.rfc-editor.org/rfc/rfc10084.html#appendix-C), and it asks for blinded comparisons.

**A simulation study.** The RFC cites the [qoosim repository](https://github.com/getCUJO/qoosim) as its [simulation study](https://www.rfc-editor.org/rfc/rfc10084.html#section-4.8). Its simulator models a first-in, first-out queue, and its five scenario scripts cover bufferbloat, WiFi and a service outage. Its analysis scripts vary sampling rate, measurement noise, requirements and test duration. The sampling advice below comes from that study.

**Example thresholds.** [Appendix A](https://www.rfc-editor.org/rfc/rfc10084.html#appendix-A.2) lists what three kinds of application ask of a network:

- remote music collaboration: under 20 ms of one-way latency;
- cloud gaming: more than 15 Mbps of downlink throughput and 80 ms round-trip time;
- virtual reality: under 20 ms round-trip time from head motion to rendered update.

It calls them examples, ["not to be interpreted as universally applicable"](https://www.rfc-editor.org/rfc/rfc10084.html#appendix-A.2).

## Why throughput and a single percentile were not enough

The doubt about throughput is older than the RFC. In 2021 the Internet Architecture Board (IAB) held a workshop on measuring network quality for end users. A key point from its opening talks: ["Measuring bandwidth is necessary but is not alone sufficient."](https://www.rfc-editor.org/rfc/rfc9318.html#section-4.1.3)

RFC 10084's [Appendix B](https://www.rfc-editor.org/rfc/rfc10084.html#appendix-B) tests each common metric on three questions. Can it assess how well applications are expected to work? Can an application's requirements be stated in it? Is it **composable**, meaning measurements from separate network segments can be [combined, or an end-to-end one decomposed](https://www.rfc-editor.org/rfc/rfc10084.html#section-1.2)?

Throughput passes the first for some applications only: ["it is not generally possible to conclude from sufficient throughput alone that an application will work well."](https://www.rfc-editor.org/rfc/rfc10084.html#appendix-B.1) A lone 99th percentile fails the third: ["It is not possible to compose 99th-percentile values"](https://www.rfc-editor.org/rfc/rfc10084.html#appendix-B.3). Two segments' percentiles do not add up to the path's.

**Quality Attenuation**, from the Broadband Forum's [TR-452.1](https://www.broadband-forum.org/pdfs/tr-452.1-1-0-0.pdf), passes the first and third. It describes a network by its [latency distributions and packet loss probabilities](https://www.rfc-editor.org/rfc/rfc10084.html#section-2.1). Two segments' distributions [compose by convolution](https://www.rfc-editor.org/rfc/rfc10084.html#section-2.1), the operation that combines two distributions into one. The RFC's table marks it down on the second question: an application's requirements are hard to state in it.

QoO is built on that base. It reads the same distributions and reduces them to one score tied to an application, so ["switching between Quality Attenuation and QoO requires no additional measurements"](https://www.rfc-editor.org/rfc/rfc10084.html#section-4.1).

## Practice one: measure the service the application gets

A score describes only the traffic that was measured. The RFC's operational guidance starts there: ["The QoO framework assumes that measurements reflect the actual connectivity service"](https://www.rfc-editor.org/rfc/rfc10084.html#section-4.3) that application flows receive. Where a network offers several service levels, such as VPN services, corporate customer tiers or network slicing, the measurement should run on the level the application uses. It should also account for any prioritisation and Quality of Service mechanisms that affect the application.

The method has to fit the application too. It ["must be able to capture characteristics of applications"](https://www.rfc-editor.org/rfc/rfc10084.html#section-3.1.1) under study with enough resolution. The RFC's examples: downloads tolerate latency better than real-time applications. Video conferences are often sensitive to a high 90th percentile, and online gaming has a low tolerance for a high 99th.

Load matters as well. Idle and loaded networks measure differently. To see the loaded case, the RFC suggests [generating synthetic traffic equivalent to the application's load](https://www.rfc-editor.org/rfc/rfc10084.html#section-3.1.1) alongside the probes.

To support reproducibility and confidence analysis, the RFC wants [each measurement reported with its metadata](https://www.rfc-editor.org/rfc/rfc10084.html#section-3.1.2). The list covers method, protocol layer, probe size, traffic class, sampling pattern, endpoints, direction, duration and sample count.

The cost: one measurement no longer serves every application, and it ages. Congestion varies and paths shift with routing and load balancing, so ["Operators should therefore repeat measurements periodically"](https://www.rfc-editor.org/rfc/rfc10084.html#section-4.4).

## Practice two: sample often and long enough to see the tail

QoO reads high percentiles, and high percentiles are the first thing sparse sampling loses. A 99.9th percentile describes one packet in a thousand.

The RFC's [sampling guidance](https://www.rfc-editor.org/rfc/rfc10084.html#section-4.8) comes from the simulation study and is marked non-normative: advice, not a requirement. It has four findings:

- **Frequency.** ["Slow sampling rates (e.g., <1 Hz) risk missing rare, short-lived latency spikes,"](https://www.rfc-editor.org/rfc/rfc10084.html#section-4.8) which makes scores too optimistic. One hertz (Hz) is one sample a second.
- **Duration.** Short tests with sparse sampling underestimate worst-case behaviour when the latency distribution is heavy-tailed, meaning rare values are far larger than typical ones. The bias is again optimistic.
- **Noise.** Measurement error on the scale of the thresholds distorts high percentiles and makes scores too pessimistic.
- **Threshold sensitivity.** A slight change to a latency threshold or percentile ["can cause significant changes in QoO"](https://www.rfc-editor.org/rfc/rfc10084.html#section-4.8), most of all when the measured distribution sits near a threshold.

The RFC sets [no minimum sample count](https://www.rfc-editor.org/rfc/rfc10084.html#section-3.1.1), though it calls a distribution built from about 10 samples clearly insufficient. To record latency so that tail percentiles stay accurate and merge across hosts, see [HDR histograms](/distributed-systems/hdr-histograms-tail-latency/).

The cost: more samples for longer means more data to keep and, with active probes, more load on the network you are measuring.

## Practice three: rate-limit active probes

A measurement is **active** when a tool sends its own test traffic. It is **passive** when the tool timestamps packets already crossing the network, such as a [TCP handshake or the QUIC spin bit](https://www.rfc-editor.org/rfc/rfc10084.html#section-3.1). Throughput tests [usually involve active testing](https://www.rfc-editor.org/rfc/rfc10084.html#section-3.1).

Active testing has a price. The RFC warns that generating artificial load [can degrade the network under test or open it to denial-of-service abuse](https://www.rfc-editor.org/rfc/rfc10084.html#section-3.1.1). Its [security section](https://www.rfc-editor.org/rfc/rfc10084.html#section-6.3) recommends three mitigations. The first: ["Implement rate-limiting and access control for active measurement tools"](https://www.rfc-editor.org/rfc/rfc10084.html#section-6.3). The others: keep measurement traffic from interfering with critical services, and monitor for abnormal measurement patterns.

The cost works against practice two. A rate limit caps how often you can sample, and sparse sampling misses spikes. Passive monitoring usually reflects actual network load, but its samples arrive [opportunistically and unevenly](https://www.rfc-editor.org/rfc/rfc10084.html#section-3.1.2), and it ["may not always allow capturing heavily loaded conditions."](https://www.rfc-editor.org/rfc/rfc10084.html#section-3.1.1) We infer the practical answer is a mix: passive samples for volume, and a small, rate-limited active probe to fill the gaps.

Either way, measurements from users' devices can carry IP addresses, timestamps and usage patterns. The RFC's line: ["User consent should be required prior to data collection."](https://www.rfc-editor.org/rfc/rfc10084.html#section-7)

## The RFC lists its own simplifications

[Section 5](https://www.rfc-editor.org/rfc/rfc10084.html#section-5) names what the score leaves out.

**The scale is linear.** QoO draws a straight line from CPUP to ROP. The RFC concedes that this ["adds an error in estimating the perceived performance of interactive applications."](https://www.rfc-editor.org/rfc/rfc10084.html#section-5.4) Its own example: ["One can conjure up scenarios where 50 ms latency is actually worse than 51 ms latency"](https://www.rfc-editor.org/rfc/rfc10084.html#section-5.4). That happens when a developer chose 50 ms as the point at which the application changes quality.

**The percentiles are arbitrary.** ["A selection of percentiles is necessary for simplicity, because more complex methods may slow adoption of the framework."](https://www.rfc-editor.org/rfc/rfc10084.html#section-5.6) Which ones to pick is left to the best available knowledge and the use case. Practice two showed the consequence: change the percentile and the score can move a lot.

**Time order is lost.** A distribution forgets sequence. The RFC gives two latency series, (1,200,1,200,1,200,1,200,1,200) and (1,1,1,1,1,200,200,200,200,200), which ["have identical distributions, but may have different application performance."](https://www.rfc-editor.org/rfc/rfc10084.html#section-5.2) The first alternates. The second stalls once, for five samples in a row. QoO cannot tell them apart, and the RFC calls that ["a trade-off between simplicity and precision."](https://www.rfc-editor.org/rfc/rfc10084.html#section-5.2)

**Throughput is pass or fail.** The [binary threshold](https://www.rfc-editor.org/rfc/rfc10084.html#section-5.5) was chosen to reduce complexity. An application with several quality levels can set a requirement per level.

## What QoO is not

**It is not Quality of Experience (QoE).** QoE is the user's [subjective perception](https://www.rfc-editor.org/rfc/rfc10084.html#section-4.1). Quality of Service (QoS) is raw network behaviour with no application in view. The RFC places QoO between them and is firm about which side it sits on: ["QoO, by design, measures network service quality, not subjective user experience."](https://www.rfc-editor.org/rfc/rfc10084.html#section-4.1) A score is a claim about the network, not about how a call felt.

**It is not Quality Attenuation.** Both use the same data. Quality Attenuation keeps the full distribution, and QoO [gives up that detail](https://www.rfc-editor.org/rfc/rfc10084.html#section-4.1) for a score tied to one application.

**It is not Round-trips Per Minute (RPM).** RPM comes from the IETF's draft Responsiveness Test, and it ["is calculated by dividing 60 by the round-trip time in seconds"](https://datatracker.ietf.org/doc/html/draft-ietf-ippm-responsiveness-09#section-1.2). The test [loads the network before it measures latency](https://www.rfc-editor.org/rfc/rfc10084.html#appendix-B.8), and the RFC notes that RPM is not composable. We infer the boundary: RPM reports how a loaded network responded, with no application's thresholds in it. QoO reports how far a measurement sits from one application's needs.

**It is not a way to find the thresholds.** The RFC sketches [one subjective method](https://www.rfc-editor.org/rfc/rfc10084.html#section-4.9): degrade a controlled network until the application stops being optimal, then until it fails. It also says: ["Direct use of the approach described below in production scenarios is discouraged"](https://www.rfc-editor.org/rfc/rfc10084.html#section-4.9). Setting ROP and CPUP is the developer's job, and [the score depends on them](https://www.rfc-editor.org/rfc/rfc10084.html#section-6.4).

## What understanding QoO makes possible

You can now write a requirement for your own service: two latency values at each percentile you care about, two loss ratios and one throughput minimum. The RFC asks developers who do this to [publish their testing methodologies](https://www.rfc-editor.org/rfc/rfc10084.html#section-3.2.2), which is what lets anyone else trust the score.

You can also score data you already hold. A latency distribution, a loss ratio and a throughput figure are enough, for a [whole path or a single segment](https://www.rfc-editor.org/rfc/rfc10084.html#section-4.2). The RFC says QoO stays valuable for troubleshooting individual segments. For an adaptive application, such as video that steps from 4K down to 480p, the RFC suggests [ROP and CPUP thresholds for each quality level](https://www.rfc-editor.org/rfc/rfc10084.html#section-4.6).

Before you trust a score, test how much it moves. The [qoosim scripts](https://github.com/getCUJO/qoosim) vary sampling rate, noise, requirements and duration against a simulated queue.

The optimistic part is the sentence the RFC is aiming for: ["This network provides 94% of optimal conditions for video conferencing"](https://www.rfc-editor.org/rfc/rfc10084.html#section-1). A user, a developer and an operator can all read that line the same way. It holds only as far as the thresholds and samples behind it, and the RFC tells you where to check both.

## Sources

- B. I. Teigen Monclair, M. Olden, I. Kunze (editor), [RFC 10084: Quality of Outcome (QoO)](https://www.rfc-editor.org/info/rfc10084/), IETF, November 2026 ([full text](https://www.rfc-editor.org/rfc/rfc10084.html)).
- W. Hardaker, O. Shapira, [RFC 9318: IAB Workshop Report: Measuring Network Quality for End-Users](https://www.rfc-editor.org/rfc/rfc9318.html), Internet Architecture Board, October 2022.
- Broadband Forum, [TR-452.1: Quality Attenuation Measurement Architecture and Requirements](https://www.broadband-forum.org/pdfs/tr-452.1-1-0-0.pdf), September 2020.
- C. Paasch, R. Meyer, S. Cheshire, W. Hawkins, [Responsiveness under Working Conditions](https://datatracker.ietf.org/doc/html/draft-ietf-ippm-responsiveness-09), Internet-Draft draft-ietf-ippm-responsiveness-09, 6 July 2026.
- getCUJO, [qoosim: Simulations of Quality of Outcome in various network scenarios](https://github.com/getCUJO/qoosim), GitHub repository, cited by RFC 10084 as its simulation study.

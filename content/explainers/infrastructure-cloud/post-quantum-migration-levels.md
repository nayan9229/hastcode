---
# Skeleton from Lead m57hqro2 (engineering.fb.com), picked 2026-12-19.
# Drafted to docs/editorial/concept-writing-guide.md. published and reviewed are the pick time in India (make daily may move them to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "Post-quantum migration priority: rank each use by its attack"
description: "Meta moves key exchange first, signatures next and weak symmetric parameters last, then tracks each use on five levels by how fast it could react."
kind: concept
vertical: infrastructure-cloud
tags: ["post-quantum", "cryptography", "ml-kem", "ml-dsa", "migration"]
published: "2026-12-18T21:46:50+05:30"
verified: 2026-12-21
reviewed: "2026-12-21T10:31:53+05:30"
author: kofi-lindqvist
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: concept-name.png
# hero_alt: "What the image shows"
related: [hybrid-post-quantum-key-exchange, cloudflare-post-quantum-origin-tls]
---

Meta's rule for which cryptography moves first is a ranking by attack. Public-key encryption and key exchange go first, because traffic recorded today can be [decrypted once a quantum computer exists](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#prioritization). Signatures come next, keys baked into hardware before keys that ship in software. Symmetric crypto with weak parameters goes last. Meta wrote the rule down in [April 2026](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/), after acting on it. By May 2024 it had [hybrid post-quantum key exchange on most internal service communication](https://engineering.fb.com/2024/05/22/security/post-quantum-readiness-tls-pqr-meta/). Where its preferred parameter set pushed a TLS message past one packet, it took the smaller one. This piece walks the ranking use by use, then the five levels Meta uses to track each use, and what every step costs.

## TL;DR

- Meta ranks each cryptographic use by [the quantum attack it faces](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#prioritization). Key exchange faces an offline attack that can start now (High). Signatures face forgery once a quantum computer exists (Medium). Weak symmetric parameters face only Grover's inefficient search (Low).
- Signatures split by how hard the key is to patch: [keys baked into hardware are Medium-high](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#prioritization), keys a software upgrade can replace are Medium-low.
- Each use sits on one of five [PQC Migration Levels](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#:~:text=The%20shorter%20the%20time%20to%20react), from PQ-Unaware to PQ-Enabled, ordered by how fast Meta could react to a quantum event.
- The targets are [ML-KEM-768 and ML-DSA-65](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#components), with ML-KEM-512 and ML-DSA-44 by exception, integrated [hybrid first](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#:~:text=To%20mitigate%20this%2C%20we%20prioritize%20the%20hybrid).
- The cost is bytes and CPU: Meta's hybrid rollout added [roughly 40 percent more CPU cycles](https://engineering.fb.com/2024/05/22/security/post-quantum-readiness-tls-pqr-meta/), and a 1,184-byte key share can cost a resumed handshake [an extra round trip](https://engineering.fb.com/2024/05/22/security/post-quantum-readiness-tls-pqr-meta/).

## Migration priority follows the attack, not the algorithm

Post-quantum migration priority, in Meta's framework, is set by when an attacker can start and how cheaply a quantum computer finishes the job. The algorithm's name matters less than the use it serves. RSA in key exchange and RSA in a signature land in different tiers.

Three attacks set the tiers. **Shor's algorithm** is the quantum attack on conventional public-key cryptography, which Meta says [quantum computers will eventually break](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/). **[Store now, decrypt later](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/)** (SNDL) is an offline attack: record ciphertext today, run Shor on it later. An **online attack** needs the quantum computer during the attack, as forging a signature does. **Grover's algorithm** is the quantum attack left for symmetric crypto, and Meta calls it [inefficient](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#prioritization).

When does this matter? Meta cites experts who estimate that public-key cryptography could fall ["within 10–15 years"](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/), and NIST and UK NCSC guidance with ["target timeframes (including 2030)"](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/). The ranking does not depend on either date. It orders the work, whatever the date turns out to be.

## One table: each use, its attack, its tier and its target

Four kinds of use get three tiers, the middle one split in two, and each has a target and a path. Every cell links the part of Meta's post that states it.

| Cryptographic use | Quantum attack it faces | Meta's priority | Move to | Integration path |
|---|---|---|---|---|
| Public-key encryption and key exchange | [Offline: store now, decrypt later with Shor](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#prioritization) | [High](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#prioritization) | [ML-KEM-768; ML-KEM-512 when 768's performance is prohibitive](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#components) | [Hybrid first](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#:~:text=To%20mitigate%20this%2C%20we%20prioritize%20the%20hybrid) |
| Signatures, public keys baked into hardware | [Online forgery, once a large quantum computer exists](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#prioritization) | [Medium-high: hard to patch](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#prioritization) | [ML-DSA-65; ML-DSA-44 for performance](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#components) | [Hybrid first](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#:~:text=To%20mitigate%20this%2C%20we%20prioritize%20the%20hybrid) |
| Signatures that ship in software | [Online forgery, once a large quantum computer exists](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#prioritization) | [Medium-low: patchable by software upgrade](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#prioritization) | [ML-DSA-65; ML-DSA-44 for performance](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#components) | [Hybrid first](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#:~:text=To%20mitigate%20this%2C%20we%20prioritize%20the%20hybrid) |
| Symmetric crypto with inadequate parameters | [Grover only, which Meta calls inefficient](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#prioritization) | [Low](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#prioritization) | Adequate parameters (we infer) | No new primitive to combine (we infer) |

The last row's last two cells are ours. Meta names the low tier by its [inadequate parameters](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#prioritization) and names no algorithm to move to. We infer the fix is larger parameters for the same cipher, since Grover attacks key length, not structure. Meta also cites a 2025 paper by Gheorghiu and Mosca on the [enormous resources](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#prioritization) a Grover attack needs, which it says raises doubts that the attack will ever be feasible.

## Key exchange moves first, because the recording has already started

Store now, decrypt later makes key exchange the first system to migrate. Meta's high tier covers uses ["Susceptible to attacks that can be initiated now"](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#prioritization) and finished later with Shor. High-priority uses with no outside dependency [can migrate immediately](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#prioritization).

Meta's TLS rollout puts numbers on the bill. It paired Kyber, [standardised as ML-KEM in FIPS 203](https://csrc.nist.gov/pubs/fips/203/final) on 13 August 2024, with X25519 in a [hybrid](https://engineering.fb.com/2024/05/22/security/post-quantum-readiness-tls-pqr-meta/). The rollout went [between data centers first, then within them](https://engineering.fb.com/2024/05/22/security/post-quantum-readiness-tls-pqr-meta/).

The Kyber768 key share is 1,184 bytes, [close to the typical 1,440-byte TCP/IPv6 maximum segment size (MSS)](https://engineering.fb.com/2024/05/22/security/post-quantum-readiness-tls-pqr-meta/). A full handshake still fits. A resumed one adds a pre-shared key of 200 to 300 bytes and up to 200 bytes of other fields. That ClientHello [exceeds one packet](https://engineering.fb.com/2024/05/22/security/post-quantum-readiness-tls-pqr-meta/), and with TCP Fast Open it costs an extra round trip before any data moves.

Our sum from Meta's figures, at the top of each range: 1,184 + 300 + 200 = 1,684 bytes against 1,440. Kyber512's 800-byte key brings the same sum to 1,300. So Meta used [Kyber512 for the internal connections affected](https://engineering.fb.com/2024/05/22/security/post-quantum-readiness-tls-pqr-meta/), still considered secure by NIST, it notes.

CPU is the other line. The hybrid group X25519_kyber768 showed [roughly 40 percent more CPU cycles](https://engineering.fb.com/2024/05/22/security/post-quantum-readiness-tls-pqr-meta/) at first rollout. Meta reads that as Kyber768 alone being faster than X25519, and gives no fleet-wide total.

## Signatures move second, and hard-to-patch keys lead

Signatures face an online attack, so they rank below key exchange but are not optional. Meta's medium tier covers uses ["Susceptible to attacks that can only be initiated"](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#prioritization) once a large quantum computer exists. Recording a signature today gives a forger nothing to finish later.

Within that tier, patchability decides. ["Medium-high risks are hard to patch"](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#prioritization), such as public keys baked into hardware. Medium-low risks can be patched, for example by a software upgrade. Meta adds that patchability matters most for long-lived systems.

The operator's reading is a lead time. A verification key in a software release can change in the next deploy. A key fused into a device can change only with the device. We infer the consequence. Hardware that ships today and outlives the arrival of a quantum computer needs its post-quantum key on board now, years before the attack is possible.

The bytes grow here too. An ML-DSA-65 public key is [1,952 bytes and a signature 3,309 bytes](https://openquantumsafe.org/liboqs/algorithms/sig/ml-dsa.html#parameter-set-summary), in the Open Quantum Safe tables. Hardware adds a dependency: some uses need [support in HSMs and CPUs](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#dependencies), and Meta says it is working closely with its hardware vendors on standardized PQC strategies.

## Automated discovery finds most uses, developer reports find the rest

A cryptographic inventory for post-quantum migration needs two feeds: monitoring of what runs, and engineers' reports of what monitoring misses. Meta calls finding every use across a large codebase ["inherently challenging"](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#inventory) and uses both.

The automated feed is Crypto Visibility. Logging sits inside FBCrypto, Meta's managed library, which [the majority of its core infrastructure services use](https://engineering.fb.com/2024/11/12/security/how-meta-built-large-scale-cryptographic-monitoring/). Each host [keeps a count per unique event](https://engineering.fb.com/2024/11/12/security/how-meta-built-large-scale-cryptographic-monitoring/), keyed by fields such as key name, method and algorithm, then flushes the counts through Scribe into Scuba and Hive. It runs with [no sampling](https://engineering.fb.com/2024/11/12/security/how-meta-built-large-scale-cryptographic-monitoring/), and Meta reports a negligible impact on compute performance. That count is what [finds the call sites of weakened algorithms](https://engineering.fb.com/2024/11/12/security/how-meta-built-large-scale-cryptographic-monitoring/).

The cost is not zero; it moves. Storage moves into [a short-term and a long-term store](https://engineering.fb.com/2024/11/12/security/how-meta-built-large-scale-cryptographic-monitoring/), and a background flush thread runs on each client host. Coverage is the harder limit. Monitoring [cannot see every edge case or shadow dependency](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#inventory).

Developer reporting fills that gap. It records cryptographic intent for new architectures, and it surfaces [legacy uses outside the monitored paths](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#inventory). The first feed is cheap per use and blind outside the library. The second sees anywhere and costs engineers' time.

## Five PQC Migration Levels measure each use by time to react

Meta's five levels are not a company score. They rate [each one of its applications and use cases](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#:~:text=each%20one%20of%20its%20applications%20and%20use%20cases), ordered by one measure: ["The shorter the time to react to a relevant quantum event the better."](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#:~:text=The%20shorter%20the%20time%20to%20react) A quantum event can be an advance in quantum computing, a new standard or a new industry practice.

```mermaid
%% title: One use case's path through Meta's five PQC Migration Levels; the moves between them are our reading
stateDiagram-v2
  direction LR
  Unaware: PQ-Unaware, threat not known
  Aware: PQ-Aware, threat known and work assessed
  Ready: PQ-Ready, solution designed, not deployed
  Hardened: PQ-Hardened, every known protection implemented, a gap remains
  Enabled: PQ-Enabled, full post-quantum protection deployed
  [*] --> Unaware
  Unaware --> Aware: inventory finds the use
  Aware --> Ready: design a PQC component
  Ready --> Hardened: deploy what exists
  Ready --> Enabled: deploy the full design
  Hardened --> Enabled: the missing primitive arrives
```

Walk it from the left. A **PQ-Unaware** use is [one nobody has flagged](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#:~:text=The%20organization%20is%20not%20aware), the least desirable place. **PQ-Aware** means the threat is known and [the work assessed](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#:~:text=The%20organization%20has%20been%20made%20aware), with no design yet. **PQ-Ready** means a post-quantum design exists but [is not deployed, for cost or priority](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#:~:text=Organizations%20start%20to%20succeed%20by%20implementing). Meta calls it not a desirable end goal, but it still cuts reaction time.

**PQ-Hardened** means every post-quantum protection the literature offers is implemented, yet the threat [remains because a primitive does not exist yet](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#:~:text=Organizations%20succeed%20by%20implementing%20all). Meta's example is efficient post-quantum oblivious pseudorandom functions (OPRFs). **PQ-Enabled** is ["the platinum standard"](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#:~:text=The%20ultimate%20goal%20for%20every%20use%20case): post-quantum protection deployed. Meta defines the levels; the arrows between them are our reading.

## ML-KEM-768 and ML-DSA-65 by default, the smaller sets by exception

Use ML-KEM-768 for key exchange and ML-DSA-65 for signatures, and drop to ML-KEM-512 or ML-DSA-44 only when the default's performance is prohibitive. That is Meta's [algorithm guidance](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#components): ML-KEM-768 sits at NIST Security Level 3, and ML-KEM-512, at Level 1, is an exception teams can be granted.

Sizes and levels are from each row's Open Quantum Safe link.

| Parameter set | Public key (bytes) | Ciphertext or signature (bytes) | Claimed NIST level | Meta's stance |
|---|---|---|---|---|
| [ML-KEM-512](https://openquantumsafe.org/liboqs/algorithms/kem/ml-kem.html#parameter-set-summary) | 800 | 768 | 1 | [Exception](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#components) |
| [ML-KEM-768](https://openquantumsafe.org/liboqs/algorithms/kem/ml-kem.html#parameter-set-summary) | 1,184 | 1,088 | 3 | [Default](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#components) |
| [ML-DSA-44](https://openquantumsafe.org/liboqs/algorithms/sig/ml-dsa.html#parameter-set-summary) | 1,312 | 2,420 | 2 | [Exception, for performance](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#components) |
| [ML-DSA-65](https://openquantumsafe.org/liboqs/algorithms/sig/ml-dsa.html#parameter-set-summary) | 1,952 | 3,309 | 3 | [Preferred](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#components) |

The step down saves 384 bytes of key on ML-KEM and 889 bytes of signature on ML-DSA, our arithmetic from the table. By our sum above, in Meta's TLS case those 384 bytes were the difference between one packet and two.

Meta also weighed the other standard signatures. SPHINCS+ has [considerably larger signatures](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#components), and Falcon needs floating-point arithmetic. HQC, which Meta cryptographers co-authored, uses different mathematics from ML-KEM, a hedge if lattice schemes weaken.

## Hybrid first: replacement waits for the standards to age

Combine a post-quantum primitive with the classical one you already run, rather than replacing it. Meta [prioritizes the hybrid path](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#:~:text=To%20mitigate%20this%2C%20we%20prioritize%20the%20hybrid) for integration, the last step in its list.

The trade is plain. Replacement reduces bandwidth and complexity, but it rests entirely on standards that are still young. Meta's warning is SIKE, a post-quantum candidate [broken by cryptanalysis](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#:~:text=The%20recent%20cryptanalysis). A hybrid is designed so the combined system [remains at least as secure](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#:~:text=designed%20so%20that%20the%20combined%20system%20should%20remain) as today's standard. An attacker has to break both layers.

The cost is the sum of both: two key shares on the wire, two computations per handshake. Our explainer on [hybrid post-quantum key exchange](/apis-networking/hybrid-post-quantum-key-exchange/) walks how two secrets become one TLS key.

## Build rules stop new quantum-vulnerable code

Inventory shrinks the backlog only if nothing new joins it. Meta's [guardrails](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#guardrails) are three:

- **Guidelines.** Internal crypto guidance warns teams about quantum-vulnerable public-key cryptography and the need to migrate.
- **Key generation.** Where the organization controls the tools, they warn on a request for a new quantum-vulnerable key, which likely brings the team to the internal crypto team.
- **Build rules.** A centrally managed repository with a tightly controlled build system can have rules against APIs such as RSA or ECDH, so teams see a warning in code review. Meta's example is [Buck](https://buck.build/).

Neither check is a wall. Meta says a key made through some other interface [escapes the key-generation warning](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#guardrails). The build rule needs the central repository, the condition Meta sets for it. Meta gives no cost figure; we infer the price is reviewer attention on every flagged change.

## Why uses stall at PQ-Ready: three outside dependencies

A design that cannot ship usually waits on someone else. Meta lists [three external dependencies](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#dependencies), each with the actor who can unblock it.

- **Standards** (NIST, IETF, ISO). FIPS 203, [FIPS 204](https://csrc.nist.gov/pubs/fips/204/final) and [FIPS 205](https://csrc.nist.gov/pubs/fips/205/final) are published. Post-quantum X.509 certificates and PKI [are not finished](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#dependencies), and most Meta products rely on TLS.
- **Hardware** (HSM, CPU and other vendors). Uses that need [PQC support in hardware](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#dependencies) wait for the vendors.
- **Implementations** (the crypto engineering community). Most cryptographic vulnerabilities come from implementation bugs and side channels, not broken algorithms. Meta backs [Open Quantum Safe's liboqs](https://openquantumsafe.org/), under the Linux Foundation's Post-Quantum Cryptography Alliance, and has helped fix its bugs.

We infer how this maps to the levels. A use waiting on a standard or a vendor can reach PQ-Ready, the design done, and no further. One waiting on a primitive nobody has invented stops at PQ-Hardened.

## What the levels are not

They are not a maturity score for a whole organization. Meta rates [each use case](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/#:~:text=each%20one%20of%20its%20applications%20and%20use%20cases), so one company holds many levels at once. An average of them would hide the one High-tier use still at PQ-Unaware.

They are not a deadline either. The measure is time to react: a PQ-Ready use can move in the time a deploy takes, a PQ-Aware use needs a design first.

Nor are they the priority. The tier says which use to work on first; the level says how far that work has got. We infer that the two read together as a grid: a High-tier use at PQ-Aware is the first page of the backlog, and a Low-tier use at PQ-Unaware can wait.

## What a per-use ranking makes possible

You can now sort your own cryptography with two questions per use. What attack does it face, and how fast could you swap it? The first gives the tier. The second gives the level.

Then the morning a quantum event lands has an answer. Say a post-quantum scheme falls to cryptanalysis, as SIKE did. A team with this table knows which uses are PQ-Enabled and need nothing, and which PQ-Ready designs can ship this week. It also knows which High-tier uses are still waiting on a vendor. Nobody has to grep the fleet under pressure, because the inventory already ran.

Meta's own verdict is that the work [takes years of phased work across protocols, products, and infrastructure](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/). The optimistic part is the order it gives those years. Key exchange first stops the recording from paying off. Hybrid integration means no team bets everything on a standard published in 2024. A build rule keeps the backlog from growing while the rest catches up.

## Sources

- Rafael Misoczki, Isaac Elbaz, Forrest Mertens, ["Post-Quantum Cryptography Migration at Meta: Framework, Lessons, and Takeaways"](https://engineering.fb.com/2026/04/16/security/post-quantum-cryptography-migration-at-meta-framework-lessons-and-takeaways/), Engineering at Meta, 16 April 2026.
- Sheran Lin, Jolene Tan, Ajanthan Asogamoorthy, Kyle Nekritz, Rafael Misoczki, Sotirios Delimanolis, ["Post-quantum readiness for TLS at Meta"](https://engineering.fb.com/2024/05/22/security/post-quantum-readiness-tls-pqr-meta/), Engineering at Meta, 22 May 2024.
- Hussain Humadi, Sasha Frolov, Rafael Misoczki, Siddhartha Khetawat, Dong Wu, ["How Meta built large-scale cryptographic monitoring"](https://engineering.fb.com/2024/11/12/security/how-meta-built-large-scale-cryptographic-monitoring/), Engineering at Meta, 12 November 2024.
- NIST, ["FIPS 203: Module-Lattice-Based Key-Encapsulation Mechanism Standard"](https://csrc.nist.gov/pubs/fips/203/final), 13 August 2024.
- NIST, ["FIPS 204: Module-Lattice-Based Digital Signature Standard"](https://csrc.nist.gov/pubs/fips/204/final), 13 August 2024.
- NIST, ["FIPS 205: Stateless Hash-Based Digital Signature Standard"](https://csrc.nist.gov/pubs/fips/205/final), 13 August 2024.
- Open Quantum Safe, ["ML-KEM"](https://openquantumsafe.org/liboqs/algorithms/kem/ml-kem.html) and ["ML-DSA"](https://openquantumsafe.org/liboqs/algorithms/sig/ml-dsa.html), liboqs algorithm documentation.
- [Buck](https://buck.build/), build system documentation.

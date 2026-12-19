---
# Skeleton from Lead zjbknwte (blog.cloudflare.com), picked 2026-12-15.
# Drafted to docs/editorial/concept-writing-guide.md. published and reviewed are the pick time in India (make daily may move them to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "Merkle Tree Certificates: how issuing by logging shrinks TLS"
description: "Merkle Tree Certificates swap a chain of post-quantum signatures for an inclusion proof under 1 kB, so TLS handshakes stay small."
kind: concept
vertical: apis-networking
tags: ["merkle-tree-certificates", "post-quantum", "tls", "ml-dsa", "certificate-transparency"]
published: "2026-12-11T23:48:11+05:30"
verified: 2026-12-19
reviewed: "2026-12-19T22:18:54+05:30"
author: callum-rook
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: concept-name.png
# hero_alt: "What the image shows"
related: [hybrid-post-quantum-key-exchange, cloudflare-post-quantum-origin-tls]
---

In an experiment Cloudflare began winding down in August 2026, half of Chrome Beta 146 checked its servers a new way. Cloudflare [served billions of Merkle Tree Certificates](https://blog.cloudflare.com/pq-ca-with-mtcs/) (MTCs). A browser that had received the CA's latest tree data in an update needed [one public key, one signature and one inclusion proof of less than 1 kB](https://blog.cloudflare.com/pq-ca-with-mtcs/). The CA never signs the certificate itself. It [appends it to a Merkle tree and signs a checkpoint](https://blog.cloudflare.com/pq-ca-with-mtcs/), a snapshot of the tree. [Cosigners](https://www.ietf.org/archive/id/draft-ietf-plants-merkle-tree-certs-09.html#section-3-1) then vouch for the log. Today's typical handshake carries [five signatures and two keys](https://blog.cloudflare.com/pq-ca-with-mtcs/), and post-quantum signatures are [roughly 40 times larger](https://blog.cloudflare.com/pq-ca-with-mtcs/). We follow one certificate from the CA's log to the browser's check, and count what crosses the wire in four forms of certificate.

## TL;DR

- A **Merkle Tree Certificate** is an X.509 certificate whose signature field holds a proof that it sits in the CA's issuance log: the CA ["certifies information by logging it"](https://www.ietf.org/archive/id/draft-ietf-plants-merkle-tree-certs-09.html#section-3-1).
- The CA signs checkpoints of its log, and a mirroring cosigner countersigns them. A browser that already holds the CA's landmark subtrees needs only a [736-byte inclusion proof, with no signatures](https://www.ietf.org/archive/id/draft-ietf-plants-merkle-tree-certs-09.html#section-6.5-6).
- The X.509 alternative is large. With the post-quantum scheme ML-DSA, a leaf signature and two signed certificate timestamps (SCTs, the CT logs' receipts) [add 7,260 bytes (ML-DSA-44) or 9,927 bytes (ML-DSA-65)](https://www.ietf.org/archive/id/draft-ietf-plants-merkle-tree-certs-09.html#section-1-2). Chrome's quantum-resistant root store [takes no post-quantum X.509 certificates](https://googlechrome.github.io/chromerootprogram/cqrp/policy/#introduction), and Cloudflare targets it for [early 2027](https://blog.cloudflare.com/pq-ca-with-mtcs/).
- The cost: servers keep a larger [standalone certificate as a fallback](https://blog.cloudflare.com/pq-ca-with-mtcs/), and a new certificate waits for the next landmark. The server's own key and handshake signature still cross the wire.

## An MTC is a certificate the CA logs instead of signing

An MTC is an ordinary X.509 certificate with a different kind of signature. The CA adds the certificate to an append-only log, and the log's signed state vouches for every entry in it. The specification is the IETF PLANTS working group's [Merkle Tree Certificates draft](https://datatracker.ietf.org/doc/draft-ietf-plants-merkle-tree-certs/), version 09 of 2 December 2026, by authors from Google, Apple, Cloudflare and Geomys.

The draft contrasts it with Certificate Transparency (CT), where a CA signs first and logs second. MTCs, it says, ["invert this process: the CA certifies information by logging it"](https://www.ietf.org/archive/id/draft-ietf-plants-merkle-tree-certs-09.html#section-3-1). The terms, from [its glossary](https://www.ietf.org/archive/id/draft-ietf-plants-merkle-tree-certs-09.html#section-2.1):

- **Issuance log**: an append-only Merkle tree of what one CA certified.
- **Checkpoint**: a snapshot of the whole log at one moment.
- **Cosigner**: a service that signs views of the log to assert it is operated correctly.
- **Inclusion proof**: a sequence of hashes that proves an entry is in a checkpoint or subtree.
- **Landmark**: a tree size the CA picks rarely, which fixes subtrees that browsers receive in advance.

The certificate keeps its X.509 shape, with what Cloudflare calls ["a 'funny' signature algorithm"](https://blog.cloudflare.com/pq-ca-with-mtcs/). The fields that change, as [Section 6.2](https://www.ietf.org/archive/id/draft-ietf-plants-merkle-tree-certs-09.html#section-6.2-5) defines them:

```text
signatureAlgorithm   id-alg-mtcProof
signatureValue       MTCProof: extensions, start, end, inclusion_proof, signatures
```

The `signatures` list holds the cosignatures in a standalone certificate. A landmark-relative one can [omit them](https://www.ietf.org/archive/id/draft-ietf-plants-merkle-tree-certs-09.html#section-6.4-1).

## One certificate, from the issuance log to the browser's check

```mermaid
%% title: One MTC from issuance to a TLS handshake, with the standalone fallback
sequenceDiagram
  participant CA as CA (issuance log)
  participant M as Mirror (cosigner, other organisation)
  participant U as Update service (browser vendor)
  participant S as Server (your origin)
  participant B as Browser (client)
  S->>CA: 1. Certificate request
  Note over CA: 2. Append entry, sign checkpoint
  CA->>M: 3. New checkpoint
  M->>CA: 4. Cosignature: log only grew
  CA->>S: 5. Standalone certificate (proof + cosignatures)
  Note over CA: 6. Next landmark, about hourly
  CA->>U: 7. Landmark subtrees
  U->>B: 8. Trusted subtrees, out of band
  CA->>S: 9. Landmark-relative certificate (proof only)
  B->>S: 10. ClientHello: trust_anchors lists CA and landmark
  alt browser holds that landmark
    S->>B: 11a. Landmark-relative certificate + CertificateVerify
  else landmarks stale or missing
    S->>B: 11b. Standalone certificate + CertificateVerify
  end
```

The draft's [size estimates](https://www.ietf.org/archive/id/draft-ietf-plants-merkle-tree-certs-09.html#section-6.5) put numbers on each step. They take a CA the size of Let's Encrypt, with about 682,000,000 active certificates. With 7-day certificates renewed 75% of the way through, it issues about 5,400,000 an hour.

At step 2 the CA appends the entry and signs a checkpoint. If it does so every 2 seconds, each subtree spans about 3,000 certificates. At steps 3 and 4 a mirroring cosigner checks the log only grew and countersigns. At step 5 the server gets a standalone certificate: [12 hashes, or 384 bytes](https://www.ietf.org/archive/id/draft-ietf-plants-merkle-tree-certs-09.html#section-6.5-5) of proof, plus the cosignatures.

At step 6 the CA allocates a landmark, [at most once per time interval](https://www.ietf.org/archive/id/draft-ietf-plants-merkle-tree-certs-09.html#section-6.4.2-2.4.1). An hourly landmark spans about 5,400,000 certificates, so the proof at step 9 is [23 hashes, or 736 bytes](https://www.ietf.org/archive/id/draft-ietf-plants-merkle-tree-certs-09.html#section-6.5-6), with no signatures. At steps 7 and 8 the browser receives the subtrees. With 7-day certificates and hourly landmarks, that state is [at most 338 subtrees, or 10,816 bytes](https://www.ietf.org/archive/id/draft-ietf-plants-merkle-tree-certs-09.html#section-6.4.2-3).

At step 10 the browser says which landmark it holds. At step 11 the server picks the form to send.

## Four forms of certificate, and what each puts on the wire

Against an X.509 chain, an MTC swaps the CA's and the logs' signatures for an inclusion proof. Overhead is counted as the draft counts it: everything beyond the server's own key and handshake signature.

| Form | Signatures carried | Who signs each | Client must already hold | Authentication overhead | When it is used |
|---|---|---|---|---|---|
| Classical X.509 chain, ECDSA, two SCTs | 3: leaf signature, two SCTs | The CA signs the leaf; each of two CT logs signs one SCT | Root store, a trusted intermediate, CT log keys | 192 bytes: 3 × [64 bytes per ECDSA-P256 signature](https://blog.cloudflare.com/bootstrap-mtc/) (our arithmetic) | Today's default |
| ML-DSA X.509 chain, two SCTs | 3: leaf signature, two SCTs | The same three signers | The same | [7,260 bytes (ML-DSA-44); 9,927 bytes (ML-DSA-65)](https://www.ietf.org/archive/id/draft-ietf-plants-merkle-tree-certs-09.html#section-1-2) | Not accepted by Chrome's [quantum-resistant root store](https://googlechrome.github.io/chromerootprogram/cqrp/policy/#introduction) |
| Standalone MTC | At least 2 cosignatures on a subtree | The CA's own cosigner and a [mirroring cosigner from another organisation](https://blog.cloudflare.com/pq-ca-with-mtcs/) | [CA ID, cosigner keys and a cosigner policy](https://www.ietf.org/archive/id/draft-ietf-plants-merkle-tree-certs-09.html#section-7.1) | [384 bytes of proof](https://www.ietf.org/archive/id/draft-ietf-plants-merkle-tree-certs-09.html#section-6.5-5) plus cosignatures: about 5,224 bytes with two ML-DSA-44 cosignatures (our arithmetic) | Issued at once; the fallback when the browser lacks the landmark |
| Landmark-relative MTC | None | Nobody at handshake time; cosigners checked the landmark earlier | The above, plus [trusted landmark subtrees](https://www.ietf.org/archive/id/draft-ietf-plants-merkle-tree-certs-09.html#section-7.4): 10,816 bytes at hourly landmarks | [736 bytes](https://www.ietf.org/archive/id/draft-ietf-plants-merkle-tree-certs-09.html#section-6.5-6), [under 1 kB](https://blog.cloudflare.com/pq-ca-with-mtcs/) | When the ClientHello signals that landmark |

The X.509 rows assume, as the draft does, a [directly-trusted intermediate](https://www.ietf.org/archive/id/draft-ietf-plants-merkle-tree-certs-09.html#section-1-2), so it adds no signature. The 5,224-byte figure assumes both cosignatures are ML-DSA-44; Chrome's policy requires that of [mirroring cosigner keys](https://googlechrome.github.io/chromerootprogram/cqrp/policy/#31-mirroring-cosigner-key-generation-and-use).

## Post-quantum signatures are why the X.509 chain stops scaling

An ML-DSA-44 signature is [2,420 bytes, against 64 bytes for ECDSA-P256](https://blog.cloudflare.com/bootstrap-mtc/). Three of them turn 192 bytes of overhead into 7,260. ML-DSA-65 uses [3,309 bytes per signature](https://www.ietf.org/archive/id/draft-ietf-plants-merkle-tree-certs-09.html#section-1-2), for 9,927.

The count of signatures grew first, and the size followed. Cloudflare's 2025 post walks the tally. The server's handshake signature and the CA's signature on the leaf make [2 signatures and 1 public key](https://blog.cloudflare.com/bootstrap-mtc/). A second CA key, signed by the first, brings it to [3 signatures and 2 public keys](https://blog.cloudflare.com/bootstrap-mtc/). CT then adds [two more signatures, one for each log](https://blog.cloudflare.com/bootstrap-mtc/). The total is five signatures and two public keys.

The logs pay too. Cloudflare estimates post-quantum signatures [would grow CT log storage by 40x](https://blog.cloudflare.com/pq-ca-with-mtcs/). An issuance log avoids most of that: entries carry hashes of public keys, and ["there are no per-entry signatures"](https://blog.cloudflare.com/pq-ca-with-mtcs/).

One cost stays in every row of the table. The leaf still [contains the server's public key](https://www.ietf.org/archive/id/draft-ietf-plants-merkle-tree-certs-09.html#section-6.2-4), and the server still sends [CertificateVerify](https://www.ietf.org/archive/id/draft-ietf-plants-merkle-tree-certs-09.html#section-2.1-2.2.1), its signature over the handshake. We infer that a server with an ML-DSA-44 key adds 3,732 bytes in every form: its [1,312-byte key and a 2,420-byte signature](https://www.ietf.org/archive/id/draft-ietf-plants-merkle-tree-certs-09.html#section-1-2).

## Mirroring cosigners do the job CT logs do today

A mirroring cosigner keeps its own [copy of the CA's issuance log](https://c2sp.org/tlog-mirror), checks that [each new view is consistent](https://www.ietf.org/archive/id/draft-ietf-plants-merkle-tree-certs-09.html#section-5.3.2-3) with the old one, and signs it. The draft says it ["performs a role comparable to CT logs"](https://www.ietf.org/archive/id/draft-ietf-plants-merkle-tree-certs-09.html#section-10.1.2-2), and puts its cost as [comparable, if not cheaper](https://www.ietf.org/archive/id/draft-ietf-plants-merkle-tree-certs-09.html#section-10.2-2).

Cloudflare's post gives two reasons for the role. The cosignature ["gives clients and monitors confidence that another trusted party has observed the same log state"](https://blog.cloudflare.com/pq-ca-with-mtcs/). The copy keeps certificates [available for monitoring](https://blog.cloudflare.com/pq-ca-with-mtcs/) even when the CA's log is down.

Unlike a CT log, an issuance log has [no public submission interface](https://www.ietf.org/archive/id/draft-ietf-plants-merkle-tree-certs-09.html#section-5.2-6): only the CA adds entries. A signed checkpoint certifies that the CA [issued every entry](https://www.ietf.org/archive/id/draft-ietf-plants-merkle-tree-certs-09.html#section-3-4.3.2.2.1) in the tree. We infer that a certificate kept out of the log cannot verify at all, because its proof is its signature.

Chrome sets the minimum. Its policy [requires at least two cosignatures](https://googlechrome.github.io/chromerootprogram/cqrp/policy/#245-criteria-for-chrome-usability) on a standalone certificate: one from the CA's own cosigner, and one from a Chrome-recognised mirroring cosigner the CA does not operate. Cloudflare [will implement its mirroring cosigner](https://blog.cloudflare.com/pq-ca-with-mtcs/) in [Azul](https://github.com/cloudflare/azul), using the C2SP [tlog-mirror](https://c2sp.org/tlog-mirror) protocol.

The cost is a new operator in the issuance path. A standalone certificate exists only after a cosigner has answered.

## Landmark-relative when the browser is current, standalone when it is not

A server sends the landmark-relative certificate only when the browser says it holds that landmark. Otherwise it sends the standalone one. The draft's overview puts it in one line: if the browser supports the landmark subtree, the server can present the small form; ["Otherwise, it presents a standalone certificate."](https://www.ietf.org/archive/id/draft-ietf-plants-merkle-tree-certs-09.html#section-3-9.4.1)

The signal travels in the ClientHello's `trust_anchors` extension, from the [TLS Trust Anchor IDs draft](https://datatracker.ietf.org/doc/draft-ietf-tls-trust-anchor-ids/). A browser current to landmark 42 of log 8 at an example CA would send [`32473.100.2.8.42`](https://www.ietf.org/archive/id/draft-ietf-plants-merkle-tree-certs-09.html#section-8.2.1-8). A server [SHOULD NOT send a landmark-relative certificate without such a signal](https://www.ietf.org/archive/id/draft-ietf-plants-merkle-tree-certs-09.html#section-8.2-1). When a browser's landmarks grow too stale, it [SHOULD advertise just the CA ID](https://www.ietf.org/archive/id/draft-ietf-plants-merkle-tree-certs-09.html#section-8.2.1-10), which selects the standalone form.

Cloudflare names who falls back: clients that are [newly installed, offline, or missing the landmark update](https://blog.cloudflare.com/pq-ca-with-mtcs/). In its experiment, a client that could not use a landmark-relative certificate [got the traditional chain](https://blog.cloudflare.com/pq-ca-with-mtcs/).

New certificates fall back too, for a while. The landmark-relative form [is not available until the next landmark](https://www.ietf.org/archive/id/draft-ietf-plants-merkle-tree-certs-09.html#section-10.4-1), and then not until browsers receive the new subtrees. The draft gives no number for that second wait.

## Servers should hold both forms and prefer the small one

A server operator provisions both certificates and lets each handshake choose. When both are usable, the draft says the server [SHOULD preferentially use the landmark-relative certificate](https://www.ietf.org/archive/id/draft-ietf-plants-merkle-tree-certs-09.html#section-8.2-5). Chrome's policy makes both forms the CA's duty: ["MTC CA Operators MUST provide both Standalone and Landmark-relative certificates."](https://googlechrome.github.io/chromerootprogram/cqrp/policy/#24-certificate-issuance-lifecycle-and-profiles)

The standalone form must keep working even when it is rarely sent. The draft lets a server [send it on some connections](https://www.ietf.org/archive/id/draft-ietf-plants-merkle-tree-certs-09.html#section-8.2-6) even when the small form would do. The draft likens this to GREASE: it lets the server ["verify that a potentially rarely exercised case still works"](https://www.ietf.org/archive/id/draft-ietf-plants-merkle-tree-certs-09.html#section-8.2-6). A fallback path that never runs is the one that breaks unnoticed.

Renewal changes rhythm too. The draft recommends renewing [around 75% of the way through](https://www.ietf.org/archive/id/draft-ietf-plants-merkle-tree-certs-09.html#section-10.4-2) the previous certificate's lifetime. With 7-day certificates, that is [every 126 hours](https://www.ietf.org/archive/id/draft-ietf-plants-merkle-tree-certs-09.html#section-6.5-4). We infer that renewing early leaves time for the next landmark to reach browsers before the old certificate expires.

The costs: two certificates to deploy per key, a renewal every few days, and full standalone overhead for every client that is behind. In exchange, a current browser receives 736 bytes of proof instead of thousands of bytes of signatures.

## Chrome's quantum-resistant root store takes only MTCs

For publicly trusted post-quantum TLS in Chrome, MTCs are the only route. Chrome's Quantum-resistant Root Program Policy, version 1.0.0 of 4 December 2026, says: ["Chrome will not add traditional X.509 certificates containing post-quantum cryptography to the Chrome Root Store."](https://googlechrome.github.io/chromerootprogram/cqrp/policy/#introduction)

Cloudflare is [targeting early 2027](https://blog.cloudflare.com/pq-ca-with-mtcs/) for inclusion in that store. Its post says it ["will need to apply to Chrome's Quantum Resistant root store"](https://blog.cloudflare.com/pq-ca-with-mtcs/) and pass its evaluation, so that date is a target, not a commitment.

The experiment behind that plan ran a [bootstrap CA](https://blog.cloudflare.com/pq-ca-with-mtcs/) for free-plan domains, with each MTC backed by a traditional certificate. At the median, landmark MTCs were ["9% faster"](https://blog.cloudflare.com/pq-ca-with-mtcs/) than a classical signature chain. Cloudflare adds the caveat itself: most of the gain came from [intermediate elision](https://blog.cloudflare.com/pq-ca-with-mtcs/), and the test used classical signatures. The post does not say which time it measured.

## What an MTC does not remove

An MTC is not post-quantum key exchange. [Hybrid key exchange](/apis-networking/hybrid-post-quantum-key-exchange/) protects the secrecy of recorded traffic; an MTC proves who the server is. Key exchange moved first because recorded traffic can be [decrypted later](https://www.rfc-editor.org/rfc/rfc9954.html#section-1.2), while RFC 9954 notes that ["session authentication cannot be retroactively broken."](https://www.rfc-editor.org/rfc/rfc9954.html#section-1.3)

It is not signature-free TLS either. The server's own key and its CertificateVerify signature remain, as the post-quantum count showed. MTCs remove the CA's and the logs' signatures, not the server's.

And an issuance log is not a CT log with a new name. In CT, each log entry [carries a signature from the CA](https://www.ietf.org/archive/id/draft-ietf-plants-merkle-tree-certs-09.html#section-1-3), and each SCT [carries a log's signature](https://www.ietf.org/archive/id/draft-ietf-plants-merkle-tree-certs-09.html#section-1-1). An issuance log [contains only entries the CA chose to add](https://www.ietf.org/archive/id/draft-ietf-plants-merkle-tree-certs-09.html#section-5.2-6), and its checkpoint signature covers them all at once. The draft claims [comparable security properties](https://www.ietf.org/archive/id/draft-ietf-plants-merkle-tree-certs-09.html#section-12.2-1) to CT, not identical machinery.

## What MTCs make possible

You can now read a post-quantum handshake as a byte budget. Count three lines. The server's key and CertificateVerify stay. The CA's and the logs' signatures become a proof. And the proof grows with the log's size, not with the signature scheme. At 4,294,967,296 certificates in a subtree, it is still only [32 hashes, or 1,024 bytes](https://www.ietf.org/archive/id/draft-ietf-plants-merkle-tree-certs-09.html#section-6.5-7).

You can also measure your own exposure to the fallback. The share of clients that receive standalone certificates tells you how far behind their landmarks run, and how many bytes that costs.

To go deeper, the draft ships [test vectors](https://www.ietf.org/archive/id/draft-ietf-plants-merkle-tree-certs-09.html#appendix-C) for its trees and proofs. Cloudflare's [Azul](https://github.com/cloudflare/azul) is its log and cosigner code.

What could go right is a web where moving to post-quantum signatures makes a current browser's certificate smaller, not 40 times larger. The signatures still happen, at the CA and the cosigners. A current browser checks them [in the background](https://www.ietf.org/archive/id/draft-ietf-plants-merkle-tree-certs-09.html#section-3-9.3.1), once per landmark, instead of in every handshake.

## Sources

- Cloudflare, ["Building a post-quantum certificate authority with Merkle Tree Certificates"](https://blog.cloudflare.com/pq-ca-with-mtcs/), Cloudflare Blog, 29 September 2026.
- D. Benjamin, D. O'Brien, B. E. Westerbaan, L. Valenta, F. Valsorda, ["Merkle Tree Certificates"](https://www.ietf.org/archive/id/draft-ietf-plants-merkle-tree-certs-09.html), draft-ietf-plants-merkle-tree-certs-09, IETF PLANTS working group, 2 December 2026 ([Datatracker](https://datatracker.ietf.org/doc/draft-ietf-plants-merkle-tree-certs/)).
- Luke Valenta, Vânia Gonçalves, Bas Westerbaan, ["Keeping the Internet fast and secure: introducing Merkle Tree Certificates"](https://blog.cloudflare.com/bootstrap-mtc/), Cloudflare Blog, 28 October 2025.
- Google Chrome, ["Chrome Quantum-resistant Root Program Policy, Version 1.0.0"](https://googlechrome.github.io/chromerootprogram/cqrp/policy/), 4 December 2026.
- IETF TLS working group, [draft-ietf-tls-trust-anchor-ids-08](https://datatracker.ietf.org/doc/draft-ietf-tls-trust-anchor-ids/), 2 December 2026.
- D. Stebila, S. Fluhrer, S. Gueron, ["Hybrid Key Exchange in TLS 1.3"](https://www.rfc-editor.org/rfc/rfc9954.html), RFC 9954, July 2026.
- C2SP, [tlog-mirror](https://c2sp.org/tlog-mirror) specification.
- Cloudflare, [Azul](https://github.com/cloudflare/azul) repository.

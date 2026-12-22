---
# Skeleton from Lead ysn7elj6 (Go blog), picked 2026-12-22.
# Written to docs/editorial/concept-writing-guide.md. published and reviewed are the pick time in India (make daily may move them to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "P-256 CA distrust: where 256-bit curves sit in one TLS handshake"
description: "Chrome blocks chains with a P-256 CA key from 15 March 2027; here is each 256-bit curve in a handshake, with its deadline and replacement."
kind: concept
vertical: apis-networking
tags: ["p-256", "tls", "certificates", "post-quantum", "go"]
published: "2026-12-22T09:28:25+05:30"
verified: 2026-12-22
reviewed: "2026-12-22T10:04:01+05:30"
author: callum-rook
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: concept-name.png
# hero_alt: "What the image shows"
related: [hybrid-post-quantum-key-exchange, merkle-tree-certificates, post-quantum-ssh-keys]
---

From 00:00:00 UTC on 15 March 2027, Chrome plans to block a TLS certificate whose chain holds [any CA key on the P-256 curve](https://groups.google.com/a/ccadb.org/g/public/c/E4M_IG6VT_o). The visitor sees a [full-page interstitial](https://blog.google/security/keeping-https-connections-safe-in-chrome/) instead of the page. On 2 December 2026 that rule covered about 330 subordinate CAs and 3 roots, behind about 25% of the unexpired certificates Chrome trusts.

The same handshake carries 256-bit curves in two more places: the key share and the server's own key. Neither is blocked, but Go has started to [demote them by default](https://go.dev/blog/go-256ecc-pqc#changes-to-default-behavior), next to the [hybrid key exchange](/apis-networking/hybrid-post-quantum-key-exchange/) we covered earlier. This piece follows one handshake, marks each place a 256-bit curve sits, and gives each its deadline, its replacement and the setting that changes it.

## TL;DR

- Retiring 256-bit curves means moving P-256, X25519 and Ed25519 out of three jobs: the key share, the CA signature and the endpoint's own key. Only the CA job has a [hard date](https://groups.google.com/a/ccadb.org/g/public/c/E4M_IG6VT_o).
- Chrome 164 and later are expected to block chains to a Chrome Root Store root with a P-256 key in any CA certificate, root or intermediate, however old. A [P-256 leaf key keeps working](https://groups.google.com/a/ccadb.org/g/public/c/E4M_IG6VT_o).
- Go 1.26.12, 1.27.5 and 1.28 [send only X25519MLKEM768 and P-384 key shares](https://go.dev/blog/go-256ecc-pqc#changes-to-default-behavior). A client then spends 26–33% more CPU per handshake with a post-quantum server, and 110–147% more with another TLS 1.3 server.
- No Source here says P-256 is broken. Check every CA certificate in your chain before 15 March 2027; the key-share and key settings in Go are [opt-in today](https://go.dev/blog/go-256ecc-pqc#opt-in-changes).

## Retiring 256-bit curves means three jobs, not one

A 256-bit curve does one of three jobs in a TLS connection. It agrees the session key, it signs a CA certificate, or it is the server's own key. The [Go team splits its plan the same way](https://go.dev/blog/go-256ecc-pqc), into confidentiality and authentication, for TLS and for SSH.

Three curves are in scope. P-256 (also called secp256r1 or prime256v1) does all three jobs. X25519 does key agreement only. Ed25519 signs. Go's new setting `tlsauth=no256ecc` [rejects P-256 and Ed25519 keys](https://go.dev/blog/go-256ecc-pqc#authentication-in-tls), and RSA, P-384, P-521 and ML-DSA keep working.

What does not count: RSA and the larger curves. Chrome's Root Program says ["no other key types or sizes are impacted at this time."](https://groups.google.com/a/ccadb.org/g/public/c/E4M_IG6VT_o) P-384 is not post-quantum either. It is a classical curve with a larger margin, which is why both Chrome and Go offer it as the interim answer.

## One handshake, three places a 256-bit curve sits

The diagram follows one TLS 1.3 connection from a Go 1.27.5 client to a server whose chain still has a P-256 intermediate.

```mermaid
%% title: One TLS 1.3 handshake, marking each place a 256-bit curve sits
sequenceDiagram
  participant C as Client (Go 1.27.5 or Chrome)
  participant S as Server (origin)
  participant R as Root store (client side)
  C->>S: 1. ClientHello, key shares X25519MLKEM768 and P-384
  Note over C,S: Job 1: key exchange. No standalone X25519 or P-256 share
  S->>C: 2. ServerHello, one chosen share
  S->>C: 3. Certificate: leaf key, then intermediate CA certificate
  Note over S,C: Job 3: leaf key may be P-256. Job 2: CA key may be P-256
  S->>C: 4. CertificateVerify, signed by the leaf key
  C->>R: 5. Build the chain to a trusted root
  alt Any CA key in the chain is P-256 (Chrome 164+, from 15 March 2027)
    R-->>C: 6a. Blocked: full-page interstitial
  else Every CA key is P-384, P-521 or RSA
    R-->>C: 6b. Chain accepted
    C->>S: 7. Finished
  end
```

At step 1 the client puts its key shares in the [`key_share` extension](https://www.rfc-editor.org/rfc/rfc8446#section-4.2.8). At step 3 the server sends its [certificate list](https://www.rfc-editor.org/rfc/rfc8446#section-4.4.2), leaf first. At step 4 it proves it holds the leaf's private key with a [`CertificateVerify` signature](https://www.rfc-editor.org/rfc/rfc8446#section-4.4.3).

Chrome's rule acts at step 5 and reads only the CA certificates. Go's new defaults act at step 1. Its opt-in `tlsauth` setting acts at steps 4 and 5. Each job has its own owner and its own clock.

## The CA chain: Chrome blocks P-256 CA keys from 15 March 2027

Chrome's rule is the only one with a date. From [00:00:00 UTC on 15 March 2027](https://groups.google.com/a/ccadb.org/g/public/c/E4M_IG6VT_o), Chrome plans to block a server certificate that chains to a Chrome Root Store root when any CA certificate in the chain has a P-256 key. That covers roots and subordinate CAs, cross-certificates included.

The date does not depend on issuance. The Root Program says ["the change applies to all certificates, regardless of when they were issued or when they expire."](https://groups.google.com/a/ccadb.org/g/public/c/E4M_IG6VT_o) A 90-day certificate issued from a P-256 CA on or after 15 December 2026 is still valid on 15 March and stops working before it expires.

Two limits narrow it. A Chrome update of 11 December says ["Chrome will not block P-256 root or intermediate CAs in locally trusted private PKIs."](https://blog.google/security/keeping-https-connections-safe-in-chrome/) And the leaf key is out of scope: ["Subscriber keys are not affected at this time."](https://groups.google.com/a/ccadb.org/g/public/c/E4M_IG6VT_o)

Chrome is not alone. The Go post says [Chrome, Apple, Mozilla and Microsoft plan to stop trusting P-256 CAs](https://go.dev/blog/go-256ecc-pqc#authentication-in-tls) by the same date. Go plans a similar change for publicly trusted chains. The [Root Program told CAs](https://groups.google.com/a/ccadb.org/g/public/c/E4M_IG6VT_o) to issue from P-384 or RSA CAs of at least 3,072 bits, and to make those chains the default for ACME.

## Checking a chain: read every CA certificate, not the leaf

The check is per certificate, and the leaf is the one that does not matter. Chrome asks operators to look at whether ["any certificate in their chain has an ECDSA P-256 CA key"](https://blog.google/security/keeping-https-connections-safe-in-chrome/). A P-256 leaf under P-384 CAs passes. A P-384 leaf under one P-256 intermediate fails.

Ask the server for the chain it sends, with [`s_client -showcerts`](https://docs.openssl.org/3.0/man1/openssl-s_client/), then print each CA certificate's key with [`x509 -text`](https://docs.openssl.org/3.0/man1/openssl-x509/):

```sh
openssl s_client -connect example.com:443 -servername example.com -showcerts </dev/null \
  | awk '/BEGIN CERT/{n++; f="cert" n ".pem"} f{print > f} /END CERT/{f=""}'
for f in cert*.pem; do
  openssl x509 -in "$f" -noout -subject -text | grep -E 'subject=|ASN1 OID|NIST CURVE|Public-Key'
done
```

The first file, `cert1.pem`, is the leaf. Any later file that shows `prime256v1` or `NIST CURVE: P-256` is a P-256 CA key, and that chain needs a replacement before 15 March. We infer one trap from the rule's wording: Chrome builds its own path to a root, so a cross-certificate the server does not send can still matter. Ask your CA which chains it issues under, not only what your server sends today.

## Key exchange: Go now leads with X25519MLKEM768 and P-384

The key share changes without a deadline, by default, in Go. From Go 1.26.12, 1.27.5 and 1.28, a TLS 1.3 client [sends only X25519MLKEM768 and P-384 key shares](https://go.dev/blog/go-256ecc-pqc#changes-to-default-behavior). Clients and TLS 1.3 servers prefer P-384 and P-521 over X25519 and P-256. `GODEBUG=tlsdemote256ecc=0` restores the old order.

The hybrid share is the post-quantum one, and [we explain how it works](/apis-networking/hybrid-post-quantum-key-exchange/) elsewhere. P-384 is the classical fallback for servers without ML-KEM. TLS 1.3 servers in Go do not force an extra round trip to upgrade a client's X25519 or P-256 share. TLS 1.2 servers still honour the client's order.

The cost is CPU on the client. Go reports it per handshake, against three kinds of peer:

| Peer | Extra client CPU per handshake |
|---|---|
| Server with post-quantum key exchange | 26–33% |
| Other TLS 1.3 server | 110–147% |
| TLS 1.2 server | 129–175% |

Go tracks the work to bring this down in [issue 83950](https://go.dev/issue/83950). To keep the defaults working, Go asks you to leave [`tls.Config.CurvePreferences`](https://pkg.go.dev/crypto/tls#Config.CurvePreferences) unset and keep `go.mod` at `go 1.24` or later.

We infer one round-trip risk from [RFC 8446's retry rule](https://www.rfc-editor.org/rfc/rfc8446#section-4.1.4). A server that supports neither offered share answers with a `HelloRetryRequest`, which costs one extra round trip: 100 ms at a 100 ms RTT, our number.

## Turning 256-bit curves off now: tlskex and tlsauth

Go ships two opt-in switches, and they are the fastest way to find what still depends on a 256-bit curve. Both are [GODEBUG settings](https://go.dev/doc/godebug), so a binary can try them without a code change.

- `tlskex=no256ecc` disables standalone X25519 and P-256 key exchange; the hybrid stays. Go says ["we expect tlskex=no256ecc to be practical in many settings and recommend rolling it out now if possible."](https://go.dev/blog/go-256ecc-pqc#opt-in-changes)
- `tlskex=pq` requires post-quantum key exchange, and with it TLS 1.3.
- `tlsauth=no256ecc` [rejects P-256 and Ed25519 keys](https://go.dev/blog/go-256ecc-pqc#authentication-in-tls); RSA, P-384, P-521 and ML-DSA keys keep working.
- `tlsauth=pq` accepts only ML-DSA keys, for the whole chain. It is not supported in Go 1.26.

For a private root, Go suggests ML-DSA certificates (Go 1.27 and later), or P-384, P-521 or RSA. One caveat: a Go 1.27.4 change that works around broken middleboxes causes interop problems with some servers offering ML-DSA chains, tracked in [issue 84037](https://go.dev/issue/84037).

Combining `tlskex=no256ecc` with `tlsdemote256ecc=0` is also Go's way to [avoid the CPU cost](https://go.dev/blog/go-256ecc-pqc#changes-to-default-behavior) above, because P-384 is no longer preferred.

## SSH and module signatures move on their own schedule

SSH has no deadline, and its defaults already lead with post-quantum key exchange. In `golang.org/x/crypto/ssh`, v0.38.0 [prefers `mlkem768x25519-sha256`](https://go.dev/blog/go-256ecc-pqc#confidentiality-in-ssh), which works with OpenSSH 9.9 or later. From v0.62.0 it prefers post-quantum, P-384, P-521 and 3,072-bit Diffie-Hellman over `curve25519-sha256` and `ecdh-sha2-nistp256`.

To require post-quantum key exchange, set `KeyExchanges` to `ssh.KeyExchangeMLKEM768X25519` alone; connections then fail instead of falling back. Keys follow. From v0.60.0 with Go 1.27, [`ssh-mldsa44-ed25519` keys](https://go.dev/blog/go-256ecc-pqc#authentication-in-ssh) work for hosts and users, and OpenSSH supports them from 10.6. Our [post-quantum SSH keys](/apis-networking/post-quantum-ssh-keys/) piece covers what they cost on the wire.

Go's own downloads moved first. The [checksum database](https://go.dev/blog/go-256ecc-pqc#the-go-checksum-database) now signs with both Ed25519 and ML-DSA-44, and `cmd/go` checks both from Go 1.26.12, 1.27.5 and 1.28. For FIPS 140-3, Go points to `GOFIPS140=v1.26.0`, the first [validated module](https://go.dev/blog/go-256ecc-pqc#fips-140-3-compliance) with ML-DSA.

## Every 256-bit curve, its deadline and its replacement

One row per place a 256-bit curve sits. Deadlines are the Sources'; an empty one means none is set.

| Where it sits | Today | Deadline | Replace with | Go setting |
|---|---|---|---|---|
| TLS CA certificate, root or intermediate | P-256 CA key | Chrome 164+, 15 March 2027, 00:00 UTC (Root Store chains) | P-384 or RSA ≥ 3,072-bit CA | `tlsauth=no256ecc` for private roots |
| TLS leaf key | P-256 or Ed25519 | none set | P-384, P-521, RSA, or ML-DSA on a private root | `tlsauth=no256ecc` |
| TLS key exchange | X25519 or P-256 share | default changed in Go 1.26.12, 1.27.5, 1.28 | X25519MLKEM768, then P-384 | `tlskex=no256ecc` or `tlskex=pq` |
| SSH key exchange | `curve25519-sha256`, `ecdh-sha2-nistp256` | none set | `mlkem768x25519-sha256` | `KeyExchanges` |
| SSH host and user keys | Ed25519, P-256 | none set | `ssh-mldsa44-ed25519` (OpenSSH 10.6+) | `HostKeyAlgorithms` |
| Go checksum database | Ed25519 signature | done from Go 1.26.12, 1.27.5, 1.28 | Ed25519 plus ML-DSA-44 | upgrade the toolchain |

Only the first row breaks pages on a known day. The rest are settings you can try today and roll back with one environment variable.

## What retiring 256-bit curves is not

It is not a confirmed break. The Go post cites an NSA advisory ["urging an immediate transition to post-quantum cryptography"](https://go.dev/blog/go-256ecc-pqc), issued after recent discoveries that frontier AI companies disclosed. It does not describe those discoveries, and it never calls P-256, X25519 or Ed25519 broken. Chrome gives its own reason as ["Chrome's commitment to keep users safe by default."](https://blog.google/security/keeping-https-connections-safe-in-chrome/)

It is also not the post-quantum migration itself. P-384 and RSA are classical, so a P-384 chain still needs a later move to ML-DSA or [Merkle Tree Certificates](/apis-networking/merkle-tree-certificates/). We infer that the 256-bit step buys margin on one class of key now, while post-quantum authentication catches up. Go puts it plainly: ["Post-quantum TLS authentication is not as available as post-quantum TLS confidentiality."](https://go.dev/blog/go-256ecc-pqc#authentication-in-tls)

And the date may move. The Root Program warns that ["further action may be needed"](https://groups.google.com/a/ccadb.org/g/public/c/E4M_IG6VT_o), possibly an earlier date or more algorithms, with less notice than usual.

## What understanding the retirement makes possible

You can now answer the one question with a date on it in a few minutes. Run the chain check against every public hostname, and ask any CA that shows a P-256 key for its P-384 or RSA chain well before 15 March 2027.

After that, the rest is measurable. Turn on `tlskex=no256ecc` in one Go service, watch handshake CPU and failed connections, and you learn which peers still speak only X25519 or P-256. Keep SSH and private roots on the table above as their own, slower track.

The direction is clear: Chrome expects Merkle Tree Certificates to be available ["very early next year"](https://blog.google/security/keeping-https-connections-safe-in-chrome/). A chain you fix this quarter is a chain that is ready for that step.

## Sources

- [Go, 256-bit ECC, and Post-Quantum Cryptography](https://go.dev/blog/go-256ecc-pqc), Go blog, Filippo Valsorda and Neal Patel, 17 December 2026
- [Keeping HTTPS Connections Safe in Chrome](https://blog.google/security/keeping-https-connections-safe-in-chrome/), Chrome Security Team, 3 December 2026, updated 11 December 2026
- [Chrome will soon block certificate chains that include P-256 CA keys](https://groups.google.com/a/ccadb.org/g/public/c/E4M_IG6VT_o), Chrome Root Program, CCADB Public, 4 December 2026
- [RFC 8446: The Transport Layer Security (TLS) Protocol Version 1.3](https://www.rfc-editor.org/rfc/rfc8446), IETF
- [Go, Backwards Compatibility, and GODEBUG](https://go.dev/doc/godebug), Go documentation
- [crypto/tls: Config.CurvePreferences](https://pkg.go.dev/crypto/tls#Config.CurvePreferences), Go documentation
- [Go issue 83950](https://go.dev/issue/83950) and [Go issue 84037](https://go.dev/issue/84037)
- [openssl-s_client](https://docs.openssl.org/3.0/man1/openssl-s_client/) and [openssl-x509](https://docs.openssl.org/3.0/man1/openssl-x509/), OpenSSL 3.0 documentation

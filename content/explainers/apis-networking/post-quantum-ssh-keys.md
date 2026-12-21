---
title: "Post-quantum SSH keys: what ML-DSA adds to ML-KEM key exchange"
description: "Hybrid ML-KEM key exchange protects an SSH session; ssh-mldsa44-ed25519 keys protect who you are, at 2,484 bytes a signature instead of 64."
kind: concept
vertical: apis-networking
tags: ["post-quantum", "ssh", "ml-dsa", "ml-kem", "gitlab"]
published: "2026-12-21T09:29:58+05:30"
verified: 2026-12-21
reviewed: "2026-12-21T09:44:45+05:30"
author: callum-rook
related: [cloudflare-post-quantum-origin-tls, merkle-tree-certificates]
---

On 18 December 2026, GitLab said that a `git push` over SSH to GitLab.com can now be [post-quantum in every part of the connection](https://about.gitlab.com/blog/gitlabcom-now-supports-post-quantum-ssh/), given OpenSSH 10.6 or later. Three algorithms make that true. Most laptops [already run one of them](https://www.openssh.org/txt/release-10.0) without anyone asking.

The one already running protects the session. The two new ones protect identity: the server's host key and your user key. We did the same split for TLS in [how Cloudflare upgrades each origin hop](/apis-networking/cloudflare-post-quantum-origin-tls/). This piece follows one push to GitLab.com hop by hop, shows which half each algorithm guards, and counts what the new keys cost on the wire.

## TL;DR

- Post-quantum SSH is two upgrades. Hybrid key exchange (`mlkem768x25519-sha256`) protects the session keys. Hybrid signatures (`ssh-mldsa44-ed25519`) protect the [host key and your user key](https://about.gitlab.com/blog/gitlabcom-now-supports-post-quantum-ssh/).
- Key exchange is [the default since OpenSSH 10.0](https://www.openssh.org/txt/release-10.0) (April 2025). The signature scheme became [non-experimental in OpenSSH 10.6](https://www.openssh.org/releasenotes.html) (October 2026) and still needs a new key and two config lines.
- [GitLab 19.7](https://docs.gitlab.com/releases/19/gitlab-19-7-released/#post-quantum-ssh-keys), released 17 December 2026, accepts `ssh-mldsa44-ed25519` user keys on GitLab.com, Self-Managed and Dedicated. GitLab.com also serves a host key of that type.
- The cost is bytes. A hybrid public key is [1,344 bytes against Ed25519's 32](https://datatracker.ietf.org/doc/draft-ietf-sshm-composite-sigs/), and a signature 2,484 against 64. The key type is [not available in FIPS mode](https://docs.gitlab.com/user/ssh/#supported-ssh-key-types).

## Post-quantum SSH means two upgrades, not one

An SSH connection does two jobs with public-key cryptography. Key exchange agrees the secret that encrypts the session. Signatures prove who is at each end: the host key proves the server, and your user key proves you. GitLab names all three parts and the algorithm for each: [`mlkem768x25519-sha256`, then `ssh-mldsa44-ed25519` twice](https://about.gitlab.com/blog/gitlabcom-now-supports-post-quantum-ssh/).

Both algorithms are **hybrids**: a post-quantum algorithm paired with a classical one. ML-KEM-768 pairs with X25519 for key exchange. ML-DSA-44 pairs with Ed25519 for signatures.

The IETF draft that defines the signature gives the reason. A composite scheme should stay "at least as secure as the chosen classical algorithm alone", in case [a flaw turns up in the post-quantum half](https://datatracker.ietf.org/doc/draft-ietf-sshm-composite-sigs/). That is draft-ietf-sshm-composite-sigs-01, by Damien Miller of OpenSSH, dated 17 November 2026. It is a working-group draft, not yet an RFC.

## One push to GitLab.com, hop by hop

The handshake keeps its usual shape. What changes is the algorithm in three messages and the bytes they carry. The diagram is ours, drawn from GitLab's walkthrough and the SSH specifications.

```mermaid
%% title: One SSH push to GitLab.com with every part post-quantum
sequenceDiagram
  participant C as Client (OpenSSH 10.6)
  participant G as GitLab.com (SSH server)
  C->>G: 1. KEXINIT, mlkem768x25519-sha256 listed first
  G->>C: 2. KEXINIT, server lists
  C->>G: 3. Key exchange init, ML-KEM-768 key plus X25519 share
  G->>C: 4. Key exchange reply, host key ssh-mldsa44-ed25519 and its signature
  Note over C: Check host key fingerprint against known_hosts
  C->>G: 5. NEWKEYS, session keys in use
  C->>G: 6. Userauth publickey, key only
  G->>C: 7. PK_OK, key is acceptable
  C->>G: 8. Userauth publickey, key plus 2,484-byte signature
  G->>C: 9. Success, Welcome to GitLab
```

At steps 1 to 3, the client offers and sends its hybrid key share. At step 4 the server answers and signs the exchange with its host key. The client checks that key against `known_hosts` before trusting anything. GitLab publishes the fingerprint as [`SHA256:GPQejtZppT30ZIAkUg/zDhPJ8CDF7Zrn7bBE0EJO+co`](https://docs.gitlab.com/user/gitlab_com/#ssh-host-keys-fingerprints).

Steps 6 to 8 are user authentication. The client first offers the key without a signature, and the server says whether it would accept it ([RFC 4252, section 7](https://www.rfc-editor.org/rfc/rfc4252#section-7)). Only then does the client sign. That offer is the `Offering` line GitLab's verification command greps for.

## Key exchange is already post-quantum on most clients

The session half is mostly done. OpenSSH 9.0 made a hybrid key exchange, `sntrup761x25519-sha512`, [the default in April 2022](https://www.openssh.org/txt/release-9.0). OpenSSH 10.0 switched the default to [`mlkem768x25519-sha256` in April 2025](https://www.openssh.org/txt/release-10.0). That is why GitLab says your key exchange is ["probably post-quantum already"](https://about.gitlab.com/blog/gitlabcom-now-supports-post-quantum-ssh/).

The reason to move this half first is "store now, decrypt later". An attacker records encrypted sessions today and decrypts them once a quantum computer exists. OpenSSH 10.1 [added a warning](https://www.openssh.org/txt/release-10.1) for any connection that negotiates a classical key agreement, for that reason. The client option is `WarnWeakCrypto`, on by default. OpenSSH 10.6 added [the same option to `sshd_config`](https://www.openssh.org/releasenotes.html), where it logs clients that use a classical scheme.

GitHub took the same path. It enabled `sntrup761x25519-sha512` on [17 September 2025](https://blog.github.com/engineering/platform-security/post-quantum-security-for-ssh-access-on-github/) and added [`mlkem768x25519-sha256` on 14 October 2026](https://blog.github.com/changelog/2026-09-22-security-improvements-for-ssh/). Both exclude its US data-residency region.

## Why your SSH key needs its own upgrade

A post-quantum key exchange does nothing for identity. Your user key and the server's host key are still Ed25519, ECDSA or RSA. GitLab points at the gap: anyone can download your public keys from [`https://gitlab.com/<username>.keys`](https://about.gitlab.com/blog/gitlabcom-now-supports-post-quantum-ssh/). A future quantum computer could derive the private key from that public key.

This attack is different in time. Recorded sessions do not help it. We infer that the risk starts the day such a computer exists, and lasts as long as the classical key stays trusted. Whoever derives your private key can push as you. Whoever derives a host key can impersonate the server to clients that trust it.

That is why signatures can move second without being optional. The work is to have new keys accepted everywhere before the attack is possible. We infer the deadline comes from key lifetimes: a key trusted today can sit in `authorized_keys`, CI secrets or an SSH certificate authority for years.

## What a hybrid ML-DSA key costs on the wire

The new keys add no message to the handshake. They make two of its messages much larger. The draft gives every size: an `ssh-mldsa44-ed25519` public key is [1,312 bytes of ML-DSA key and 32 of Ed25519](https://datatracker.ietf.org/doc/draft-ietf-sshm-composite-sigs/). A signature is 2,420 bytes of ML-DSA and 64 of Ed25519.

| What crosses the wire | Ed25519 | ssh-mldsa44-ed25519 | Message in the diagram |
|---|---|---|---|
| Host public key | 32 bytes | 1,344 bytes | 4 |
| Host signature over the exchange | 64 bytes | 2,484 bytes | 4 |
| User public key, offered | 32 bytes | 1,344 bytes | 6 |
| User public key, sent again with the signature | 32 bytes | 1,344 bytes | 8 |
| User signature | 64 bytes | 2,484 bytes | 8 |
| **Total key and signature bytes** | **224 bytes** | **9,000 bytes** | |

The totals are our arithmetic from the draft's sizes. They leave out SSH framing, algorithm names and the key exchange itself. The round trips stay the same: we infer that from the unchanged message sequence, since no Source measured a handshake.

The private side stays small. The draft stores [two 32-byte seeds](https://datatracker.ietf.org/doc/draft-ietf-sshm-composite-sigs/), one per algorithm. The text form of the public key grows to about 1,800 characters, which GitLab calls [normal](https://about.gitlab.com/blog/gitlabcom-now-supports-post-quantum-ssh/).

## Both signatures must verify

A composite signature passes only when both halves pass. The draft says both the ML-DSA and the elliptic-curve checks ["MUST return success"](https://datatracker.ietf.org/doc/draft-ietf-sshm-composite-sigs/). So a forger has to break ML-DSA-44 and Ed25519 together.

The signature covers the same input in both halves. The draft hashes the message with SHA-512 and adds a fixed prefix and label first. It also forbids reusing key material: an implementation [must not share a component key](https://datatracker.ietf.org/doc/draft-ietf-sshm-composite-sigs/) between a composite and a plain key. Your old Ed25519 key cannot become half of the new one.

The specification also defines a larger pair, `ssh-mldsa87-p384`, with ML-DSA-87 and ECDSA P-384. OpenSSH's implementation note in the draft lists only `ssh-mldsa44-ed25519`.

## Who accepts post-quantum SSH keys today

GitLab's pages accept post-quantum keys for both identities. GitHub's pages name post-quantum key exchange only.

| Where | Session (key exchange) | Server identity (host key) | Your identity (user key) |
|---|---|---|---|
| OpenSSH client | `mlkem768x25519-sha256` by default since [10.0](https://www.openssh.org/txt/release-10.0) | `ssh-mldsa44-ed25519` since [10.6](https://www.openssh.org/releasenotes.html), chosen only when configured | Same: `ssh-keygen -t mldsa44-ed25519` from 10.6 |
| GitLab.com | `mlkem768x25519-sha256`, picked by OpenSSH 10.0 and later | `ssh-mldsa44-ed25519`, [fingerprint published](https://docs.gitlab.com/user/gitlab_com/#ssh-host-keys-fingerprints) | Accepted since [GitLab 19.7](https://docs.gitlab.com/releases/19/gitlab-19-7-released/#post-quantum-ssh-keys) (17 Dec 2026) |
| GitLab Self-Managed and Dedicated | Not stated by the Source | Needs gitlab-sshd 19.7 or OpenSSH 10.6 [on the server](https://docs.gitlab.com/user/ssh/#supported-ssh-key-types) | Accepted by default in 19.7, and admins [can forbid it](https://docs.gitlab.com/security/ssh_keys_restrictions/) |
| GitHub.com | `sntrup761x25519-sha512` since 17 Sep 2025, `mlkem768x25519-sha256` since [14 Oct 2026](https://blog.github.com/changelog/2026-09-22-security-improvements-for-ssh/), not in the US data-residency region | No post-quantum host key named | No post-quantum key type named. It [recommends Ed25519](https://blog.github.com/changelog/2026-09-22-security-improvements-for-ssh/) for new keys |

FIPS splits both hosts. GitLab's key type is [not available in FIPS mode](https://docs.gitlab.com/user/ssh/#supported-ssh-key-types). GitHub kept `sntrup761x25519-sha512` out of its US region because it ["isn't approved by FIPS"](https://blog.github.com/engineering/platform-security/post-quantum-security-for-ssh-access-on-github/).

## Turning it on: a new key and two config lines

The client needs OpenSSH 10.6 or later. GitLab notes that macOS ships [an older OpenSSH](https://about.gitlab.com/blog/gitlabcom-now-supports-post-quantum-ssh/), and that some Linux distributions do not ship 10.6 yet. Keys made by the experimental builds (OpenSSH [10.4 and 10.5](https://www.openssh.org/releasenotes.html)) carry the old `@openssh.com` name. GitLab rejects them, and OpenSSH says to regenerate them.

Generate the key with `ssh-keygen -t mldsa44-ed25519`. Add the `.pub` file to GitLab next to your current key, and keep the old one until a test passes. Then check the host key fingerprint against GitLab's documentation before adding it to `known_hosts`.

The new algorithms are not chosen by default. A `Host gitlab.com` block moves them to the front of each list:

```text
Host gitlab.com
  IdentityFile ~/.ssh/id_mldsa44_ed25519
  HostKeyAlgorithms ^ssh-mldsa44-ed25519
  KexAlgorithms ^mlkem768x25519-sha256
```

The `^` puts an algorithm first and keeps the others as fallbacks. GitLab says the block must sit [above any `Host *` block](https://about.gitlab.com/blog/gitlabcom-now-supports-post-quantum-ssh/), because SSH uses the first value it finds. `ssh -v -T git@gitlab.com` then shows the key exchange, the host key algorithm and the key offered.

## What post-quantum SSH keys are not

They are not protection for traffic recorded today. Only the key exchange gives that, and it is the half most clients already have. A post-quantum user key on a classical key exchange still leaves the session open to "store now, decrypt later".

They are also not the TLS certificate problem. In TLS, a chain of post-quantum signatures makes every handshake heavier, which is what [Merkle Tree Certificates](/apis-networking/merkle-tree-certificates/) try to shrink. SSH has no chain by default, so one push pays for two signatures. We infer that SSH certificates would add a CA signature, and OpenSSH 10.6p2 [allows this scheme as a CA signature algorithm](https://www.openssh.org/releasenotes.html).

## What understanding post-quantum SSH makes possible

You can now check each half on its own. Run `ssh -v` against a host and read two lines: `kex: algorithm` for the session and `host key algorithm` for the server. On your own servers, OpenSSH 10.6's `WarnWeakCrypto` logs which clients still use classical key exchange.

The identity half is where the work is. GitLab also takes these keys for [signing commits](https://docs.gitlab.com/user/project/repository/signed_commits/ssh/) and as [SSH certificate authority keys for groups](https://docs.gitlab.com/user/group/ssh_certificates/) on Premium and Ultimate. Start with the keys that live longest: deploy keys, CI keys and CA keys.

Watch the draft become an RFC and other hosts publish their own key types. When they do, a post-quantum push stops being a GitLab setting and becomes the default path.

## Sources

- [GitLab.com now supports post-quantum SSH keys](https://about.gitlab.com/blog/gitlabcom-now-supports-post-quantum-ssh/), Stan Hu, GitLab, 18 December 2026.
- [GitLab 19.7 release notes: post-quantum SSH keys](https://docs.gitlab.com/releases/19/gitlab-19-7-released/#post-quantum-ssh-keys), GitLab, 17 December 2026.
- [Use SSH keys to communicate with GitLab: supported SSH key types](https://docs.gitlab.com/user/ssh/#supported-ssh-key-types), GitLab documentation.
- [GitLab.com settings: SSH host keys fingerprints](https://docs.gitlab.com/user/gitlab_com/#ssh-host-keys-fingerprints), GitLab documentation.
- [SSH key restrictions](https://docs.gitlab.com/security/ssh_keys_restrictions/), GitLab documentation.
- [Sign commits with SSH keys](https://docs.gitlab.com/user/project/repository/signed_commits/ssh/), GitLab documentation.
- [SSH certificates for groups](https://docs.gitlab.com/user/group/ssh_certificates/), GitLab documentation.
- [Post-Quantum Composite Signatures in SSH](https://datatracker.ietf.org/doc/draft-ietf-sshm-composite-sigs/), draft-ietf-sshm-composite-sigs-01, Damien Miller, IETF sshm working group, 17 November 2026.
- [OpenSSH release notes](https://www.openssh.org/releasenotes.html), including 10.4, 10.5, 10.6 and 10.6p2.
- [OpenSSH 9.0 release notes](https://www.openssh.org/txt/release-9.0), 8 April 2022.
- [OpenSSH 10.0 release notes](https://www.openssh.org/txt/release-10.0), 9 April 2025.
- [OpenSSH 10.1 release notes](https://www.openssh.org/txt/release-10.1), 6 October 2025.
- [RFC 4252: The Secure Shell (SSH) Authentication Protocol, section 7](https://www.rfc-editor.org/rfc/rfc4252#section-7), IETF, January 2006.
- [Post-quantum security for SSH access on GitHub](https://blog.github.com/engineering/platform-security/post-quantum-security-for-ssh-access-on-github/), brian m. carlson and Taylor Blau, GitHub, 15 September 2025.
- [Security improvements for SSH](https://blog.github.com/changelog/2026-09-22-security-improvements-for-ssh/), GitHub changelog, 22 September 2026.

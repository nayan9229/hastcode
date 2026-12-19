---
# Skeleton from Lead kjy423zq (composio.dev), picked 2026-12-15.
# Follow docs/editorial/case-study-writing-guide.md; the Author's check list
# is in the review queue. published and reviewed are the pick time in India (make daily may move them to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "Composio OAuth tokens: envelope encryption after the May breach"
description: "Composio decrypts OAuth tokens only at execution time, so apps and models never hold one, but an agent can still misuse scopes it holds."
kind: case-study
vertical: infrastructure-cloud
tags: ["security", "encryption", "kms", "ai-agents", "composio"]
published: "2026-12-06T23:48:46+05:30"
verified: 2026-12-19
reviewed: "2026-12-19T22:18:54+05:30"
author: kofi-lindqvist
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: system-name.png
# hero_alt: "What the image shows"
related: [github-nx-console-token-breach, bee-zero-operator-access]
---

In May 2026 an attacker [accessed internal Composio systems and compromised customer credentials](https://composio.dev/content/how-composio-rebuilt-credential-security-after-may-2026). Composio's rebuild now keeps every OAuth token under [AES-256-GCM envelope encryption](https://composio.dev/content/how-composio-rebuilt-credential-security-after-may-2026#envelope-encryption): a per-organization key, wrapped by a key-encryption key in AWS KMS. In the default Composio Cloud, a token is decrypted only in the execution runtime, for one call, and [the application and the language model never receive it](https://composio.dev/content/how-composio-rebuilt-credential-security-after-may-2026#envelope-encryption). This piece maps where the token is plaintext on each path, what each control limits when something leaks, and what none of them stops.

## TL;DR

- Composio [encrypts OAuth access and refresh tokens at rest with AES-256-GCM](https://composio.dev/content/how-composio-rebuilt-credential-security-after-may-2026#envelope-encryption), under per-organization keys wrapped by an AWS KMS key-encryption key. It [stores its own API keys and session keys only as hashes](https://composio.dev/content/how-composio-rebuilt-credential-security-after-may-2026#hashed-api-keys).
- It rebuilt the layer after a breach in which an attacker [registered malicious tool definitions to escalate privileges](https://composio.dev/content/how-composio-rebuilt-credential-security-after-may-2026), and it replaced single-key encryption as part of the fix.
- A call carries a Composio API key, which an IP allowlist can [refuse with a 403 even when the key is valid](https://composio.dev/content/how-composio-rebuilt-credential-security-after-may-2026#ip-allowlisting). A per-call runtime then decrypts the token and [retains none afterward](https://composio.dev/blog/two-questions-every-security-review-asks-us#question-one-can-your-staff-read-our-tokens). Proxy Execute reaches endpoints that have no predefined tool this way, and an optional proxy in the customer's cloud can hold the plaintext instead.
- The price is toil: allowlists to maintain, keys to rotate, a proxy to run. The hard limit is Composio's own: "Credential isolation does not prevent an agent from misusing permissions it legitimately has" ([Composio](https://composio.dev/content/how-composio-rebuilt-credential-security-after-may-2026)).

## Where the token is plaintext on one tool call

The diagram is ours, redrawn from the text of Composio's posts; Composio draws the same path as a text diagram in [its architecture post](https://composio.dev/blog/two-questions-every-security-review-asks-us). A call crosses Composio's control plane (the services that authenticate, decide and hold keys) and reaches the data plane, the runtime that calls the provider. The dashed branch is the customer-managed key option. The sections below walk it in order: the two checks on the API key, the envelope, Proxy Execute, then custody in the customer's cloud.

```mermaid
%% title: Where a provider token is plaintext on one Composio tool call (redrawn from Composio's description)
flowchart TD
  App["App or agent: Composio API key, no token"]
  subgraph CP["Composio control plane"]
    Edge["Edge: key check, IP allowlist, 403"]
    Orch["Orchestration: policy, refresh, routing"]
    Keys[("Ciphertext store, org keys under KMS key")]
  end
  Run["Execution runtime, one per call: token plaintext"]
  Proxy["Customer cloud: credential proxy, plaintext only here"]
  Prov["Provider API"]
  App --> Edge --> Orch --> Run
  Keys --> Run
  Run -->|"token attached"| Prov
  Run -->|"response, no token"| App
  Run -.->|"customer-managed keys"| Proxy
  Proxy -.-> Prov
```

| Path | Where the provider token is plaintext | Who holds the key material |
|---|---|---|
| Composio Cloud (default) | The execution runtime, for one call, [retaining no credential afterward](https://composio.dev/blog/two-questions-every-security-review-asks-us#question-one-can-your-staff-read-our-tokens) | Composio, under an AWS KMS key-encryption key |
| Proxy Execute | The same runtime (we infer) | Composio |
| Customer-managed keys | [The proxy in the customer's cloud](https://composio.dev/content/how-composio-rebuilt-credential-security-after-may-2026#customer-managed-kms) | The customer's KMS |
| BYOC | [The customer's cloud account](https://docs.composio.dev/docs/security/token-custody#deployment-options) | Not stated |

Three marks are ours. The docs say [the execution service decrypts credentials to authenticate provider requests](https://docs.composio.dev/docs/security/token-custody) and draw no separate path for Proxy Execute, so we place its plaintext in the same runtime. The posts do not say which service calls KMS, so the line from the key store is our reading. And they put token refresh in orchestration without saying where the refresh token is decrypted, so that box is unmarked.

## What the May 2026 breach reached

An attacker got into Composio's internal tooling and climbed to code execution in the tool sandbox. The bulletin [traces four steps](https://composio.dev/blog/composio-may-2026-security-incident#v-2026-05-27-17-26-what-we-know-so-far). The first was a foothold in an internal agentic tool that monitored infrastructure. The second was elevated access to the automated systems that fix connector errors. Then came malicious tool definitions in the sandboxed execution environment, and finally arbitrary code in that sandbox. Separately, the attacker used [the Gmail OAuth token of certain Composio employees](https://composio.dev/blog/composio-may-2026-security-incident#v-2026-05-27-17-26-notice-of-threat-vector) to reach auxiliary systems "using magic link sign-in".

The published counts measure two different things. The leaked connections were [about 0.3% of active connections, including 5,001 GitHub connections](https://composio.dev/content/how-composio-rebuilt-credential-security-after-may-2026). Separately, 5,241 Composio API keys were identified as potentially exposed; the bulletin says [an auxiliary cache service the attacker likely had access to](https://composio.dev/blog/composio-may-2026-security-incident#v-2026-05-27-17-26-who-is-impacted) held them. [Composio calls these](https://composio.dev/content/how-composio-rebuilt-credential-security-after-may-2026) "different categories of exposure, not a single count of confirmed stolen customer credentials."

GitHub dominates the first count. The bulletin's [per-toolkit table](https://composio.dev/blog/composio-may-2026-security-incident#v-2026-05-27-17-26-who-is-impacted) lists 5,001 GitHub connections and no other toolkit above Gmail's 12. By our sum of its rows, that is 5,001 of 5,042 listed connections, about 99%.

By our reading of its times, the response left customers one day. [API keys created before 11:00 PM PST on 22 May 2026 were deleted](https://composio.dev/blog/composio-may-2026-security-incident) at 11:00 PM PST on 23 May. Production projects that did not rotate to new keys [would break](https://composio.dev/blog/composio-may-2026-security-incident#v-2026-05-27-17-26-recommendations). The bulletin does not say which step gave up the connection tokens.

## Why Composio stopped handing out tokens

Composio removed the token-read path rather than guard it. [Connected-account APIs no longer return access tokens, refresh tokens or request tokens](https://composio.dev/content/how-composio-rebuilt-credential-security-after-may-2026#proxy-execute), and custom OAuth client secrets are withheld too. That closes the path developers used to call a provider themselves.

The architecture post gives the reason: direct calls with a raw token [would bypass Composio's execution logs and policies](https://composio.dev/blog/two-questions-every-security-review-asks-us#question-one-can-your-staff-read-our-tokens). A token that leaves the platform is beyond every later control. [IP allowlisting](https://composio.dev/content/how-composio-rebuilt-credential-security-after-may-2026#ip-allowlisting), for one, "does not revoke a provider token that has already leaked outside Composio."

The second choice was the key. Composio [replaced single-key encryption with envelope encryption and an independently rotated key-encryption key](https://composio.dev/blog/composio-may-2026-security-incident#credential-access-and-encryption). Under one key, whoever reads that key reads every stored token.

The third choice belongs to the customer: who holds the key. [Composio Cloud is the default; BYOC and customer-managed keys](https://docs.composio.dev/docs/security/token-custody#deployment-options) move decryption into the customer's cloud. The posts name no other design that Composio weighed and turned down.

## Hashed API keys: a leaked key works until it is revoked

A leaked Composio API key still works. Hashing protects the stored copy, not the key in an attacker's hands. Composio [stores API keys and session keys only as hashes, with no recoverable copy](https://composio.dev/content/how-composio-rebuilt-credential-security-after-may-2026#hashed-api-keys), and shows each key once. A copied key table yields no usable keys. But "a leaked key can still authorize requests until it is revoked or its permissions prevent the action."

These keys authenticate callers to Composio. They are [distinct from connected-account credentials](https://composio.dev/content/how-composio-rebuilt-credential-security-after-may-2026#hashed-api-keys), which Composio must use to authenticate provider requests. So a leaked key does not hand over a GitHub token. It hands over the right to ask Composio to use one.

Take a default key leaked from a build log (our example). Default project keys [keep full access](https://docs.composio.dev/reference/authenticating-to-composio/project-api-key-permissions), and [a key for one project cannot use another project's connected accounts](https://docs.composio.dev/docs/security/token-custody). From an allowed address, that key can run tools against the project's connected accounts. It cannot read a token back, because no API returns one.

A scoped project API key shrinks that reach to the areas chosen at creation. Its permissions [can't be changed afterward](https://docs.composio.dev/reference/authenticating-to-composio/project-api-key-permissions#create-a-scoped-api-key): a change means a new key and a rotation. The docs add one limit: "Scoped API keys gate endpoints, not tools" ([Composio docs](https://docs.composio.dev/docs/governance/action-permissions#what-the-session-policy-does-not-cover)).

## IP allowlisting: a valid key from the wrong address gets a 403

An allowlisted Composio API key works only from listed addresses: [a request from outside the configured allowlist is rejected even if the key is valid](https://composio.dev/content/how-composio-rebuilt-credential-security-after-may-2026#ip-allowlisting). The caller gets a 403. Composio's FAQ [names allowlisting as the most common cause of a 403 with a valid key](https://composio.dev/blog/composio-may-2026-security-incident#v-2026-05-27-17-26-frequently-asked-questions), typically on a VPN or after the egress IP changed.

We infer it is a control-plane check, made before any token is touched, at the edge, which [the architecture post](https://composio.dev/blog/two-questions-every-security-review-asks-us) says handles authentication.

The cost is toil, and it lands on whoever owns deploys. Composio [tells teams](https://composio.dev/content/how-composio-rebuilt-credential-security-after-may-2026#ip-allowlisting) to use their actual outbound addresses and allow for VPNs, changing egress IPs and deployment networking. For an app without static IPs, [the FAQ's fix](https://composio.dev/blog/composio-may-2026-security-incident#v-2026-05-27-17-26-frequently-asked-questions) is a new API key with no IP restriction, which gives the control up.

Composio used the control during the incident: its response [restricted API keys to the addresses each organization had used in the two weeks before](https://composio.dev/blog/composio-may-2026-security-incident#v-2026-05-27-17-26-things-we-have-done-so-far). Customers still [need to configure restrictions for their workloads](https://composio.dev/content/how-composio-rebuilt-credential-security-after-may-2026#ip-allowlisting).

## Envelope encryption: per-organization keys under a KMS key-encryption key

Envelope encryption encrypts the data with one key, then encrypts that key with another. In Composio's version, [OAuth access and refresh tokens are encrypted at rest with AES-256-GCM, and a key-encryption key in AWS KMS wraps a per-organization key](https://composio.dev/content/how-composio-rebuilt-credential-security-after-may-2026#envelope-encryption). GCM (Galois/Counter Mode) is [NIST's mode for authenticated encryption](https://csrc.nist.gov/pubs/sp/800/38/d/final): it encrypts and also detects tampering. The key-encryption key [rotates on its own schedule](https://composio.dev/blog/two-questions-every-security-review-asks-us#question-one-can-your-staff-read-our-tokens), which neither post publishes.

The point is [separation](https://composio.dev/content/how-composio-rebuilt-credential-security-after-may-2026#envelope-encryption): stored tokens sit apart from the key material that decrypts them. We infer that a copy of the token store holds ciphertext and wrapped keys, and that reading it also takes KMS to unwrap the organization's key. We also infer that a per-organization key bounds one unwrapped key to one organization's tokens; the posts do not state that as a goal.

Encryption at rest stops where execution starts, and [Composio says so](https://composio.dev/content/how-composio-rebuilt-credential-security-after-may-2026#envelope-encryption): "Encryption at rest still has an execution boundary." The runtime decrypts a token for its call, attaches it to the provider request, and [retains no credential afterward](https://composio.dev/blog/two-questions-every-security-review-asks-us#question-one-can-your-staff-read-our-tokens). Each call gets one container per execution.

## Proxy Execute: the app names the endpoint, Composio attaches the token

Proxy Execute lets an application call a provider endpoint without holding the provider token. [The application names the endpoint and builds the request; Composio adds the connected account's credentials on its servers and passes back the provider's response](https://composio.dev/content/how-composio-rebuilt-credential-security-after-may-2026#proxy-execute), without the token. It covers endpoints with no predefined Composio tool.

A request names [a toolkit, an endpoint, a method, and an optional body and parameters](https://docs.composio.dev/docs/extending-sessions/proxy-execute#parameters). The endpoint must stay on the connection's domain: a GitHub connection [can only call `api.github.com` paths](https://docs.composio.dev/docs/extending-sessions/proxy-execute#session-restrictions). Composio [sends each proxied call exactly once](https://docs.composio.dev/docs/extending-sessions/proxy-execute#error-handling). A timeout or a 5xx goes back to the caller, and Composio does not retry a 429.

Raw HTTP cannot match tool rules, so Composio switches it off where tool rules exist. Session proxy calls obey toolkit allow and deny lists. But in Composio's words, "A proxy request names an endpoint, not a tool," so per-tool rules and hint filters cannot apply. A session therefore refuses proxy calls for any toolkit with a tool list or hint filter, [with a 403](https://docs.composio.dev/docs/extending-sessions/proxy-execute#session-restrictions).

Proxy access also needs its own key permission: Session tool execution or [Proxy execute (Legacy)](https://docs.composio.dev/reference/authenticating-to-composio/project-api-key-permissions#proxy-execute-legacy), set to Write only. A scoped key without it cannot open the raw path.

## Customer-managed KMS and BYOC: plaintext in the customer's cloud

With customer-managed keys, [a stateless credential proxy in the customer's cloud](https://composio.dev/content/how-composio-rebuilt-credential-security-after-may-2026#customer-managed-kms) decrypts tokens with keys in the customer's KMS: AWS KMS, Google Cloud KMS or HashiCorp Vault Transit. It is the only component that handles plaintext. "Composio retains the control plane but does not hold the key material needed to decrypt those credentials."

The kill switch moves with the key. The architecture post says that if you [revoke your master key, every credential goes dead immediately](https://composio.dev/blog/two-questions-every-security-review-asks-us#question-one-can-your-staff-read-our-tokens), without waiting on Composio. We infer the reverse is true too: one revocation stops every connection, healthy ones included.

The option rearranges the work rather than removing it. It is neither the default Cloud configuration nor a self-service toggle; setup goes through Composio's team. The customer runs a proxy on the path of every call. The posts do not say whether the provider request leaves from that proxy. Since it alone holds plaintext, we infer it attaches the token itself.

BYOC goes further. [Composio operates its services in the customer's own cloud account; credentials are stored and decrypted there, and provider requests leave from the customer's network](https://docs.composio.dev/docs/security/token-custody#deployment-options). It is Enterprise-only, on AWS, Google Cloud or Azure. The docs do not say who holds BYOC's key material.

## The blast radius of each failure

Each control narrows one failure, and none narrows all four. The table walks them from the outside in; the Sources for each cell are linked in the sections above.

| Failure | What the attacker gets | What limits it |
|---|---|---|
| A Composio API key leaks | Requests until the key is revoked or its permissions block them; no provider token | Scoped project keys; an IP allowlist that answers a valid key from elsewhere with a 403 |
| The token store is copied | Ciphertext and wrapped keys; we infer nothing readable without KMS | AES-256-GCM envelope encryption under an AWS KMS key-encryption key; API keys only as hashes; with customer-managed keys, no Composio key material at all |
| The execution runtime is compromised | Plaintext tokens for calls in flight; we infer only those, since it retains no credential afterward | One container per execution; customer-managed keys move plaintext to the customer's proxy |
| An agent misuses scopes it holds | Every action the session and the provider scopes allow | [Session tool lists and hint filters](https://docs.composio.dev/docs/sessions/tool-access#filtering-tools-by-tags); [approval settings, still experimental](https://docs.composio.dev/docs/sessions/tool-access#requiring-tool-approval); no credential control |

The first three rows are control-plane and data-plane failures, and encryption or custody shrinks each. The fourth is neither. The agent is using the system as built.

## What no control stops

Two gaps stay open in every deployment. The first is the agent itself. A prompt injection in an email or a ticket can steer an agent into [misusing access it already has](https://composio.dev/blog/two-questions-every-security-review-asks-us). Composio enforces permissions in the request path as code, so "A successful injection is still subject to the session's permissions." That bound is the session's grant, not the user's intent.

The session policy has edges. [Direct execution runs outside any session policy](https://docs.composio.dev/docs/governance/action-permissions#what-the-session-policy-does-not-cover), and in a session, proxy calls to a toolkit with no tool or hint filter may hit any endpoint on its API domain. Of the four layers [the docs](https://docs.composio.dev/docs/governance/action-permissions) describe, "Scopes are the only layer the app itself enforces."

The second gap is deletion. [Deleting a Composio connection alone does not guarantee provider-side revocation](https://composio.dev/content/how-composio-rebuilt-credential-security-after-may-2026). Deletion requests it only with `?revoke_on_delete=true`, which [defaults to false](https://composio.dev/blog/two-questions-every-security-review-asks-us). The [revoke endpoint](https://docs.composio.dev/reference/api-reference/connected-accounts/postConnectedAccountsByNanoidRevoke) is best-effort. It returns a 400 for a non-OAuth2 scheme or a toolkit without a revoke configuration, and a 500 when every upstream dispatch failed, so the token may still be live.

## What to do at 3 a.m. when a credential may have leaked

Revoke at the provider first, then clean up in Composio. [Composio's advice](https://composio.dev/content/how-composio-rebuilt-credential-security-after-may-2026) is to request revocation where supported, or revoke and rotate directly with the provider. For API-key connections, which Composio [cannot revoke for you](https://composio.dev/blog/composio-may-2026-security-incident#v-2026-05-27-17-26-recommendations), the bulletin's advice was to revoke and rotate at the provider.

What heals itself is small: a runtime container ends with its call. Everything else needs a person:

- A leaked Composio API key: revoke it and issue a scoped replacement.
- A leaked provider token: revoke it at the provider, then read the provider's audit log, as Composio told customers to do in May with [the attacker's 24 IP addresses](https://composio.dev/blog/composio-may-2026-security-incident#v-2026-05-27-17-26-indicators-of-compromise-iocs).
- A customer-managed key deployment in doubt: revoking the master key stops every credential at once.

What the operator must not do is delete the connection and call it closed. That removes the record in Composio while the token may still work at GitHub.

## The evidence, and what the posts leave out

Composio's evidence is independent review, not measurement. [AppSecure Security assessed the web application, developer APIs and both SDKs](https://composio.dev/content/how-composio-rebuilt-credential-security-after-may-2026#appsecure-verification) against the OWASP Top 10 for web, API and LLM applications. "All critical and high findings in that assessment were remediated and re-verified." Latacora's AWS and GitHub review reported [findings closed and independently confirmed, with remaining items in progress](https://composio.dev/blog/composio-may-2026-security-incident#independent-review). IntrusionOps validated the investigation and scope.

These results [reflect Composio's August 2026 security whitepaper](https://composio.dev/content/how-composio-rebuilt-credential-security-after-may-2026), and the October post "does not represent a new assessment." Composio itself calls the AppSecure result scoped: it does not mean every vulnerability is gone.

The posts publish no numbers for the design itself. They give no rotation period for the key-encryption key and no latency for the per-call runtime or the KMS unwrap. No price appears for customer-managed keys or BYOC, and no count of customers who turned on allowlisting or scoped keys. They also do not say which step of the May intrusion exposed the connection tokens.

## What it makes possible

The rebuild turns "can your staff read our tokens" into a map with an answer on every path. In Composio Cloud the plaintext lives in one container for one call. With customer-managed keys it lives only in the customer's proxy, and with BYOC only in the customer's account. Each step out costs more setup and buys a shorter list of people who could ever see a token.

For anyone building agents, the transferable part is the shape. The model gets a capability, a session with named tools, never a secret. A token that never leaves the platform cannot be pasted into a log, a prompt or a model's context. When a GitHub token does escape, as in [the Nx Console breach](/infrastructure-cloud/github-nx-console-token-breach/), its reach is whatever that token's scopes allow.

So draw the blast-radius table for your own stack, one row per failure. Where a row's control column is empty, write down who acts at 3 a.m. and what they revoke. The row that stays hard is the agent with legitimate scopes. Narrow sessions and provider scopes are the only answer there, and Composio says so plainly. That honesty is the most useful thing in the rebuild: it tells you which work is still yours.

## Sources

- [How Composio rebuilt credential security after May 2026](https://composio.dev/content/how-composio-rebuilt-credential-security-after-may-2026), Composio, 21 October 2026
- [Composio May 2026 security incident update](https://composio.dev/blog/composio-may-2026-security-incident), Composio, published 21 May 2026, updated 10 November 2026
- [Two questions every security review asks us](https://composio.dev/blog/two-questions-every-security-review-asks-us), Brendan O'Leary, Composio, 9 September 2026
- [Token custody and credential isolation](https://docs.composio.dev/docs/security/token-custody), Composio docs
- [Proxy execute](https://docs.composio.dev/docs/extending-sessions/proxy-execute), Composio docs
- [Scoped Project API Key](https://docs.composio.dev/reference/authenticating-to-composio/project-api-key-permissions), Composio docs
- [Restrict tool access](https://docs.composio.dev/docs/sessions/tool-access), Composio docs
- [Per-action permissions](https://docs.composio.dev/docs/governance/action-permissions), Composio docs
- [Revoke a connected account at the provider](https://docs.composio.dev/reference/api-reference/connected-accounts/postConnectedAccountsByNanoidRevoke), Composio API reference
- [NIST SP 800-38D: Galois/Counter Mode (GCM) and GMAC](https://csrc.nist.gov/pubs/sp/800/38/d/final), NIST

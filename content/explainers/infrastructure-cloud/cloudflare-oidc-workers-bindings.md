---
# Skeleton from Lead vzkjeift (Cloudflare blog), picked 2026-12-21.
# Drafted to docs/editorial/case-study-writing-guide.md. published and reviewed are the pick time in India (make daily may move them to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "Cloudflare OIDC bindings: how a Worker calls AWS without a token"
description: "Cloudflare signs and exchanges the OIDC token outside the Worker, so code never holds a cloud credential, but it can still use one while it runs."
kind: case-study
vertical: infrastructure-cloud
tags: ["workload-identity", "oidc", "cloudflare-workers", "secrets", "aws"]
published: "2026-12-20T10:01:26+05:30"
verified: 2026-12-21
reviewed: "2026-12-21T12:49:57+05:30"
author: kofi-lindqvist
related: [composio-credential-isolation, bee-zero-operator-access]
---

A Worker that writes to AWS through Cloudflare's new binding holds no access key, no OIDC token and no STS session. Cloudflare signs a [five-minute token, exchanges it and signs the request](https://blog.cloudflare.com/oidc-workers-bindings/) in a separate isolate. The Worker's code sees one call, `env.ORDERS_AWS.fetch(url)`, and the response.

The idea is the one Composio applied to OAuth tokens: [decrypt the secret only where the call is made](/infrastructure-cloud/composio-credential-isolation/), never in the application. Cloudflare moves that point into the runtime itself. This is how the binding is built, the options Cloudflare turned down, what it costs, and what still pages a person.

## TL;DR

- Cloudflare's [`federated_credentials` binding](https://developers.cloudflare.com/workers/configuration/federated-credentials/), in open beta since 16 December 2026, calls AWS, Google Cloud, Anthropic and OpenAI for a Worker with no stored keys.
- It exists because short-lived OIDC credentials still sit in application memory, where [logging, SSRF and supply-chain code](https://blog.cloudflare.com/oidc-workers-bindings/) can leak them.
- On each call the runtime checks the host against an allowlist, signs a five-minute JWT on a cache miss, exchanges it, strips the caller's auth headers and blocks redirects.
- A role trusts only the `/federated` issuer and one exact Worker ID, so a raw token from the sister `oidc_tokens` binding cannot assume it.
- The cost: an allowlist per provider, no presigned URLs or role chaining, no local signer yet, and a Worker that can still use the access while its code runs.

## OIDC bindings at a glance: the credential lives in a second isolate

The binding splits one Worker into two trust domains. Your code runs in its isolate. The signing, the exchange and the cached credential live in the binding's own isolate, which [never shares memory](https://blog.cloudflare.com/oidc-workers-bindings/) with yours. The diagram is ours, drawn from Cloudflare's post and documentation; Cloudflare's own figures are in the original post.

```mermaid
%% title: One federated_credentials call from a Worker to AWS
flowchart LR
  subgraph W["Your Worker isolate"]
    A["Code calls env.ORDERS_AWS.fetch"]
  end
  subgraph B["Binding isolate, Cloudflare runtime"]
    V["1. Check URL against AWS host allowlist"]
    S["2. Cache miss: sign 5-minute JWT, /federated issuer"]
    X["2b. Cached 15-minute STS session"]
    R["3. Strip caller auth headers, block redirects"]
    G["4. Sign request with SigV4"]
  end
  subgraph C["AWS"]
    T["STS AssumeRoleWithWebIdentity"]
    API["AWS API, e.g. S3"]
  end
  A --> V --> S --> T --> X --> R --> G --> API
  API -->|response only| A
```

The sections walk it in order: the problem, the options weighed, then steps 1 to 4. The trust policy on the AWS side comes last, because it decides which Worker may cross at all.

## The problem: short-lived tokens still sit in memory

Standard OIDC removed long-lived keys from code, but not every secret. Cloudflare's post counts [two left in the application](https://blog.cloudflare.com/oidc-workers-bindings/): the signed OIDC token and the short-lived credential the provider returns for it.

Either one is usable until it expires. The post names three ways they get out:

- logging of an `Authorization` header or token payload;
- server-side request forgery (SSRF) and redirect replay, where a request carrying the credential goes to a host the attacker chose;
- exfiltration by supply-chain code or prompt injection.

Standard OIDC also leaves toil in every application. The post lists it: fetch a JWT, post it to the provider's token endpoint, cache the credential with a refresh margin, and handle retries. Each team writes that code, and each copy is a place to log the wrong header.

## The options Cloudflare weighed

Cloudflare compared [four designs](https://blog.cloudflare.com/oidc-workers-bindings/), and only one keeps both secrets out of code it does not run itself. The table is ours, condensed from the post's comparison.

| Design | Secret in app or proxy memory | Who exchanges and signs | Can the cloud tell where the token came from |
|---|---|---|---|
| Static API keys in the app | Yes, long-lived | The app | No |
| Do-it-yourself egress proxy | Yes, in the proxy | The proxy | No |
| Standard OIDC, in the app or a proxy | Yes, JWT and short-lived credential | Whoever runs it | No |
| `federated_credentials` binding | No | The runtime, built in | Yes, the `/federated` issuer |

The egress proxy loses on the same point as the app. The post says such proxies still hold long-lived keys or raw OIDC tokens in memory. Moving the secret to a different process moves the leak, and does not remove it.

The deciding argument is the last column. A separate issuer for binding tokens lets the cloud refuse any token that did not come from a binding (step 4 below).

## Step 1: the destination is checked before anything is signed

The binding refuses the URL before it signs anything. The runtime rejects [non-HTTPS URLs, custom ports, URL userinfo, credential-minting endpoints and hosts outside the provider allowlist](https://developers.cloudflare.com/workers/configuration/federated-credentials/oidc-identity/).

| Provider | Hosts the binding will call | Kept out |
|---|---|---|
| [AWS](https://developers.cloudflare.com/workers/configuration/federated-credentials/aws/) | `*.amazonaws.com`, `*.api.aws`, `*.on.aws` | STS hosts, including VPC endpoints; presigned URLs |
| [Google Cloud](https://developers.cloudflare.com/workers/configuration/federated-credentials/google-cloud/) | `*.googleapis.com` | Hosts labelled `sts`, `iamcredentials` or `oauth2` |
| [Anthropic](https://developers.cloudflare.com/workers/configuration/federated-credentials/anthropic/) | `https://api.anthropic.com` | `/v1/oauth`, `/v1/organizations` |
| [OpenAI](https://developers.cloudflare.com/workers/configuration/federated-credentials/openai/) | `https://api.openai.com` | `auth.openai.com`, `/v1/organization` and the realtime and ChatKit session endpoints |

The excluded paths share a pattern. Each one mints or manages credentials. We infer the rule: a Worker may spend the access it is given, but may not turn it into a credential it can carry away.

The check runs first, so an SSRF bug in the Worker cannot point the binding at an attacker's host. The request fails before a token exists.

## Step 2: a five-minute JWT, exchanged only on a cache miss

On a cache miss, Cloudflare signs a [five-minute `ES256` JWT](https://developers.cloudflare.com/workers/configuration/federated-credentials/oidc-identity/) for the account and Worker, then exchanges it at the provider's token endpoint. The exchanged credential stays cached in the binding's isolate, per Worker version, never at rest.

The token names its caller. `sub` is `worker:<WORKER_ID>`, an ID that survives a rename and [changes only if the Worker is deleted and recreated](https://blog.cloudflare.com/oidc-workers-bindings/). An `execution` claim says `deployed` or `preview`. For AWS, the token also carries the role ARN and a session duration of 900 seconds.

Each provider then gets its own lifetime:

- **AWS**: a [15-minute STS session](https://developers.cloudflare.com/workers/configuration/federated-credentials/aws/), refreshed in runtime memory when fewer than five minutes remain.
- **Google Cloud**: tokens [refresh when a third of their lifetime remains](https://developers.cloudflare.com/workers/configuration/federated-credentials/google-cloud/), capped at five minutes. Impersonation tokens last an hour and are cached for 55 minutes.
- **Anthropic and OpenAI**: an OAuth bearer token from each provider's own workload identity federation. The docs state no cache duration for either.

A token exchange that takes more than [five seconds fails](https://developers.cloudflare.com/workers/configuration/federated-credentials/oidc-identity/).

## Step 3: the caller's credentials are stripped and redirects blocked

The binding throws away any authentication the Worker tries to send, then adds its own. Every request goes out with [`redirect: "manual"`](https://blog.cloudflare.com/oidc-workers-bindings/), so a 3xx answer cannot carry the credential to a second host.

What it strips depends on the provider:

| Provider | Headers and parameters removed |
|---|---|
| AWS | `Authorization`, `X-Amz-Date`, `X-Amz-Security-Token`, and SigV4 presigned query parameters |
| Google Cloud | `Authorization`, `X-Goog-Api-Key`, the IAM selector and token headers, and `access_token`, `key` and `signature` query parameters |
| Anthropic | `Authorization`, `X-Api-Key` |
| OpenAI | `Authorization`, `OpenAI-Organization`, `OpenAI-Project` |

The lists are from each provider's page in [Cloudflare's documentation](https://developers.cloudflare.com/workers/configuration/federated-credentials/). Stripping matters for SDKs. The Anthropic example passes a placeholder key, and the post says the binding [strips it before forwarding](https://blog.cloudflare.com/oidc-workers-bindings/). The SDK works unchanged, and the real credential never enters it.

## Step 4: the trust policy decides which Worker gets in

The cloud side holds the last check. An AWS role trusts the [`/federated` issuer](https://developers.cloudflare.com/workers/configuration/federated-credentials/aws/), requires `aud` to equal `sts.amazonaws.com`, and matches `sub` exactly to `worker:<WORKER_ID>`. It also requires `sts:RoleAuthorizedByIdp` to be true.

Two issuers make this work. Binding tokens come from `https://oidc.cloudflare.com/accounts/<ACCOUNT_ID>/federated`. Tokens from the sister `oidc_tokens` binding come from the account issuer without `/federated`, and a Worker can read those itself. Cloudflare's docs say a role that trusts only `/federated` [refuses them](https://developers.cloudflare.com/workers/configuration/federated-credentials/aws/).

The docs also say to [never match `sub` by prefix or wildcard](https://developers.cloudflare.com/workers/configuration/federated-credentials/oidc-identity/). Preview deployments get `worker:<WORKER_ID>:preview:<PREVIEW_ID>`, so a prefix match would hand production access to every preview. Previews never inherit production bindings either: they declare their own, for example pointed at a staging role.

## oidc_tokens: the raw-JWT escape hatch, behind a gateway

For a provider without built-in support, the [`oidc_tokens` binding](https://blog.cloudflare.com/oidc-workers-bindings/) returns the signed JWT itself through `getToken()`. That puts a token back in Worker memory, so Cloudflare advises against giving it to application Workers.

Its pattern is a gateway. One Worker holds `oidc_tokens`, has no public URL, and performs the exchange. Application Workers reach it through a [Service binding](https://developers.cloudflare.com/workers/runtime-apis/bindings/service-bindings/) and never see the token. The post's example is Microsoft Entra ID, which [requires RSA](https://blog.cloudflare.com/oidc-workers-bindings/), so the gateway sets `RS256` instead of the default `ES256`.

The gateway rebuilds steps 1 to 3 by hand: a host allowlist, manual redirects, an overwritten `Authorization` header, and a cache that drops the token on a 401. We infer that a gateway is only as safe as that code. The built-in binding gives the same checks without a team owning them.

## What it costs

The binding trades flexibility and some control for keys that cannot leak from the Worker.

**Money.** The post gives no price. Both bindings are in open beta, with no plan limits stated in the post or the docs we read.

**Toil.** It moves from code to configuration. Each role needs a trust policy per Worker ID, and each Wrangler environment must [declare its bindings](https://developers.cloudflare.com/workers/configuration/federated-credentials/oidc-identity/), because they are not inherited. Deleting and recreating a Worker changes its ID, and every trust policy that names it must change too.

**Risk, and the limits that come with it:**

- **Capability, not credential.** We infer that code running inside the Worker can still call the binding, to any allowlisted host, for as long as it runs. A compromise ends when the code stops, not when a stolen key expires.
- **AWS**: presigned URLs are refused, and role chaining is [not supported](https://developers.cloudflare.com/workers/configuration/federated-credentials/aws/).
- **Platform**: no Version URLs for Workers with these bindings, and no support in Workers for Platforms user Workers.
- **Development**: there is [no local signer](https://developers.cloudflare.com/workers/configuration/federated-credentials/oidc-identity/) today. The post says [local development is coming](https://blog.cloudflare.com/oidc-workers-bindings/) through remote bindings.

## The 3 a.m. section: what fails and who notices

Most failures here are in the control plane that mints credentials, not the data plane that uses them. A cached credential keeps calls working while it lasts: up to 15 minutes on AWS.

- **The exchange is slow or down.** It times out after [five seconds](https://developers.cloudflare.com/workers/configuration/federated-credentials/oidc-identity/), and a 429 from the provider maps to an `unavailable` error. We infer that calls keep working on cached credentials until they expire, then fail.
- **The keys are unavailable.** Cloudflare's JWKS endpoint answers 503 with `no-store`. The provider cannot verify new tokens until it recovers.
- **A credential is revoked early.** A 401 drops a cached credential at least 60 seconds old, and the next call exchanges again.
- **The logs.** Binding errors carry codes and support references, [never tokens](https://developers.cloudflare.com/workers/configuration/federated-credentials/oidc-identity/). The on-call engineer can paste one into a ticket safely.

What a person must not do: widen the trust policy to a `sub` prefix to get a preview working. That turns every preview into production.

## The evidence, and what the Source leaves out

The evidence is the design, not a measurement. The post publishes no latency for the first call that misses the cache, no count of Workers using the binding, and no incident it would have prevented. The table of designs is Cloudflare's own comparison.

The post also does not say how the binding isolate is protected from a runtime bug that crosses isolates. We read the guarantee as the one stated: the JWT and the provider credential never [enter the Worker's memory](https://developers.cloudflare.com/workers/configuration/federated-credentials/). It is a claim about the Worker, not about Cloudflare's runtime.

Signatures today are classical, `ES256` or `RS256`. The post says major cloud and AI providers [do not yet verify ML-DSA OIDC tokens](https://blog.cloudflare.com/oidc-workers-bindings/). It plans post-quantum tokens across Cloudflare's interfaces by the end of Q2 2027.

## What it makes possible

A Worker can now reach AWS, Google Cloud, Anthropic or OpenAI with nothing to rotate and nothing to leak from its own memory. The operator's list of secrets gets shorter. What remains is a trust policy per Worker, which is reviewable text instead of a key in a vault.

Adopt it when a Worker calls one of the four built-in providers and you can pin roles to Worker IDs. Use the gateway pattern for anything else, and keep `oidc_tokens` out of application Workers. Skip it, for now, when you need presigned URLs, role chaining or local development against real credentials.

Watch three things: more built-in providers, the local signer, and post-quantum tokens. Each one moves another credential out of application code, and that is a list worth shortening.

## Sources

- [You can't leak an OIDC token your Worker never sees: OIDC bindings for Workers](https://blog.cloudflare.com/oidc-workers-bindings/), Cloudflare blog, 16 December 2026.
- [Federated credentials](https://developers.cloudflare.com/workers/configuration/federated-credentials/), Cloudflare Workers documentation.
- [OIDC identity: reference and security model](https://developers.cloudflare.com/workers/configuration/federated-credentials/oidc-identity/), Cloudflare Workers documentation.
- [Federated credentials: AWS](https://developers.cloudflare.com/workers/configuration/federated-credentials/aws/), Cloudflare Workers documentation.
- [Federated credentials: Google Cloud](https://developers.cloudflare.com/workers/configuration/federated-credentials/google-cloud/), Cloudflare Workers documentation.
- [Federated credentials: Anthropic](https://developers.cloudflare.com/workers/configuration/federated-credentials/anthropic/), Cloudflare Workers documentation.
- [Federated credentials: OpenAI](https://developers.cloudflare.com/workers/configuration/federated-credentials/openai/), Cloudflare Workers documentation.
- [Service bindings](https://developers.cloudflare.com/workers/runtime-apis/bindings/service-bindings/), Cloudflare Workers documentation.

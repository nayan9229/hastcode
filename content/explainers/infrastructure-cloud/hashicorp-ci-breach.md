---
# Written by hand from docs/editorial/case-study-template.md, 2026-12-23,
# to docs/editorial/case-study-writing-guide.md. published and reviewed are
# the draft time in India; make release keeps them (ADR-0012). verified: is
# the Author's alone (ADR-0007).
title: "HashiCorp's CI breach: what reached releases and HCP Terraform"
description: "HashiCorp's bulletin HCSEC-2026-64, layer by layer: what its CI breach exposed, what it verified, and the 5.5-day HCP Terraform suspension."
kind: case-study
vertical: infrastructure-cloud
tags: ["hashicorp", "terraform", "supply-chain", "incident", "ci-cd"]
published: "2026-12-17T11:30:11+05:30"
verified: 2026-12-23
reviewed: "2026-12-23T19:28:05+05:30"
author: kofi-lindqvist
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: system-name.png
# hero_alt: "What the image shows"
related: [composio-credential-isolation, cloudflare-oidc-workers-bindings]
---

At 16:13 UTC on 9 December 2026, HashiCorp added a line to its security bulletin: ["HashiCorp has identified unauthorized access within the HCP Terraform environment."](https://discuss.hashicorp.com/t/hcsec-2026-64-security-update-regarding-hashicorp-ci-systems-updated-december-17-2026/78844/1) It suspended the hosted service that plans and applies its customers' infrastructure. The update announcing full restoration came at 05:33 UTC on 15 December.

That suspension was the second front of an incident that began in HashiCorp's continuous integration (CI) systems. HCP Terraform holds the keys its customers' clouds trust, much as [Composio's vault](/infrastructure-cloud/composio-credential-isolation/) holds an agent's tokens. This piece walks the bulletin layer by layer: what each layer exposed, what HashiCorp verified, and what operators had to do.

## TL;DR

- On 5 December 2026 HashiCorp found malicious activity in its CI systems that [exposed internal automation credentials](https://discuss.hashicorp.com/t/hcsec-2026-64-security-update-regarding-hashicorp-ci-systems-updated-december-17-2026/78844/1) used to build, sign and distribute its software.
- It reports no evidence that any published release or signing key was compromised, after checking releases across 16 distribution channels.
- A second path reached HCP Terraform: a small subset of customers' API tokens were used, within their existing permissions. The service was suspended for about five and a half days.
- The bulletin gives no root cause and no time of first access. The customer-side lessons hold anyway: pin dependencies, audit runs, and match workload identity claims tightly.

## The bulletin at a glance: four layers, two attack paths

HashiCorp published one bulletin, HCSEC-2026-64, as a single post with seven dated sections, from 7 to 17 December. Its sections describe four layers and two attack paths. The diagram is ours, drawn from the bulletin's text; HashiCorp published no figure.

```mermaid
%% title: Layers HCSEC-2026-64 describes, and what it says reached each one
flowchart LR
  subgraph GH["GitHub organization and CI"]
    CI["CI workflows and bots: automation credentials exposed"]
  end
  subgraph SIGN["Signing"]
    K["Signore1 signing key: no evidence of compromise"]
  end
  subgraph DIST["Distribution"]
    R["16 official channels: releases verified authentic"]
  end
  subgraph HCP["HCP Terraform control plane"]
    T["Customer API tokens: small subset used within their permissions"]
    W["Workload identity tokens: not mentioned in the bulletin"]
  end
  CI -->|"build and sign"| K
  K --> R
  R -->|"downloads"| U["Customers' machines and pipelines"]
  T -->|"plan and apply runs"| C["Customers' cloud accounts"]
  W -->|"OIDC trust"| C
```

The sections below walk it from the CI layer outward to the customer's own cloud account. Each one ends on what broke there and who had to act.

## Timeline in UTC, from the bulletin's own update stamps

Every time below is from [the bulletin](https://discuss.hashicorp.com/t/hcsec-2026-64-security-update-regarding-hashicorp-ci-systems-updated-december-17-2026/78844/1). Dates without a time are the dates the bulletin gives.

| Time (UTC) | What the bulletin reports |
|---|---|
| 5 Dec | Potentially malicious activity in CI systems identified |
| 7 Dec, 18:51 | First bulletin; new releases restricted |
| 8 Dec, 21:49 | No evidence published releases were compromised; Signore1 key not found compromised |
| 9 Dec, 16:13 | Unauthorized access within HCP Terraform; service suspended |
| 11 Dec, 18:25 | "A small subset of customers have been impacted"; investigation ongoing |
| 14 Dec, 19:31 | Return to service expected by 8 p.m. Eastern (01:00 UTC on 15 Dec, our conversion) |
| 15 Dec, 05:33 | HCP Terraform fully restored |
| 17 Dec, 20:22 | Investigation into HCP Terraform customer data access complete |

From the 9 December update to the restoration update is 5 days, 13 hours and 20 minutes, our arithmetic. The bulletin says the CI activity and the API token activity happened ["during overlapping time periods"](https://discuss.hashicorp.com/t/hcsec-2026-64-security-update-regarding-hashicorp-ci-systems-updated-december-17-2026/78844/1), without dating the second.

## The CI layer: automation credentials, exposed and rotated

The first update describes ["potentially malicious activity involving our continuous integration (CI) systems"](https://discuss.hashicorp.com/t/hcsec-2026-64-security-update-regarding-hashicorp-ci-systems-updated-december-17-2026/78844/1). The exposure was of internal automation credentials, the kind used in build, signing and distribution.

The bulletin is spare about the mechanics. It names no bot account, no repository and no count of either. It says the review covered public and private repository commits and merges to main and release branches, with their GitHub Actions and workflow logs. It lists five indicators of compromise: three IP addresses and two domains.

Its remediation shows where HashiCorp located the risk. The 15 December update says: ["We have removed all bots from the HashiCorp GitHub organization."](https://discuss.hashicorp.com/t/hcsec-2026-64-security-update-regarding-hashicorp-ci-systems-updated-december-17-2026/78844/1) Removing every bot, rather than the ones involved, suggests the bot accounts were the path or could not be cleared one by one, we infer.

What broke here was HashiCorp's ability to ship. New releases were restricted from the first update, so a fix to any product waited on the investigation.

## The signing and distribution layers: verified, not assumed

A stolen build credential matters most if it can produce a signed release. HashiCorp's answer comes in two steps. On 8 December it reported no evidence that ["the key was compromised or exfiltrated"](https://discuss.hashicorp.com/t/hcsec-2026-64-security-update-regarding-hashicorp-ci-systems-updated-december-17-2026/78844/1) for its Signore1 signing key, and no unauthorized signing in the review window.

On 15 December it widened the check. It lists 16 official channels it assessed, including releases.hashicorp.com, the Terraform Registry, Docker Hub, its apt and rpm repositories and its Homebrew tap. Products, Terraform providers, Vault plugins and container images were ["verified as authentic"](https://discuss.hashicorp.com/t/hcsec-2026-64-security-update-regarding-hashicorp-ci-systems-updated-december-17-2026/78844/1).

Two limits stay in the text. The review window grew from 4–8 December to 4–12 December between updates. And third-party, community and partner providers ["are considered out-of-scope"](https://discuss.hashicorp.com/t/hcsec-2026-64-security-update-regarding-hashicorp-ci-systems-updated-december-17-2026/78844/1), because they do not use HashiCorp's CI or signing.

The bulletin publishes no new key fingerprint, checksum file or verification command. Customers were told to use official channels, not how to check a download.

## The HCP Terraform layer: tokens used within their permissions

The second path ran through the hosted control plane. HCP Terraform runs `plan` and `apply` against customers' cloud accounts, so access to it is access to what those runs can change.

The 17 December update narrows what happened. A small subset of customer organizations' API tokens may have been used maliciously. HashiCorp concluded they ["were used within the scope of their existing permissions"](https://discuss.hashicorp.com/t/hcsec-2026-64-security-update-regarding-hashicorp-ci-systems-updated-december-17-2026/78844/1). It found no evidence of access to customer data through a compromise of the platform or its cryptographic systems.

One design choice limited the damage. In the bulletin's words, ["HCP Terraform does not store customer API tokens."](https://discuss.hashicorp.com/t/hcsec-2026-64-security-update-regarding-hashicorp-ci-systems-updated-december-17-2026/78844/1) Tokens are generated in memory, returned to the user and checked against one-way HMAC-SHA512 hashes. An attacker inside the platform finds no table of usable tokens to copy, we infer. So the tokens that were used must have come from somewhere else, which the bulletin does not say.

This layer is the control plane. Suspending it stopped new runs; it did not touch resources already running in customers' clouds, we infer, since those run in the customers' own accounts.

## What HashiCorp rotated and rebuilt, and what it cost customers

The 15 December update lists the work. Within HCP Terraform, HashiCorp rotated ["all cloud access credentials; internal service-to-service credentials; source control related credentials; and internal cryptography keys"](https://discuss.hashicorp.com/t/hcsec-2026-64-security-update-regarding-hashicorp-ci-systems-updated-december-17-2026/78844/1). It changed network segmentation, service access policies and service trust policies. It rebuilt the hosting and deployment infrastructure.

That is a rebuild, not a patch, and it explains the five and a half days. The cost landed on customers as time without their control plane:

| Cost | Who paid | From the bulletin |
|---|---|---|
| No HCP Terraform runs | every HCP Terraform customer | about 5.5 days, our arithmetic from the update stamps |
| Auto-apply switched off | every workspace | re-enable by hand after restoration |
| Release freeze | anyone waiting on a HashiCorp fix | new releases restricted from 7 December |
| Upgrade pause | anyone on automated upgrades | "Temporarily avoid automated upgrades" |

The bulletin gives no count of affected customers beyond "a small subset", and no figure for money or engineering time. We give none either.

## The 3 a.m. section: what an HCP Terraform operator had to do

What paged someone: the suspension itself. Every run stopped, so pipelines that end in an HCP Terraform apply failed or waited for the 5.5 days, we infer.

What healed itself: nothing in the control plane. Resources already deployed kept running, we infer, because HCP Terraform changes infrastructure and does not serve it.

What needed a human decision, per [the bulletin](https://discuss.hashicorp.com/t/hcsec-2026-64-security-update-regarding-hashicorp-ci-systems-updated-december-17-2026/78844/1):

- re-enable auto-apply per workspace, at the customer's discretion;
- read audit trails through the Audit trails API, open to Standard and Premium tier customers. Retention was extended back to 26 November 2026, until 28 December, against the usual 14 days;
- pin Terraform dependencies with lock files, and download only from official channels.

What we would not do: re-enable auto-apply everywhere before reading the audit trail. A run that applied nothing unusual before suspension says little about runs a stolen token could have queued.

## Workload identity: the trust the bulletin does not mention

HCP Terraform can also hand clouds short-lived credentials through workload identity. Each run gets a JSON Web Token that, per HashiCorp's documentation, [is signed by HCP Terraform's private key](https://developer.hashicorp.com/terraform/cloud-docs/dynamic-provider-credentials/workload-identity-tokens). Clouds verify it with the public keys at `https://app.terraform.io/.well-known/jwks`.

The bulletin does not say whether the token-signing key was among the "internal cryptography keys" it rotated. It does not mention workload identity at all.

The customer's own defence is in the trust policy. The documentation says that ["at the minimum, you should match against the following claims"](https://developer.hashicorp.com/terraform/cloud-docs/dynamic-provider-credentials/workload-identity-tokens#configuring-trust-with-your-cloud-platform): `aud` and `sub`. The `sub` claim has this shape:

```text
organization:<org>:project:<project>:workspace:<workspace>:run_phase:<plan|apply>
```

A policy that matches only the organization trusts every workspace in it. Matching the workspace and `run_phase:apply` limits what one stolen run identity can reach, we infer. Our piece on [Cloudflare's OIDC bindings](/infrastructure-cloud/cloudflare-oidc-workers-bindings/) walks the same trust pattern from a Worker to AWS.

## The evidence, and what the bulletin leaves out

What HashiCorp measured and reported: releases across 16 channels verified authentic, no evidence of signing key compromise, API token use within existing permissions, and no evidence of customer data access through the platform.

What it does not report, as of the 17 December update:

- how the attacker first got in, or when;
- which accounts, repositories or workflows were involved;
- how the HCP Terraform tokens were obtained;
- how many customers were in the "small subset";
- whether the overall investigation, beyond HCP Terraform customer data, is complete. The 8 December update said its forensic checks did not ["constitute completion of the overall incident investigation"](https://discuss.hashicorp.com/t/hcsec-2026-64-security-update-regarding-hashicorp-ci-systems-updated-december-17-2026/78844/1).

A fuller root cause may come later. Until it does, the bulletin is a record of response and scope, not of cause.

## What the response makes possible, and the lesson for your own pipeline

Three of HashiCorp's choices are worth copying. It verified every release channel instead of asserting the signing key was safe. It stored no customer API tokens, so the platform had no token table to lose. It removed every CI bot rather than hunting for the bad ones.

For your own systems, the bulletin's precautions double as a checklist. Pin providers with lock files. Download from official channels. Keep audit logs long enough to cover a breach found a week late. Scope every workload identity trust policy to the workspace and the run phase that needs it.

An incident like this one cannot be prevented by a customer. Its reach into your cloud can be limited, with settings you control today.

## Sources

- [HCSEC-2026-64: Security Update Regarding HashiCorp CI Systems](https://discuss.hashicorp.com/t/hcsec-2026-64-security-update-regarding-hashicorp-ci-systems-updated-december-17-2026/78844/1), HashiCorp, first posted 7 December 2026 18:51 UTC, updated through 17 December 2026
- [Workload identity](https://developer.hashicorp.com/terraform/cloud-docs/dynamic-provider-credentials/workload-identity-tokens), HashiCorp Developer, HCP Terraform documentation

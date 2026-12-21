---
# Skeleton from Lead ijysyjbr (redis.io), picked 2026-12-21.
# Follows docs/editorial/case-study-writing-guide.md. published and reviewed are the pick time in India (make daily may move them to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "Redis security incident: how GitHub Actions exposed credentials"
description: "An attacker reached Redis's test and build systems and ran credential-exposing workflows. How Redis contained it and proved each release clean."
kind: case-study
vertical: infrastructure-cloud
tags: ["incident-response", "supply-chain", "github-actions", "package-signing", "redis"]
published: "2026-12-20T10:00:40+05:30"
verified: 2026-12-21
reviewed: "2026-12-21T10:31:53+05:30"
author: kofi-lindqvist
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: system-name.png
# hero_alt: "What the image shows"
related: [github-nx-console-token-breach]
---

On 13 December 2026, an attacker [got into a service Redis uses to manage software test results](https://redis.io/blog/security-incident-redis-development-systems-122026/). The next day, [compromised GitHub tokens put malicious workflows into public and internal Redis repositories](https://redis.io/blog/security-incident-redis-development-systems-122026/), and GitHub Actions ran the attacker's code on Redis build and test systems. Credentials leaked into job output. On 17 December, Redis reported that [no software was modified](https://redis.io/blog/security-incident-redis-development-systems-122026/). This is the chain in UTC, what the attacker reached and what it did not, and how Redis proved each release channel clean.

## TL;DR

- In December 2026 an attacker [reached a test-results service and read stored credentials on 13 December, then used compromised GitHub tokens on 14 December](https://redis.io/blog/security-incident-redis-development-systems-122026/). Its workflows exposed credentials in job output. Redis does not say how the tokens were obtained.
- Redis revoked the GitHub tokens on 14 December and [had GitHub Actions disabled across 208 repositories by 15 December](https://redis.io/blog/security-incident-redis-development-systems-122026/). It replaced three GitHub App release keys and [created separate APT and RPM signing keys, with signatures generated in AWS KMS](https://redis.io/blog/security-incident-redis-development-systems-122026/).
- It then cleared each release channel. The public module workflows [were held for approval and never ran](https://redis.io/blog/security-incident-redis-development-systems-122026/). All 13 Terraform provider 2.21.0 binaries [rebuilt byte-for-byte identical](https://redis.io/blog/security-incident-redis-development-systems-122026/). Docker Hub showed no attacker activity, and four package registries got no new versions.
- The cost: [new releases are paused](https://redis.io/blog/security-incident-redis-development-systems-122026/), APT and RPM users must change keys, and [8.4 MB of backup data from 26 entry-level databases](https://redis.io/blog/security-incident-redis-development-systems-122026/) was taken. Redis found no attacker access to the systems that run customer databases. The surprise: the strongest checks relied on records and rebuilds outside the breached CI.

## The development plane was reached; production was not

The diagram is ours, redrawn from the text of [Redis's incident report](https://redis.io/blog/security-incident-redis-development-systems-122026/), which has no figure. Read it top to bottom. The first box is the development and release plane, where the attack ran. The second holds the release channels Redis checked, each with its check. The third is customer data. Solid arrows are steps Redis states. Dashed arrows are access Redis reports without saying how it happened.

```mermaid
%% title: What the attacker reached at Redis, 13 to 17 December 2026 (redrawn from Redis's report)
flowchart TB
  subgraph Dev["Development, build and test systems (reached)"]
    TR["13 Dec: test-results service"]
    Key["13 Dec: compromised access key reads stored credentials"]
    Tok["14 Dec: compromised GitHub tokens, revoked the same day"]
    Int["Internal repos: workflows ran, credentials in job output and files"]
    Pub["9 public module repos: workflows held for approval, never ran"]
    Off["By 15 Dec: Actions disabled in 208 repos"]
  end
  subgraph Rel["Release channels (no software modified)"]
    Soft["Redis Software storage: read only, no writes in audit records"]
    Pkg["packages.redis.io: APT and RPM re-signed, new separate keys"]
    TF["Terraform provider 2.21.0: 13 archives rebuilt byte-for-byte"]
    Hub["Docker Hub redis and redislabs: no attacker activity"]
    Reg["crates.io, PyPI, npm, Maven Central: no new versions"]
  end
  subgraph Data["Customer data"]
    Bk["Backup storage: 8.4 MB from 26 entry-level databases (exposed)"]
    Cloud["Systems that run customer databases (no attacker access found)"]
  end
  TR --> Key
  Key -.->|"link not stated"| Tok
  Tok --> Int
  Tok --> Pub
  Int --> Off
  Pub --> Off
  Key -.->|"how not stated"| Soft
  Key -.->|"how not stated"| Bk
```

The sections walk it in order: the timeline, how the tokens came into play, what the workflows did, containment, then each release channel and the customer data. The cost and the gaps come last.

## The timeline in UTC, 13 to 17 December 2026

Every row is from [Redis's report](https://redis.io/blog/security-incident-redis-development-systems-122026/). The report gives days, not times, for the attack itself. Its own updates are stamped in UTC, and we infer its event days are UTC too.

| Date (UTC) | What the attacker did | What Redis did |
|---|---|---|
| 13 Dec | Gained access to a service used to manage software test results | |
| 13 Dec, later | Used a compromised access key to read stored credentials | |
| 14 Dec | Used compromised GitHub tokens to add malicious workflows; ran code on build and test systems | Revoked the GitHub tokens; published Terraform provider 2.21.0 |
| By 15 Dec | | Confirmed Actions disabled across 208 repositories |
| 15 Dec, 04:55 | | End of the Docker Hub review window |
| 16 Dec | | Revoked the crates.io token for jsonpath_rs |
| 16 Dec, 16:14 | | First public report |
| 16 Dec, 18:00 | | New APT and RPM signing keys; packages re-signed |
| 17 Dec, 23:26 | | Review complete: "no software was modified" |

By our arithmetic, the attack ran for about two days, and Redis's first report followed about three days after first access.

## How the attacker got the GitHub tokens is not in the report

Redis does not say how the attacker obtained the GitHub tokens. Its account is three sentences. On 13 December the attacker [gained access to the test-results service](https://redis.io/blog/security-incident-redis-development-systems-122026/). "Later that day, the attacker used a compromised access key to read stored credentials." On 14 December, in Redis's words, "an attacker used compromised GitHub tokens to add malicious workflows to public and internal Redis repositories."

We infer that the stored credentials read on 13 December included those tokens, because nothing else in the report explains where they came from. Redis does not make that link. The diagram draws it dashed for that reason.

The report leaves the first hop open too. It does not name the test-results service, say who runs it, say how the attacker got in, or say whose access key was compromised.

In operator terms, the tokens hit a control plane: the GitHub API that changes repositories and their workflows. A workflow is a YAML file in a repository that tells GitHub Actions what to run. A token with write access can add one, and GitHub Actions then runs it with whatever credentials that job is given. The attacker did not need to break a build server. It needed permission to describe a new build.

## Malicious workflows exposed credentials in job output; the public ones never ran

The workflows ran only in internal repositories, and there they leaked credentials. Redis says they ["exposed credentials in job output and, in some repositories, wrote them to files"](https://redis.io/blog/security-incident-redis-development-systems-122026/). Redis then disabled Actions across the affected repositories and [used audit logs to identify the credentials passed to those jobs](https://redis.io/blog/security-incident-redis-development-systems-122026/). GitHub relied on the same kind of record in [the Nx Console breach](/infrastructure-cloud/github-nx-console-token-breach/): it turns "rotate everything" into a known list.

The public repositories are the projects that provide [Redis Search, RedisJSON and Redis Time Series features in Redis 8 and Redis Stack](https://redis.io/blog/security-incident-redis-development-systems-122026/). There the workflows "were designed to expose credentials through job logs or files committed to temporary branches." They did not get the chance. In the 17 December update they ["never ran: GitHub held them for approval and none were approved"](https://redis.io/blog/security-incident-redis-development-systems-122026/). Redis disabled Actions in [all nine public repositories where it found malicious workflow files](https://redis.io/blog/security-incident-redis-development-systems-122026/) and rotated the credentials at risk.

Redis does not name the setting that held them. GitHub documents one such gate: [runs from a fork's pull request "may require manual approval from a maintainer with write access"](https://docs.github.com/en/actions/managing-workflow-runs-and-deployments/managing-workflow-runs/approving-workflow-runs-from-public-forks). Whatever the setting, the effect Redis reports is the same. A person had to click approve, and nobody did.

## Containment: tokens revoked, 208 repositories without Actions, keys replaced

Redis contained the attack by cutting the CI path first, then replacing the keys that publish releases. The GitHub tokens were [revoked on 14 December](https://redis.io/blog/security-incident-redis-development-systems-122026/). By 15 December Redis had confirmed Actions disabled across [208 repositories in its incident inventory](https://redis.io/blog/security-incident-redis-development-systems-122026/). The 208 counts repositories with Actions turned off, not repositories the attacker touched. Redis found malicious workflow files in nine public repositories. It gives no count for internal ones and does not say whether the nine are among the 208.

The rest, [per the report](https://redis.io/blog/security-incident-redis-development-systems-122026/):

- **Systems:** affected development and test systems isolated, and automated deployments restricted.
- **Backup storage:** the access key used to reach it disabled.
- **Release apps:** three GitHub App keys used for releases in Redis JSON, Redis Time Series and Redis Bloom replaced. Redis revoked the old keys and checked that each app had only its new key registered.
- **Other credentials:** a review covering cloud access keys, AI service credentials and the crates.io publishing token for jsonpath_rs. That token ["never reached the attacker's jobs"](https://redis.io/blog/security-incident-redis-development-systems-122026/), and Redis revoked it on 16 December as a precaution.

The report describes no automatic revocation. In our reading, every step was a person's decision.

## packages.redis.io now signs APT and RPM with separate keys, generated in AWS KMS

Since 16 December, packages.redis.io signs with [new, separate keys for APT and RPM](https://redis.io/blog/security-incident-redis-development-systems-122026/), and Redis re-signed the APT repository metadata and the RPM packages already there. If you install Redis Open Source from it, [remove the old key and configure the replacement](https://redis.io/blog/security-incident-redis-development-systems-122026/) before your next install or update. Old-key installs fail: on [Debian, Ubuntu, Rocky Linux and Amazon Linux](https://redis.io/blog/security-incident-redis-development-systems-122026/), "packages verify with the new keys and are refused with the old key."

Redis's install pages give the steps. The [APT page](https://redis.io/docs/latest/operate/oss_and_stack/install/install-stack/apt/#signing-key-change) moves the key from `https://packages.redis.io/gpg` to `https://packages.redis.io/keys/deb`. The [RPM page](https://redis.io/docs/latest/operate/oss_and_stack/install/install-stack/rpm/#signing-key-change) uses `https://packages.redis.io/keys/rpm`. Each lists the fingerprint to check first.

The structural change is where signing happens. Redis says it is [generating signatures in AWS Key Management Service (AWS KMS), "which keeps the private signing keys out of GitHub Actions"](https://redis.io/blog/security-incident-redis-development-systems-122026/). An asymmetric KMS private key ["never leaves AWS KMS unencrypted"](https://docs.aws.amazon.com/kms/latest/developerguide/symmetric-asymmetric.html), and using it means calling KMS. We infer the trade: a stolen CI credential can no longer copy the key, but one allowed to call KMS could still ask for a signature.

The two Redis pages describe the old key differently. The report says ["As a precaution we replaced the package signing keys"](https://redis.io/blog/security-incident-redis-development-systems-122026/) The APT page says it ["has been compromised and is revoked"](https://redis.io/docs/latest/operate/oss_and_stack/install/install-stack/apt/#signing-key-change). Either way it is revoked: treat it as untrusted.

## Terraform provider 2.21.0 was rebuilt byte-for-byte from 13 archives

Redis Cloud Terraform provider 2.21.0 is clean, and Redis proved it four ways. The release went out [on 14 December](https://redis.io/blog/security-incident-redis-development-systems-122026/), the day the workflows were added. We infer that is why it got the deepest check. Redis [confirmed the malicious workflow was not pushed to the provider repository](https://redis.io/blog/security-incident-redis-development-systems-122026/).

Then, [per the 17 December update](https://redis.io/blog/security-incident-redis-development-systems-122026/), Redis:

1. reviewed every commit since 2.20.0;
2. validated the release signature;
3. matched all 13 published platform archives to their signed checksums and to the Terraform Registry and OpenTofu Registry records;
4. rebuilt all 13 provider binaries from the tagged source, and each "was byte-for-byte identical to the published file."

In our reading, each check catches a different tamper. The commit review catches a change to the source. The signature and checksums catch a file swapped after signing. The registry records catch an upload that differs from the release. The rebuild catches the case the others miss: a build machine that inserted code before signing, so that everything else looks valid. Each of the 13 files was matched four times: to its signed checksum, to two registry records and to a fresh build. By our count that is 52 comparisons, and all agreed.

The report does not name the 13 platforms.

## Docker Hub, registries and Redis Software were checked channel by channel

Every row is from [Redis's 17 December update](https://redis.io/blog/security-incident-redis-development-systems-122026/). The "reached" column is ours.

| Channel | Reached? | The check Redis reports |
|---|---|---|
| Redis Open Source | No change found | Source and packages reviewed; test installs verify with new keys |
| Redis Software storage | Read only: "a small number of existing artifacts" | Audit records show no writes, deletions or permission changes |
| Redis modules | Workflows added, never ran | Held for approval; every file written to module storage in the incident came from Redis's own build pipeline |
| Terraform provider 2.21.0 | Published in the window, clean | Commits, signature, 13 checksums, registry records, rebuild |
| Docker Hub, redis and redislabs | No attacker activity | Records reviewed through 15 Dec, 04:55 UTC |
| crates.io, PyPI, npm, Maven Central | No new version published | None stated beyond the publish history |
| Client libraries | Not affected | None stated |
| Redis Cloud | No release deployed | No attacker access to systems that run customer databases |

The table shows a pattern. Where the attacker could read, Redis answered with write records. Where code could have shipped, it answered with signatures, rebuilds and a person's approval. For client libraries and the registries, the report states the result without the method.

## 26 entry-level databases' backups were exposed; production was not

Yes, some customer data left: backups, not live databases. The attacker [retrieved 8.4 MB of backup data from 26 entry-level Redis databases](https://redis.io/blog/security-incident-redis-development-systems-122026/) "purchased through third-party services in Redis-managed storage." Redis says the exposure ["does not extend to any other tier"](https://redis.io/blog/security-incident-redis-development-systems-122026/) and that it contacted the owners of all 26 directly.

The serving path held. Redis reports ["no attacker access to the systems that run customer databases"](https://redis.io/blog/security-incident-redis-development-systems-122026/), and that "No production database was affected and no service was interrupted."

For scale: 8.4 MB across 26 databases averages about 0.32 MB each, by our arithmetic. The report gives no split. Small backups still hold whole datasets, so the size says little about the harm.

In blast-radius terms, the attacker hit stored data, not the data plane that answers queries. Redis does not say how the attacker reached backup storage, or whether the key it disabled is the access key from 13 December. It does not say whether the backups were encrypted, or name the tier or the third-party services. For Redis Cloud backup questions, Redis asks you to [include your subscription and database IDs in a support request](https://redis.io/blog/security-incident-redis-development-systems-122026/).

## What it cost: paused releases and a key change for every package user

Redis gives no cost in money or staff hours, so we give none. It does give the operational price, [per the report](https://redis.io/blog/security-incident-redis-development-systems-122026/):

- **Releases:** "New Redis releases are paused while we restore our build and release systems with new credentials and signing keys held outside those systems." No end date is given.
- **CI:** Actions off in 208 repositories. We infer they run no automatic builds or tests until it returns.
- **Package users:** everyone installing from packages.redis.io must change keys.
- **Rotation:** three GitHub App keys replaced, the backup storage key disabled, and cloud and AI service credentials under review.
- **Customers:** 26 database owners contacted.

The 3 a.m. view is about who must act, and most Readers need not. If you install from packages.redis.io, change keys. If you installed or updated Redis Software on or after 14 December, [follow Redis's guidance](https://redis.io/blog/security-incident-redis-development-systems-122026/). Redis says its releases, across every product it lists, "are safe to use, and you do not need to roll back, pin, or reinstall any version because of this incident." Terraform provider, Docker image and client library users have nothing to do, by Redis's account. Redis also asks you to keep APT signature verification enabled.

## What Redis's report leaves out

The report is specific about checks and quiet about the attack's first hops.

- **Initial access:** how the attacker got into the test-results service, and what that service is.
- **The tokens:** how they were obtained, whose they were, and what they could do.
- **The leaked credentials:** which ones appeared in internal job output, and how many.
- **Times:** no time of day for any step of the attack, so no time-to-detect or time-to-revoke.
- **The 208:** whether the count includes the nine public repositories.
- **The old signing key:** "a precaution" in the report, "compromised" on the APT page.

None of this undercuts the release checks. It marks where a Reader should not fill gaps with guesses.

## How to prove a release clean after a CI compromise

Prove each release channel with evidence the attacker could not have forged. That is Redis's method, and you can set it up before you need it.

1. **Keep write audit logs for distribution storage outside CI.** Redis cleared Redis Software with records showing no writes, deletions or permission changes.
2. **Require approval before untrusted workflows run.** The approval hold kept nine repositories' workflows from running.
3. **Make builds reproducible:** the same source gives the same bytes. A byte-for-byte rebuild is the one check that catches a poisoned build machine. Test it on a quiet day.
4. **Keep signing keys out of CI.** A key in a key service can be used but not copied. Scope who may call it.
5. **Log which credentials each job receives.** That turns rotation into a list.

The cost is real: a pause, a key change for every user, and days of review. What could go right is the outcome Redis reached: a breach inside CI that ended with every published release shown clean, one check at a time.

## Sources

- [Security Incident: Update on Redis development systems and software releases](https://redis.io/blog/security-incident-redis-development-systems-122026/), Riaz Lakhani, Redis blog, 16 December 2026, updated 17 December 2026
- [Install Redis Open Source on Linux with APT: signing key change](https://redis.io/docs/latest/operate/oss_and_stack/install/install-stack/apt/#signing-key-change), Redis documentation
- [Install Redis Open Source on Linux with RPM: signing key change](https://redis.io/docs/latest/operate/oss_and_stack/install/install-stack/rpm/#signing-key-change), Redis documentation
- [Asymmetric keys in AWS KMS](https://docs.aws.amazon.com/kms/latest/developerguide/symmetric-asymmetric.html), AWS Key Management Service Developer Guide
- [Approving workflow runs from forks](https://docs.github.com/en/actions/managing-workflow-runs-and-deployments/managing-workflow-runs/approving-workflow-runs-from-public-forks), GitHub Docs

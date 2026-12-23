---
# Started by hand from docs/editorial/case-study-template.md (the Lead is not in the Intake queue).
# Follows docs/editorial/case-study-writing-guide.md. verified: and reviewer: are the Author's alone (ADR-0007).
title: "1Password breach root cause: a release tag that skipped review"
description: "A stolen GitHub token tagged unreviewed code as a 1Password release, and it ran in production for 24 minutes. Where review stopped, and what changed."
kind: case-study
vertical: infrastructure-cloud
tags: ["incident-response", "supply-chain", "github-actions", "secrets", "1password"]
published: "2026-12-16T12:48:12+05:30"
verified: 2026-12-23
reviewed: "2026-12-23T19:28:05+05:30"
author: kofi-lindqvist
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: system-name.png
# hero_alt: "What the image shows"
related: [github-nx-console-token-breach, redis-github-actions-credential-breach]
---

At 13:46:49 UTC on 19 November 2026, a backend service in 1Password's U.S. environment [went live with code that no one at 1Password had reviewed](https://1password.com/blog/security-incident-technical-analysis-nov-2026#stage-6). A stolen GitHub token had pushed it and tagged it as a release, and the release pipeline built and deployed it. Responders [rolled it back 24 minutes later](https://1password.com/blog/security-incident-technical-analysis-nov-2026#stage-8). In that window it copied account records for a subset of users.

The stolen CLI token and the secret-printing workflows will look familiar from [GitHub's Nx Console breach](/infrastructure-cloud/github-nx-console-token-breach/). What is new here is the last step: a tag name that the pipeline trusted more than the review process. This is the root cause [1Password published on 17 December](https://1password.com/blog/security-incident-root-cause-remediation-nov-2026), walked one layer at a time, with what each layer cost and what now closes it.

## TL;DR

- A fake job interview put malicious code on a developer's personal computer on 14 November. From there the attacker [reached a work Linux device and stole a GitHub CLI token](https://1password.com/blog/security-incident-technical-analysis-nov-2026#stage-0), first used on 17 November.
- On 19 November the attacker rewrote workflows on new, unprotected branches. [Repository-level secrets were passed to those runs](https://1password.com/blog/security-incident-technical-analysis-nov-2026#attack-chain) and printed in an encoded form that log masking did not catch.
- The attacker then pushed a tag matching the release pattern. [Deployment workflows assumed such tags pointed only at reviewed code](https://1password.com/blog/security-incident-technical-analysis-nov-2026#attack-chain), so the pipeline shipped it, and the service's own role exported rows from two database tables.
- No vault data was accessed, per [1Password's review of its access logs](https://1password.com/blog/security-incident-root-cause-remediation-nov-2026). Only approved automation can now create `release/` tags, and publishing credentials go only to reviewed code.

## The release path at a glance: where review stopped and the tag took over

The diagram is ours, redrawn from the text of [1Password's technical analysis](https://1password.com/blog/security-incident-technical-analysis-nov-2026#what-happened), which has no architecture figure. Read it left to right. The endpoint box is where the token was stolen. The GitHub box is the control plane for deploys: rulesets, secrets and tags. The production box is the data plane that served the export. Labels marked "bypassed" or "reached" are what the attacker got through.

```mermaid
%% title: The path from a stolen token to a production export at 1Password, 14 to 19 November 2026 (redrawn from 1Password's technical analysis)
flowchart LR
  subgraph EP["Endpoints"]
    PC["Personal computer: coding challenge run, 14 Nov"]
    LX["Work Linux device, partial tooling (reached)"]
  end
  subgraph GH["GitHub organization: deploy control plane"]
    TOK["GitHub CLI OAuth token (stolen)"]
    RS["Rulesets read first"]
    BR["New branch, workflow rewritten (unprotected)"]
    SEC["Repository secrets printed, encoded (reached)"]
    TAG["Tag matching the release pattern (review bypassed)"]
    APP["GitHub App private keys, from job logs (reached)"]
  end
  subgraph PR["U.S. production: data plane"]
    SVC["Backend service, malicious build live 24 min"]
    DB["Two tables: users, file_references (rows read)"]
    BKT["File-attachments bucket, staging"]
    CDN["CDN, signed 24-hour links"]
  end
  PC -->|"SSH connection"| LX --> TOK --> RS --> BR --> SEC
  RS --> TAG --> SVC --> DB
  SVC --> BKT --> CDN
  SEC -.->|"after the token was revoked"| APP
```

The sections follow the arrows: the timeline, the endpoint, the secrets, the tag, the export, then the rollback and what it cost.

## Timeline in UTC, from 1Password's own table

The analysis [publishes its timeline in UTC](https://1password.com/blog/security-incident-technical-analysis-nov-2026#what-happened). The attack ran in two bursts: a few minutes on 17 November, then about three hours on 19 November. Every time below is the Source's; the right-hand column adds what responders did where the posts give it.

| Time (UTC) | What the attacker did | What 1Password did |
|---|---|---|
| 14 Nov | Coding challenge with malicious code run on a personal computer | |
| 17 Nov, 20:35:39 | First use of the stolen token | |
| 17 Nov, 20:43:32 | First repositories cloned | |
| 19 Nov, 04:23:14 | First AWS key, found in a cloned repository, tested | |
| 19 Nov, 13:27:06 to 13:31:05 | Secret names and rulesets read | |
| 19 Nov, 13:40:28 | First workflow overwritten and run to steal secrets | |
| 19 Nov, 13:40:41 | First malicious release tag pushed | |
| 19 Nov, 13:46:49 | First deployment live in production | |
| 19 Nov, 13:53 | First export files downloaded through the CDN | |
| 19 Nov, 14:11 | | Service rolled back; continuous delivery suspended |
| 19 Nov, 14:17:10 to 15:43:33 | Re-release attempts; 11 tries to unsuspend a GitHub App | |
| 20 to 23 Nov | Probes of removed routes; blocked or rotated credentials retried | |
| 25 Nov | | [First public update](https://1password.com/blog/update-on-nov-2026-security-incident) |
| 26 Nov, 13:58:41 | Last evidence of the attacker | |
| 1 Dec | | [All affected customers notified](https://1password.com/blog/update-on-nov-2026-security-incident) |
| 17 Dec | | Root cause and technical analysis published |

Thirteen seconds (our arithmetic) separate the first secret-stealing run from the first malicious tag. The analysis says the stages [overlap](https://1password.com/blog/security-incident-technical-analysis-nov-2026#stage-4): the attacker tested stolen secrets while the export was already running.

## The way in: a personal laptop with a path to a work device

The entry point was an endpoint, not GitHub. A "recruiter" offered a [live coding challenge, which the developer ran on a personal computer on 14 November](https://1password.com/blog/security-incident-technical-analysis-nov-2026#stage-0). The attacker then used an established SSH connection to reach the developer's work Linux device, which had only part of the security tooling.

From that device the attacker took a GitHub CLI OAuth token for the internal organization. The developer [last used it on 16 November; the attacker first used it on 17 November](https://1password.com/blog/security-incident-technical-analysis-nov-2026#attack-chain), from their own infrastructure. Its scopes were `gist`, `read:org`, `read:packages`, `repo` and `workflow`, per [Stage One](https://1password.com/blog/security-incident-technical-analysis-nov-2026#stage-1).

1Password names three gaps at this layer. Endpoint controls did not stop remote sessions onto corporate laptops. This Linux device reached company resources without the full tooling stack. And the token, in 1Password's words, "worked from any network once copied" ([the gaps](https://1password.com/blog/security-incident-technical-analysis-nov-2026#attack-chain)).

What breaks here is one developer's identity. The posts describe no alert on the token's use from a new address. The first repositories were cloned [in under nine minutes](https://1password.com/blog/security-incident-technical-analysis-nov-2026#stage-1).

## Repository secrets were readable from any branch

The secrets leaked because a workflow's secrets did not depend on who had reviewed the workflow. [Repository-level secrets were available to workflows running on any branch](https://1password.com/blog/security-incident-technical-analysis-nov-2026#attack-chain), while branch protection covered only `main` and release branches.

The attacker first [read secret names and rulesets](https://1password.com/blog/security-incident-technical-analysis-nov-2026#stage-3) across infrastructure repositories. 1Password reads that as a target list, and as a way to avoid protected refs and keep failed attempts out of the logs.

Then, [per repository](https://1password.com/blog/security-incident-technical-analysis-nov-2026#stage-4):

1. Download the existing deploy workflow to get the file's SHA.
2. Create a branch named `audit-<repo>-<number>` from `main`, and overwrite the workflow with one that prints its secrets, encoded.
3. Start it by manual dispatch, or by opening a pull request from that branch. A same-repository branch is not a fork, so GitHub treated it as trusted.
4. Poll the run and download the log archive.

GitHub's masking did not catch the encoded values. The haul included [three GitHub App private keys with write access to code and releases](https://1password.com/blog/security-incident-technical-analysis-nov-2026#stage-5), and a second AWS key that could assume only a read role. A bot account's token returned 404 on every repository tried. Earlier in 2026, 1Password had disabled classic personal access tokens for the organization; we infer that is why the token failed.

## A tag matching the release pattern deployed unreviewed code

This is the root cause of the production change. The review gate sat on the merge, but the deploy trigger was the tag. In 1Password's words, ["The trust boundary was the merge itself"](https://1password.com/blog/security-incident-technical-analysis-nov-2026#attack-chain): rulesets stopped an author merging their own change. Deployment workflows were not tied to that path.

[The write permission that lets someone contribute also lets them create tags](https://1password.com/blog/security-incident-technical-analysis-nov-2026#attack-chain). So the attacker pushed their own commit and tagged it `release/2026.11.19.dump-git`. It matched the repository's release pattern, and [the pipeline built it into a container image and deployed it](https://1password.com/blog/security-incident-technical-analysis-nov-2026#stage-6). The commit also stripped steps such as tests from the release workflow.

The first build failed. The attacker read the job log and pushed a fix 30 seconds later. [Within 21 minutes there were five pushes and three successful deployments](https://1password.com/blog/security-incident-technical-analysis-nov-2026#stage-6).

Why the tag rule was missing is a story of systems, not of one mistake. Deployment workflows were [adapted when 1Password moved from self-hosted GitLab, a migration finished in mid-2026](https://1password.com/blog/security-incident-technical-analysis-nov-2026#attack-chain). Merge rules were organization-wide, but deployment patterns varied, so tag and release protection lived in each repository and was configured unevenly.

## Twenty-four minutes in production: the service's own role did the export

The export used the service's own identity, so no database credential was stolen to do it. The code [ran `SELECT *` with the service's production database credentials](https://1password.com/blog/security-incident-technical-analysis-nov-2026#stage-7). It wrote rows in chunks into the customer file-attachments bucket, and took over an existing route to hand back download links signed with the service's CDN key. The attacker never touched the database or the bucket directly.

Now the blast-radius walk, by failure domain:

- **Region.** Only the U.S. environment, 1Password.com. [Canadian, European and other environments run on separate infrastructure](https://1password.com/blog/security-incident-root-cause-remediation-nov-2026) and were not affected.
- **Service.** [One production service](https://1password.com/blog/security-incident-root-cause-remediation-nov-2026). Apps and browser extensions were not changed, and customer data was not modified.
- **Data.** [Rows from two tables, `users` and `file_references`](https://1password.com/blog/security-incident-technical-analysis-nov-2026#data-means). Not all user rows were downloaded.
- **Time.** [24 minutes live, 4 of them CDN propagation](https://1password.com/blog/security-incident-technical-analysis-nov-2026#what-happened).

The posts give no count or share of affected users. Every affected customer [was notified by 1 December](https://1password.com/blog/update-on-nov-2026-security-incident).

## What the downloaded records can and cannot open

The records cannot sign anyone in on their own, because the keys that open a vault never reach 1Password's servers. Vault keys derive from the Account Password and a [Secret Key generated on the device](https://1password.com/blog/security-incident-technical-analysis-nov-2026#data-means), or a Device Key for SSO users.

| Data taken | What it lets an attacker do, per 1Password |
|---|---|
| Names, email addresses, language | Target phishing; 1Password [warns about unexpected invitation and recovery emails](https://1password.com/blog/update-on-nov-2026-security-incident) |
| SRP verifier, salt, algorithm, iteration count | Not sign in or read a vault: the verifier is ["non-reversible"](https://1password.com/blog/security-incident-root-cause-remediation-nov-2026), and an attacker still needs both the Account Password and the Secret Key |
| Secret Key format and identifier, such as `A3-ABC123` | Nothing secret: [the structural prefix only](https://1password.com/blog/security-incident-technical-analysis-nov-2026#data-means); the Secret Key itself is random, 128 bits |
| 13-character verification tokens | Not finish recovery or provisioning without the emailed confirmation code |
| File references | Which file belongs to which item version, by internal identifiers; [no file names or contents](https://1password.com/blog/security-incident-technical-analysis-nov-2026#data-means) |
| Private source code | Read it; it [contains no user secrets](https://1password.com/blog/update-on-nov-2026-security-incident) |

The confirmation code was [six numeric digits, with up to six attempts](https://1password.com/blog/security-incident-technical-analysis-nov-2026#data-means). That is a 6-in-1,000,000 chance per token, about 1 in 166,667 (our arithmetic). 1Password saw no guessing attempts, and moved the code to 10 alphanumeric characters anyway.

## Rollback and re-entry: why suspending delivery mattered

Rolling back the service did not end the attack; suspending the delivery tool did. At 14:11 UTC responders [rolled back the service and suspended continuous delivery](https://1password.com/blog/security-incident-technical-analysis-nov-2026#stage-8). Six minutes later the attacker pushed more releases to the same repository. The workflow ran, and nothing reached production.

The attacker tried two other routes. One workflow in a second repository tried to re-tag an earlier malicious release. A change to a third repository's Kubernetes manifests tried to deploy the service across namespaces, and [was rejected because each service owns its namespace, with access denied by default](https://1password.com/blog/security-incident-technical-analysis-nov-2026#attack-chain).

When the OAuth token was revoked, the attacker [switched to the GitHub App private keys from the workflow logs](https://1password.com/blog/security-incident-technical-analysis-nov-2026#stage-8). They tried to unsuspend one App 11 times in under two minutes. Probes of removed routes and retries of rotated credentials ran [until 26 November](https://1password.com/blog/security-incident-technical-analysis-nov-2026#stage-9).

## What the incident cost, in time and toil

1Password publishes no money figure, and we do not estimate one. What it does give is time and work, and who carried it.

| Cost | Who paid | Size, per the Sources |
|---|---|---|
| Malicious code serving in production | 1Password, then affected users | [24 minutes, 4 of them CDN propagation](https://1password.com/blog/security-incident-technical-analysis-nov-2026#what-happened) |
| Releases frozen | Every team shipping through the suspended tool | Not stated: the posts give no time for the suspension |
| Credential rotation | Security and platform teams | [Every credential the attacker had access to](https://1password.com/blog/security-incident-root-cause-remediation-nov-2026) |
| Customer notices | Affected users | Sent by [1 December](https://1password.com/blog/update-on-nov-2026-security-incident); no account change required |
| New release flow | Every team cutting releases | Tags only through automation; [builds that fail under the new rules explain why](https://1password.com/blog/security-incident-technical-analysis-nov-2026#attack-chain) |
| Linux work devices | Developers who used them | [Internal use is being fully deprecated](https://1password.com/blog/security-incident-root-cause-remediation-nov-2026) |

The trade is visible in the last two rows. Less risk on the release path costs some developer freedom and some toil, and 1Password chose it.

## The 3 a.m. section: what responders had to do

The posts say responders [began investigating "indications" on 19 November](https://1password.com/blog/update-on-nov-2026-security-incident), but not what raised them. Nothing healed itself here; every step was a human decision.

- **Stop the data plane.** Roll back the service. That removed the export route.
- **Freeze the control plane.** Suspend continuous delivery. This blocks good releases too, and it is the step that made the 14:17 pushes harmless.
- **Revoke the identity.** Disable the GitHub account, revoke the token and remove access the attacker created, as [the update lists](https://1password.com/blog/update-on-nov-2026-security-incident).
- **Treat every printed secret as stolen.** The GitHub App keys were the way back in after the token died.

What we would not do: roll back while leaving the pipeline that deployed the code running. The pipeline was the attacker's tool, not ours.

One earlier choice helped the triage. Workflows that fetched secrets with a [1Password Connect token showed, from its vault scope, exactly which secrets were exposed](https://1password.com/blog/security-incident-technical-analysis-nov-2026#attack-chain). Revoking one token cut them all off.

## One control for each gap 1Password names

1Password's remediation maps onto its own list of gaps. The table pairs them; the right column is from the [remediation section of the analysis](https://1password.com/blog/security-incident-technical-analysis-nov-2026#attack-chain).

| Gap | Control now in place |
|---|---|
| Remote sessions onto corporate devices allowed | A technical control blocks inbound remote access |
| Linux device reached resources with partial tooling | Sensitive resources need the full tooling stack; Linux work devices deprecated |
| Anyone with write access could create a release tag | An organization-level rule reserves `release/` for approved release automation |
| Tags could point at unreviewed commits | Automation tags only commits on the default branch or a protected release tag, reached through a reviewed pull request |
| Repository secrets reached any branch | Publishing credentials issued per job, only to reviewed code, scoped to that repository's images; long-lived release tokens moved into protected environments |
| A scanned AWS key was flagged but not rotated | Extra detection for secrets without a known format; alert handling reviewed |
| Broad standing access | Old broad CI roles deleted; unneeded maintainer access removed |

Organization-level rules like the tag rule [can be changed only by a short list of administrators](https://1password.com/blog/security-incident-technical-analysis-nov-2026#attack-chain). Build caches and CI base images are now written only by reviewed code, so a later legitimate build cannot inherit a tampered input.

## The evidence, and what the posts leave out

The evidence is 1Password's own access logs and its reading of the malicious code. [CrowdStrike is validating the investigation](https://1password.com/blog/security-incident-root-cause-remediation-nov-2026), and that work was still ongoing on 17 December. 1Password's view that the attack was AI-assisted is [an assessment from user agents, speed and commit style](https://1password.com/blog/security-incident-technical-analysis-nov-2026#threat-actor), not an attribution.

The posts leave out:

- how many users, or what share, had rows downloaded;
- what signal started the investigation;
- how long continuous delivery stayed suspended;
- how many repositories had the tag gap before the fix.

The third gap, a token that "worked from any network once copied", gets no control of its own in the remediation list. We infer that the endpoint controls are meant to stop the theft rather than the reuse. Wording also drifts: the update says "ten alphanumeric digits", the root-cause post "10 alphanumeric characters". We use the latter.

## What the fix makes possible, and the check for your own pipeline

The fix moves trust from a tag's name to who may create it and what it points at. A release now means reviewed code, and a credential only reaches that code. Any GitHub organization can do the same.

GitHub's environments offer the credential half. [Environment secrets are only available to jobs that reference the environment](https://docs.github.com/en/actions/reference/workflows-and-actions/deployments-and-environments#environment-secrets), and with required reviewers a job cannot read them until approved. A [deployment rule on branch and tag names](https://docs.github.com/en/actions/reference/workflows-and-actions/deployments-and-environments#deployment-branches-and-tags) matches the run's ref by pattern. We infer that a `release/*` pattern alone would not have stopped this attack: the attacker's tag matched it. The name rule needs a ruleset on who may create the tag.

Four questions to ask of your own release path this week:

1. Who can create a tag that your pipeline deploys?
2. Does the deploy job check that the tagged commit is on the default branch?
3. Can a workflow edited on a new branch read your deploy secrets?
4. Would an encoded secret in a job log ever reach an alert?

In our reading, if every answer points back at review, a stolen token can still read your code but can no longer ship it. That is the line 1Password has now drawn.

## Sources

- [November 2026 security incident: Root cause and remediation](https://1password.com/blog/security-incident-root-cause-remediation-nov-2026), 1Password blog, 17 December 2026
- [Technical analysis of the November 2026 security incident](https://1password.com/blog/security-incident-technical-analysis-nov-2026), 1Password blog, 17 December 2026
- [Update on a security incident involving 1Password's backend systems](https://1password.com/blog/update-on-nov-2026-security-incident), 1Password blog, 25 November 2026, updated 26 November, 1 December and 17 December 2026
- [Deployments and environments](https://docs.github.com/en/actions/reference/workflows-and-actions/deployments-and-environments), GitHub Docs

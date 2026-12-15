---
# Skeleton from Lead kce64bmh (GitHub Engineering), picked 2026-12-15.
# Follows docs/editorial/case-study-writing-guide.md. published and reviewed are the pick time in India (make daily may move them to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "GitHub Nx Console breach: how one extension reached 4,300 repos"
description: "A poisoned editor extension stole one GitHub CLI token. Which controls failed, which records held, and what GitHub changed after 4,300 repos left."
kind: case-study
vertical: infrastructure-cloud
tags: ["incident-response", "supply-chain", "github-actions", "secrets", "github"]
published: "2026-12-13T22:48:01+05:30"
verified: 2026-12-15
reviewer: johan-s
reviewed: "2026-12-15T23:08:15+05:30"
author: kofi-lindqvist
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: system-name.png
# hero_alt: "What the image shows"
# Optional: related Explainer slugs and extra sources (title + url).
# related: [metastable-failures]
---

A malicious Nx Console 18.95.0 auto-updated on one GitHub employee's laptop. At about 15:21 UTC on 18 May 2026, it [sent that employee's GitHub CLI OAuth token to the attacker](https://blog.github.com/security/update-on-the-may-2026-github-security-incident/#what-happened). The token pushed secret-printing GitHub Actions workflows into internal repositories. By the end, the attacker had [run them in 11 repositories and copied about 4,300](https://blog.github.com/security/update-on-the-may-2026-github-security-incident/#summary). This is that chain in UTC, and which control held at each step.

## TL;DR

- A malicious release of the Nx Console editor extension [updated itself on an employee's laptop and harvested the GitHub CLI OAuth token](https://blog.github.com/security/update-on-the-may-2026-github-security-incident/#what-happened) at about 15:21 UTC on 18 May 2026.
- The attacker pushed GitHub Actions workflows that printed their secrets, then deleted the runs to erase the logs. It downloaded [3,566 internal repositories as archives between 16:48 and 17:47 UTC](https://blog.github.com/security/update-on-the-may-2026-github-security-incident/#what-happened), and stolen bot credentials took the total to about 4,300.
- Automated detection fired at [16:45 UTC, about 85 minutes after the compromise](https://blog.github.com/security/update-on-the-may-2026-github-security-incident/#detection), on run deletions plus bulk archive downloads. Audit logs of the secrets passed to each run named exactly what leaked.
- Containment took [revocation, rotation in order of privilege and an eight-hour deploy pause](https://blog.github.com/security/update-on-the-may-2026-github-security-incident/#how-we-responded), and GitHub found [no evidence of access to customer repositories](https://blog.github.com/security/update-on-the-may-2026-github-security-incident/#impact-to-customers). The surprise: the controls that held were records, not barriers.

## The failure chain, from one extension update to containment

The diagram is ours, drawn from the text and the UTC timeline table of [GitHub's update](https://blog.github.com/security/update-on-the-may-2026-github-security-incident/#timeline). Read it top to bottom. The left half is the attack: an extension update, a stolen token, workflows that print secrets, deleted runs and a bulk download. The right half is GitHub's answer: an audit log that kept what the deleted runs lost, detections, canary tokens and a team revoking and rotating credentials.

```mermaid
%% title: The Nx Console failure chain at GitHub, 18 to 23 May 2026 (drawn from GitHub's update)
sequenceDiagram
  participant M as VS Code Marketplace
  participant L as Employee laptop, Nx Console
  participant A as Attacker
  participant R as Internal repos and Actions
  participant G as Audit log and detections
  participant C as GitHub incident response
  M->>L: 18.95.0 auto-updates (malicious)
  L->>A: 15:21 GitHub CLI OAuth token
  A->>R: push workflows that print secrets
  R-->>A: secrets printed in run logs
  A->>R: delete the workflow runs (logs gone)
  R->>G: secrets passed to each run stay recorded
  G->>C: 16:45 alert: run deletions plus bulk archive downloads
  A->>R: 16:48 to 17:47, 3,566 archives, then more clones
  A->>R: 19:57 to 22:55, more workflows with bot credentials
  C->>A: 19:58 OAuth token revoked
  A->>G: 19 to 20 May, stolen tokens trip canary tokens
  C->>R: 20 May 18:57, deploys paused about 8 hours, secrets rotated
  Note over C: 23 May: contained
```

The sections below walk the chain in that order: the extension and the token, the workflows and their secrets, the bulk copy, detection, then containment. A table of every control and whether it held comes after them.

## Seven and a half hours on 18 May, five days to containment

Every row is from [GitHub's timeline table](https://blog.github.com/security/update-on-the-may-2026-github-security-incident/#timeline), in UTC. The gaps are our arithmetic.

| Time (UTC) | What happened | Gap from 15:21 (ours) |
|---|---|---|
| 18 May, 15:21 | Malicious extension harvests the GitHub CLI token; first unauthorized workflows run | 0 |
| 18 May, 16:45 | Automated detection fires on workflow-run deletions and archive downloads | 1 h 24 min |
| 18 May, 16:48 to 17:47 | Bulk download of internal repositories | 1 h 27 min to 2 h 26 min |
| 18 May, 17:58 | Incident response engaged; incident opened at 18:03 | 2 h 37 min |
| 18 May, 19:57 to 22:55 | More secret-extraction workflows, using compromised bot credentials | 4 h 36 min onward |
| 18 May, 19:58 | CSIRT (GitHub's incident response team) revokes the OAuth token | 4 h 37 min |
| 19 May, 01:25 | Attacker publicly claims responsibility | 10 h 4 min |
| 19 to 20 May | Exposed tokens query the internal API and Slack; canary tokens alert; Slack apps removed | 1 to 2 days |
| 20 May, 18:57 | Production deployments paused while high-risk credentials rotate | 2 days 3 h 36 min |
| 20 May, 20:27 | Primary compromised credentials confirmed revoked | 2 days 5 h 6 min |
| 21 May, 03:13 | Deployment pause lifted | 2 days 11 h 52 min |
| 21 May | Affected laptop reimaged | 3 days |
| 23 May | GitHub Enterprise Server signing-key rotation begins; incident confirmed contained | 5 days |

## Root cause: an auto-updated extension handed over a CLI token

The root cause was an editor extension that updated itself. A malicious Nx Console 18.95.0 was [published to the Visual Studio Marketplace as part of a broader supply-chain attack against the Nx ecosystem](https://blog.github.com/security/update-on-the-may-2026-github-security-incident/#what-happened), built to harvest developer credentials. One GitHub employee had Nx Console installed, and, in GitHub's words, "the extension updated automatically to the malicious version."

Nx's own timeline shows how short the window was. The Marketplace [registered the upload at 12:30 UTC and the unpublish at 12:48](https://github.com/nrwl/nx-console/security/advisories/GHSA-c9j4-9m59-847w), and Microsoft's telemetry counted [28 installs](https://nx.dev/blog/nx-console-v18-95-0-postmortem#install-numbers). GitHub's token left at 15:21, about two and a half hours after the unpublish. We infer that the update arrived inside the window and the extension ran later, since pulling a release does not reach copies already installed.

The malware [ran on extension activation and harvested GitHub tokens, `gho_` among them, from places including `~/.config/gh/hosts.yml`](https://nx.dev/blog/nx-console-v18-95-0-postmortem#what-the-malware-does), the file where the `gh` command-line tool keeps its OAuth token. [GitHub says](https://blog.github.com/security/update-on-the-may-2026-github-security-incident/#what-happened) "the attacker used the token to push GitHub Actions workflows to internal GitHub repositories."

Nothing in this step broke a GitHub system. As [GitHub puts it](https://blog.github.com/security/update-on-the-may-2026-github-security-incident/#learnings-to-share), "developer tools and editor extensions run with the same access as the developer."

The post does not name the token's scopes. We infer that it carried the employee's normal write access, since the post describes no escalation step.

## Secret-printing workflows ran in 11 repositories, and audit logs named every secret

The exposed secrets were whatever each attacker workflow was given, and GitHub knows the exact list. [In its words](https://blog.github.com/security/update-on-the-may-2026-github-security-incident/#what-happened), "Audit-log records of the secrets passed to each workflow run allowed us to identify exactly which secrets were exposed".

A GitHub Actions workflow is a YAML file in a repository that defines jobs for GitHub to run. Within minutes of the theft, the attacker [pushed workflows that printed the secrets available to them](https://blog.github.com/security/update-on-the-may-2026-github-security-incident/#what-happened). Then the attacker deleted the workflow runs, which removed their logs. The post does not list the secrets.

The attacker repeated this over the following hours, using the original token and bot-account credentials obtained from the first workflows. The total reached [11 internal repositories](https://blog.github.com/security/update-on-the-may-2026-github-security-incident/#summary). The bot-credential runs went [from 19:57 to 22:55 UTC](https://blog.github.com/security/update-on-the-may-2026-github-security-incident/#timeline), so they started one minute before the OAuth token was revoked and ran for almost three hours after it.

Deleting a run removed the printed output. It did not remove the audit log's record of which secrets the run had received. That record is why GitHub could rotate a known set, not guess. GitHub is now [making it impossible to erase a run's forensic record by deleting the run](https://blog.github.com/security/update-on-the-may-2026-github-security-incident/#what-were-changing).

## About 4,300 repositories copied: why the count moved from 3,800

GitHub's final count is "approximately 4,300 GitHub-internal repositories", [updated from the approximately 3,800 it reported in May](https://blog.github.com/security/update-on-the-may-2026-github-security-incident/#summary) after more forensic analysis. A third figure, 3,566, is the first wave only.

The three numbers are layers of one copy, [per the post](https://blog.github.com/security/update-on-the-may-2026-github-security-incident/#what-happened):

- **3,566:** private internal repositories downloaded as archives between 16:48 and 17:47 UTC on 18 May, plus several more cloned.
- **About 3,800:** the attacker's claim, which GitHub's [May post](https://blog.github.com/security/investigating-unauthorized-access-to-githubs-internal-repositories/) called "directionally consistent with our investigation so far".
- **About 4,300:** the total once further cloning with compromised bot credentials was counted.

The first wave was fast. By our arithmetic, 3,566 archives in 59 minutes is about 60 repositories a minute, or one a second.

The blast radius stopped at GitHub's own estate. GitHub reports [no evidence the attacker accessed customer enterprises, organizations or repositories](https://blog.github.com/security/update-on-the-may-2026-github-security-incident/#impact-to-customers). Some internal repositories did hold a limited amount of customer-provided information, primarily operational and administrative. GitHub notified those customers directly on [10 December 2026](https://blog.github.com/security/update-on-the-may-2026-github-security-incident/#summary).

## Detection fired 84 minutes in, on deletions plus bulk downloads

GitHub detected the attack with an automated rule. It flagged workflow-run deletions together with bulk archive downloads [at 16:45 UTC, "about 85 minutes after the initial compromise"](https://blog.github.com/security/update-on-the-may-2026-github-security-incident/#detection), as the bulk download began. By our count, 15:21 to 16:45 is 84 minutes.

Either signal alone is ordinary: people delete runs, and tools download archives. The pair is not. We infer that the combination is what made the alert specific enough to act on.

The alert did not stop the copy. The download [ran on until 17:47, and the incident response team took over at 17:58](https://blog.github.com/security/update-on-the-may-2026-github-security-incident/#timeline). Its first analysis showed Actions jobs dumping repository secrets with the compromised credential. The OAuth token was revoked at 19:58, two hours after the team engaged.

[Later detections](https://blog.github.com/security/update-on-the-may-2026-github-security-incident/#detection) followed the attacker's later credentials: the bot credentials, an internal automation token and Slack canary tokens. A canary token is a planted fake credential that raises an alert when anyone uses it. On 19 and 20 May, the attacker used exposed tokens to query GitHub's internal API and Slack workspace, and [the canary tokens alerted GitHub](https://blog.github.com/security/update-on-the-may-2026-github-security-incident/#what-happened). Those credentials were revoked and the affected Slack apps removed.

In operator terms, the stolen token hit the control plane: the API that changes things, here repository contents and workflows. GitHub found [no evidence that it reached customers' own repositories](https://blog.github.com/security/update-on-the-may-2026-github-security-incident/#impact-to-customers).

## Containment: revoke, rotate by privilege, pause deploys for eight hours

GitHub contained the incident by treating every secret it could not prove safe as stolen. All secrets [exposed to an affected workflow or present in a copied repository](https://blog.github.com/security/update-on-the-may-2026-github-security-incident/#how-we-responded) counted as compromised. In GitHub's words: "We revoked the stolen token and bot credentials first, then rotated remaining secrets in order of privilege."

The deploy pause is the step the post puts a clock on. Production deployments stopped at 18:57 UTC on 20 May and resumed at 03:13 on 21 May, which is 8 hours 16 minutes by our arithmetic. GitHub [describes it as "about eight hours"](https://blog.github.com/security/update-on-the-may-2026-github-security-incident/#how-we-responded).

The other work ran in parallel, [per the post](https://blog.github.com/security/update-on-the-may-2026-github-security-incident/#how-we-responded):

- **The laptop:** isolated, evidence kept, then reimaged on 21 May. A fleet-wide search for the bad version found one more affected device.
- **The GitHub Enterprise Server signing key:** one copied repository held the private key that signs its update packages. GitHub rotated it out of band, starting 23 May, and published [guidance for administrators to rotate GPG public keys](https://blog.github.com/security/investigating-unauthorized-access-to-githubs-internal-repositories/) on 26 May.
- **Copied source code:** scanned with AI-assisted code scanning. A limited number of vulnerabilities went through normal vulnerability management; none gave an unauthenticated attacker a direct path into a production service.
- **The edge:** the attacker copied load balancer and cache configuration, so GitHub tightened its defences against denial of service.

GitHub confirmed the incident contained on 23 May.

## Which controls held and which did not

Each row's facts are from [GitHub's update](https://blog.github.com/security/update-on-the-may-2026-github-security-incident/); the verdict is ours.

| Control | What it did in this incident | Held? |
|---|---|---|
| Extension auto-update on the laptop | Installed malicious 18.95.0 on its own | No |
| GitHub CLI OAuth token | Worked from attacker infrastructure until revoked at 19:58 UTC, 4 h 37 min after theft | No |
| Workflow run logs | Attacker deleted the runs and their printed secrets | No |
| Audit log of secrets passed to each run | Survived the deletions; named exactly which secrets were exposed | Yes |
| Automated detection (run deletions plus bulk archive downloads) | Fired at 16:45, about 85 minutes in; the download ran to 17:47 | Partly: found it, did not stop it |
| Manual revocation of the OAuth token | Done at 19:58; bot-credential workflows ran 19:57 to 22:55 | Partly: too late for the bot credentials |
| Canary tokens | Alerted on 19 to 20 May when stolen tokens queried the API and Slack | Yes |
| Deploy pause during rotation | About eight hours, 20 to 21 May | Yes, at a cost |
| Boundary around customer data | No evidence of access to customer enterprises, organizations or repositories | Yes |

Every barrier on the attack path failed or acted late. The records held: the audit log and the canaries did their whole job, and the detection rule saw the attack it could not stop. We infer that GitHub could scope the damage precisely because those records were kept somewhere the attacker's credentials could not reach.

## What the incident cost, and who had to act

The update gives no cost in money or staff hours, so we give none. What it does give is time and toil.

- **Deploys:** no production deployments for about [eight hours on 20 and 21 May](https://blog.github.com/security/update-on-the-may-2026-github-security-incident/#how-we-responded).
- **Rotation:** every secret [present in about 4,300 copied repositories, or exposed to a workflow in the 11 affected ones](https://blog.github.com/security/update-on-the-may-2026-github-security-incident/#how-we-responded), treated as compromised. The post gives no count of secrets rotated.
- **Customers:** GitHub Enterprise Server administrators had to [rotate GPG public keys](https://blog.github.com/security/investigating-unauthorized-access-to-githubs-internal-repositories/), because the update-signing key was copied.
- **Review:** because the copied data set was so large, [a third-party firm reviewed it](https://blog.github.com/security/update-on-the-may-2026-github-security-incident/#how-we-responded) for customer information. The final update came on 10 December, more than six months after containment.

The 3 a.m. view is plain. A detection rule raised the alarm 84 minutes in. Nothing healed itself: in the post, every revocation and rotation is a human action. The one thing responders had to avoid was trusting a credential they could not rule out. Hence rotation by privilege and the deploy pause.

## GitHub's response: extension allowlists, automatic token revocation, SHA pinning

GitHub's fixes, [listed in the update](https://blog.github.com/security/update-on-the-may-2026-github-security-incident/#what-were-changing), target each failed row in the table:

- **Extensions:** an allowlist and auto-update controls for VS Code extensions on employee devices.
- **Token revocation:** "We are building automatic revocation of tokens that show anomalous behavior, such as bulk cloning from a new location." We infer that this moves the 19:58 decision from a person to the system.
- **Workflow logs:** a run's forensic record that deleting the run cannot erase.
- **Slack:** GitHub-owned Slack apps limited to trusted networks, so stolen bot tokens cannot be used elsewhere.
- **Actions pinning:** "We have pinned third-party Actions to full commit SHAs across about 1,950 internal repositories", enforced by policy since 10 June.

SHA pinning means a workflow names a third-party Action by its full commit hash, not by a tag the Action's owner can move. It answers a different attack from this one. This attacker wrote new workflows with a stolen token, and by our reading pinning would not have stopped that. We infer GitHub pinned because a poisoned Action release is the same failure as a poisoned extension release: trusted code that changes under you. Nx [made the same change](https://nx.dev/blog/nx-console-v18-95-0-postmortem#what-we-have-changed) after its own incident.

One lesson concerns chat bots. [GitHub warns](https://blog.github.com/security/update-on-the-may-2026-github-security-incident/#learnings-to-share) that "deactivating a Slack app or using “reinstall” in its settings does not change its OAuth token". Rotating it takes a full uninstall and a fresh install.

## What GitHub's update leaves out

The update is specific about times and counts, and quiet on four things a Reader would want.

- **Token scope:** it never says what the GitHub CLI token could do, or why it could push to internal repositories.
- **The secrets:** it says audit logs identified them, but not how many, or of which kinds beyond an internal automation token and Slack bot tokens.
- **Why detection waited for the download:** the first workflows ran at 15:21. The post does not say why pushing a new secret-printing workflow raised no alert before the deletions and downloads at 16:45.
- **Customer numbers:** it gives no count of customers notified.

None of this undercuts the account. It marks where a Reader should not fill gaps with guesses.

## What this makes possible for your own fleet

The useful result is a map of where to spend. Three of GitHub's controls held under real attack, and you can copy each on your own fleet.

1. **Record what each CI run receives, outside the run.** If your CI can log which secrets a job got, keep that log where a deleted job cannot reach it. It turns "rotate everything" into a known list.
2. **Alert on combinations.** Run deletions plus bulk downloads caught this attack. Pick two events that are normal apart and rare together.
3. **Plant canary tokens** where stolen credentials go: CI secrets, chat bots and internal API keys.

Then the barriers. If anyone on your team uses Nx Console, check that 18.95.0 was never installed, and if it was, follow [the Nx advisory](https://github.com/nrwl/nx-console/security/advisories/GHSA-c9j4-9m59-847w) and rotate that machine's credentials. Put editor extensions under the same review as code dependencies.

Start with the records. They are what let GitHub rotate a known list of secrets, not everything it owns, and they keep working on the day the barriers fail.

## Sources

- [Update on the May 2026 GitHub security incident](https://blog.github.com/security/update-on-the-may-2026-github-security-incident/), Alexis Wales, GitHub blog, 10 December 2026
- [Investigation update: GitHub Enterprise Server signing key rotation](https://blog.github.com/security/investigating-unauthorized-access-to-githubs-internal-repositories/), Alexis Wales, GitHub blog, 20 May 2026, updated 26 May 2026
- [Nx Console v18.95.0 postmortem](https://nx.dev/blog/nx-console-v18-95-0-postmortem), Jack Hsu, Nx blog, 21 May 2026
- [Nx Console security advisory GHSA-c9j4-9m59-847w](https://github.com/nrwl/nx-console/security/advisories/GHSA-c9j4-9m59-847w), nrwl/nx-console on GitHub, 18 May 2026

---
# Bulletin from Lead kgszw4cw (GitHub Changelog), picked 2026-12-24.
# published is the pick time in India; lead_published is the Lead's date,
# at most 72 hours before published. A Bulletin is never moved to a Gap
# Day (ADR-0015). Keep draft: true while bulletins_enabled is off.
# verified: is the Author's alone (ADR-0007).
title: "GitHub secret scanning adds CrowdStrike and GoDaddy detectors"
description: "GitHub now flags CrowdStrike and GoDaddy tokens, and enabled push protection blocks seven more token types by default. Nothing needs doing."
tags: ["cloud-and-developer-tools", "github", "secret-scanning", "push-protection"]
published: "2026-12-24T18:43:37+05:30"
verified: 2026-12-24
lead_published: "2026-12-24T00:05:45+05:30"
author: tomas-eklund
source_url: "https://blog.github.com/changelog/2026-12-23-secret-scanning-adds-crowdstrike-and-godaddy-detectors/"
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: event-name.png
# hero_alt: "What the image shows"
---

## What changed

GitHub secret scanning now detects three CrowdStrike and GoDaddy token types, [its changelog said on 23 December 2026](https://blog.github.com/changelog/2026-12-23-secret-scanning-adds-crowdstrike-and-godaddy-detectors/). [CrowdStrike Falcon tokens are detected as `crowdstrike_falcon`, and CrowdStrike CIDs as `crowdstrike_cid`](https://blog.github.com/changelog/2026-12-23-secret-scanning-adds-crowdstrike-and-godaddy-detectors/). GoDaddy personal access tokens are detected as `godaddy_personal_access_token`. [Where push protection is enabled, it now blocks seven more token types by default](https://blog.github.com/changelog/2026-12-23-secret-scanning-adds-crowdstrike-and-godaddy-detectors/), refusing commits that contain them.

## Who is affected and what to do

| Provider | Token type | Change |
|---|---|---|
| CrowdStrike | `crowdstrike_cid` | [New detector](https://blog.github.com/changelog/2026-12-23-secret-scanning-adds-crowdstrike-and-godaddy-detectors/) |
| CrowdStrike | `crowdstrike_falcon` | [New detector](https://blog.github.com/changelog/2026-12-23-secret-scanning-adds-crowdstrike-and-godaddy-detectors/) |
| GoDaddy | `godaddy_personal_access_token` | [New detector](https://blog.github.com/changelog/2026-12-23-secret-scanning-adds-crowdstrike-and-godaddy-detectors/) |
| Buildkite | `buildkite_user_access_token` | [Push-protection default](https://blog.github.com/changelog/2026-12-23-secret-scanning-adds-crowdstrike-and-godaddy-detectors/) |
| Cloudflare | `cloudflare_access_service_token` | [Push-protection default](https://blog.github.com/changelog/2026-12-23-secret-scanning-adds-crowdstrike-and-godaddy-detectors/) |
| Docker | `docker_swarm_unlock_key` | [Push-protection default](https://blog.github.com/changelog/2026-12-23-secret-scanning-adds-crowdstrike-and-godaddy-detectors/) |
| Firebase | `firebase_cloud_messaging_server_key` | [Push-protection default](https://blog.github.com/changelog/2026-12-23-secret-scanning-adds-crowdstrike-and-godaddy-detectors/) |
| Flickr | `flickr_api_key` | [Push-protection default](https://blog.github.com/changelog/2026-12-23-secret-scanning-adds-crowdstrike-and-godaddy-detectors/) |
| GitLab | `gitlab_pipeline_trigger_token` | [Push-protection default](https://blog.github.com/changelog/2026-12-23-secret-scanning-adds-crowdstrike-and-godaddy-detectors/) |
| Siemens | `siemens_code_token` | [Push-protection default](https://blog.github.com/changelog/2026-12-23-secret-scanning-adds-crowdstrike-and-godaddy-detectors/) |

Public repositories get both changes [free](https://blog.github.com/changelog/2026-12-23-secret-scanning-adds-crowdstrike-and-godaddy-detectors/); organization-owned private and internal ones need GitHub Secret Protection. Nothing needs doing. Where push protection is off, we infer nothing is blocked; the new detectors only raise alerts.

## Why it matters

An alert comes after the token reaches Git history, so it must still be rotated. A block stops the commit first. For seven token types, where push protection is on, cleanup becomes a refused commit; we infer some automated commits will now fail. This week, check that push protection is on, and search CI config for these tokens.

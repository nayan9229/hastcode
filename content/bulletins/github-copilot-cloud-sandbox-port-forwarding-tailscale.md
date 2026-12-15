---
# Skeleton from Lead yekin3t2 (GitHub Changelog), picked 2026-12-15.
# published is the pick time in India; lead_published is the Lead's date,
# at most 72 hours before published. A Bulletin is never moved to a Gap
# Day (ADR-0015). Keep draft: true while bulletins_enabled is off.
# verified: is the Author's alone (ADR-0007).
title: "GitHub Copilot cloud sandboxes add port forwarding and Tailscale"
description: "Private port forwarding rolls out in December; a Tailscale link needs a COPILOT_TAILSCALE_AUTH_KEY Agents secret and grants."
tags: ["cloud-and-developer-tools", "github-copilot", "ai-agents", "tailscale"]
published: "2026-12-15T22:48:01+05:30"
verified: 2026-12-16
reviewer: johan-s
lead_published: "2026-12-15T21:12:40+05:30"
author: tomas-eklund
source_url: "https://blog.github.com/changelog/2026-12-15-new-ways-to-build-and-test-with-copilot-in-the-cloud/"
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: event-name.png
# hero_alt: "What the image shows"
---

## What changed

GitHub Copilot cloud sandboxes now have a file browser, a terminal, port forwarding and a Tailscale connection, [GitHub announced on 15 December 2026](https://blog.github.com/changelog/2026-12-15-new-ways-to-build-and-test-with-copilot-in-the-cloud/). A forwarded port gets a private URL that only you can open, after signing in with your GitHub account. Tailscale joins cloud sessions to your private network, so the agent can reach private package registries and staging environments. The file browser views, uploads and downloads sandbox files; the terminal runs commands there.

## Who is affected and what to do

| Feature | Availability | Access and setup |
|---|---|---|
| [File browser](https://blog.github.com/changelog/2026-12-15-new-ways-to-build-and-test-with-copilot-in-the-cloud/) | Generally available | Copilot App, VS Code, github.com |
| [Terminal](https://blog.github.com/changelog/2026-12-15-new-ways-to-build-and-test-with-copilot-in-the-cloud/) | Generally available | github.com, GitHub Mobile, Copilot App |
| [Port forwarding](https://blog.github.com/changelog/2026-12-15-new-ways-to-build-and-test-with-copilot-in-the-cloud/) | Phased rollout in December | Only you can open it |
| [Tailscale](https://blog.github.com/changelog/2026-12-15-new-ways-to-build-and-test-with-copilot-in-the-cloud/) | Generally available | `COPILOT_TAILSCALE_AUTH_KEY` Agents secret |

Anyone running Copilot cloud sessions is affected. Port forwarding rolls out to all Copilot plans, including GitHub Enterprise Cloud with data residency. The changelog names no setup for the file browser, terminal or port forwarding. To connect Tailscale, add the `COPILOT_TAILSCALE_AUTH_KEY` Agents secret to a repository, or set it for the organization and apply it to selected repositories. Then write Tailscale grants, its access rules, naming the resources agent sessions may reach.

## Why it matters

The Tailscale secret puts an agent sandbox on your private network, and the grants decide what it can reach. We infer that an organization-level secret gives every selected repository's sessions the same reach. Before you add it, list the hosts one session needs and grant those alone.

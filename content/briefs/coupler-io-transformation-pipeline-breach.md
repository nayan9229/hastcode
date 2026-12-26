---
# From Lead 7uqlp75x (blog.coupler.io), picked 2026-12-26.
# published is the pick time in India (make daily may move it to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "Coupler.io's security incident: user input reached credentials"
description: "An attacker got through Coupler.io's transformation pipeline and took stored credentials. Isolate the step that handles user input from secrets."
tags: [incidents, security, credentials, coupler-io]
published: "2026-12-26T23:22:24+05:30"
verified: 2026-12-27
author: selin-ardent
source_url: "https://blog.coupler.io/security-incident-dec-2026/"
explainers: [composio-credential-isolation, netflix-ai-agent-sandbox]
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: event-name.png
# hero_alt: "What the image shows"
# Optional: related Explainer slugs and extra sources (title + url).
# related: [metastable-failures]
# sources: [{title: "The page's title", url: "https://example.com/page"}]
---

## What happened

Coupler.io [puts the root cause](https://blog.coupler.io/security-incident-dec-2026/) of its December 2026 security incident in how its data transformation pipeline handled user input. An attacker [registered an ordinary account](https://blog.coupler.io/security-incident-dec-2026/) at 09:21 UTC on 20 December, then ran commands inside the service and took stored connection credentials. Of all registered organizations, Coupler.io [estimates](https://blog.coupler.io/security-incident-dec-2026/) the incident affected about 15%; for about 1.5%, the files accessed may include connection credentials or data. Coupler.io says it is [safe to use](https://blog.coupler.io/security-incident-dec-2026/) with new credentials.

## Why it matters

We infer from the fix that the step that handles user input could reach stored credentials for other companies' systems: the gap [credential isolation](composio-credential-isolation) closes. Coupler.io ["restricted what this part of our service can access"](https://blog.coupler.io/security-incident-dec-2026/); the post does not say how it stored credentials. [Netflix's agent sandbox](netflix-ai-agent-sandbox) closes that gap with a proxy outside the sandbox, so code inside holds no valid credentials.

| When (UTC) | Step | Hours since the theft window's end and start (our arithmetic, rounded) |
|---|---|---|
| 20 Dec, 11:23 to 17:43 | [Pipeline breached; first credentials taken](https://blog.coupler.io/security-incident-dec-2026/) | 0 |
| 21 Dec, 13:49 | [First known use of stolen credentials](https://blog.coupler.io/security-incident-dec-2026/) | 20 to 26 |
| 21 Dec, 17:23 | [Detected](https://blog.coupler.io/security-incident-dec-2026/) | 24 to 30 |
| 21 Dec, 18:14 | [Patch in production](https://blog.coupler.io/security-incident-dec-2026/) | 25 to 31 |

[Revoke every credential Coupler.io held](https://blog.coupler.io/security-incident-dec-2026/#What_you_should_do_now), starting with those that can write or delete data. Search each connected system's logs for [65.108.206.145](https://blog.coupler.io/security-incident-dec-2026/#What_you_should_do_now). [The post says from 21 December](https://blog.coupler.io/security-incident-dec-2026/#What_you_should_do_now); we would start on 20 December, the theft date in its timeline. In your own service, list what the input-handling step can read.

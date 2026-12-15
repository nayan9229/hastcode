---
# Skeleton from Lead dl6jsr6v (support.apple.com), picked 2026-12-15.
# Follows docs/editorial/bulletin-writing-guide.md. published is the pick
# time in India; lead_published is the Lead's date, at most 72 hours before
# published. A Bulletin is never moved to a Gap Day (ADR-0015). Keep
# draft: true while bulletins_enabled is off. verified: is the Author's
# alone (ADR-0007).
title: "iOS 27.3 features: Siri AI app intents and daily usage limits"
description: "iOS 27.3 gives Siri AI app intents and 1,000-item requests, sets daily limits on some AI features and adds Safari Vertical Tabs. Update to get them."
tags: ["os-browsers-and-runtimes", "ios", "siri", "apple-intelligence"]
published: "2026-12-15T23:35:38+05:30"
lead_published: "2026-12-14T13:30:00+05:30"
author: kenji-hallberg
verified: 2026-12-16
source_url: "https://support.apple.com/en-us/149076"
# Optional: the slug of every Explainer the body links, and no other.
# explainers: [raft-leader-election]
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: event-name.png
# hero_alt: "What the image shows"
---

## What changed

[iOS 27.3](https://support.apple.com/en-us/149076), on a page dated 14 December 2026, gives Siri AI 1,000-item requests, multi-accessory Home control and custom app intents in apps such as Messages, Mail and Safari. Safari gains Vertical Tabs and Adaptive Dark Mode; Health is redesigned; iPhone Duo gets lock and unlock options. Where iOS 27.2 said usage limits may apply, 27.3 says [daily limits apply](https://support.apple.com/en-us/149076) to some Apple Intelligence and Siri AI features.

## Who is affected and what to do

| Change | Needs | Daily limit |
|---|---|---|
| [Custom app intents](https://support.apple.com/en-us/149076) | [Siri AI](https://support.apple.com/en-us/149076) | [Can apply](https://support.apple.com/en-us/127901) |
| [1,000-item requests](https://support.apple.com/en-us/149076) | [Siri AI](https://support.apple.com/en-us/149076) | [Can apply](https://support.apple.com/en-us/127901) |
| [Multi-accessory Home control](https://support.apple.com/en-us/149076) | [Siri AI](https://support.apple.com/en-us/149076) | [Can apply](https://support.apple.com/en-us/127901) |
| [Daily usage limits](https://support.apple.com/en-us/127901) | [iCloud+ boost: not China, Brazil, EU, UK, South Korea](https://support.apple.com/en-us/127901) | [Up to 20x with iCloud+](https://support.apple.com/en-us/127901) |
| [Safari Vertical Tabs, Adaptive Dark Mode](https://support.apple.com/en-us/149076) | [None named](https://support.apple.com/en-us/149076) | [Not listed](https://support.apple.com/en-us/127901) |
| [Health redesign](https://support.apple.com/en-us/149076) | [Same iPhones as Siri AI; not mainland China](https://support.apple.com/en-us/149076) | [Not listed](https://support.apple.com/en-us/127901) |
| [iPhone Duo lock and unlock options](https://support.apple.com/en-us/149076) | [iPhone Duo](https://support.apple.com/en-us/149076) | [Not listed](https://support.apple.com/en-us/127901) |

Siri AI needs [an iPhone 15 Pro, 15 Pro Max, or iPhone 16 and later](https://support.apple.com/en-us/149076), outside the EU and mainland China. Chinese (Traditional), Vietnamese, Turkish and Norwegian are its new languages. Update to iOS 27.3. Third-party apps using Apple Foundation Models in Private Cloud Compute [also have daily limits](https://support.apple.com/en-us/127901).

## Why it matters

We infer that an app built on Private Cloud Compute can work at noon and fail by night. Apple's [limits page](https://support.apple.com/en-us/127901) says the cap resets around midnight local time, not what an app's request gets back. Test your over-limit path this week.

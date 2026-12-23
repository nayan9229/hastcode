---
# Skeleton from Lead 6uhjl3o3 (support.apple.com), picked 2026-12-23.
# published is the pick time in India; lead_published is the Lead's date,
# at most 72 hours before published. A Bulletin is never moved to a Gap
# Day (ADR-0015). Keep draft: true while bulletins_enabled is off.
# verified: is the Author's alone (ADR-0007).
title: "iOS 27.3.1 fixes possibly exploited MobileBackup flaw CVE-2026-145459"
description: "iOS and iPadOS 27.3.1 fix a MobileBackup flaw Apple says may have been exploited; its same-day older-line updates do not list it."
tags: ["security", "ios", "ipados", "webkit"]
published: "2026-12-23T09:50:31+05:30"
verified: 2026-12-23
lead_published: "2026-12-21T13:30:00+05:30"
author: nadia-okafor
source_url: "https://support.apple.com/en-us/150281"
---

## What changed

iOS 27.3.1 and iPadOS 27.3.1, [released on 21 December 2026](https://support.apple.com/en-us/150281), fix CVE-2026-145459, a MobileBackup flaw where processing a crafted SQLite database may lead to arbitrary code execution. Apple says the flaw ["may have been exploited"](https://support.apple.com/en-us/150281) against specific targeted individuals on versions before iOS 27.3. The fix restricts the folders where backup processes SQLite databases. CVE-2026-145443, a WebKit flaw through which a website may learn a user's IP address with Private Relay on, and CVE-2026-114015, a boringssl certificate-validation flaw, are fixed in the [same update](https://support.apple.com/en-us/150281).

## Who is affected and what to do

27.3.1 is for iPhone 11 and later and the iPads [Apple lists](https://support.apple.com/en-us/150281). Apple's five advisories, all dated 21 December 2026:

| Release line | CVE-2026-145459 (MobileBackup) | CVE-2026-145443 (WebKit) | CVE-2026-114015 (boringssl) |
|---|---|---|---|
| iOS/iPadOS 27.3.1 | [Listed](https://support.apple.com/en-us/150281) | [Listed](https://support.apple.com/en-us/150281) | [Listed](https://support.apple.com/en-us/150281) |
| iPadOS 26.7.5 | [Not listed](https://support.apple.com/en-us/150282) | [Not listed](https://support.apple.com/en-us/150282) | [Listed](https://support.apple.com/en-us/150282) |
| iOS/iPadOS 18.7.13 | [Not listed](https://support.apple.com/en-us/150283) | [Not listed](https://support.apple.com/en-us/150283) | [Listed](https://support.apple.com/en-us/150283) |
| iPadOS 17.7.12 | [Not listed](https://support.apple.com/en-us/150284) | [Not listed](https://support.apple.com/en-us/150284) | [Listed](https://support.apple.com/en-us/150284) |
| macOS Golden Gate 27.3.1 | [Not listed](https://support.apple.com/en-us/150285) | [Listed](https://support.apple.com/en-us/150285) | [Listed](https://support.apple.com/en-us/150285) |

Apple gives no instruction; we infer two:

- Update every eligible device to 27.3.1.
- Install the older-line updates for the boringssl fix.

The 18.7.13 advisory is silent on whether that line carries CVE-2026-145459. Apple gives no way to check whether a device was compromised.

## Why it matters

We infer that a fleet report counting "latest for this device" as patched will show an [iPhone XS on 18.7.13](https://support.apple.com/en-us/150283) as current, though its advisory never mentions the MobileBackup flaw. This week, flag every device not on 27.3.1, grouped by release line.

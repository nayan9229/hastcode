---
# Skeleton from Lead cjkrl2tk (Chrome Releases), picked 2026-12-19.
# published is the pick time in India; lead_published is the Lead's date,
# at most 72 hours before published. A Bulletin is never moved to a Gap
# Day (ADR-0015). Keep draft: true while bulletins_enabled is off.
# verified: is the Author's alone (ADR-0007).
title: "ChromeOS 16868.42.0 security update fixes CVE-2026-155242"
description: "ChromeOS Stable 16868.42.0 (Chrome 158.0.8127.138) fixes 34 security bugs, two rated Critical. Check the OS build, not the Chrome version."
tags: ["security", "chromeos", "chrome", "use-after-free"]
published: "2026-12-19T21:34:13+05:30"
verified: 2026-12-21
lead_published: "2026-12-19T02:03:17+05:30"
author: nadia-okafor
source_url: "https://chromereleases.googleblog.com/2026/12/stable-channel-update-for-chromeos_0949362430.html"
---

## What changed

ChromeOS [16868.42.0 (Chrome 158.0.8127.138)](https://chromereleases.googleblog.com/2026/12/stable-channel-update-for-chromeos_0949362430.html) fixes CVE-2026-155242, a use-after-free (code using memory after freeing it) in FileAPI that Google rates Critical. Google posted the Stable update on 18 December 2026 at 20:33 UTC. Its [list](https://chromereleases.googleblog.com/2026/12/stable-channel-update-for-chromeos_0949362430.html) holds 34 security fixes: 2 Critical, 30 High, 1 Medium and 1 Low. The second Critical is CVE-2026-147984, an out-of-bounds read in CSS.

## Who is affected and what to do

Every earlier 16868 Stable build is affected. We infer this: the post lists these fixes for 16868.42.0 and names no affected range.

ChromeOS Flex is in the post's title, but its text says only that the update reaches ["most ChromeOS devices"](https://chromereleases.googleblog.com/2026/12/stable-channel-update-for-chromeos_0949362430.html) and lists no models.

- Move every device to 16868.42.0.
- Check the OS build, not the Chrome major version.

## Why it matters

The fix ships inside Chrome 158, not a new major version, so we infer a fleet report that groups devices by Chrome major version can show an unpatched device as current. Only the full platform build separates a patched device from an unpatched one. This week, add the platform build to your device inventory and flag anything below 16868.42.0.

---
# Skeleton from Lead 5znuxnk2 (blogs.windows.com), picked 2026-12-15.
# Follows docs/editorial/bulletin-writing-guide.md. published is the pick
# time in India; lead_published is the Lead's date, at most 72 hours before
# published. A Bulletin is never moved to a Gap Day (ADR-0015). Keep
# draft: true while bulletins_enabled is off. verified: is the Author's
# alone (ADR-0007).
title: "Windows Insider builds drop Legacy BIOS: UEFI only from January 2027"
description: "From early January 2027, Insider builds need UEFI: Legacy BIOS PCs and Hyper-V Generation 1 VMs get none. Released Windows is unaffected."
tags: ["os-browsers-and-runtimes", "windows", "uefi", "hyper-v"]
published: "2026-12-15T23:27:44+05:30"
lead_published: "2026-12-14T05:30:00+05:30"
author: kenji-hallberg
source_url: "https://blogs.windows.com/windows-insider/2026/12/14/announcing-new-builds-for-11-december-2026/"
# Optional: the slug of every Explainer the body links, and no other.
# explainers: [raft-leader-election]
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: event-name.png
# hero_alt: "What the image shows"
draft: true
---

## What changed

From early January 2027, Windows Insider Preview builds support only UEFI firmware, the [Windows Insider Blog said on 14 December 2026](https://blogs.windows.com/windows-insider/2026/12/14/announcing-new-builds-for-11-december-2026/). Devices that boot with Legacy BIOS, Hyper-V Generation 1 virtual machines (VMs) included, [will no longer be offered new builds](https://blogs.windows.com/windows-insider/2026/12/14/announcing-new-builds-for-11-december-2026/). New builds [will not start up on them](https://blogs.windows.com/windows-insider/2026/12/14/announcing-new-builds-for-11-december-2026/) either.

## Who is affected and what to do

[Released versions of Windows are not affected](https://blogs.windows.com/windows-insider/2026/12/14/announcing-new-builds-for-11-december-2026/); only Insider Preview builds change. To check a machine, open System Information (msinfo32): [BIOS Mode "Legacy" means it is affected](https://blogs.windows.com/windows-insider/2026/12/14/announcing-new-builds-for-11-december-2026/). To keep receiving builds, [move to a UEFI device or a Generation 2 VM](https://blogs.windows.com/windows-insider/2026/12/14/announcing-new-builds-for-11-december-2026/).

| Machine | From early January 2027 | Action |
|---|---|---|
| [PC, BIOS Mode "Legacy"](https://blogs.windows.com/windows-insider/2026/12/14/announcing-new-builds-for-11-december-2026/) | [Not offered; new builds will not start](https://blogs.windows.com/windows-insider/2026/12/14/announcing-new-builds-for-11-december-2026/) | [Move to a UEFI device](https://blogs.windows.com/windows-insider/2026/12/14/announcing-new-builds-for-11-december-2026/) |
| [Hyper-V Generation 1 VM](https://blogs.windows.com/windows-insider/2026/12/14/announcing-new-builds-for-11-december-2026/) | [Not offered; new builds will not start](https://blogs.windows.com/windows-insider/2026/12/14/announcing-new-builds-for-11-december-2026/) | [Use a Generation 2 VM](https://blogs.windows.com/windows-insider/2026/12/14/announcing-new-builds-for-11-december-2026/) |
| [UEFI PC or Generation 2 VM](https://blogs.windows.com/windows-insider/2026/12/14/announcing-new-builds-for-11-december-2026/) | [Keeps flighting](https://blogs.windows.com/windows-insider/2026/12/14/announcing-new-builds-for-11-december-2026/) | None |
| [Released Windows](https://blogs.windows.com/windows-insider/2026/12/14/announcing-new-builds-for-11-december-2026/) | [Not affected](https://blogs.windows.com/windows-insider/2026/12/14/announcing-new-builds-for-11-december-2026/) | None |

## Why it matters

We infer the cost lands in test labs, not production fleets: older PCs kept for compatibility testing and VM templates built as Generation 1. The post says the change ["applies to future Windows releases only"](https://blogs.windows.com/windows-insider/2026/12/14/announcing-new-builds-for-11-december-2026/) but names none, so a report that ties Legacy BIOS to a specific release goes beyond it. Before January, run msinfo32 on every Insider machine and list your Generation 1 VMs.

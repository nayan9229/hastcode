---
# Bulletin template (ADR-0015). `make lead KIND=bulletin` writes it as a
# skeleton at content/bulletins/<slug>.md, only from a dated Lead at most
# 3 days old; to start by hand, copy it there on a branch. Follow
# docs/editorial/bulletin-writing-guide.md. Replace every TODO(author)
# line: a production build fails while one is left. Keep draft: true:
# while site.yaml's bulletins_enabled is false, a production build fails
# on any Bulletin that is not a draft (bulletins-off). A Bulletin takes its
# beat's House Byline from site.yaml bylines.bulletins (ADR-0021); on a
# beat mapped to none it is credited to HastCode, the Publisher, and has no
# author line. It has no kind, vertical or reviewed. `verified:` and
# `reviewer:` are written by the Author's Release alone, once a Reviewer
# has checked every claim against its Source (ADR-0007, ADR-0021); an
# agent never writes them.
# Scope (ADR-0020): what changed in a product, platform or specification,
# whether or not the Reader has anything to do. Never funding, layoffs,
# earnings, acquisitions, court rulings, government policy, people stories,
# deals or gadgets.
title: "TODO(author): {product} {version or change}: what changed, in a few words"
description: "TODO(author): one sentence, 150 characters at most: what changed and what the Reader should do, or that nothing needs doing."
tags: ["TODO(author): the beat tag (security, cloud-and-developer-tools, os-browsers-and-runtimes, ai-platforms or standards-and-protocols), then one to three lower-case tags"]
published: "TODO(author): RFC 3339 in India time, at most 3 days after the Lead, e.g. 2026-11-24T09:30:00+05:30"
lead_published: "TODO(author): the Lead's date, when the document the Bulletin reports was published, RFC 3339 with its offset, e.g. 2026-11-23T18:00:00+05:30"
author: "TODO(author): the beat's House Byline slug, from site.yaml bylines.bulletins (make lead writes it); delete this line on a beat mapped to none"
source_url: "TODO(author): the one first-party document the Bulletin reports: the release, advisory, changelog, deprecation notice, root-cause report or specification"
# Optional: the slug of every Explainer the body links, and no other.
# explainers: [raft-leader-election]
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: event-name.png
# hero_alt: "What the image shows"
draft: true
---

## What changed

TODO(author): the facts of the document in our own words, linked to it. Name the product, the versions or identifiers, and the date with its time zone. Two to four sentences.

## Who is affected and what to do

TODO(author): who runs the affected versions or settings, and the action the document gives. Say what to patch, upgrade or migrate, by when, and any workaround it names. When there is nothing to do, say who is affected and who can ignore it.

## Why it matters

TODO(author): our own analysis in two or three sentences, never the document restated. Say what the change means for a Reader's systems. Link an Explainer that teaches the idea when one fits.

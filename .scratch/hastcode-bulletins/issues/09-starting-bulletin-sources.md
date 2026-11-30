# 09: Starting Bulletin Sources

**What to build:** Intake lists Bulletin Leads across all five beats from the starting Sources the Author approved (grilling Q13): CISA KEV, GitHub Advisory Database (reviewed), Chrome Releases, AWS Security Bulletins (security); GitHub Changelog (cloud and developer tools); the release feeds already in the Source Watchlist for Go, Node, Python, Kubernetes and the like, reused (OS, browsers and runtimes); one official AI-platform changelog chosen from research §2.2 (AI platforms); IETF Last Call and EU Digital Strategy (standards and regulation). Before each is added, its terms of use are read from its own page and recorded in its `terms` note, with the date; a Source whose terms forbid this use is left out and named in the ticket. Spec: `../spec.md` (stories 40–41, 46).

**Blocked by:** 07 (`make lead KIND=bulletin` and the Source Watchlist), 08 (Intake reads CISA KEV and GitHub Advisories)

**Status:** resolved

- [x] Each starting Source is in the Source Watchlist as kind `bulletin` with its beat and a dated `terms` note quoting or citing its own terms page; reused runtime feeds gain a beat without changing how they feed Briefs
- [x] The AI-platform changelog is named, with why it was chosen and its terms
- [x] Any Source left out is listed in a Comments note with the reason
- [ ] One live, read-only `make intake` run lists at least one Bulletin Lead per beat that had new items; the counts are recorded in a Comments note (no Piece is drafted)
- [x] The watchlist check passes; `make test` passes

## Comments

**Sources added, 2026-11-24** (branch `impl/b09`; one commit per Source, as `sources.yaml` asks). Every terms page was read that day on the Source's own site; robots.txt was read too and allows every feed path used. Verdict "allowed" means the terms do not forbid Intake reading the feed and a Bulletin stating the facts in our own words with a link and at most a short credited quote; none of them licenses copying the text beyond what the note says.

| Source | Beat | Terms read | Verdict |
|---|---|---|---|
| CISA Known Exploited Vulnerabilities (JSON, `cisa-kev`) | security | KEV licence file: CC0 1.0, "You may use this data in any legal manner"; no CISA logo or DHS seal | allowed |
| GitHub Advisory Database (JSON, `github-advisories`, `ecosystems: [go, npm, pip, maven, rust]`) | security | github/advisory-database: CC-BY 4.0 (credit GitHub); API under GitHub ToS §H | allowed |
| Chrome Releases (`?redirect=false`, to stay on Google's HTTPS host instead of a plain-HTTP FeedBurner redirect) | security | Google Terms of Service (effective 2026-07-30): automation barred only against robots.txt | allowed |
| GitHub Changelog | cloud-and-developer-tools | GitHub ToS (effective 2026-04-27) and Acceptable Use Policies §7 | allowed on a reading the Author should confirm (below) |
| Google DeepMind blog | ai-platforms | Google Terms of Service, as Chrome Releases | allowed |
| IETF Last Call | standards-and-regulation | IETF Trust Legal Provisions 5.0 §3.c: in full unmodified, or attributed unmodified portions | allowed |
| EU Digital Strategy | standards-and-regulation | its legal notice (last update 2026-01-19): CC BY 4.0, credit and changes indicated | allowed |
| Go blog, Rust blog, Python Insider, Node.js releases, Kubernetes releases (reused, still `kind: brief` with their Vertical) | os-browsers-and-runtimes | go.dev/copyright (CC BY 4.0); rust-lang.org licences (Apache 2.0 / MIT); blog.python.org footer (CC BY-NC-SA 3.0, non-commercial: no reuse of its text beyond a short quote); GitHub ToS §H and §D.5 for the two release Sources | allowed |

**GitHub Advisories ecosystems:** go, npm, pip, maven, rust, the languages the site covers (GitHub's identifiers). The Author may change this list; it is the `ecosystems:` line of that entry.

**AI-platform changelog: Google DeepMind blog** (https://deepmind.google/blog/rss.xml). None of research §2.2's AI rows is a changelog in the strict sense; this one is closest. Its posts are mostly Gemini models and APIs becoming available (for example "Gemini 4 Carbon is now available", 2026-11-10), things a Reader adopts or migrates to. It had 14 posts in 30 days, all dated, and sends an ETag. Google's Terms bar automation only against robots.txt, which allows the feed. Not chosen:
- OpenAI News: about 100 posts a month, mostly company news. Its Terms of Use (effective 2026-01-01) also cover its websites and forbid "Automatically or programmatically extract data".
- Anthropic: no feed (404).
- Hugging Face blog: mostly community and library tutorials.
- NVIDIA Newsroom: corporate press releases, which ADR-0015 puts out of scope.

**Left out: AWS Security Bulletins** (https://aws.amazon.com/security/security-bulletins/rss/feed/). The AWS Site Terms (https://aws.amazon.com/terms/, last updated 2025-06-04) grant "a limited license to access and make personal use of the AWS Site". They exclude "any resale or commercial use of the AWS Site or its contents", any derivative use, and "any use of data mining, robots, or similar data gathering and extraction tools". A Bulletin on an ad-funded site, built from a feed Intake polls, is all three. The bulletins page links "Subscribe to the RSS Feed", but that grants nothing beyond the Site Terms. The security beat still has KEV, GitHub Advisories and Chrome Releases. If the Author reads the RSS link as permission, the entry is ready to paste: `name: AWS Security Bulletins`, `site: https://aws.amazon.com/security/security-bulletins/`, `feed: https://aws.amazon.com/security/security-bulletins/rss/feed/`, `kind: bulletin`, `beat: security`, a `terms` note quoting the clause above, and a `reason`. **For the Author:** the same Site Terms govern three Sources already in the Watchlist: AWS Architecture Blog, AWS Database Blog and AWS Health Dashboard. This ticket did not change them.

**GitHub Changelog, the reading taken.** GitHub's Acceptable Use Policies §7 allow scraping ("extracting information from our Service via an automated process, such as a bot or webcrawler") only for research or archives. GitHub's terms set no personal-use limit on its public pages, unlike AWS. The changelog page itself offers this RSS feed ("Copy RSS feed URL"), and Intake reads only that feed, not the pages. I counted reading the offered feed as subscription, not scraping. The Watchlist already reads two github.blog feeds the same way: GitHub Engineering and GitHub availability reports. If the Author disagrees, remove the entry; the cloud-and-developer-tools beat then needs another Source from research §2.2.

**Live run, 2026-11-24 09:25 UTC (14:55 IST).** One `make intake` from the `impl/b09` worktree, with `INTAKE_STATE` set to a fresh scratch directory, no `.env` and no `GITHUB_TOKEN`. It wrote nothing but that directory; no Lead was picked and no Piece drafted. It printed "248 new Leads, 248 open" and "new by kind: … brief 25, bulletin 70". Every GitHub-backed Source failed with `GITHUB_TOKEN is not set`, as expected: GitHub Advisory Database, Node.js releases and Kubernetes releases, plus etcd, Valkey, Envoy, vLLM and PyTorch releases, which name no beat. KEV recorded its 1,792 entries: 13 listed, the rest `too-old`. Feed or JSON Sources that failed: none. Undated items: none.

Open Leads per beat in that run. "≤ 72 h" counts Leads dated at most 72 hours before the run, which a `KIND=bulletin` pick can take now.

| Beat | Leads listed | ≤ 72 h | By Source |
|---|---|---|---|
| security | 38 | 7 | KEV 13, Chrome Releases 25, GitHub Advisory Database failed (no token) |
| cloud-and-developer-tools | 10 | 4 | GitHub Changelog 10 |
| os-browsers-and-runtimes | 4 | 0 | Rust blog 3, Python Insider 1, Go blog 0 (nothing in 14 days), Node.js and Kubernetes releases failed (no token) |
| ai-platforms | 8 | 1 | Google DeepMind blog 8 |
| standards-and-regulation | 14 | 2 | IETF Last Call 11, EU Digital Strategy 3 |

Every beat had new items, and every beat listed at least one Lead. The four os-browsers-and-runtimes Leads are `kind: brief` Leads carrying the beat, so they need `KIND=bulletin` at the pick; none was within 72 hours on this run. Chrome Releases is the loudest Source (25 Leads, every channel and platform). Its Dev, Beta and iOS posts rarely carry a Reader action, and unpicked Leads expire after 7 days.

**2026-11-24, resolved; the live-run box is left for the Author.** Merged as `b20f2fa` ("Merge 09: Starting Bulletin Sources"); the work is one commit per Source (`8b70ec4`, `86c2db8`, `84861a6`, `43328cc`, `e1a0c3b`, `c1ea385`, `b2450ff`, `adfc87c`) and `8e4edea` (docs). Review fix: `c412e6c` (the KEV `terms` note adds cve.org's Terms of Use, read 2026-11-24). Checked at `66f6118`: `sources.yaml` holds the seven Bulletin Sources as `kind: bulletin`, each with a beat and a dated `terms` note; the five reused runtime feeds keep `kind: brief` and their Vertical and gain `beat: os-browsers-and-runtimes`; `TestLoadWatchlist_TheCommittedWatchlistPasses` and `TestLoadWatchlist_TheCommittedWatchlistHasASourceOnEveryBeat` pass; `make test` passes. The live-run box stays unticked: the 2026-11-24 run listed Leads on all five beats, but it had no `GITHUB_TOKEN`, so the GitHub Advisory Database, Node.js releases and Kubernetes releases were never read. Only the Author can run `make intake` with the token (ticket 13); add its per-beat counts here and tick the box then. Two questions above stay open for the Author: AWS Security Bulletins, left out under the AWS Site Terms (which also govern the three AWS Sources already watched), and the reading that lets GitHub Changelog's RSS feed in.

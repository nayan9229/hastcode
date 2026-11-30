# A technology-news section: inputs, volume and bylines

Research for hastcode.com. The question is the Author's: "add new section for the news related to technology. Do the hard research what will be input source and how many article can go along with current articles. Add 5 new user with its details persona pages and news will be publish by those users."

Researched **2026-11-24** (IST). Three research passes (input sources, volume, bylines) were merged into this note; claims the passes disagreed on were re-checked.

**Verification (2026-11-24):** an adversarial pass checked 46 groups of load-bearing claims (over 60 individual claims): every TL;DR number, the legal texts, the Google and AdSense quotes, the 76 feed and API URLs in §2.2–§2.6 (re-fetched once each; statuses all matched) and the §2.7 robots and terms, the volume maths, and the repo counts, recomputed from `content/` frontmatter and every `fact-checker:` line. It fixed 27 claims: 7 wrong numbers (the feed count, the AWS What's New rate, the KEV 90-day count and vendors, four truncated-feed spans), 2 outdated by the 00:44 IST commit `25e65e5` (the "run in progress", and the claim tables' scope), 12 overstated, imprecise or mislabelled, 3 quotes reworded to the source's exact text, 2 upgraded after a successful read (PIB terms; the Bombay order on Rules 7 and 16), and 1 robots.txt reading. Nothing fabricated was found: every [P] quote checked was on its page, and the three reworded ones only paraphrased inside quotation marks. Labels: **[P]** primary (the owner's own page, a statute, spec, official guidance or a publisher's own standards page), **[observed]** what a live request, the repo or `git` returned on the access date, **[S]** secondary, **[inferred]** our deduction, **[opinion]** a recommendation, **[unverified]** the owner's page could not be read. Repo files are cited by path. This is not legal advice: the law sections quote what the texts say.

Builds on, and does not repeat: [GLOSSARY.md](../../GLOSSARY.md), [ADR-0005](../adr/0005-repo-profiles-as-an-explainer-kind-with-a-fetched-fact-pack.md), [ADR-0007](../adr/0007-content-intake-produces-leads-not-pieces.md), [ADR-0009](../adr/0009-daily-drafting-is-automated-the-author-verifies.md), [ADR-0010](../adr/0010-two-pieces-a-day-enforced-by-the-build.md), [ADR-0012](../adr/0012-gap-days-backfilled-by-make-daily-released-by-make-release.md), [ADR-0014](../adr/0014-no-ai-note-is-published.md) (status: proposed), [content-source-intake.md](content-source-intake.md) (77 verified first-party feeds; its §3 Google policies, §4 copyright and §5 polling still apply), [google-news-discover-requirements.md](google-news-discover-requirements.md), [ad-rpm-tech-audience.md](ad-rpm-tech-audience.md), [traffic-growth-ethical-channels.md](traffic-growth-ethical-channels.md), [persona-inspiration-cleo-abram.md](persona-inspiration-cleo-abram.md), [sources.yaml](../../sources.yaml), [editorial-policy.md](../../content/pages/editorial-policy.md), [mira-vance.md](../../content/authors/mira-vance.md), [house-byline-voice.md](../editorial/house-byline-voice.md), [brief-writing-guide.md](../editorial/brief-writing-guide.md), and the ten `.scratch/daily/*/review-queue.md` files.

---

## TL;DR

- **What the section would be [opinion].** A news item would be a short, dated report of one first-party document: a release, security advisory, changelog, filing or regulator's decision. It says what changed, who is affected and what the Reader should do, and every claim links to that document. It is wider than a Brief: it may cover security, platforms, standards and regulation, and it need not link an Explainer. Like a Brief, it is never original reporting and never built on other outlets. GLOSSARY says Brief "_Avoid_: News", so the term and the section's name are decisions for the Author (§1).
- **Input sources: there is plenty of supply.** Beyond the 47 Sources in `sources.yaml`, about 70 more feeds and APIs answered live on 2026-11-24, almost all first-party: 72 URLs in §2.2–§2.6 returned 200, two of them stale [observed, re-fetched by the verifier]. They cover security (CISA KEV, the GitHub Advisory Database, vendor PSIRTs), company newsrooms, cloud changelogs, OS and browser releases, AI labs, standards bodies and regulators. Several of the best are JSON APIs, which `make intake` cannot read yet (§2).
- **Some inputs must never reach the drafter.** Google News RSS, Lobsters and Reddit forbid or block automated use. Y Combinator's terms forbid scraping Hacker News, so read it only through its official API [inferred]. AP's and Thomson Reuters' terms forbid reuse without consent, and AP's forbid copy being "rewritten"; PTI's terms could not be read [unverified]. At most, these are pointers a human follows to the first-party page (§2.7, §2.8).
- **Volume: the Author's time is the limit, not the cap.** Since the cap began on 2026-10-30 there have been 34 Pieces in 25 days, 68% of what the cap allows. Seven days had no Piece, and one Brief expired before release [observed]. A Brief-sized news item carries a median of 22 claims to verify (n=11) [observed]. Google uses site-wide signals and presumes new pages "match the overall quality of other pages on the domain" [P], so a `/news/` folder does not keep news pages apart from the Explainers [inferred] (§3).
- **How many a day [opinion].**
  - Start with none until the Author has logged verification time for 14 days.
  - Then publish at most **1 news item a day**, inside a hard total of 3 Pieces a day. That needs a new ADR amending ADR-0010 and ADR-0012, and news is never backfilled.
  - Allow 2 a day only after 90 days, and only if four straight weeks meet the trigger metrics.
  - 5 or 10 a day is not supported by any capacity figure (§3.8).
- **Five invented people: no.** Google says "Fabricating creator profiles (such as by using AI-generated headshots, made-up names, or false credentials …) is a form of deception". Its raters mark such pages Lowest, and AdSense bars misrepresenting "the content creator". The Editorial Policy already promises "We never present an invented person as real, and never give the byline invented credentials or photos" (§4).
- **The byline answer [opinion].** Publish news now under one byline: Mira Vance, or HastCode credited as the publisher. Five *disclosed* house bylines are allowed, but only with:
  - an ADR and glossary changes;
  - a visible "(house byline)" next to each name;
  - no faces and no invented biographies.

  They add no expertise and no verification capacity. Real contributors are the only route to real expertise signals, and only on Pieces they write themselves (§4.5).
- **Calling it "News" may bring in India's IT Rules 2021, Part III.** These apply to a "publisher of news and current affairs content" that operates in India (a physical presence there) or "conducts systematic business activity of making its content available in India" (Rule 8(2)). The duties include telling the Ministry within 30 days, naming a Grievance Officer based in India on the site, joining a self-regulating body and publishing a monthly compliance report. In 2021 the Bombay High Court stayed Rule 9(1) and 9(3) as interim relief; whether that stay still operates is unverified. Ask a lawyer before launching anything labelled "news" (§4.7).

### How the three findings were merged

1. **Brief claim counts.** The sources pass reported n=10, an average of 22.2 claims and an 18% fix rate. The volume pass reported n=11, a median of 22, a mean of 21.9 and 20%. Our re-count of every `fact-checker:` line kept **n=11: 241 claims, median 22 (17–28), mean 21.9, 48 fixed (19.9%), 2 removed** [observed]. The n=10 count missed the 2026-11-18 Brief, because its line reads "222 words (recounted by the build's `brief-length` counter …)".
2. **The size of `sources.yaml`.** The sources pass said 49 Sources with 13 incident feeds. The file holds **47**: 36 Vertical Sources (6 per Vertical) plus 11 incident feeds, as its header says ("6 Sources per Vertical plus the 11 incident feeds"). 12 of the 47 are `kind: brief` [observed]. We kept 47.
3. **What binds first, the cap or the Author's time.** The sources pass said "the cap, not supply or verification, binds first". The volume pass showed the cap is 68% used, with 7 empty days and one expired Brief. If the cap bound first, every day would have two Pieces. **We kept the volume reading: the Author's verification time binds first** [inferred from the observed pace].
4. **"No drafts pending."** That was true when the volume pass ran. At 00:36–00:40 IST on 2026-11-24 four new `draft: true` Explainers appeared from a second 2026-11-23 run (`20261123-184850`). That run has since finished: commit `25e65e5` at 00:44 IST added the four drafts and appended them to `.scratch/daily/2026-11-23/review-queue.md` [observed: `git log`, verifier]. The pace figures below count live Pieces only, and the claim figures cover the 35 drafts before that run (§3.2, Open question 12).
5. **IT Rules Rule 9.** The sources pass listed Rule 9(1) as a duty. The bylines pass found the Bombay High Court's interim stay. We read the order text ourselves: "as an interim relief on the petitions, we direct stay of operation of sub-rules (1) and (3) of Rule 9 of the 2021 Rules", digitally signed 14 Aug 2021 [P, order as hosted at https://indiankanoon.org/doc/89846076/]. Both findings are kept: the text imposes the duty, and the stay's status today is unverified.

---

## 1. What "News" would be at HastCode, and how it differs from a Brief

### 1.1 What the repo already says [observed]

- **Brief** (GLOSSARY): "A short, dated commentary on something that just happened in tech, with the architectural 'why it matters', linking into Explainers. Curated from public sources; never original reporting." _Avoid_: "News, article, update, digest".
- **The Brief rules** ([brief-writing-guide.md](../editorial/brief-writing-guide.md)):
  - the Lead is "at most 3 days (72 hours) old";
  - "At most 250 words";
  - "Exactly two sections", `## What happened` and `## Why it matters`;
  - "Why it matters" is "HastCode's own analysis" and at least as long as "What happened";
  - at least one Explainer link, enforced by `brief-explainer-link`. The guide adds: "Every Brief needs an Explainer to point at, so Brief volume follows Explainer volume (ADR-0007)."
- **Editorial Policy, Sources**: "First-party public sources only … We do not build on other outlets' summaries, rumours, leaks or private information."
- **CLAUDE.md** describes the site as "tech news + architecture explainers". So Briefs are already HastCode's tech news. The request widens them: more beats, more items, more bylines.
- **Where supply is lost today.** Across the first 10 daily runs, 249 Leads were rejected (the second 2026-11-23 run rejected 17 more). About 42 were rejected because "no live Explainer teaches" the lesson, and about 52 because no cause had been published [observed, review queues, counted by the volume pass; the 249 re-counts exactly, but the two reason counts are keyword estimates: the verifier's re-count found 44 and 43–69 depending on the words matched]. Dropping the Explainer-link rule would add about 4 candidates per run. The cause-less ones would be thin pages (§3.5).

### 1.2 A proposed definition [opinion]

**News item** (a working name; §1.3 covers the term): a short, dated report of one first-party document that changes what a working engineer should know or do. It says what changed, who is affected and what to do, and links every claim to that document. It is never original reporting and never built on another outlet's coverage.

| | Brief (today) | News item (proposed) |
|---|---|---|
| Lead | First-party, at most 72 h old | Same |
| Length | At most 250 words | At most 250 words (keeps the claim load about 22, §3.2) |
| Sections | What happened / Why it matters | What changed / Who is affected and what to do / Why it matters (one line linking an Explainer when one exists) |
| Explainer link | Required | Optional. Without it, the "what to do" section carries the unique value Google asks for (§2.9 rule 6) |
| Beats | The six Verticals | The six Verticals, plus Security and Frontend (already "Planned" Verticals in GLOSSARY), and possibly platforms, standards and regulation (decision 2) |
| Source types | Engineering blogs, release feeds, incident pages | Adds advisories (KEV, GHSA, PSIRTs), changelogs, newsrooms, filings, regulators' releases, standards drafts |
| Never | Other outlets, rumours, leaks | Same; plus no wire copy and no story whose only record is press coverage |
| Date shown | Date only (§3.6) | Date and time, as Google News asks |
| Backfill | Never (ADR-0012) | Never |

What this excludes, by design [inferred]: scoops, "sources say" stories, layoffs or deals reported only by newspapers, and anything without a first-party document. That is a large share of mainstream tech news.

### 1.3 The glossary conflict to resolve

GLOSSARY lists "News" under Brief's _Avoid_. There are three ways out, and each needs the domain-modeling skill (GLOSSARY change, and an ADR if the kind is new) [opinion]:

1. **Widen Brief.** Keep one kind, and let a Brief skip the Explainer link when it has a "what to do" section. This is the smallest change. It weakens the guide's defence against "mainly summarizing" (the guide's own words).
2. **Add a new kind with its own term**, one that is not on any _Avoid_ list. Brief's list already rules out "update" and "digest"; candidates are "Bulletin" or "Dispatch" [opinion]. Brief keeps its Explainer-link rule.
3. **Use "News" as the section label only**, while the term stays something else. The glossary still has to say so, because "News" is listed as a word to avoid.

The section label also matters outside the codebase [inferred]:
- Google News asks for "labeling to indicate the article type, for example Opinion or News" (§3.6).
- India's IT Rules define "news and current affairs content" by what the content is, not by what it is called. Even so, a section called "News" makes it harder to argue that the site is not a news publisher (§4.7).

---

## 2. Input sources

**Method [observed].** Every URL in this section was fetched on 2026-11-24 IST (about 19:00 UTC on 2026-11-23) with `curl -sL --compressed` and the generic User-Agent `Mozilla/5.0 (compatible; feed-check/1.0)`, or with WebFetch where noted.
- **Cadence** is counted from each feed's own item dates. "Truncated" means every item the feed holds falls inside a short window.
- **Terms**: "not checked" means no statement was found or fetched, so assume all rights reserved [inferred].
- **Beat** codes: SEC security, PLAT platforms and companies, CLOUD cloud and dev tools, OSB OS and browsers, AI AI labs, STD standards and governance, REG regulation and filings, INC incidents.

### 2.1 What `sources.yaml` watches today, and the gaps

`sources.yaml` holds 47 Sources [observed]: 6 per Vertical, plus 11 incident feeds. Its news-like Sources are:
- project release feeds: etcd, Valkey, Envoy, Kubernetes, vLLM, PyTorch, Node;
- project blogs: Go, Rust, Python Insider, PostgreSQL news;
- the RFC Editor feed;
- status pages.

It deliberately leaves out "AWS What's New, Google Cloud blog, Azure updates (firehoses of 20-75 items a week that would bury the Author …)" and the "CNCF blog (mostly member-vendor posts)" (its own comments). Security and Frontend are only "Planned" Verticals (GLOSSARY).

| Beat | Watched today | Missing for a news section [inferred] |
|---|---|---|
| Security | none (the Kubernetes CVE feed appears only in the research table) | CISA KEV and advisories, GHSA, NVD/CVE, vendor PSIRTs (MSRC, Cisco, AWS, Chrome, Apple, Android, Mozilla), CERT/CC, NCSC, CERT-In |
| Platforms and companies | engineering blogs (first-party for their *systems*, not for corporate news) | newsrooms: Microsoft Source, Google Keyword, Apple Newsroom, Meta Newsroom, NVIDIA, OpenAI News |
| Cloud and dev tools | AWS Architecture and Database blogs, HashiCorp | AWS What's New / News Blog / Security Bulletins, GCP release notes, Azure updates, GitHub Changelog, VS Code, .NET, TypeScript, Docker |
| OS and browsers | none | Chrome Releases, WebKit, Mozilla, Android Developers, Windows, Apple Developer releases, kernel.org, Ubuntu |
| AI labs | vLLM, PyTorch, Google Research, Meta ML | OpenAI News, Google DeepMind, Hugging Face, AI status pages (OpenAI, Claude) |
| Standards and governance | RFC Editor | IETF Last Call, IETF blog, W3C, Unicode, ICANN, LF/CNCF/Apache/PSF/OpenSSF announcements |
| Regulation and filings | none | SEC (press and EDGAR), EC Press Corner and Digital Strategy, FTC, DoJ Antitrust, CMA, NIST, MeitY/PIB, CCI |

### 2.2 Company newsrooms, product, changelog and release feeds

| Source | Type | Feed URL | Status 2026-11-24 [observed] | Cadence [observed] | Terms | Beat |
|---|---|---|---|---|---|---|
| AWS What's New | product firehose | https://aws.amazon.com/about-aws/whats-new/recent/feed/ | 200 RSS | 100 in about 4 d (truncated: 19 Nov 21:51 to 23 Nov 19:03 UTC), about 26 a day | AWS Site Terms: "limited license to access and make personal use" ([content-source-intake.md](content-source-intake.md) §1.1) | CLOUD (filter hard) |
| AWS News Blog | vendor announcements | https://aws.amazon.com/blogs/aws/feed/ | 200 RSS | 8 in 30 d | as above | CLOUD |
| AWS Security Bulletins | PSIRT | https://aws.amazon.com/security/security-bulletins/rss/feed/ | 200 RSS | 37 in 21 d | as above | SEC |
| Google Cloud release notes | changelog | https://cloud.google.com/feeds/gcp-release-notes.xml (redirects to docs.cloud.google.com) | 200 Atom | 28 in 30 d | not checked | CLOUD |
| Google Cloud blog | vendor blog | https://cloudblog.withgoogle.com/rss/ | 200 RSS | 20 in about 5 d (truncated) | not checked | CLOUD |
| Azure updates | product firehose | https://www.microsoft.com/releasecommunications/api/v2/azure/rss | 200 RSS | 195 in 30 d | not checked | CLOUD |
| Microsoft Source | corporate newsroom | https://news.microsoft.com/source/feed/ | 200 RSS | 10 in about 3 d (truncated) | not checked | PLAT |
| Official Microsoft Blog | corporate | https://blogs.microsoft.com/feed/ | 200 RSS | 6 in 30 d | not checked | PLAT |
| Google, The Keyword | corporate | https://blog.google/rss/ | 200 RSS | 20 in about 5 d (truncated) | not checked | PLAT |
| Google Developers Blog | developer | https://developers.googleblog.com/rss/ | 200 RSS, **items carry no dates** | n/a | not checked | CLOUD |
| Apple Newsroom | corporate (includes retail and marketing) | https://www.apple.com/newsroom/rss-feed.rss | 200 Atom | 17 in 30 d | not checked | PLAT |
| Apple Developer News | developer | https://developer.apple.com/news/rss/news.rss | 200 RSS | 11 in 30 d | not checked | OSB |
| Apple Developer Releases | OS and SDK releases | https://developer.apple.com/news/releases/rss/releases.rss | 200 RSS | 24 in 30 d | not checked | OSB |
| Meta Newsroom | corporate | https://about.fb.com/feed/ | 200 RSS | 10 in 7 d (truncated) | not checked | PLAT |
| GitHub Changelog | changelog | https://github.blog/changelog/feed/ | 200 RSS | 10 in 4 d (truncated) | not checked | CLOUD |
| GitHub blog (all) | corporate | https://github.blog/feed/ | 200 RSS | 10 in 16 d | not checked | CLOUD |
| GitHub Security blog | security research | https://github.blog/security/feed/ | 200 RSS | 1 in 30 d, 7 in 90 d | not checked | SEC |
| Chrome Releases | browser releases (security fixes listed) | https://chromereleases.googleblog.com/feeds/posts/default (redirects to feeds.feedburner.com) | 200 Atom | 25 in 9 d | not checked | OSB, SEC |
| Chrome for Developers blog | browser | https://developer.chrome.com/static/blog/feed.xml | 200 RSS | 0 in 30 d (newest 2026-10-07) | not checked | OSB |
| Mozilla blog | browser vendor | https://blog.mozilla.org/en/feed/ | 200 RSS | 6 in 30 d | not checked | OSB |
| Mozilla Hacks | browser engineering | https://hacks.mozilla.org/feed/ | 200 RSS, **stale** (newest 2026-08-24) | 0 in 90 d | not checked | n/a |
| WebKit blog | browser engine | https://webkit.org/feed/ | 200 RSS | 7 in 30 d | not checked | OSB |
| Android Developers blog | OS | https://android-developers.googleblog.com/feeds/posts/default (redirects to developer.android.com/static/blog/atom.xml) | 200 Atom | 16 in 30 d | not checked | OSB |
| Windows blog | OS | https://blogs.windows.com/feed/ | 200 RSS | 10 in 14 d | not checked | OSB |
| kernel.org releases | OS kernel | https://www.kernel.org/feeds/kdist.xml | 200 RSS | 10 in 22 d | not checked | OSB |
| Ubuntu blog | OS vendor | https://ubuntu.com/blog/feed | 200 RSS | 11 in 30 d | not checked | OSB |
| OpenAI News | AI lab | https://openai.com/news/rss.xml | 200 RSS (full archive, 1,422 items) | 100 in 30 d, 235 in 90 d | not checked | AI |
| Anthropic news | AI lab | https://www.anthropic.com/news/rss.xml | **404**; no feed found (the intake note found none for its engineering blog either) | n/a | not checked | AI (check by hand) |
| Google DeepMind blog | AI lab | https://deepmind.google/blog/rss.xml | 200 RSS | 14 in 30 d | not checked | AI |
| Hugging Face blog | AI platform | https://huggingface.co/blog/feed.xml | 200 RSS | 30 in 30 d | not checked | AI |
| NVIDIA Newsroom | corporate | https://nvidianews.nvidia.com/releases.xml | 200 RSS | 20 in 7 d (truncated) | not checked | PLAT, AI |
| Node.js blog | runtime | https://nodejs.org/en/feed/blog.xml | 200 RSS | 10 in 30 d | not checked | CLOUD |
| TypeScript blog | language | https://devblogs.microsoft.com/typescript/feed/ | 200 RSS | 0 in 30 d, 1 in 90 d | not checked | CLOUD |
| .NET blog | runtime | https://devblogs.microsoft.com/dotnet/feed/ | 200 RSS | 10 in 25 d | not checked | CLOUD |
| VS Code updates | dev tool | https://code.visualstudio.com/feed.xml | 200 Atom | 8 in 30 d | not checked | CLOUD |
| Docker blog | dev tool | https://www.docker.com/feed/ | 200 RSS | 10 in 21 d | not checked | CLOUD |

### 2.3 Status and incident pages

These are in addition to the 11 incident feeds already watched.

| Source | Feed URL | Status [observed] | Cadence [observed] | Beat |
|---|---|---|---|---|
| OpenAI status | https://status.openai.com/feed.rss | 200 RSS | 24 in 30 d, 104 in 87 d | INC, AI |
| Claude status | https://status.claude.com/history.rss | 200 RSS | 17 in 30 d | INC, AI |
| Vercel status | https://www.vercel-status.com/history.rss | 200 RSS | 3 in 30 d | INC |
| Cloudflare status | https://www.cloudflarestatus.com/history.atom | 200 Atom, **still all scheduled maintenance** (items dated 2026-12-01 to 12-11), as `sources.yaml` already notes | n/a | not usable |

Status pages give timestamps, not causes ([content-source-intake.md](content-source-intake.md) §2). They are thin for news unless a post-incident review follows [inferred].

### 2.4 Security

| Source | Type | Feed or API URL | Status [observed] | Cadence [observed] | Terms | Notes |
|---|---|---|---|---|---|---|
| CISA Known Exploited Vulnerabilities | US government catalogue (JSON/CSV) | https://www.cisa.gov/sites/default/files/feeds/known_exploited_vulnerabilities.json | 200, `catalogVersion` 2026.11.23, 1,790 entries, ETag and Last-Modified | 34 added in 30 d, 114 in 90 d, `dateAdded` 2026-08-26 to 2026-11-23 (top vendors over 90 d: Cisco 8, Microsoft 6, Linux 6, Google 5, Citrix 5) [verifier re-count; the earlier 108 could not be reproduced for any 90-day window] | [P] "The KEV database is distributed under the Creative Commons 0 1.0 License… Use of the information does not authorize you to use the CISA Logo or DHS Seal" (https://www.cisa.gov/sites/default/files/licenses/kev/license.txt) | The best single "exploited now" signal [opinion] |
| CISA advisories | US government | https://www.cisa.gov/cybersecurity-advisories/all.xml | 200 RSS | 30 in 16 d | 17 U.S.C. §105 (§2.6) | Alerts, Cybersecurity Advisories, Malware Analysis Reports [P, https://www.cisa.gov/news-events/cybersecurity-advisories] |
| CISA ICS advisories | US government | https://www.cisa.gov/cybersecurity-advisories/ics-advisories.xml | 200 RSS | 25 in 30 d | §105 | Mostly OT vendors, outside the audience [opinion] |
| CISA news | US government | https://www.cisa.gov/news.xml | 200 RSS | 4 in 30 d | §105 | |
| NVD CVE API 2.0 | US government firehose | https://services.nvd.nist.gov/rest/json/cves/2.0 | 200; `totalResults` **1,598** CVEs published 2026-11-20 to 23 | about 400 a day | NVD pages are a JavaScript app and could not be read. Rate limits, from a search result for https://nvd.nist.gov/developers/start-here: 5 requests per rolling 30 s without a key, 50 with one, with a sleep between requests recommended [**unverified**: search snippet only; the page renders by JavaScript and WebFetch saw only its title on 2026-11-24] | Filter it; never read it raw |
| GitHub Advisory Database | curated (`github_reviewed`) | https://api.github.com/advisories?type=reviewed | 200 **without a token**, `x-ratelimit-limit: 60`, ETag; newest 2026-11-23 | several a day | [P] "This project is licensed under the terms of the CC-BY 4.0 open source license" (https://github.com/github/advisory-database). [P] "By default, all responses will exclude advisories for malware"; the endpoint filters on `published`, `ecosystem`, `severity` (https://docs.github.com/en/rest/security-advisories/global-advisories) | Fits the existing token and REST client (ADR-0005) [inferred] |
| CVE records | programme | https://www.cve.org/Legal/TermsOfUse | JavaScript app, not read | n/a | Licence text from the SPDX mirror only (https://spdx.org/licenses/cve-tou.html): a perpetual, royalty-free licence on condition "you reproduce MITRE's copyright designation and this license" [**live page unverified**] | |
| OSV | aggregate | https://api.osv.dev/v1/vulns/{id} | 200 | n/a | not checked | lookup, not intake |
| EU Vulnerability Database (ENISA) | EU | https://euvdservices.enisa.europa.eu/api/lastvulnerabilities | 200 JSON (4 items, newest 23 Nov 2026) | n/a | not checked | |
| Go vulndb | language | https://vuln.go.dev/index/db.json | 200, `modified` 2026-11-11 | n/a | not checked | |
| MSRC Security Update Guide | vendor PSIRT firehose | https://api.msrc.microsoft.com/update-guide/rss | 200, 3.3 MB, 5,781 items in 87 d | about 66 a day | not checked | Patch Tuesday roll-up only [opinion] |
| MSRC blog | vendor | https://msrc.microsoft.com/blog/feed | redirects to HTML; **no feed found** | n/a | not checked | check by hand |
| Google Project Zero | research | https://googleprojectzero.blogspot.com/feeds/posts/default (redirects to https://projectzero.google/feed.xml) | 200 Atom | 3 in 30 d | not checked | |
| Cisco PSIRT | vendor | https://sec.cloudapps.cisco.com/security/center/psirtrss20/CiscoSecurityAdvisory.xml | 200 RSS | 20 in 30 d | not checked | |
| CERT/CC Vulnerability Notes | coordinator | https://www.kb.cert.org/vuls/atomfeed/ | 200 Atom | 11 in 30 d | not checked | |
| NCSC UK | government | https://www.ncsc.gov.uk/api/1/services/v1/all-rss-feed.xml | 200 RSS | 5 in 30 d | not checked | |
| oss-security list (seclists.org archive) | maintainer posts on a third-party mirror | https://seclists.org/rss/oss-sec.rss | 200 RSS | 15 items, all 2026-11-23 (truncated) | not checked | A pointer; cite the maintainer's own advisory |
| Android, Apple, Mozilla security bulletins | vendor | https://source.android.com/docs/security/bulletin ; https://support.apple.com/en-us/100100 ; https://www.mozilla.org/en-US/security/advisories/ | pages 200, **no feed link found** | monthly or per release | not checked | Apple [P]: "Apple doesn't disclose, discuss, or confirm security issues until an investigation has occurred and patches or releases are generally available" |
| CERT-In (India) | government | https://www.cert-in.org.in/ | 200, a frameset page, **no feed found** | n/a | not checked | check by hand |

### 2.5 Standards and governance

| Source | Feed URL | Status [observed] | Cadence [observed] | Terms | Beat |
|---|---|---|---|---|---|
| RFC Editor (already watched) | https://www.rfc-editor.org/rfcrss.xml | 200 RSS | 15 in 20 d | IETF Trust TLP ([content-source-intake.md](content-source-intake.md) §4.5) | STD |
| IETF Last Call | https://datatracker.ietf.org/feed/last-call/ | 200 Atom | 15 in 20 d | TLP | STD (what is about to become an RFC) |
| IETF blog | https://www.ietf.org/blog/feed/ | 200 RSS | 4 in 30 d | TLP | STD |
| W3C news | https://www.w3.org/news/feed/ | 200 RSS | 1 in 30 d, 14 in 90 d | [P] W3C Document License: "Permission to copy, and distribute… in any medium for any purpose and without fee or royalty is hereby granted, provided that you include… A link or URL to the original W3C document" (https://www.w3.org/copyright/document-license-2023/) | STD |
| W3C TR | https://www.w3.org/TR/feed/ | **404**; no feed link on /TR/ | n/a | as above | n/a |
| WHATWG blog | https://blog.whatwg.org/feed | 200, **stale** (newest 2025-04-28) | 0 in 90 d | not checked | n/a |
| Unicode blog | https://blog.unicode.org/feeds/posts/default | 200 Atom | 2 in 30 d, 7 in 90 d | Unicode Terms of Use, "Copyright © 1991-Present Unicode, Inc." (https://www.unicode.org/copyright.html; the reuse grant was not read in full) | STD |
| ICANN announcements | https://www.icann.org/en/announcements | page 200 (newest 23 Nov 2026); `/en/announcements/rss` **404**; "Subscribe" is email (subscribe.icann.org) | about 4 in 8 d | not checked | STD (check by hand) |
| Linux Foundation press | https://www.linuxfoundation.org/press/rss.xml | 200 RSS | 9 in 30 d | LF terms, CC BY 3.0 (intake note §1.4) | STD |
| Linux Foundation blog | https://www.linuxfoundation.org/blog/rss.xml | 200 RSS | 6 in 30 d | same | STD |
| CNCF blog | https://www.cncf.io/feed/ | 200 RSS | 10 in 8 d | same | STD (member-vendor heavy) |
| CNCF announcements | https://www.cncf.io/announcements/feed/ | 200 RSS | 10 in 2 d (a burst; event timing [inferred]) | same | STD |
| Apache Software Foundation news | https://news.apache.org/feed/ | 200 RSS | 3 in 30 d | not checked | STD |
| PSF news | https://pyfound.blogspot.com/feeds/posts/default | 200 Atom | 6 in 30 d | not checked | STD |
| OpenSSF | https://openssf.org/feed/ | 200 RSS | 10 in 14 d | not checked | STD, SEC |

### 2.6 Regulators and filings

| Source | Feed or API URL | Status [observed] | Cadence [observed] | Terms | Notes |
|---|---|---|---|---|---|
| SEC press releases | https://www.sec.gov/news/pressreleases.rss | 200 RSS | 8 in 30 d | §105 | |
| SEC EDGAR (www.sec.gov) | e.g. `https://www.sec.gov/cgi-bin/browse-edgar?action=getcurrent&type=8-K&output=atom` | **403**: "Your Request Originates from an Undeclared Automated Tool… Please declare your traffic by updating your user agent to include company specific information" | n/a | Filings are the *companies'* text, not §105 government works [inferred] | [P] "Please declare your user agent in request headers: … Sample Company Name `AdminContact@<sample company domain>.com`"; "Current max request rate: 10 requests/second" (https://www.sec.gov/search-filings/edgar-search-assistance/accessing-edgar-data, last updated Nov. 20, 2026). [P] "The SEC does not allow 'unclassified' bots or automated tools to crawl the site" (https://www.sec.gov/about/developer-resources) |
| SEC EDGAR submissions API | https://data.sec.gov/submissions/CIK0000789019.json | 200 JSON | Microsoft: 11 8-Ks and 3 10-Qs in 365 d | as above | Per-company JSON. Use a declared User-Agent anyway [inferred]. Intake's `HastCode-Intake/1 (+https://hastcode.com/contact/; …)` (README "Intake") already has the shape SEC asks for |
| EU Commission Press Corner | https://ec.europa.eu/commission/presscorner/api/rss?language=en&pagesize=50 | 200 RSS | 50 in about 5 d, about 10 a day (all policy areas) | [P] "content owned by the EU on this website is licensed under the Creative Commons Attribution 4.0 International (CC BY 4.0) licence" (https://commission.europa.eu/legal-notice_en). Whether this covers ec.europa.eu/presscorner too: yes [inferred], not verified; the notice speaks of "European Commission websites on the europa.eu domain" | Filter to DG COMP, DMA, DSA, AI Act |
| EU Digital Strategy | https://digital-strategy.ec.europa.eu/en/rss.xml | 200 RSS | 10 in 25 d | as above | REG (DMA, DSA, AI Act) |
| FTC | https://www.ftc.gov/feeds/press-release-competition.xml (also `press-release.xml` and `press-release-consumer-protection.xml`, listed at https://www.ftc.gov/news-events/stay-connected/ftc-rss-feeds) | **404 to the scripted request**; WebFetch read the competition feed (newest 2026-11-13) | about 2–4 a month (competition) | §105 | Intake may be refused; test with the declared Intake User-Agent |
| US DoJ Antitrust | https://www.justice.gov/news/rss?type=press_release&component=376 | 200 RSS, but **the component filter was not applied**: 25 DoJ-wide releases dated 2026-11-23. https://www.justice.gov/atr/press-releases served a bot "Challenge Validation" page | n/a | §105 | No working antitrust-only feed found |
| UK CMA | https://www.gov.uk/government/organisations/competition-and-markets-authority.atom | 200 Atom | 20 in 6 d (all CMA output) | [P] "All content is available under the Open Government Licence v3.0, except where otherwise stated" (https://www.gov.uk/help/terms-conditions) | Filter to digital markets |
| UK ICO | guessed feed | 404 | n/a | n/a | not found |
| NIST news | https://www.nist.gov/news-events/news/rss.xml | 200 RSS | 4 in 30 d | §105 | CSRC (PQC, SP drafts) feed not found (`/csrc/media/feeds/metafeeds/all.rss` 404) |
| India PIB | https://pib.gov.in/RssMain.aspx?ModId=6&Lang=1&Regid=3 | 200, but **redirected to `Lang=2` (Hindi); items carry no dates**. WebFetch got 403 | n/a | [P, read by the verifier with curl on 2026-11-24] "Material featured on this website may be reproduced free of charge and there is no need for any prior approval"; the permission "shall not extend to any third-party material"; it "must be reproduced accurately and not used in a derogatory manner or in a misleading context", and "the source must be prominently acknowledged" (https://pib.gov.in/Content/102_2_Copyright-Policy.aspx) | No English MeitY feed obtained |
| India MeitY | https://www.meity.gov.in/ | JavaScript app; WebFetch 403 | n/a | not checked | check by hand |
| India CCI | https://www.cci.gov.in/media-gallery/press-release | the page renders an empty table without JavaScript; **no feed** | n/a | "Copyright © 2026 Competition Commission of India" (policy text not read) | check by hand |

US government works [P]: "Copyright protection under this title is not available for any work of the United States Government" (17 U.S.C. §105, https://www.copyright.gov/title17/92chap1.html). That covers SEC, FTC, DoJ, CISA and NIST releases. It does not cover third-party text quoted inside them [inferred].

### 2.7 Discovery only: never a Source, never input to the drafter

| Source | URL | Status [observed] | Cadence | Terms and robots | Allowed use [opinion] |
|---|---|---|---|---|---|
| Hacker News API | https://hacker-news.firebaseio.com/v0/topstories.json | 200 JSON (500 IDs) | continuous | [P] The README says "There is currently no rate limit" (https://github.com/HackerNews/API; the repository's code is MIT). [P] Y Combinator Terms (https://www.ycombinator.com/legal/): users may not "use any data mining, robots, scraping or similar data gathering or extraction methods"; "you agree not to display, distribute, license…" unless authorised. news.ycombinator.com robots.txt: `Crawl-delay: 30` [observed] | Read through the official API only; titles and links as pointers to Leads; never quote comments |
| HN RSS | https://news.ycombinator.com/rss | 200 RSS | 30 items over 3 d | as above | as above |
| Lobsters | https://lobste.rs/rss | 200 (one manual check, made before robots.txt was read) | 25 in 1 d | [P] About page: "Per-tag, multi-tag and site-wide RSS feeds are available to the public" (https://lobste.rs/about). robots.txt: `User-agent: *` / `Disallow: /`; the group for named search crawlers (GoogleBot, BingBot and others) carries **`Content-Signal: ai-input=no, ai-train=no, search=yes`** [observed] | A human's feed reader only; **never** `make intake` or `make daily` (that is AI input) |
| Techmeme | https://www.techmeme.com/feed.xml | 200 RSS, ETag | 15 items, same day | No terms page found (About page and search). robots.txt allows `/` except `/r/`, `/goto/`, `/search/` and others [observed] | Its headlines are other publishers' reporting: a pointer only |
| Reddit | https://www.reddit.com/r/programming/.rss | **404** with rate-limit headers; `hot.json` **403** "blocked by network security"; robots.txt `Disallow: /` [observed] | n/a | [P] Data API Terms (last revised July 20, 2026): "If you are interested in using the Data APIs for commercial purposes… you will need to enter into a separate agreement with Reddit"; no right to use User Content "for other purposes, such as for training a machine learning or AI model, without the express permission of rightsholders". [P] Developer Terms (last revised March 24, 2026): no "derive revenues of any kind… directly or indirectly" without written approval; deleted User Content must be deleted (https://redditinc.com/policies/data-api-terms , https://redditinc.com/policies/developer-terms) | Do not automate; a human may browse |
| Google News RSS | https://news.google.com/rss/search?q=… | 200 (one manual check, made before robots.txt was read) | n/a | robots.txt: `User-agent: *` `Disallow: /` with an allow-list that excludes `/rss`; it also blocks `ClaudeBot`, `anthropic-ai`, `GPTBot` [observed]. [P] Google Terms (effective July 30, 2026): no "using automated means to access content from any of our services in violation of the machine-readable instructions" (https://policies.google.com/terms). [P] Google News terms (last updated January 17, 2006; whether they still apply is unknown): "You may only display the content of the Service for your own personal use (i.e., non-commercial use)", and not "to increase traffic to your Web site for commercial reasons, such as advertising sales" (https://www.google.com/intl/en_us/terms_google_news.html) | Do not automate |
| LWN headlines | https://lwn.net/headlines/rss | 200 RSS | 15 in 4 d | not checked; press, not first-party | a pointer only |

### 2.8 Paid wires

| Wire | What could be verified | Can a small ad-funded site rewrite it? |
|---|---|---|
| AP | apnews.com returned **403** to scripts, and the search tool could not reach ap.org [observed]. AP's terms as shown on a licensee's site [P, AP text on a licensee page, https://news5cleveland.com/associated-press-terms-of-use]: AP material "shall not be published, broadcast, rewritten for broadcast or publication" or "redistributed directly or indirectly in any medium"; "No Associated Press materials nor any portion thereof may be stored in a computer except for personal and non-commercial use"; AP reserves the right to "audit". | No: the terms say "rewritten" explicitly. A licence is a commercial negotiation; no price was found. |
| Reuters | reuters.com's terms returned **401** to scripts (not read). Thomson Reuters terms [P] (https://www.thomsonreuters.com/en/terms-of-use): "The Thomson Reuters Content may not be reproduced, transmitted or distributed without the prior written consent of Thomson Reuters"; the site "may not be reproduced, duplicated, copied… or otherwise exploited for any commercial purpose without the express written consent". | No, not without a licence. |
| PTI | ptinews.com is a JavaScript app; its terms were **not retrieved [unverified]**. | Assume no [inferred]. |

Facts themselves are not protected: US §102(b) excludes "any idea, procedure, process, system… or discovery", and India's Copyright Office handbook excludes "factual information" ([content-source-intake.md](content-source-intake.md) §4.1). The wire's wording is protected, and the EU press publishers' right lasts two years (same note, §4.3). The Editorial Policy already says "We do not build on other outlets' summaries". The honest route is to wait for the first-party document the wire is reporting on [inferred].

### 2.9 Usage rules

1. **A Lead must resolve to a first-party page before drafting.** Some stories exist only in press coverage: a scoop, "sources say", a leak, layoffs reported by a paper. HastCode cannot cover those under its own policy [P, Editorial Policy]. That excludes a large share of mainstream tech news, by design [inferred].
2. **Use the right first-party document for each beat [opinion]:**
   - company news: the company's newsroom, its filing (8-K or 10-Q) or its changelog;
   - security: the vendor advisory, plus KEV, GHSA or the CVE record;
   - incidents: the status page, then the post-incident review;
   - standards: the RFC, Last Call or spec, and the body's announcement;
   - regulation: the regulator's release and the decision or legal text;
   - AI labs: the lab's post and the model card.
3. **Discovery sources are pointers for a human only.** Google News RSS, Lobsters and Reddit forbid or block automated or AI use (§2.7). So `make intake` must never fetch them, and `make daily`'s headless session must never read them. For Hacker News, use only the official API, never page scraping (Y Combinator terms).
4. **Fetch politely, and never spoof:**
   - **EDGAR:** declare the User-Agent and stay at or below 10 requests a second (SEC).
   - **NVD:** at most 5 requests per 30 s without a key.
   - **GitHub:** 60 requests an hour without a token, 5,000 with one (intake note §5.3).
   - **Hosts that refused the scripted request** (FTC 404, DoJ challenge, MeitY 403, AP 403, Reuters 401): retry with the declared Intake User-Agent, and drop the Source if it is still refused. Never switch to a browser User-Agent.
5. **An open licence permits reuse, but reuse alone is not a news item.** These can be quoted more freely, on their own conditions:
   - KEV (CC0);
   - GHSA (CC-BY 4.0, with attribution);
   - EU content (CC BY 4.0: "appropriate credit… changes are indicated");
   - GOV.UK (OGL v3.0);
   - PIB (credit, and not "used in a derogatory manner or in a misleading context");
   - US federal works (§105);
   - W3C (link and notice).

   Google still lists "Reproducing content feeds from other sites without providing some type of unique benefit to the user" and "Scraping feeds… to generate many pages" as spam [P, https://developers.google.com/search/docs/essentials/spam-policies, last updated 2026-11-23].
6. **What a news item must add to survive in Google [P quotes; the checklist is opinion].** Google's questions:
   - "Does the content provide original information, reporting, research, or analysis?"
   - "If the content draws on other sources, does it avoid simply copying or rewriting those sources".

   Its warning signs include "Are you mainly summarizing what others have to say without adding much value?" and "Are you writing about things simply because they seem trending" (https://developers.google.com/search/docs/fundamentals/creating-helpful-content, last updated 2026-10-05). Its ranking systems guide speaks of "showing original content prominently in search results, including original reporting, ahead of those who merely cite it" (https://developers.google.com/search/docs/appearance/ranking-systems-guide, last updated 2025-12-10).

   So each news item needs:
   - (a) a reading of the primary document that coverage skipped: the exact 8-K item, the CVE's affected versions, the RFC diff, or the decision's operative paragraph;
   - (b) what the Reader must do: patch, upgrade, or check a config;
   - (c) the architectural "why", linked to an Explainer where one exists (the Brief guide's rule);
   - (d) a topic inside the Reader's interest;
   - (e) a pace the Author can verify (ADR-0010).
7. **Quote and image rules are unchanged** (intake note §4.5): facts in our own words, one short credited quote that is never the lede, and never a newsroom image. Press images were not checked; assume all rights reserved [inferred].

### 2.10 What intake would need

- **New code for JSON sources.** `make intake` reads RSS 2.0 or Atom and GitHub releases through the REST API [observed, README "Intake"]. KEV, GHSA, NVD, EDGAR, OSV and EUVD are JSON APIs.
- **Deterministic filters for the firehoses.** These include AWS What's New (about 26 a day), MSRC (about 66), NVD (about 400), the EC Press Corner (about 10) and the CMA and DoJ-wide feeds. ADR-0007 says "no AI classification" [observed], so any filter must be a fixed rule, such as a keyword or vendor list.
- **Undated items break the 72-hour rule.** The Google Developers Blog and PIB items carry no date. Intake lists an undated entry "once, on the run that first sees it" (README), so the Brief rule that a Lead is at most 72 hours old cannot be checked for them.
- **Conditional GET is not yet tested** on the new feeds. Most send ETag or Last-Modified, including KEV, Techmeme and GHSA; Google News and the HN API send `no-cache` [observed].

---

## 3. Volume: how many news items can run beside current output

### 3.1 Current pace against ADR-0010 [observed]

Counted from `published` in the frontmatter of the 83 live Pieces (69 Explainers, 14 Briefs):

| Period | Explainers | Briefs | Pieces | Notes |
|---|---|---|---|---|
| 2026-10-22 | 10 | 0 | 10 | before the cap (exempt) |
| 2026-10-26 | 5 | 1 | 6 | before the cap |
| 2026-10-28 / 10-29 | 30 | 3 | 33 | the burst ADR-0010 cites ("32 Explainers went live on 28 and 29 October"; the frontmatter now shows 30 after re-dating) |
| **2026-10-30 → 2026-11-23 (25 days)** | **24** | **10** | **34** | 16 days with 2, 2 days with 1 (11-14, 11-19), 7 days with 0 (11-01, 11-03, 11-04, 11-06, 11-08, 11-21, 11-22) |

- **The cap is 68% used:** 1.36 Pieces a day against a ceiling of 2.
- **Releases are bunched.** Releases happened on 11 of the 25 days (44%), and `make daily` ran on 10 (40%) (`.scratch/daily/`). Seven Publication Days carry Pieces released on a later day. Two (11-09, 11-11) were backdated on 2026-11-12, before ADR-0012 existed ("the Author chose to clear the backlog in one day", release-plan.md). Five (11-13, 11-14, 11-17, 11-19, 11-20) were filled as Gap Days under ADR-0012, accepted 2026-11-15 [observed: frontmatter `published` against release commits].
- **Briefs are irregular, and one expired.** A Brief appeared on only 7 of the 25 days. The Brief "Fly.io's fleet reboot", drafted 2026-11-07, "expired 2026-11-09" without being released (release-plan.md).
- **The news sitemap is empty.** The live `news-sitemap.xml` holds no URLs today, and `sitemap.xml` lists 102 (https://hastcode.com/news-sitemap.xml, https://hastcode.com/sitemap.xml).
- **Four drafts are pending.** A second 2026-11-23 run (`20261123-184850`) finished and was committed at 00:44 IST on 2026-11-24 (`25e65e5`): two Explainers dated 2026-11-21 (Gap Day fills) and two dated `2026-11-23T18:54:04Z`. These are not counted above (Open question 12).

**Why ADR-0010 exists [observed, repo].**
- ADR-0010: "Google's scaled-content policy applies from the first page, and a new domain that grows in bursts of AI-drafted pages is the pattern it names". It also records that the cap, while it was only a policy, "was broken within a day".
- ADR-0009 had already called the cap "the safer path against Google's scaled-content policy, which applies from the first page, not after 500", in its considered options, before choosing to lift the cap.
- ADR-0012 refused to raise the cap on catch-up days: "ADR-0010's whole point is steady growth; four live Pieces dated one day is the burst it forbids."
- The public promise in the Editorial Policy is "We publish only as many pieces as the Author can verify this way."
- The build enforces the cap in `builder/step_validate_publish_pace.go` (`maxPublishedPerDay = 2`, "Explainers and Briefs together"). It counts each Piece "per `published` day, in published's own offset".

### 3.2 What one news item costs to verify [observed]

From the 35 drafts in the first 10 daily runs (through run `20261123-092320`). "Claims checked" is the fact-checker's count; "asks" is the drafter's "asks you to check" list; "could not confirm" is the fact-checker's list. The re-count in "How the three findings were merged" item 1 applies. The verifier recomputed every figure in this table from the `fact-checker:` lines on 2026-11-24 and all match.

The second 2026-11-23 run added four Explainers (62, 96, 98 and 76 claims). With them, Explainers are n=28: median 73, mean 78.3, 324 of 2,192 fixed (14.8%), 41 removed [observed]. The Brief figures are unchanged.

| | Brief (n=11) | Explainer (n=24) |
|---|---|---|
| Words, median (range) | 240 (222–248) | 2,450 (2,300–2,804) |
| Claims checked, median (range); mean | **22 (17–28); 21.9** | **71 (58–130); 77.5** |
| Claims since 2026-11-15, median | 21.5 | 78 (the 11-23 run: 95, 98, 110, 130) |
| Fixed by the fact-checker | 48 of 241 (19.9%) | 269 of 1,860 (14.5%) |
| Removed | 2 | 32 |
| Drafter "asks you to check", median (range) | 14 (10–19) | 12.5 (9–21) |
| "Fact-checker could not confirm", median (range) | 2 (0–9) | 4.5 (0–12) |
| Claims per 100 words | 9.2 | 3.1 |

By Explainer kind: Case Study n=11, mean 77.2 claims (62–130); Concept n=8, mean 79.1 (58–110); Comparison n=5, mean 75.6 (64–98).

What this means [inferred]:
- A Brief-sized news item costs about 0.28 of an Explainer in claim-checking.
- The drafter still gets about 4 claims wrong per item before the fact-checker fixes them.
- Items built on long primary documents take more time per claim than a blog post: an 8-K, a 60-page decision, an advisory with many version ranges.
- ADR-0010 counts Pieces, not claims. So under today's rule each news item takes a whole Explainer's slot.

### 3.3 Observed Author windows [observed]

- **Run start** comes from the run ID (`date -u` in `scripts/daily.sh`), shown here in IST.
- **Release** is the "Release" commit. The Publish tag timestamps match the release commits.
- Drafts cannot exist before the run starts, so each window is an upper bound on verification time.

| Day | Run start → release (IST) | Window | Fresh drafts released | Claims | Asks + could not confirm | Seconds per claim (upper bound) |
|---|---|---|---|---|---|---|
| 11-05 | 18:26 → 22:33 | 247 min | 2 Briefs | 34 | 30 | 436 |
| 11-07 | 11:33 → 11:57 | 24 min | 1 Brief (+1 Explainer drafted 10-30) | 25 (+62) | 17 | 58 |
| 11-10 | 12:00 → 12:27 | 27 min | 2 Briefs | 50 | 33 | 32 |
| 11-12 | 14:41 → 15:56 | 75 min | 2 Briefs (+4 backlog Explainers) | 45 (+252) | 33 | 100 (Briefs only) |
| 11-15 | 12:35 → 13:21 | 46 min | 1 Brief + 2 Explainers | 156 | 43 | 18 |
| 11-16 | 15:07 → 15:34 | 27 min | 4 Explainers | 282 | 69 | 6 |
| 11-18 | 11:58 → 15:27 | 209 min | 1 Brief + 3 Explainers | 281 | 112 | 45 |
| 11-23 | 14:53 → 15:40 | 47 min | 4 Explainers (+1 from 11-18) | 433 | 90 | 6.5 |

- On 10-30, 10 Explainers (673 claims) were marked verified 44 minutes after the run started. Eight were later turned back into drafts (release-plan.md).
- Across the eight days: 702 minutes for 1,306 fresh claims. That is about 32 s per claim, or about 99 s per "ask" or "could not confirm" item. The median window is about 46 minutes [inferred from the table].

[inferred] These windows are too short for a claim-by-claim re-check of about 100 claims per Explainer. They fit a review of the drafter's ask list and the fact-checker's report, at 30–100 s per item. That is not a finding about the Author's care, and some checking may happen outside the logged window. It does mean the binding number, "as many pieces as the Author can verify this way", has never been measured, and every news item adds to it.

### 3.4 Daily load at different volumes [inferred]

**Cost per news item:**
- A Brief-shaped news item has about 22 claims (about 14 at 150 words).
- At 1 minute per claim (open the Source, find the passage, compare), that is 22 minutes.
- At 2 minutes per claim (numbers, times, quotes, labelled inferences), it is 44 minutes.
- Checking only the ask list (about 17 items at the observed rate of up to 1.65 minutes each) takes about 28 minutes.

**Today's base** uses the observed mix since the cap (24 Explainers to 10 Briefs). That averages about 61 claims per Piece: 122 claims and 36 ask items a day.

| News items a day | Pieces a day | Claims a day | Every claim at 1 min | Every claim at 2 min | Ask list only at 1.65 min |
|---|---|---|---|---|---|
| 0 (today) | 2 | 122 | 2.0 h | 4.1 h | 1.0 h |
| +1 | 3 | 144 | 2.4 h | 4.8 h | 1.5 h |
| +2 | 4 | 166 | 2.8 h | 5.5 h | 1.9 h |
| +4 | 6 | 210 | 3.5 h | 7.0 h | 2.9 h |
| +6 | 8 | 254 | 4.2 h | 8.5 h | 3.8 h |
| +10 | 12 | 342 | 5.7 h | 11.4 h | 5.7 h |

What the table hides:
- **News is perishable.** A Lead must be under 72 hours old, the news sitemap lists only the last 2 days, and ADR-0012 already forbids backfilling Briefs. So this load arrives every day, weekends included. Today `make daily` runs on 40% of days.
- **Five bylines add no capacity.** The same Author verifies every item. Google also asks whether content is "outsourced to a large number of creators … so that individual pages … don't get as much attention or care" (§3.5).
- **Supply is not the limit** (§1.1, §2).

### 3.5 Google on volume and frequency (first-party only)

| Text (verbatim) | Source | Label |
|---|---|---|
| "Scaled content abuse is when many pages are generated for the primary purpose of manipulating search rankings and not helping users. This abusive practice is typically focused on creating large amounts of unoriginal content that provides little to no value to users, no matter how it's created." Examples include "Using generative AI tools or other similar tools to generate many pages without adding value for users" and "Scraping feeds … to generate many pages". | Spam policies, https://developers.google.com/search/docs/essentials/spam-policies (last updated 2026-11-23) | [P] |
| "Google generally applies a presumption that individual pages (including new pages) match the overall quality of other pages on the domain." | same page, site reputation policy | [P] |
| "Policy circumvention … may include restricting or removing eligibility for some of our search features (for example, Top Stories, Discover) and taking broader action … Using existing or creating new subdomains, subdirectories, or sites with the intention of continuing to violate our policies" | same page | [P] |
| "Our ranking systems are designed to work on the page level … Site-wide signals and classifiers are also used and contribute to our understanding of pages." The helpful content system "In March 2024 … became part of our core ranking systems". | Ranking systems guide, https://developers.google.com/search/docs/appearance/ranking-systems-guide (2025-12-10) | [P] |
| "it could take several months for our systems to learn and confirm that the site as a whole is now producing helpful, reliable, people-first content" | Core updates, https://developers.google.com/search/docs/appearance/core-updates (2025-12-10) | [P] |
| "using generative AI tools or other similar tools to generate many pages without adding value for users may violate Google's spam policy on scaled content abuse." "It is critical to manually factcheck and review all AI-generated content for accuracy and trustworthiness before publishing." | Using gen-AI content, https://developers.google.com/search/docs/fundamentals/using-gen-ai-content (2026-10-01) | [P] |
| Warning signs: "Are you producing lots of content on many different topics in hopes that some of it might perform well in search results?" "Are you using extensive automation to produce content on many topics?" "Are you mainly summarizing what others have to say without adding much value?" "Are you writing about things simply because they seem trending and not because you'd write about them otherwise for your existing audience?" "Are you adding a lot of new content … primarily because you believe it will help your search rankings overall by somehow making your site seem 'fresh?' (No, it won't)" | Creating helpful content, https://developers.google.com/search/docs/fundamentals/creating-helpful-content (2026-10-05) | [P] |
| "Is the content mass-produced by or outsourced to a large number of creators … so that individual pages or sites don't get as much attention or care?" | same page | [P] |
| Rater Guidelines §4.6.5: "Creating an abundance of content with little effort or originality with no editing or manual curation is often the defining attribute of spammy websites." Raters "should still use the Lowest rating when you strongly suspect scaled content abuse after looking at several pages on the website." §4.6.6: Lowest applies if the main content is "copied, paraphrased, embedded, auto or AI generated, or reposted from other sources with little to no effort … even if the page assigns credit for the content to another source." "Automated tools can also be used to create paraphrased content by restating or summarizing the content on other pages." | Search Quality Rater Guidelines (cover dated September 11, 2025, the version served today), https://static.googleusercontent.com/media/guidelines.raterhub.com/en//searchqualityevaluatorguidelines.pdf. The gen-AI page points to these sections and says ratings "don't directly influence ranking". | [P]; text extracted from the PDF by a local script [observed] |
| **Posting frequency:** no Search Central page states a preferred or penalised frequency. The nearest first-party text is the "(No, it won't)" line above. John Mueller's posts ("Publishing frequency alone does not make something spam" and "Posting every day is fine, if you have new & relevant things to post every day", 2023-01-17; "a site isn't a machine that pumps out content at a fixed rate", 2018-03-08) reach us only through Search Engine Roundtable. The original tweets returned 404 from X's oEmbed endpoint today. | https://www.seroundtable.com/google-publishing-frequency-spam-34744.html ; https://www.seroundtable.com/google-content-frequency-25367.html | [S], originals unverified |
| November 2026 core update: started 10 Nov 2026, no duration posted. September 2026 spam update: 24 Sep, 13 days 16 hours. | Search Status Dashboard, https://status.search.google.com/products/rGHU1u87FJnkP6W2GwMi/history | [observed] |

Also new [observed]: the spam-policies page now says "Last updated 2026-11-23 UTC". The earlier notes in this folder quote the 2026-08-28 version. The Scaled content abuse, Scraping and Site reputation sections still read word for word as those notes quote them, and the page now has a "Back button hijacking FAQ" under Malicious practices. The whole page was not diffed.

What this means for volume [inferred]:
- Volume is not banned. The pattern Google names is "many pages" with "little effort or originality", judged across "several pages on the website" and applied to the whole domain through site-wide signals.
- A `/news/` subdirectory does not keep news pages apart from the Explainers. The domain presumption applies, and Google names subdirectories under circumvention.
- Launching during an unfinished core update makes before-and-after measurement unreliable.

### 3.6 Google News and Discover: what is new since the 2026-10-20 note

The following are unchanged and covered in [google-news-discover-requirements.md](google-news-discover-requirements.md): automatic inclusion, the news sitemap rules (the doc is still dated 2025-12-10 [observed]), the content-policy list and the transparency list.

New, or not covered there:
- **No new Publisher Center announcement since 2025.** The newest was published 2025-02-10 and last updated 2025-03-20 [observed, https://support.google.com/news/publisher-center/announcements/10146168].
- **Top stories:** "Publishers are automatically considered for 'Top stories' or the News tab of Search. They just need to produce high-quality content and comply with Google News content policies." [P, https://support.google.com/news/publisher-center/answer/9607025]
- **Article-page rules** [P, https://support.google.com/news/publisher-center/answer/9607104]:
  - "To be considered in Google News, articles need to show both a clear, visible date and time."
  - "it's against our guidelines to artificially freshen a story when the publisher didn't add significant information".
  - A headline "should not exceed 110 characters"; titles "at least 10 characters and between 2 and 22 words"; "Do not include a date or time in your article title."
  - **Gap [observed]:** live Briefs show only the date, for example `Published <time datetime="2026-11-18T06:32:27Z">18 November 2026</time>` (https://hastcode.com/briefs/fly-io-database-connection-exhaustion/; `humanDate` uses the format "2 January 2006").
- **Transparency** [P, https://developers.google.com/search/blog/2021/06/google-news-sources, 2021-06-01]:
  - "labeling to indicate the article type, for example Opinion or News";
  - at site level, "staff information and bios for both editorial and business staff, non-generic contact information, and other organizational-level information like owners and/or funding sources".
- **Discover core update** [P, https://developers.google.com/search/blog/2026/02/discover-core-update, 2026-02-05]:
  - It favours "more locally relevant content from websites based in their country", "Reducing sensational content and clickbait", and "more in-depth, original, and timely content from websites with expertise in a given area".
  - Expertise is judged "on a topic-by-topic basis".
  - It was released first to "English language users in the US", to expand later; the rollout lasted 21 days 17 hours [observed, dashboard].
  - [inferred] An India-based site may surface less in US Discover, and the US is the Tier-1 audience that pays ([ad-rpm-tech-audience.md](ad-rpm-tech-audience.md) §6). A broad "technology news" beat also dilutes topic-by-topic expertise.
- **Ranking:** "Google News aims to promote original journalism" [P, https://support.google.com/news/publisher-center/answer/9606702]. [inferred] A section built from first-party announcements, never original reporting (GLOSSARY), should expect to rank below the Sources it cites, at any volume.
- **The news sitemap is not the constraint [inferred].** Even 10 items a day puts only about 20 URLs in a 2-day news sitemap, far below its 1,000 limit [P, https://developers.google.com/search/docs/crawling-indexing/sitemaps/news-sitemap: "up to 1,000 news:news tags"]. The real constraint is "a consistent history of producing original news-related content", Google's 2021-07-16 eligibility wording as quoted in [google-news-discover-requirements.md](google-news-discover-requirements.md) (not re-read here). Releasing on 44% of days produces bursts, not a consistent history.

### 3.7 Ads: short news pages vs long Explainers

- **From [ad-rpm-tech-audience.md](ad-rpm-tech-audience.md):**
  - RPM is per pageview and driven by geography; tech is "a mid-to-low display niche".
  - 72.3% of developers had an ad blocker (Stack Overflow 2018).
  - $10k a month needs about 0.5–1.3M monetisable pageviews, or 2–3M+ with a lot of Indian traffic.
  - [inferred] Page count is not the lever; Tier-1 pageviews are. A news page's traffic comes in the first days, because freshness systems favour new pages ("query deserves freshness" [P, ranking systems guide]), and its life in the news sitemap is 2 days. An Explainer is evergreen, so it likely earns more over its lifetime.
- **HastCode's templates [observed].** A Brief has two ad slots (`after-what-happened`, `after-body`), and so does an Explainer (`after-tldr`, `after-body`). Both are fixed at 280 px (`internal/views/article_brief.templ`, `article_explainer.templ`, `site.css --ad-slot-height: 280px`). So a short page offers the same number of ad impressions per pageview, not more.
- **Viewability.**
  - "Short form content yields higher viewability, therefore set pages to have only one fold." [P, Ad Manager, https://support.google.com/admanager/answer/6199883]
  - A viewable impression means "50% of the ad's pixels need to be on screen for at least one continuous second" [P, https://support.google.com/adsense/answer/4510652].
  - [inferred] On a short page the `after-body` slot is more likely to be seen, which helps per-page revenue a little.
- **Ad density.** The Better Ads Standards for mobile cover ads over "30% of the vertical height of a page", measured against "the main content portion of the page, not the viewport". "The main content portion of the page excludes headers, footers and site navigation including related articles", and "Ads below the main content portion of the page are not included in the density calculation" [P, https://www.betterads.org/mobile-ad-density-higher-than-30/, revised 2018-02-16].
  - [inferred, rough] At a 343 px column and 17 px type with 1.65 line height, a 240-word Brief's main content is about 1,400 px tall. The 280 px in-content slot is then about 20% of it.
  - A news item under about 120 words gets close to 30%.
  - The `after-body` slot sits below the body, so by the text above it should not count [inferred]. If a measurement counted it anyway, a Brief would be at about 40%.
- **AdSense inventory value.**
  - "We do not allow Google-served ads on screens … without publisher-content or with low-value content"; "Don't place ads on automatically generated content without manual review or curation." [P, https://support.google.com/publisherpolicies/answer/11112688]
  - Replicated content: "Publishers who publish articles from other sources, and publish them as their own are in violation of this policy", with "Automatically generated content without manual review or curation" as an example [P, https://support.google.com/publisherpolicies/answer/11190248].
  - [inferred] At high volume, keeping ads eligible depends on the same proof of manual review that Search needs.

### 3.8 Recommended range [opinion]

- **Phase 0 (14 days, before any news page goes live).**
  - Keep today's 2 Pieces a day.
  - For each Piece, log the start time, end time and the claims actually checked, in the review queue beside the draft.
  - This replaces the 1–2 minutes-per-claim guesses in §3.4 with the Author's real rate.
- **Phase 1 (days 1–90 of the section).**
  - **0–1 news item per Publication Day, at most 7 a week, within a hard total of 3 Pieces a day.**
  - A news item is published only on a day it is verified, and is never backfilled.
  - Keep the Brief rules: a first-party Lead under 72 hours old, at most 250 words, a "why it matters" that is our own analysis, every claim linked. Without them, news is the SQRG §4.6.6 pattern.
  - If Phase 0 shows the Author cannot cover 2 Pieces plus about 22 more claims a day at the logged rate, use Option A instead (news inside the cap of 2, §3.9).
- **Phase 2 (after day 90).**
  - Up to 2 news items a day, a total of 4, only if every trigger below holds for 4 consecutive weeks.
  - More than 2 news items a day needs a new ADR and new evidence. Six or ten a day is not supported by any capacity figure in §3.4.

**Triggers to raise the limit.** All must hold for 4 straight weeks, and none counts until the November 2026 core update shows a duration on the dashboard:

| Metric | Where | Threshold [opinion] |
|---|---|---|
| Author time | the Phase 0 log | Logged minutes cover every claim at the Author's measured rate, inside their stated daily budget. 0 news drafts expired. 0 Gap Days, so the cap is 100% used. |
| Indexing ratio | Search Console, Page indexing | At least 90% of news URLs older than 14 days are indexed, and the share in "Crawled – currently not indexed" is no higher than the Explainers' share. Google says "Don't expect every URL on your site to be indexed" [P, https://support.google.com/webmasters/answer/7440203], so compare kinds, not absolute numbers. |
| News surfaces | Search Console: Performance with search type News; the Google News report; the Discover report | Impressions on news URLs are above zero and rising week on week. |
| Site-wide health | Search Console Performance for Explainer URLs; Manual actions | Explainer impressions and clicks are not falling since news launched. No manual action, including for Discover or News. |
| Accuracy | Corrections under the Editorial Policy | At most 1 correction that changes a fact per 20 news items. |
| Ads | AdSense Policy center | No "low-value" or "replicated content" issues. News-page RPM recorded beside Explainer RPM. |
| Purpose | GA4 | Track the share of news sessions that click through to an Explainer; that route into Explainers is the Brief's stated job. |

Go back to Option A at once if there is a manual action, an expired news draft, or a falling indexing ratio for news.

### 3.9 What it means for ADR-0010 and ADR-0012

| Option | Daily ceiling | What changes | Risk and cost [inferred] |
|---|---|---|---|
| A. News inside the cap of 2 | 2 (unchanged) | News competes with Explainers and Briefs for the same 2 slots. In practice it is a Brief with a looser Explainer-link rule. | No added volume, and every news item displaces an evergreen Explainer. The glossary must still settle "Brief … _Avoid_: News". |
| B. A separate news cap (e.g. +1) | 3 | `publish-pace` counts by kind; `make daily` and `make release` learn the new kind. | 50% more pages a day. ADR-0010's reasons apply to news pages as much as to any other. News expires (72-hour Lead, 2-day news sitemap), so it cannot wait in the backlog the way Explainers can. |
| C. Raise the cap (e.g. 3–4, any kind) | 3–4 | One number changes in the build rule. | This is what ADR-0012 rejected as "the burst it forbids". Explainers could fill the new slots, so nothing guarantees news. |

If the Author agrees to Option B, a new ADR (e.g. 0015) would amend ADR-0010 and ADR-0012 [opinion]:
- "At most two Explainers and Briefs, plus at most one News item, per Publication Day (three in all)", from a named date.
- `publish-pace` counts by kind, and a Production build fails over either limit. A Preview only warns, as now.
- `make daily` drafts at most one news item. Like Briefs, news is never drafted for a Gap Day: ADR-0012's "Never a Brief" extends to news.
- `make release` refuses a day over the new limits.
- The reasons: the scaled-content quotes in §3.5 and the Author rate measured in Phase 0. Options considered: A, B and C.

---

## 4. Bylines: five new "users", and what is honest

### 4.1 What the repo already decides [observed]

- **[GLOSSARY.md](../../GLOSSARY.md)**:
  - **House Byline**: "A disclosed editorial voice the team publishes under, with its own name and author page, never presented as a real individual. HastCode's is Mira Vance." _Avoid_: "Persona, pen name, ghostwriter, fake author". The request's word, "persona pages", is on that _Avoid_ list; the glossary's term is "author page".
  - **Author**: "The named person, or the team publishing under one byline, who has an author page and is accountable for an Explainer or Brief. At launch the only Author is the House Byline."
- **[Editorial Policy](../../content/pages/editorial-policy.md)**: "Every piece is published under our house byline, Mira Vance … We never present an invented person as real, and never give the byline invented credentials or photos."
- **[mira-vance.md](../../content/authors/mira-vance.md)**:
  - It is `kind: organization`, and its JSON-LD names "an Organization (the team), never … a Person".
  - The live page says "Mira Vance is HastCode's house byline, not a single real person" and serves `{"@type":"Organization","name":"Mira Vance","url":"https://hastcode.com/authors/mira-vance/"}`. It has no `description`, no ProfilePage and no link to the publisher [observed, https://hastcode.com/authors/mira-vance/].
- **[house-byline-voice.md](../editorial/house-byline-voice.md)**, rule 8: no first person singular, "because Mira is a team voice. Use 'we'." Five separate "voices" that each say "I" would break this rule.
- **[ADR-0014](../adr/0014-no-ai-note-is-published.md)** (status: proposed):
  - "The site never claims or implies that the Pieces are written only by humans or without tools."
  - It relies on the exception in EU AI Act Art. 50(4), which needs "a natural or legal person" to hold editorial responsibility.
  - It records that the source repository is public and shows the AI drafting, so any invented staff would be easy to expose.
- **Ticket 06 part (b) is still open** ([06-decide-ai-note-placement-and-byline.md](../../.scratch/hastcode-writing-craft/issues/06-decide-ai-note-placement-and-byline.md), status `ready-for-human`): "Whether the Editorial Policy and the Author page say plainly who verifies the work behind the house byline." Every option below depends on that answer.
- **`builder/step_validate_author_photos.go`** warns about a Person Author without a photo, because "a real face is the strongest sign the profile is not fabricated". An AI face would pass the rule and defeat its purpose [inferred].
- **About and research notes.** `content/pages/about.md` says "edited by the HastCode editorial team" and names no company or person behind HastCode. [traffic-growth-ethical-channels.md](traffic-growth-ethical-channels.md) describes "one solo Author".
- **No ADR records the house byline yet.** The GLOSSARY entry and the Editorial Policy are the only records.

### 4.2 Google

- **Who made it** [P, https://developers.google.com/search/docs/fundamentals/creating-helpful-content, updated 2026-10-05]:
  - "Is it self-evident to your visitors who authored your content?"
  - "Do bylines lead to further information about the author or authors involved, giving background about them and the areas they write about?"
  - "We strongly encourage adding accurate authorship information … However, avoid using deceptive authorship information. Fabricating creator profiles (such as by using AI-generated headshots, made-up names, or false credentials to make content appear as if it was written by human experts) is a form of deception."
  - "Any form of deception makes a page untrustworthy to both users and our automated quality systems."
- **How it was made** (same page): "Is the use of automation, including AI-generation, self-evident to visitors through disclosures or in other ways?" Disclosures are "useful for content where someone might think 'How was this created?'" [P]. ADR-0014 removed the AI note, so the byline page is now the main place a Reader learns who made a Piece [inferred].
- **The AI-content FAQ** [P, https://developers.google.com/search/blog/2023/02/google-search-and-ai-content]:
  - "consider having accurate author bylines when readers would reasonably expect it";
  - "publishers that appear in Google News should use bylines and author information";
  - "Giving AI an author byline is probably not the best way".
- **Article structured data** [P, https://developers.google.com/search/docs/appearance/structured-data/article, updated 2026-09-08]:
  - "Make sure that all the authors that are presented as authors on the web page are also included in markup."
  - "Use the Person type for people, and the Organization type for organizations … don't use the wrong type (for example, using the Organization type for a person)."
  - Put only the name in `author.name`; a job title goes in `jobTitle`.
  - `author.url` is "a web page that uniquely identifies the author"; for an internal profile page, "we recommend marking up that author using profile page structured data".
- **ProfilePage** [P, https://developers.google.com/search/docs/appearance/structured-data/profile-page, updated 2026-09-08]: "The primary focus of the page must be a single person or organization that is affiliated with the overall website." It lists "An author page on a news site" as a valid use.
- **Structured data policies** [P, https://developers.google.com/search/docs/appearance/structured-data/sd-policies, updated 2026-07-10]: "Don't use structured data to deceive or mislead users. Don't impersonate any person or organization, or misrepresent your ownership, affiliation, or primary purpose."
- **Search Quality Rater Guidelines** (September 11, 2025 version) [P, https://static.googleusercontent.com/media/guidelines.raterhub.com/en//searchqualityevaluatorguidelines.pdf]:
  - §2.5.2 (p.16): it should be clear "Who … created the content". On forums and social media, "the alias or username is an acceptable way to identify the content creator".
  - §2.5.3 (p.18): "Occasionally, you may encounter a website or content creator with a legitimate reason for anonymity".
  - §4.5.1 (p.35): "some information about who … is responsible for the website and who created the MC … unless there is a good reason for anonymity".
  - §4.5.3 (pp.36–37): "All pages or websites using deception of any type should be rated Lowest". Deceptive information about creators is "deliberately inaccurate or misleading information about the website or content creators to make the website appear trustworthy". The examples given:
    - "A webpage or website with 'fake' owner or content creator profiles. For example, AI generated content with made up 'author' profiles (AI generated images or deceptive creator descriptions) in order to make it appear that the content is written by people."
    - "an author or creator profile inaccurately claims to have credentials or expertise".
- **Google News** [P, https://support.google.com/news/publisher-center/answer/6204050]:
  - Transparency: "Clear dates and bylines; Information about the authors, publication, and publisher; Information about the company or network behind the content; Contact information."
  - News content must also meet the Search features policies, which include **Deceptive practices**: "We don't allow content or accounts that impersonate any person or organization, misrepresent or hide ownership or primary purpose, or engage in false or coordinated behavior to deceive, defraud, or mislead" [P, https://support.google.com/websearch/answer/10622781, updated March 2023].
  - The 2021 post: transparency means "readers can easily learn information about both the content … and the creators of that content" [P, https://developers.google.com/search/blog/2021/06/google-news-sources].
  - About names no company or person behind HastCode. That is a separate gap on the Google News transparency list [inferred].
- **AdSense and Google Publisher Policies, "Misleading representation"** [P, https://support.google.com/publisherpolicies/answer/10502938?hl=en]: "We do not allow content that: misrepresents, misstates, or conceals information about the publisher, the content creator, the purpose of the content, or the content itself."

**Reading [inferred]:** read alone, Google's "made-up names" sentence would also cover Mira Vance. What separates a house byline from fabrication is the purpose clause, "to make content appear as if it was written by human experts", and the disclosure. The more human detail a byline page carries (face, biography, location, personality), the closer it gets to the §4.5.3 example, whatever the footer says.

### 4.3 Newsroom standards

- **AP**, Statement of News Values and Principles [P, https://www.ap.org/wp-content/uploads/2026/02/THE-ASSOCIATED-PRESS-STATEMENT-OF-NEWS-VALUES-AND-PRINCIPLES-1.pdf]:
  - Bylines and datelines (pp.5–6): "A byline tells the reader who wrote the story." AP runs "short, un-bylined stories (routine speeches, game stories, announcements, etc.)". Separately: "For staffers who do voice or on-camera work, we do not use pseudonyms or 'air names.'" That line is about broadcast staff, not print bylines.
  - Fabrications (p.10): "Nothing in our news report … may be fabricated. We don't use pseudonyms (except for established literary names or noms de guerre, which should be identified as such), composite characters or fictional names, ages, places or dates."
- **NYT**, Guidelines on Integrity [P, https://www.nytimes.com/editorial-standards/guidelines-on-integrity.html]: "No reader should find cause to suspect that the paper would knowingly alter facts. For that reason, The Times refrains outright from assigning fictional names." That passage is about people in stories; applying it to bylines is our reading [inferred].
- **Reuters**, Standards and Values [P, https://reutersagency.com/about/standards-values/]:
  - "Accuracy is paramount in our use of datelines and bylines."
  - On generative AI: "Reuters remains responsible for the content we publish, whether an AI tool is involved in its creation or not. And individual Reuters journalists remain fully accountable for all work that they produce."
  - "The use of any AI-generated or AI-modified visual elements is strictly prohibited."
- **The Guardian**, Editorial Code, March 2026 [P, https://uploads.guim.co.uk/2026/03/03/Editorial_Code_of_Practice_Guidelines_March2026.pdf]:
  - B: commissioned articles are published "anonymously or pseudonymously" only "in exceptional circumstances", apart from "authors with established pseudonyms".
  - F: "Bylines should be carried only on material that is substantially the work of the bylined journalist."
  - H: "Guardian audiences are entitled to expect that work that appears under your byline has been authored by you … Any significant use of GenAI … must be clearly signalled to the user."
- **BBC**:
  - Accuracy 3.2.3: content "should not … present invented material as fact" [P, https://www.bbc.co.uk/editorialguidelines/guidelines/accuracy].
  - AI guidance: "Any use of AI by the BBC in the creation, presentation or distribution of content must be transparent and clear to the audience" [P, https://www.bbc.co.uk/editorialguidelines/guidance/use-of-artificial-intelligence].
- **SPJ Code of Ethics [unverified]:** spj.org returned 403 to every route. A search summary places "Explain ethical choices and processes to audiences" under "Be Accountable and Transparent", and says a revised code was approved on 2026-10-04 (https://www.spj.org/wp-content/uploads/2026/10/2026-10-04-Approved-SPJ-Code-of-Ethics.pdf). Not read.
- **The Economist's unsigned articles [unverified]:** economist.com blocked both fetch routes, and no archive copy was used to get around the block. Search snippets describe a "collective voice". Quote it only after reading https://www.economist.com/the-economist-explains/2013/09/04/why-are-the-economists-writers-anonymous.
- **Press Council of India, Norms of Journalistic Conduct 2022**, which the IT Rules' Code of Ethics names [P, https://static.pib.gov.in/WriteReadData/specificdocs/documents/2022/nov/doc20221117126801.pdf]:
  - 1(i) (p.11): "The Press shall eschew publication of inaccurate, baseless, graceless, misleading or distorted material."
  - 2(xii) (p.15): "An editor shall be responsible for all matters".
  - The text has no norm on bylines or pseudonyms [observed: searched for "byline", "pseudonym", "pen name", "anonymous"].

**Reading [inferred]:** unsigned and house credits are normal in newsrooms (AP's un-bylined stories; a collective voice). Invented named people are not: AP lists "fictional names" by name.

### 4.4 AI photos and invented biographies

Every source that speaks to this says no:
- Google names "AI-generated headshots, made-up names, or false credentials" [P, helpful content].
- The rater guidelines name "AI generated images or deceptive creator descriptions" and false credentials as Lowest [P, §4.5.3].
- AdSense bars misrepresenting "the content creator" [P].
- The structured data policies bar impersonation and misrepresented ownership in markup [P].
- Reuters prohibits "any AI-generated or AI-modified visual elements" [P].
- The EU AI Act may require a deep-fake disclosure for a photorealistic face [P text; the application is inferred] (§4.7).
- India's 2026 amendment makes such an image "synthetically generated information" on platforms [P definition; the application is inferred] (§4.7).
- The repo already forbids it: "never give the byline invented credentials or photos" (Editorial Policy).

A house byline can use a non-photographic mark, such as a monogram or an illustration, without presenting a face [opinion].

### 4.5 The four options

| | (a) Five disclosed House Bylines | (b) Five invented people presented as real | (c) One byline for news, or the publisher credited | (d) Real contributors |
|---|---|---|---|---|
| **JSON-LD** | Article `author`: `{"@type":"Organization","name":"<Name>","url":"…/authors/<slug>/"}`, already supported (`kind: organization`, `builder/head.go`). Author page: `ProfilePage` with that Organization as `mainEntity`, plus a `description` stating it is a house byline and `parentOrganization` HastCode [opinion on the last two; Google's type rule is P]. | `Person` with `image`, `jobTitle`, `sameAs`: false markup ("Don't impersonate … or misrepresent", sd-policies [P]). | `author`: `{"@type":"Organization","name":"HastCode","url":"https://hastcode.com/about/"}` (the same entity as `publisher`), or Mira's Organization as today. | `author`: `{"@type":"Person","name":…,"url":"…/authors/<slug>/","sameAs":[…],"image":…}`, with the title only in `jobTitle` [P, Article best practices]. The build already supports a Person with a photo [observed]. |
| **Main risks** | Stays inside Google's and AdSense's rules only while the disclosure is visible. Google asks for authorship to be "self-evident" on the Piece, not one click away. With no AI note (ADR-0014), five human-sounding names drift toward the §4.5.3 example, "made up 'author' profiles … to make it appear that the content is written by people". Five names over one verifier can overstate the staff ("misrepresents … the publisher", AdSense). No expertise gain, because none of the five has any experience. | Google: deception, a low-quality signal. Raters: Lowest. AdSense: Misleading representation. Google News and Search features: Deceptive practices. AP "fictional names"; NYT; BBC 3.2.3; PCI 1(i) if Part III applies. AI faces: EU Art. 50 deep-fake disclosure, India's synthetic-information rules on platforms. Discoverable through the public repository. | The lowest risk. Organization authors are allowed ("Use … the Organization type for organizations"), and AP runs un-bylined short stories. Google News wants "Information about the authors": answer that on the About page and in ticket 06(b). | Cost, contracts and consent. A real person's byline on an AI draft conflicts with Guardian F and H and with Google's "accurate authorship", unless the contributor substantially writes the Piece or the AI note returns. A Grievance Officer is needed anyway if Part III applies. |
| **Conflicts with repo docs** | GLOSSARY: "HastCode's is Mira Vance" (singular), and _Avoid_ "Persona". Editorial Policy and About: "Every piece is published under our house byline, Mira Vance". The voice guide is Mira-only, with rule 8 "we". `make daily` sets `author: mira-vance`. "Author" would mean six things; ticket 06 already flags the ambiguity. Needs an ADR, since none records the house byline yet. | GLOSSARY _Avoid_ "fake author". Editorial Policy: "never present an invented person as real … invented credentials or photos". ADR-0014's honesty guard and its Art. 50(4) reliance. The persona note's "disclosed persona". The purpose of the build's `author-photo` warning. | GLOSSARY Brief _Avoid_ "News" (so not "News Desk"). The Editorial Policy line naming Mira as the only byline changes if news moves to "HastCode". | ADR-0009 and ADR-0014 (AI-drafted, no note) versus a human byline. CLAUDE.md, ADR-0007 and ADR-0012 ("the Author" verifies and runs `make release`). The Editorial Policy's Independence section needs per-person disclosures. |
| **Verdict [opinion]** | Possible, but adds nothing real. Only with an ADR, glossary changes, a visible "(house byline)" next to each name, and no human detail. | Do not do it. | **Recommended for a news section now.** | Best in the long term, and only for Pieces the contributor writes. |

**Five bylines add no capacity [inferred].** One Author verifies every Piece (ADR-0007, ADR-0009). At the cap of 2 a day, five bylines would share about 14 Pieces a week, roughly 3 each; at today's pace of 1.36 a day, about 2 each. Under the Phase 1 news limit (at most 7 a week), five news bylines would each publish about once a week.

### 4.6 What each Author page may and may not say

| Option | The Author page may say | The Author page must not say |
|---|---|---|
| (a) Five disclosed House Bylines | "[Name] is a HastCode house byline for [beat], not a real person. Pieces under this name are researched, verified and edited by [who verifies, per ticket 06(b)], who are accountable for them." The beat, the list of Pieces, links to the Editorial Policy and Contact. A monogram, not a face. | A photo or AI face, an age, a city, a career, degrees, an employer, hobbies, first person singular, a title such as "Senior Reporter", or social accounts in the byline's name. |
| (b) Invented people presented as real | Nothing that would be honest. | Everything this option needs is barred: biographies, photos, credentials. |
| (c) One byline or the publisher | "News items are published by HastCode and verified by [role or name]." Or keep Mira Vance for news, Briefs and Explainers. | "News Desk" or "our newsroom" if one person runs it; "News" as the section term unless the GLOSSARY changes. |
| (d) Real contributors | Their real name, a real photo used with consent, their real role, real credentials anyone can check, `sameAs` links to their own profiles, their beat, and conflict-of-interest disclosures (Editorial Policy, "Independence"). | That they wrote a Piece they did not substantially write (Guardian F). Anything implying the Pieces are made without tools (ADR-0014). |

### 4.7 Legal obligations (not legal advice)

#### India: IT Rules 2021, Part III

**Texts read [P]:**
- the Gazette text G.S.R. 139(E) of 25 Feb 2021, as hosted by the Tripura High Court: https://www.thc.nic.in/Central%20Governmental%20Rules/IT(Intermediary%20Guidelines%20and%20Digital%20Media%20Ethics%20Code)%20Rules,%202021.pdf ;
- MeitY's consolidated text, "updated as on 10.02.2026": https://www.meity.gov.in/static/uploads/2026/02/550681ab908f8afb135b0ad42816a1c9.pdf. Part III is unchanged in the 2026 text [observed].

**What the Rules say:**
- **Rule 2(1)(m)**: "'news and current affairs content' includes newly received or noteworthy content, including analysis, especially about recent events primarily of socio-political, economic or cultural nature".
- **Rule 2(1)(t)**: a publisher of news and current affairs content means "an online paper, news portal, news aggregator, news agency and such other entity … functionally similar". It excludes "any individual or user who is not transmitting content in the course of systematic business, professional or commercial activity".
- **Rule 8(2)**: Part III applies where "(a) such publisher operates in the territory of India; or (b) such publisher conducts systematic business activity of making its content available in India". A publisher "shall be deemed to operate in the territory of India where such publisher has a physical presence in the territory of India" (Explanation).
- **Rule 9(1)**: the publisher "shall observe and adhere to the Code of Ethics". For news, the Appendix names the PCI Norms, the Programme Code under the Cable TV Act, and "Content which is prohibited under any law".
- **Rule 11(2)**: the publisher must "appoint a Grievance Officer based in India", "display … the name and contact details of its Grievance Officer" on the site, decide every grievance "within fifteen days", and "be a member of a self-regulating body" (Rule 12).
- **Rule 18**: such a publisher "operating in the territory of India, shall inform the Ministry about the details of its entity", "within thirty days from the date of start of its operations", and "publish periodic compliance report every month".
- **Rule 19**: disclose grievances publicly, "updated monthly", and preserve content records for "a minimum period of sixty days".
- The Ministry of I&B's own summary: digital news publishers "would be required to observe Norms of Journalistic Conduct of the Press Council of India" under a "three-level grievance redressal mechanism" [P, https://mib.gov.in/sites/default/files/2024-02/Background%20Note%20%20IT%28Intermidiary%20Guidelines%20and%20%20Digital%20Media%20Ethics%20Code%29%20Rules%2C%202021%20%20_0.pdf].

**Does Part III reach HastCode? [inferred]**
- The Author is in India, and the site is ad-funded, which is commercial activity.
- A section labelled "News" that carries tech-business stories (layoffs, acquisitions, regulation) reads as "economic".
- Explainers fit the definition less well. Briefs are dated "analysis … about recent events", so they may already be close.
- Neither the Rules nor the PCI Norms say anything about bylines [observed]. But Rule 11 requires a real, named Grievance Officer on the site anyway, so a fully pseudonymous news operation is not possible under Part III.

**Court status:**
- Bombay High Court, 14 Aug 2021 (*Agij Promotion / Nikhil Wagle v. Union of India*): "as an interim relief on the petitions, we direct stay of operation of sub-rules (1) and (3) of Rule 9 of the 2021 Rules" [P, order text as hosted at https://indiankanoon.org/doc/89846076/, re-read for this note]. It refused stays of Rules 7 and 16: "We are, thus, not inclined to consider the prayer for stay of Rule 16. The prayer stands rejected" and "We, however, do not propose to grant stay of Rule 7" [P, same order, re-read by the verifier]. The order does not mention Rules 11, 18 or 19.
- The Supreme Court refused to stay High Court interim orders on 9 May 2022 [S, https://www.scobserver.in/cases/transfer-of-it-rules-challenges/]. It transferred all IT Rules challenges to the Delhi High Court on 22 Mar 2024 [S, https://www.scobserver.in/journal/supreme-court-transfers-challenges-to-it-rules-2021-to-the-delhi-high-court/].
- **Whether the Rule 9 stay still operates after the transfer: [unverified].**

**The 2023 fact-check unit amendment:**
- It amends Rule 3(1)(b)(v), which is "Due diligence by an intermediary", not a publisher duty [P, MeitY consolidated text]. The consolidated text still prints the clause [observed].
- Reported events: a Supreme Court stay of the fact-check unit notification on 21 Mar 2024; a Bombay High Court tie-breaker striking it down in September 2024 (sources disagree on the 20th or 26th); a Supreme Court notice on the Union's appeal in March 2026. All three are **[S/unverified]**, from search results only (https://www.aljazeera.com/news/2024/3/21/india-top-court-stays-government-move-to-form-fact-check-unit-under-it-laws, https://www.tribuneindia.com/news/india/sc-issues-notice-to-kunal-kamra-editors-guild-on-centres-petition-against-bombay-hc-order-striking-down-it-rules-on-fake-content/).
- It has no direct bearing on bylines [inferred].

**The 2026 amendment on synthetically generated information**, G.S.R. 120(E) of 10 Feb 2026 [P, MeitY consolidated text]:
- Rule 2(1)(wa) covers "audio, visual or audio-visual information … artificially or algorithmically created … that … appears to be real … and depicts or portrays any individual … indistinguishable from a natural person".
- The duties fall on **intermediaries**. So a photorealistic AI headshot posted to a platform (X, LinkedIn) would likely be labelled or declared under that platform's duties [inferred].

#### EU AI Act

Text read [P]: the Commission's AI Act Service Desk, consolidated as at 27 July 2026, including the Digital Omnibus.
- **Art. 50(4), second subparagraph**: "Deployers of an AI system that generates or manipulates text which is published with the purpose of informing the public on matters of public interest shall disclose that the text has been artificially generated or manipulated. This obligation shall not apply … where the AI-generated content has undergone a process of human review or editorial control and where a natural or legal person holds editorial responsibility for the publication of the content." (https://ai-act-service-desk.ec.europa.eu/en/ai-act/article-50)
- **The first subparagraph**: deep fakes in image, audio or video must be disclosed.
- **Art. 3(60)**: "'deep fake' means AI-generated or manipulated image … that resembles existing persons … and would falsely appear to a person to be authentic" (https://ai-act-service-desk.ec.europa.eu/en/ai-act/article-3).
- **Art. 113**: "It shall apply from 2 August 2026" (https://ai-act-service-desk.ec.europa.eu/en/ai-act/article-113).
- **Art. 2(1)(c)**: it covers deployers "located in a third country, where the output produced by the AI system is used in the Union" (https://ai-act-service-desk.ec.europa.eu/en/ai-act/article-2).

Reading [inferred]:
- A fictional journalist is neither a natural nor a legal person. The exception ADR-0014 relies on rests on a real person or entity, and presenting fictional staff blurs who that is.
- The Act does not say that person must be named publicly [observed: the text is silent].
- Whether an AI face of a person who does not exist "resembles existing persons" is an open question.

#### EU Digital Services Act

The Commission says the DSA covers "marketplaces, social media networks, app stores, and online travel and accommodation platforms" [P, https://digital-strategy.ec.europa.eu/en/policies/digital-services-act]. A static site publishing its own content, with no user uploads, is likely outside it [inferred]. The Art. 3 definitions could not be read, because EUR-Lex returned 202 with an empty body [unverified].

#### US FTC

- 15 U.S.C. §45(a)(1): "unfair or deceptive acts or practices in or affecting commerce, are hereby declared unlawful". §45(a)(4)(A) reaches foreign acts that "cause or are likely to cause reasonably foreseeable injury within the United States" [P, https://www.law.cornell.edu/uscode/text/15/45].
- 16 CFR §465.2 makes it unlawful for a business to "write, create, or sell a consumer review, consumer testimonial, or celebrity testimonial that materially misrepresents … That the reviewer or testimonialist exists" [P, https://www.ecfr.gov/current/title-16/chapter-I/subchapter-D/part-465]. The FTC names "AI-generated fake reviews" as the target [P, https://www.ftc.gov/news-events/news/press-releases/2024/08/federal-trade-commission-announces-final-rule-banning-fake-reviews-testimonials].
- Reading [inferred]: news items are not reviews, so Part 465 applies only if a byline "tests" or recommends products. Whether Section 5 reaches editorial content is uncertain; the Google and AdSense policies are the nearer risk.

---

## 5. Decisions for the Author

These are for `/grill-with-docs` to settle, in order. Each "if yes" needs the domain-modeling skill (GLOSSARY, ADR) before any code or content changes.

1. **What the section is, and what it is called.**
   - Widen Brief, or add a new kind (§1.3)?
   - Which term goes in GLOSSARY? Brief's _Avoid_ list includes "News", "update" and "digest".
   - Which label do Readers see? A "News" label strengthens the case that IT Rules Part III applies (§4.7).
2. **The rules for a news item.**
   - Must it link an Explainer?
   - Does it stay inside the six Verticals, or open Security and Frontend (already Planned), or add platforms, standards and regulation?
   - What sections, what length, and does it need a "what to do" section (§1.2)?
3. **The cap.**
   - Option A (inside the 2), B (+1 for news, total 3) or C (§3.9)?
   - Run Phase 0, the 14-day verification-time log, first?
   - Write the new ADR amending ADR-0010 and ADR-0012. Confirm that news is never backfilled.
   - Decide the triggers and the fallback (§3.8).
4. **The byline option: (a), (c) or (d)** (§4.5). Option (b) is ruled out by Google's and AdSense's policies and by the Editorial Policy.
   - Settle ticket 06(b) at the same time: do the Policy and the Author page(s) say who verifies (a role, a team or a named person)?
   - If (a): write an ADR that makes "House Byline" plural in GLOSSARY and updates the Editorial Policy, About and the voice guide. The ADR-0010 cap still applies across all bylines.
5. **Beats per byline, only if (a) or (d).** The source inventory suggests five beats: Security; Cloud and dev tools; OS and browsers; AI labs; Standards and regulation (§2.1) [opinion]. At no more than 7 news items a week, five bylines would each publish about once a week (§4.5).
6. **Which Sources enter `sources.yaml`.**
   - Pick a short list from §2.2–§2.6 [opinion: CISA KEV, GHSA (reviewed), Chrome Releases, GitHub Changelog, AWS Security Bulletins, IETF Last Call, EU Digital Strategy].
   - Read each Source's terms before it is added (intake note, Open question 3).
   - Decide whether intake gets JSON-API support and fixed keyword or vendor filters for the firehoses (§2.10).
   - Confirm that discovery-only sites (§2.7) never enter intake.
7. **The drafting pipeline.**
   - Does `make daily` draft at most one news item a day?
   - What does `make lead KIND=<news kind>` produce?
   - Which build rules apply (length, sections, `source_url`, the Explainer link or "what to do")?
   - Should news pages show a visible time (Google News asks for "date and time"), use `NewsArticle` markup, and appear in the news sitemap?
   - Which offset counts for a Publication Day when the Author works in IST (Open question 12)?
8. **The legal set-up.**
   - Ask a lawyer whether Part III applies (to Briefs today, and to a "News" section).
   - If it does: inform the Ministry within 30 days of starting, appoint and display a Grievance Officer based in India, join a self-regulating body, publish monthly compliance reports, and keep records for 60 days.
   - Separately, name the publisher on About (Google News transparency, §4.2).
9. **Measurement.** Which Search Console, AdSense and GA4 numbers are checked weekly, and who checks them (§3.8 triggers)?

---

## Open questions and unverifiable items

1. **The Author's real verification rate is not recorded anywhere.** Every capacity figure in §3.4 uses an assumed 1–2 minutes per claim. Phase 0 is meant to fix that.
2. **No Search Central page on posting frequency was found.** The Mueller statements are [S], and their originals returned 404.
3. **Rater Guidelines edition.** The PDF served today is dated September 11, 2025. No newer edition was found.
4. **IT Rules Part III.**
   - Does it apply to an ad-funded tech site that publishes Briefs, or to one with a "News" section?
   - Does the Bombay High Court's interim stay of Rule 9(1) and 9(3) survive the 2024 transfer to the Delhi High Court?
   - What is the Supreme Court's current position on the fact-check-unit appeal?
5. **Legal points not reviewed.** US "hot news" misappropriation case law; whether the EU legal notice's CC BY 4.0 covers the Press Corner; the EU DSA Art. 3 definitions (EUR-Lex returned an empty body).
6. **Terms not read.**
   - Most corporate newsrooms (Microsoft, Google, Apple, Meta, OpenAI, NVIDIA), Techmeme, OSV and EUVD.
   - The live CVE terms (read only via the SPDX mirror); NVD's terms and rate-limit pages (JavaScript-rendered, seen only through a search snippet); PTI's terms.
   - The SPJ code (403), The Economist's own page (blocked) and the Guardian's live page (403; the March 2026 PDF was read instead).
7. **No usable feed** for: Anthropic news, the MSRC blog, ICANN, the Apple, Android and Mozilla security pages, W3C TR, NIST CSRC, CERT-In, MeitY, CCI, an English PIB feed, or DoJ Antitrust alone. Each needs a manual check, or a page-change check that its terms allow.
8. **Hosts that refused the scripted request:** FTC (404), DoJ (bot challenge), www.sec.gov (undeclared User-Agent), MeitY (403), AP (403), Reuters (401). None was retested with the declared `HastCode-Intake/1` User-Agent, and none should be retried with a spoofed browser User-Agent.
9. **Stale or broken feeds:** the WHATWG blog (newest 2025-04-28), Mozilla Hacks (2026-08-24), Chrome for Developers (2026-10-07), Cloudflare status (maintenance only), and the TypeScript blog (1 post in 90 days).
10. **Rough estimates.**
    - The Better Ads density figure (§3.7) is a pixel estimate, not a measured layout.
    - The repo has no RPM data comparing Briefs with Explainers.
    - Conditional GET (304) was not tested on the new feeds.
11. **The Google spam-policies page changed on 2026-11-23.** The sections quoted here match the earlier notes, but the whole page was not diffed.
12. **Four drafts from the second 2026-11-23 run (commit `25e65e5`, 00:44 IST on 2026-11-24) are pending:**
    - two dated 2026-11-21 (`application-level-vs-proxy-sharding`, `parallel-compiler-frontend`), each marked "Fills Gap Day 2026-11-21" in the review queue;
    - two dated `2026-11-23T18:54:04Z` (`kv-cache-offloading`, `cloudflare-flamingo-dns-probing`), with no Gap Day note.

    The pace check counts "in published's own offset" (`builder/step_validate_publish_pace.go`). So the last two count against 2026-11-23, which already has two live Pieces (`bee-zero-operator-access`, `cognition-devin-macos-vms`), even though 18:54Z is 00:24 IST on 24 November. `make release`'s plan uses the same day key: `NewPlan` in `internal/release/release.go` adds each draft to `p.Day()` (its `published` date in its own offset) and refuses any day over `MaxPerDay = 2`. So a `make release` of all four drafts should refuse, naming 2026-11-23 (4 Pieces) [inferred from the code; the command was not run]. 2026-11-22 stays a Gap Day. The same question decides which day a time-stamped news item counts against when the Author publishes from IST (decision 7).

---

## Sources (accessed 2026-11-24)

**Feeds and APIs.** Every feed and API URL in the §2 tables was fetched on 2026-11-24 IST. Status, format and cadence are recorded there and not repeated here. The raw evidence (headers, bodies, extracted PDF text) was saved to a temporary scratchpad and is not kept in the repo.

**Repository context** [observed]
- `GLOSSARY.md`, `CLAUDE.md`, `README.md` ("Intake"), `sources.yaml`
- `docs/adr/0005`, `0007`, `0009`, `0010`, `0012`, `0014` (`*.md`)
- `docs/research/content-source-intake.md`, `google-news-discover-requirements.md`, `ad-rpm-tech-audience.md`, `traffic-growth-ethical-channels.md`, `persona-inspiration-cleo-abram.md`
- `content/pages/editorial-policy.md`, `content/pages/about.md`, `content/authors/mira-vance.md`
- `docs/editorial/house-byline-voice.md`, `docs/editorial/brief-writing-guide.md`
- `.scratch/daily/*/review-queue.md` (10 files, 11 runs, 2026-10-30 to 2026-11-23; the 11th run was appended to the 2026-11-23 file at 00:44 IST on 2026-11-24), `.scratch/daily/2026-10-30/release-plan.md`
- `internal/release/release.go` (`NewPlan`, `GapDays`, `MaxPerDay`), read by the verifier
- `.scratch/hastcode-writing-craft/issues/06-decide-ai-note-placement-and-byline.md`
- `builder/step_validate_publish_pace.go`, `builder/step_validate_author_photos.go`, `builder/head.go`, `builder/author_organization_test.go`
- `internal/views/article_brief.templ`, `internal/views/article_explainer.templ`, `internal/views/site.css`, `scripts/daily.sh`
- `git log` (release and daily commits); `git status` (untracked drafts)

**Live site** [observed]
- https://hastcode.com/news-sitemap.xml ; https://hastcode.com/sitemap.xml
- https://hastcode.com/briefs/fly-io-database-connection-exhaustion/
- https://hastcode.com/authors/mira-vance/

**Google Search Central**
- https://developers.google.com/search/docs/essentials/spam-policies (last updated 2026-11-23)
- https://developers.google.com/search/docs/fundamentals/creating-helpful-content (2026-10-05)
- https://developers.google.com/search/docs/fundamentals/using-gen-ai-content (2026-10-01)
- https://developers.google.com/search/docs/appearance/ranking-systems-guide (2025-12-10)
- https://developers.google.com/search/docs/appearance/core-updates (2025-12-10)
- https://developers.google.com/search/docs/appearance/structured-data/article (2026-09-08)
- https://developers.google.com/search/docs/appearance/structured-data/profile-page (2026-09-08)
- https://developers.google.com/search/docs/appearance/structured-data/sd-policies (2026-07-10)
- https://developers.google.com/search/blog/2023/02/google-search-and-ai-content (2023-02-08)
- https://developers.google.com/search/blog/2021/06/google-news-sources (2021-06-01)
- https://developers.google.com/search/blog/2026/02/discover-core-update (2026-02-05)
- https://static.googleusercontent.com/media/guidelines.raterhub.com/en//searchqualityevaluatorguidelines.pdf (September 11, 2025)
- https://status.search.google.com/products/rGHU1u87FJnkP6W2GwMi/history

**Google News, Search help, terms**
- https://support.google.com/news/publisher-center/answer/6204050
- https://support.google.com/news/publisher-center/answer/9607025
- https://support.google.com/news/publisher-center/answer/9607104
- https://support.google.com/news/publisher-center/answer/9606702
- https://support.google.com/news/publisher-center/announcements/10146168
- https://support.google.com/websearch/answer/10622781 (March 2023)
- https://support.google.com/webmasters/answer/7440203
- https://policies.google.com/terms (effective July 30, 2026)
- https://www.google.com/intl/en_us/terms_google_news.html ; https://www.google.com/intl/en_ie/terms_google_news.html

**Ads**
- https://support.google.com/publisherpolicies/answer/10502938?hl=en
- https://support.google.com/publisherpolicies/answer/11112688
- https://support.google.com/publisherpolicies/answer/11190248
- https://support.google.com/admanager/answer/6199883
- https://support.google.com/adsense/answer/4510652
- https://www.betterads.org/mobile-ad-density-higher-than-30/ (revised 2018-02-16)

**Discovery sites: robots and terms**
- https://news.google.com/robots.txt ; https://lobste.rs/robots.txt ; https://news.ycombinator.com/robots.txt ; https://www.reddit.com/robots.txt ; https://www.techmeme.com/robots.txt
- https://lobste.rs/about ; https://github.com/HackerNews/API ; https://www.ycombinator.com/legal/
- https://redditinc.com/policies/data-api-terms ; https://redditinc.com/policies/developer-terms

**Wires**
- https://news5cleveland.com/associated-press-terms-of-use (AP terms as shown by a licensee)
- https://www.thomsonreuters.com/en/terms-of-use

**Security, standards and regulators: terms and licences**
- https://www.cisa.gov/known-exploited-vulnerabilities-catalog ; https://www.cisa.gov/sites/default/files/licenses/kev/license.txt ; https://www.cisa.gov/news-events/cybersecurity-advisories
- https://nvd.nist.gov/developers/start-here (search snippet only)
- https://github.com/github/advisory-database ; https://docs.github.com/en/rest/security-advisories/global-advisories
- https://spdx.org/licenses/cve-tou.html (a mirror of https://www.cve.org/Legal/TermsOfUse)
- https://support.apple.com/en-us/100100
- https://www.w3.org/copyright/document-license-2023/ ; https://www.unicode.org/copyright.html
- https://www.icann.org/en/announcements ; https://www.ftc.gov/news-events/stay-connected/ftc-rss-feeds
- https://www.sec.gov/search-filings/edgar-search-assistance/accessing-edgar-data (last updated Nov. 20, 2026) ; https://www.sec.gov/about/developer-resources
- https://commission.europa.eu/legal-notice_en ; https://www.gov.uk/help/terms-conditions
- https://pib.gov.in/Content/102_2_Copyright-Policy.aspx (403 to WebFetch; read with curl by the verifier on 2026-11-24)
- https://www.copyright.gov/title17/92chap1.html (§§102, 105)

**Newsroom standards**
- https://www.ap.org/wp-content/uploads/2026/02/THE-ASSOCIATED-PRESS-STATEMENT-OF-NEWS-VALUES-AND-PRINCIPLES-1.pdf
- https://www.nytimes.com/editorial-standards/guidelines-on-integrity.html
- https://reutersagency.com/about/standards-values/
- https://uploads.guim.co.uk/2026/03/03/Editorial_Code_of_Practice_Guidelines_March2026.pdf
- https://www.bbc.co.uk/editorialguidelines/guidelines/accuracy ; https://www.bbc.co.uk/editorialguidelines/guidance/use-of-artificial-intelligence
- https://static.pib.gov.in/WriteReadData/specificdocs/documents/2022/nov/doc20221117126801.pdf (PCI Norms 2022)
- [unverified] https://www.spj.org/wp-content/uploads/2026/10/2026-10-04-Approved-SPJ-Code-of-Ethics.pdf ; https://www.economist.com/the-economist-explains/2013/09/04/why-are-the-economists-writers-anonymous

**Law**
- IT Rules 2021 (G.S.R. 139(E)), as hosted at https://www.thc.nic.in/Central%20Governmental%20Rules/IT(Intermediary%20Guidelines%20and%20Digital%20Media%20Ethics%20Code)%20Rules,%202021.pdf
- MeitY consolidated IT Rules, updated 10.02.2026: https://www.meity.gov.in/static/uploads/2026/02/550681ab908f8afb135b0ad42816a1c9.pdf
- Ministry of I&B background note: https://mib.gov.in/sites/default/files/2024-02/Background%20Note%20%20IT%28Intermidiary%20Guidelines%20and%20%20Digital%20Media%20Ethics%20Code%29%20Rules%2C%202021%20%20_0.pdf
- Bombay High Court order, 14 Aug 2021: https://indiankanoon.org/doc/89846076/
- EU AI Act Service Desk: https://ai-act-service-desk.ec.europa.eu/en/ai-act/article-50 ; https://ai-act-service-desk.ec.europa.eu/en/ai-act/article-3 ; https://ai-act-service-desk.ec.europa.eu/en/ai-act/article-113 ; https://ai-act-service-desk.ec.europa.eu/en/ai-act/article-2
- https://digital-strategy.ec.europa.eu/en/policies/digital-services-act
- https://www.law.cornell.edu/uscode/text/15/45
- https://www.ecfr.gov/current/title-16/chapter-I/subchapter-D/part-465
- https://www.ftc.gov/news-events/news/press-releases/2024/08/federal-trade-commission-announces-final-rule-banning-fake-reviews-testimonials

**Secondary (labelled [S])**
- https://www.seroundtable.com/google-publishing-frequency-spam-34744.html ; https://www.seroundtable.com/google-content-frequency-25367.html
- https://www.scobserver.in/cases/transfer-of-it-rules-challenges/ ; https://www.scobserver.in/journal/supreme-court-transfers-challenges-to-it-rules-2021-to-the-delhi-high-court/
- https://www.aljazeera.com/news/2024/3/21/india-top-court-stays-government-move-to-form-fact-check-unit-under-it-laws
- https://www.tribuneindia.com/news/india/sc-issues-notice-to-kunal-kamra-editors-guild-on-centres-petition-against-bombay-hc-order-striking-down-it-rules-on-fake-content/

# Daily review queue, 2026-12-22

Drafted by `make daily` (ADR-0009) or `make write` (ADR-0021). Every Piece is `draft: true` and unverified. First tick each draft's self-edit boxes while you read it, before you verify ([the checklist](../../../docs/editorial/self-edit-checklist.md)): they check the writing, not the facts, and the self-edit does not replace verification. Then a Reviewer verifies every claim against its Source and writes their id (site.yaml's `reviewers`) in the draft's `Reviewer: __` line, and the Author releases the drafts each Reviewer verified with `make release REVIEWER=<that id>` (ADR-0012, ADR-0021; while site.yaml lists no Reviewer, the Author verifies and releases without `REVIEWER=`): it sets `verified:`, removes `draft: true` and keeps each Publication Day. Ticked self-edit boxes never stand in for `verified:`. When you finish a draft, replace the `__` in its `Minutes spent: __` line with the whole minutes you spent on it, reading and checking included (Phase 0, ADR-0015; `make minutes` totals them). The Minutes spent line only logs your time: it never stands in for `verified:`.

## Run 20261222-042531

### Cloudflare global rate limiting: one count across data centers

`content/bulletins/cloudflare-global-rate-limiting-early-access.md` · bulletin · 248 words · fact-checker: 24 claims checked, 3 fixed, 0 removed

**Publish within 72 hours of the Lead's date**, by 2026-12-24 19:30 IST (`lead_published` plus 72 hours). A Bulletin is never moved to a Gap Day: past that time it is stale, so delete it (`git rm`) instead of releasing it.

Source: https://blog.cloudflare.com/global-rate-limiting/ · beat `cloud-and-developer-tools`

**Aim** ([query-first](../../../docs/editorial/query-first-guide.md)): does the page answer these?

- Primary query: cloudflare global rate limiting
- Follow-up queries:
  - cloudflare global rate limiting how it works
  - cloudflare advanced rate limiting cf.colo.id characteristics
  - cloudflare global rate limiting ip.src not supported
  - cloudflare rate limiting eventual consistency overshoot
  - cloudflare global rate limiting early access
- Gap: The launch post scatters the limits across its prose. Nothing puts in one place which characteristics are excluded, how to opt in, the consistency model, and the fallback when coordination is delayed.
- Artifact: Limits table: opt-in method; excluded fields (ip.src, cf.unique_visitor_id); counting (asynchronous, eventually consistent, sliding window); promotion rule (key hash seen in a second data center); fallback (per-data-center threshold); overshoot (possible in spikes, no bound stated). Every row linked to the Cloudflare post.

**Drafter asks you to check:**
- [ ] Date: post JSON-LD datePublished 2026-12-21T14:00:00Z; body says 'announced on 21 December 2026 at 14:00 UTC'. lead_published in the skeleton is 2026-12-21T19:30:00+05:30, which matches.
- [ ] Early access 'as part of Advanced Rate Limiting'; access through the account team. The post names no plan (Enterprise or other) and no GA date. Workers appears only as a future GA target and is left out.
- [ ] Opt-in: tick 'Use global rate limiting' in the dashboard, or drop cf.colo.id from the characteristics field via the API. The post says nothing about Terraform or about existing rules changing automatically.
- [ ] Excluded characteristics: ip.src and cf.unique_visitor_id. The post gives no reason specific to each. 'IP traffic usually stays in one data center' paraphrases the post's 'typically hits the same data center'.
- [ ] Tiers: the bottom tier is in-process in the proxy (FL2), then the data center, then the region. The body writes 'proxy process, data center, region'. Sync uses delta updates; the post states no interval.
- [ ] Promotion: replication is triggered when the same key fingerprint (hash) arrives from another data center. The post gives no numeric threshold.
- [ ] Fallback: 'if global coordination is delayed or unavailable, rules fall back to this per-data-center enforcement'. The table writes this as 'When sync lags or fails'.
- [ ] Overshoot: counts can lag during sharp spikes and let extra requests through. The post gives no bound and no propagation latency. 'Eventually consistent' is our inference, marked 'we infer'; the post says 'asynchronous'.
- [ ] Sliding window: the post says it builds on the existing sliding window algorithm and gives no window parameters.
- [ ] Example: 10 requests per 10 seconds, 6 in SFO plus 6 in LHR, so 12 reach the origin under per-data-center counting (figure caption).
- [ ] Our inferences in Why it matters, unsourced by design: treat the limit as a soft ceiling and keep a hard quota at the origin; rules that keep cf.colo.id still count per data center (inferred from the opt-in).
- [ ] No follow-up query was dropped: all five are answered from the post.
- [ ] Not linked: the post's docs link https://developers.cloudflare.com/waf/rate-limiting-rules/, because a Bulletin cites only its one document. No Explainer is linked; none on rate limiting exists.

**Fact-checker could not confirm:**
- [ ] Date: the page body has no visible 'announced on' date, which contradicts the drafter's note. 21 December 2026 14:00 UTC comes only from the post's JSON-LD datePublished (2026-12-21T14:00:00.000Z). The date is correct, but the Author should know it is metadata, not body text.
- [ ] Frontmatter keeps author: tomas-eklund, against the brief's 'no author'. site.yaml bylines.bulletins maps cloud-and-developer-tools to tomas-eklund, and the writing guide says the build fails a Bulletin without its beat byline (byline-area). Removing it would break the build; the Author should decide.

**Self-edit before you verify** ([checklist](../../../docs/editorial/self-edit-checklist.md)), ticked by you while you read the draft:
- [ ] Point: I can say the point in one sentence: ______________________________
- [ ] Point: The piece covers one idea; anything else is a Related link.
- [ ] Top of the page: Title: key term in the first two words, plain words, no pun, under ~65 chars.
- [ ] Top of the page: Description: adds the "so what", has a verb, doesn't repeat the title, <=150 chars.
- [ ] Top of the page: Nothing comes before "What changed".
- [ ] Structure: Read only the headings: do they tell the story in order?
- [ ] Structure: No heading says "Background", "Overview", "Introduction" or "Conclusion".
- [ ] Structure: No question headings outside a Repo Profile FAQ.
- [ ] Structure: Each paragraph has one topic, stated in its first sentence.
- [ ] Structure: The whole Bulletin is 250 words at most, headings included (`bulletin-length`); cut, don't pad.
- [ ] Sentences: Average about 20 words or fewer; every sentence over ~40 words is split or earns its length.
- [ ] Sentences: Active voice with a named actor ("the client retried", not "requests were retried").
- [ ] Sentences: Hardest parts use the shortest sentences.
- [ ] Words: Every technical term is defined at first use, and kept where it is the right term.
- [ ] Words: One name per thing: the Source's term every time; a synonym appears once, in brackets, only if Readers search for it.
- [ ] Words: No hype or filler word from voice rule 5's banned list (`house-byline-voice.md`), and no "there is/are" openings.
- [ ] Words: At most one analogy, and it says where it stops being true.
- [ ] Words: No idioms or pop-culture references a non-native reader would miss.
- [ ] Teaching: A concrete example comes before the abstract statement.
- [ ] Teaching: Every "what" has a "why" or a cost.
- [ ] Teaching: The common confusion is named and corrected ("what it is not").
- [ ] Teaching: Code: introduced by a sentence, realistic, under its licence; README commands verbatim.
- [ ] Evidence: Every claim has its link where the claim is made.
- [ ] Evidence: Every number has a unit, a date or version, what it is compared with, and its caveat.
- [ ] Evidence: Quotes are exact, short, credited, and followed by our own analysis.
- [ ] Evidence: Each inference says "we infer" in its own sentence.
- [ ] Our contribution: Name what this Piece adds that no Source says: ____________________ ("Why it matters" is the contribution: our own analysis, never the document restated.)
- [ ] Our contribution: Delete every paragraph that only restates a Source.
- [ ] Ending: The last section tells the Reader what they can now do, measure or decide.
- [ ] Ending: No new idea in the last paragraph; no recap of what they just read.
- [ ] Last pass: Read it aloud once. Fix every place you stumbled or got bored.
- [ ] Last pass: Cut big (sections, paragraphs), then small (words). Then cut 10% more.

Minutes spent: __
Reviewer: __

<details><summary>What the fact-checker changed</summary>

- Fixed: Opt-in row: dropped the gloss '(data center ID)' after cf.colo.id; the post never defines cf.colo.id
- Fixed: 'customers whose rules count on non-IP fields, such as an API key, gain most' was reading more into the post than it says: now marked 'We infer', and 'an API key' links to the post, which names API keys and session IDs as the case per-data-center counting handles badly
- Fixed: 'list your rules that still carry cf.colo.id: they count per data center' became 'we infer they still count per data center'; the post never says what happens to rules that keep cf.colo.id or to existing rules

</details>

### Not drafted

- none

<details><summary>Leads the editor rejected</summary>

- `vdca4lbr`: Fetched. The vaadin/flow advisory was first published Dec 11 and reached the GitHub Advisory Database Dec 22, so it is 11 days old by its own date. Outside the 72-hour Bulletin window, and no live Explainer teaches it.
- `2xaufdbt`: Fetched. The repository advisory dates from Oct 21 (it reached the database Dec 21), so it is stale. The lock leak does not match lease-fenced-writes (distributed leases).
- `fzq7zkti`: Fetched. The moby advisory dates from Oct 1, so it is stale. No live Explainer teaches DNS-based insecure-registry fallback.
- `dp5t6p4g`: Fetched. The repository advisory dates from Oct 26, so it is stale. No live Explainer teaches event-loop blocking from unbounded IFD traversal.
- `iafi4jxf`: Fetched. The repository advisory dates from Oct 20, so it is stale. No live Explainer teaches unsafe deserialization.
- `4ftzgmwn`: Fetched. The repository advisory dates from Nov 30, so it is stale. No live Explainer teaches client-side escaping under NO_BACKSLASH_ESCAPES.
- `j6hyxzjd`: Fetched. RFC 10095 (BCP 249) qualifies as a standards-and-protocols Bulletin but is older (28.4h) than fgfwnica (14.4h). Only one Bulletin a day, freshest first.
- `ltwborrm`: Fetched. Git 2.98 highlights is a release list. Its incremental connectivity check is not the lesson of any live Explainer (github-agent-scale-git covers Spokes quorum, not object checks).
- `rrh3e2da`: Duplicate of ltwborrm (same post).
- `3dkl2gou`: Netflix TechBlog refused the fetch (403), so the design change and a vllm-gr-generative-recommendation link cannot be confirmed.
- `4wfq3cip`: Fresher Bulletin candidate (model availability in Copilot), but not fetched in this run, so not confirmed as a technical change. A model-availability notice is weaker than a design launch.
- `en4wad63`: GPT-Ada private preview in Copilot: an availability notice, not fetched or confirmed.
- `jpqmt6zd`: kuberc reaching stable is a feature graduation. Not fetched; no live Explainer teaches it.
- `vy7tyhup`: GitHub issue timeline UI change, with no design lesson.
- `lcurbr6j`: GitHub email notification fixes: bug fixes only.
- `3uwwegoz`: ChromeOS Dev channel build with no stated security change.
- `fpj3mrpp`: Small webhook feature, less fresh than the chosen Bulletin.
- `bjhcojid`: Fowler Fragments: link roundup, no event.
- `4rju7mjc`: Copilot skills usage post, not an event.
- `ovojd6p4`: Duplicate of 4rju7mjc.
- `fwxovnjw`: PyTorch wheel how-to, no event at a named system.
- `kiy523ww`: curl year-in-review stats.
- `rm5eqnyh`: Java Vector API essay, no event.
- `rsiqmphy`: Fastly customer marketing.
- `uvcsa6xy`: vLLM-SR recipes site announcement.
- `w55x64s2`: APNIC research commentary, no system event.

</details>


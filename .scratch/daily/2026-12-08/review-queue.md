# Daily review queue, 2026-12-08

Drafted by `make daily` (ADR-0009). Every Piece is `draft: true` and unverified. First tick each draft's self-edit boxes while you read it, before you verify ([the checklist](../../../docs/editorial/self-edit-checklist.md)): they check the writing, not the facts, and the self-edit does not replace verification. Then verify every claim against its Source, then `make release` (ADR-0012): it sets `verified:`, removes `draft: true` and keeps each Publication Day. Ticked self-edit boxes never stand in for `verified:`. When you finish a draft, replace the `__` in its `Minutes spent: __` line with the whole minutes you spent on it, reading and checking included (Phase 0, ADR-0015; `make minutes` totals them). The Minutes spent line only logs your time: it never stands in for `verified:`.

## Run 20261208-042421

### Copilot Fusion's routing: a judge decides when the big model runs

`content/briefs/github-copilot-fusion-model-routing.md` · brief · 249 words · fact-checker: 24 claims checked, 1 fixed, 0 removed

**Publish within 72 hours of the Lead's date**, with or after its Explainer: github-copilot-code-review-ensemble, meta-thin-orchestrator

**Drafter asks you to check:**
- [ ] Date: the post is dated 7 December 2026 and has no time. The Brief says 'On 7 December 2026' with no UTC time.
- [ ] 'generally available': the post says Copilot Fusion is 'generally available on all Copilot plans' (it grew from the Project HydraFusion research preview).
- [ ] 'versioned decision table': the post says 'Each effort level's decision table is a versioned file'. The Brief calls it one table for each turn; strictly, there is one table per effort level.
- [ ] Cascade: an efficient model drafts, a read-only judge scores it from 1 to 5, 'A score of 3 or more accepts the draft', and lower scores send the work to a stronger model to repair it. The Brief says the stronger model runs 'only when the judge rejects' the draft. That 'only' is our reading of accept-or-escalate; the post has no 'only'.
- [ ] Critique: 'up to three critics' and 'critics from a different model family'; the original model then revises.
- [ ] 'most turns run as Single': the post says 'Most turns end here' and 'Copilot Fusion runs most turns as Single'.
- [ ] Rank: Fusion Max is first of 17 agents with a score of 60 on the Artificial Analysis Coding Agent Index v2.1 (data dated 4 December 2026), as GitHub reports it. The Artificial Analysis link is https://artificialanalysis.ai/agents/coding-agents?routers=true. The index page itself was not checked: confirm it.
- [ ] Cost per task: $4.13 for Fusion Max and $12.61 for Claude Code with Claude Opus 5.5 (max). These come from table rows in GitHub's post, not a single sentence.
- [ ] Terminal-Bench 4.1: a 71.2% resolution rate, 5.4 points ahead of Claude Code with Claude Opus 5.5 (max) or Claude Fable 5.2 (max), on the tbench.ai leaderboard of 4 December 2026, as GitHub reports it. The post gives no link to the leaderboard. The Brief shortens the comparison to 'Claude Code'.
- [ ] Inference 1: 'We infer the costly call becomes the exception; GitHub publishes no escalation rate.' Check that the post gives no escalation or cascade-rate figure.
- [ ] Inference 2: GitHub's Fusion post and its HydraFusion post never say that critics from another family catch what repeats of one model miss. That claim is sourced to GitHub's code review post ('each model has its own blind spots', https://blog.github.com/ai-and-ml/github-copilot/more-agents-fewer-blind-spots-inside-github-copilot-code-review/) and the github-copilot-code-review-ensemble Explainer. Applying it to Fusion is labelled 'we infer'.
- [ ] 'data, not code: policy rolls back without a code change': the post says policies are data and 'Policy changes ship and roll back without code changes'.
- [ ] Meta comparison: 'Meta's thin orchestrator also routes by fixed rules' is our framing of the meta-thin-orchestrator Explainer (a deterministic router). Check that the analogy to Fusion's decision table is fair: the post does not say whether Fusion scores a turn with a model or with rules.
- [ ] Editor's angle covered: the three plans, the judge escalating scores below 3, critics from another family, and the #1 rank, the $4.13 vs $12.61 figures and the Terminal-Bench numbers attributed to GitHub's post and the Artificial Analysis run. Not included: the post's other figures (67% less cost, 7.7M vs 15.9M tokens, 30 vs 66 min, the 95% cache hit rate, the prompt-cache cost of switching models), cut for the 250-word cap.

**Fact-checker could not confirm:**
- [ ] Artificial Analysis page (https://artificialanalysis.ai/agents/coding-agents?routers=true) confirms 'Coding Agent Index v2.1', but its charts are JS-rendered: rank 1 of 17, score 60, $4.13 / $12.61 and the 4 December data date are not readable there; the Brief attributes them to GitHub's post, which states them
- [ ] Terminal-Bench 4.1 leaderboard (tbench.ai, 4 December 2026) not checked directly; GitHub's post gives no link; 71.2% and 5.4 points are confirmed as GitHub reports them
- [ ] Body word count not measured (Bash wc denied); hand estimate ~246 of 250; check-page reported no brief-length error

**Self-edit before you verify** ([checklist](../../../docs/editorial/self-edit-checklist.md)), ticked by you while you read the draft:
- [ ] Point: I can say the point in one sentence: ______________________________
- [ ] Point: The piece covers one idea; anything else is a Related link.
- [ ] Top of the page: Title: key term in the first two words, plain words, no pun, under ~65 chars.
- [ ] Top of the page: Description: adds the "so what", has a verb, doesn't repeat the title, <=150 chars.
- [ ] Top of the page: Nothing comes before "What happened".
- [ ] Structure: Read only the headings: do they tell the story in order?
- [ ] Structure: No heading says "Background", "Overview", "Introduction" or "Conclusion".
- [ ] Structure: No question headings outside a Repo Profile FAQ.
- [ ] Structure: Each paragraph has one topic, stated in its first sentence.
- [ ] Structure: The whole Brief is 250 words at most, headings included (`brief-length`); cut, don't pad.
- [ ] Sentences: Average about 20 words or fewer; every sentence over ~30 words is split or earns its length.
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
- [ ] Our contribution: Name what this Piece adds that no Source says: ____________________ ("Why it matters" is the contribution: our own analysis, never the Source restated.)
- [ ] Our contribution: Delete every paragraph that only restates a Source.
- [ ] Ending: The last section tells the Reader what they can now do, measure or decide.
- [ ] Ending: No new idea in the last paragraph; no recap of what they just read.
- [ ] Last pass: Read it aloud once. Fix every place you stumbled or got bored.
- [ ] Last pass: Cut big (sections, paragraphs), then small (words). Then cut 10% more.

Minutes spent: __

<details><summary>What the fact-checker changed</summary>

- Fixed: 'picks one of three plans for each coding-agent turn' -> 'picks each turn's plan from three patterns' (post: three workflow patterns, 'tens of thousands of possible plans')

</details>

### ASEA: how Meta's agents reclaim ads inference capacity

`content/explainers/infrastructure-cloud/meta-ads-serving-efficiency-agent.md` · case-study · 2350 words · fact-checker: 78 claims checked, 18 fixed, 4 removed

**Drafter asks you to check:**
- [ ] The Lead was read through a fetch agent that quoted only short fragments and paraphrased the rest. Check every quoted string word for word against the live page, including straight or curly apostrophes in "If a result can't be checked, the task can't be safely delegated.", plus "none can change production on its own", "a signal, not proof", "quietly drain fleet efficiency", "prevents agents from repeatedly pursuing plausible but invalid optimizations.", "Agents find efficiencies faster than we can prove them safe." and "a small latency increase that stayed well within budget".
- [ ] ASEA expanded as 'Ads Serving Efficiency Agent': check the post spells it out this way.
- [ ] Hook and case study: the modeling team ran the investigation using ASEA's domain skills and telemetry view, not ASEA on its own. Check that the hook's 'how ASEA finds capacity like that' does not overstate ASEA's role in the launch.
- [ ] Hook gloss: 'Historical traffic showed that kept capacity high after demand fell, and a one-hour window let it follow demand down.' This paraphrases the post's 'kept capacity elevated after the daily peak' and 'follow declining demand more closely'.
- [ ] TL;DR and costs: 'find efficiencies faster than they can be proven safe' paraphrases the quoted lesson. Check it is fair.
- [ ] Job 2: the p95 from 80% to 60% is read from Figure 4's caption ('Illustrative p95, the 95th percentile'). We gloss it as the 95th-percentile replica's utilization. Check what the p95 actually measures. The 'about a quarter fewer replicas (60 ÷ 80 = 0.75)' figure is our arithmetic and assumes load scales linearly.
- [ ] Job 1: 'a deployment whose demand halves within an hour of its peak … about five extra hours' is a hypothetical labelled as ours.
- [ ] Kraken: the Lead links 'load tests' to the OSDI '16 USENIX page. We name it Kraken, Facebook's 2016 system that load-tests with live user traffic, based on the USENIX page (all ten authors listed under Facebook Inc.).
- [ ] The tail-utilization post (10 July 2024) is linked only as the Lead's 'earlier work'. Its title was taken from the Lead's Related Posts sidebar, and the post itself was not read.
- [ ] Areas listed beyond the four subagents (traffic routing, container sizing, capacity estimation, deployment topology) come from the post's intro. Check the wording.
- [ ] 'Finding quiet ones is relatively straightforward' links the Lead's wording. Check it.
- [ ] Inferences labelled 'we infer': a new telemetry source reaches every subagent; agents would keep rediscovering rejected ideas without recorded exclusions; a wrong retirement hits the data plane; regression detection closes the loop; shorter windows and higher thresholds spend surge headroom.
- [ ] Internal links: /distributed-systems/hdr-histograms-tail-latency/ and /ai-ml-systems/meta-thin-orchestrator/ are both live, with no draft: line. Check that the link format renders.

**Fact-checker could not confirm:**
- [ ] Meta post read through a fetch agent that quoted fragments of up to 125 characters and paraphrased the substrate list, so the remaining paraphrases were checked against its summaries, not the full page text
- [ ] 'The post does not say how many subagents exist': the post names four subagents and lists more optimization areas; left in, since the post gives no count
- [ ] Tail-utilization 2024 post: read; it covers tail utilization and CPU utilization being a poor, time-aggregated load counter, but it doesn't word this as 'hides short bursts'. The I/O claim is now linked to the 2026 post, which credits the earlier work

**Self-edit before you verify** ([checklist](../../../docs/editorial/self-edit-checklist.md)), ticked by you while you read the draft:
- [ ] Point: I can say the point in one sentence: ______________________________
- [ ] Point: The piece covers one idea; anything else is a Related link.
- [ ] Top of the page: Title: key term in the first two words, plain words, no pun, under ~65 chars.
- [ ] Top of the page: Description: adds the "so what", has a verb, doesn't repeat the title, <=150 chars.
- [ ] Top of the page: Hook: one real, linked moment (system, number, failure), not a definition or history.
- [ ] Top of the page: Nut graf: the hook's last sentence says what this piece gives the Reader.
- [ ] Top of the page: TL;DR: the answer in plain words; a reader who stops here is not misled.
- [ ] Structure: Read only the headings: do they tell the story in order?
- [ ] Structure: No heading says "Background", "Overview", "Introduction" or "Conclusion".
- [ ] Structure: No question headings outside a Repo Profile FAQ.
- [ ] Structure: Each paragraph has one topic, stated in its first sentence.
- [ ] Structure: Each H2 is under 250 words; cut, don't pad.
- [ ] Sentences: Average about 20 words or fewer; every sentence over ~30 words is split or earns its length.
- [ ] Sentences: Active voice with a named actor ("the client retried", not "requests were retried").
- [ ] Sentences: Hardest parts use the shortest sentences.
- [ ] Words: Every technical term is defined at first use, and kept where it is the right term.
- [ ] Words: One name per thing: the Source's term every time; a synonym appears once, in brackets, only if Readers search for it.
- [ ] Words: No hype or filler word from voice rule 5's banned list (`house-byline-voice.md`), and no "there is/are" openings.
- [ ] Words: At most one analogy, and it says where it stops being true.
- [ ] Words: No idioms or pop-culture references a non-native reader would miss.
- [ ] Teaching: A concrete example comes before the abstract statement.
- [ ] Teaching: At least one worked example with real numbers (Concept, Case Study, Comparison).
- [ ] Teaching: Every "what" has a "why" or a cost.
- [ ] Teaching: The common confusion is named and corrected ("what it is not").
- [ ] Teaching: The text walks the diagram box by box; the diagram is never left to speak alone.
- [ ] Teaching: Code: introduced by a sentence, realistic, under its licence; README commands verbatim.
- [ ] Evidence: Every claim has its link where the claim is made.
- [ ] Evidence: Every number has a unit, a date or version, what it is compared with, and its caveat.
- [ ] Evidence: Quotes are exact, short, credited, and followed by our own analysis.
- [ ] Evidence: Each inference says "we infer" in its own sentence.
- [ ] Our contribution: Name what this Piece adds that no Source says: ____________________
- [ ] Our contribution: Delete every paragraph that only restates a Source.
- [ ] Ending: The last section tells the Reader what they can now do, measure or decide.
- [ ] Ending: No new idea in the last paragraph; no recap of what they just read.
- [ ] Last pass: Read it aloud once. Fix every place you stumbled or got bored.
- [ ] Last pass: Cut big (sections, paragraphs), then small (words). Then cut 10% more.

Minutes spent: __

<details><summary>What the fact-checker changed</summary>

- Fixed: Hook nut graf: 'how ASEA finds capacity like that' -> 'how ASEA and its encoded skills help engineers find capacity like that' (the six-hour window finding came from historical traffic data, in an investigation the modeling engineers ran themselves)
- Fixed: Quote 'If a result can’t be checked, the task can’t be safely delegated.' now uses curly apostrophes, as the post does
- Fixed: 'leave excess capacity on every other model' -> 'can leave excess capacity on other models' (post: 'can leave excess capacity allocated to other models')
- Fixed: 'Manual tuning fixes one deployment at a time' (not in the post) -> 'Manual tuning cannot keep pace, because the optimal value goes stale'
- Fixed: 'small over-provisioning raises resource use' -> 'even slightly more capacity than needed can significantly raise resource use', now linked
- Fixed: 'assembled the evidence by hand' -> 'assembled the evidence' (the post doesn't say 'by hand')
- Fixed: Skills derive thresholds 'from current load tests' -> 'from current evidence' (post's wording)
- Fixed: Job 1: 'Historical traffic sizes the window' (unsourced) -> 'In Meta's case study, historical traffic showed what a long window cost'
- Fixed: Job 2 p95: removed the unsourced gloss '95th-percentile replica's utilization'; it now says the caption doesn't name the metric, and that we infer it is replica utilization
- Fixed: Job 3 heading: 'two telemetry checks' -> 'three checks' (the post lists three criteria)
- Fixed: Job 3: 'the check reclaimed stranded capacity' -> 'the workflow has helped reclaim otherwise stranded accelerator and CPU capacity', now linked
- Fixed: Case study: removed 'instead of waiting for infrastructure experts' (not in the post); the latency-budget finding is now credited to 'ASEA's analysis', as the post does
- Fixed: Case study table: 'Load tests set the metric and thresholds' -> 'gave evidence for' (the post says load tests 'provided evidence for selecting'); the quote in the table is now linked
- Fixed: 'Two engineers could unknowingly run conflicting tests' -> 'Multiple engineers' (post's wording)
- Fixed: Future validation system: 'Independent systems widen exposure ... roll back on any failure' -> independent systems validate the patch and build staged tests, and a failure at any stage triggers rollback (post's wording)
- Fixed: 'feed canary outcomes back into the skills' -> 'feed production-validation and post-deployment outcomes back', now linked
- Fixed: Thin-orchestrator comparison: that Piece's agents write code changes, so 'keeps the agent on the read side' was wrong; it now says the thin orchestrator keeps its routing deterministic
- Fixed: Added inline Source links to claims that had none (accelerator-to-CPU example, scripts example, three reasons, average CPU/I-O, Figure 4, regression review)
- Removed: 'by hand' (evidence assembly)
- Removed: 'instead of waiting for infrastructure experts'
- Removed: 'Manual tuning fixes one deployment at a time'
- Removed: p95 gloss stated as fact ('95th-percentile replica's utilization')

</details>

### Surrogate keys: purging a CDN cache by group, not by URL

`content/explainers/apis-networking/surrogate-key-cache-purging.md` · concept · 2300 words · fact-checker: 62 claims checked, 7 fixed, 0 removed

**Fills Gap Day 2026-12-05** (ADR-0012): `published` is that day; `make release` keeps it.

**Drafter asks you to check:**
- [ ] Hook: it retells the Lead's illustrative bad-deploy scenario (1 in 1,000 invalid JSON, 99%+ hit ratio), credited as Fastly's scenario, not a real incident. Decide whether that meets the 'real, sourced moment' bar.
- [ ] The Lead's combined example header uses `git-sha-a243ds2`, which is not a valid hex SHA. It is reproduced verbatim in the on-the-wire block and the diagram walk. The hook uses the Lead's other, valid 40-character SHA key.
- [ ] Limit wording differs between Fastly pages: the Surrogate-Key reference says '1024 bytes' and '16,384 bytes'; the Working with surrogate keys guide says '1KB' and '16KB'. The draft cites the reference.
- [ ] https://www.fastly.com/documentation/guides/concepts/edge-state/cache/purging/ returned 200, but its own metadata names it .../full-site-delivery/purging/getting-started-with-purging ('Getting started with purging'). It is the source of the 100,000 purges an hour per customer, 'each key targeted counts as one purge', and the purge definition. Confirm the canonical URL.
- [ ] The API reference anchor #purge-tag (linked by Fastly's guide, and used twice in the draft) did not appear in the fetched content. Check that it resolves.
- [ ] Soft purge serving stale at the edge: only the shield-POP behaviour is stated outright (stale page, Shielding considerations). The edge claim rests on the purging-with-surrogate-keys guide's 'may continue to serve the pre-purge content based on your stale content settings'. Diagram step 8 (else branch) depends on this.
- [ ] Diagram step 6 (the Purge API invalidating at the edge) is labelled our simplification: no Fastly page fetched states how purges propagate, or how long they take.
- [ ] Our arithmetic, labelled as ours: about 100 times the origin request rate right after purge-all at a 99% hit ratio, and about 1,170 keys of the form `product-62952` (14 bytes with a space) in 16,384 bytes.
- [ ] Inferences, each marked 'we infer': keys play no part in request lookup; request collapsing works per object and so cannot absorb a purge-all; a rollout bucket splits cached objects, not users; put broad keys first because of the truncation rule; a dropped key fails silently; the edge cannot tag what only page code knows; a hard purge is the right tool for invalid JSON and Right To Be Forgotten requests; log your own purges, since key purges are not logged.
- [ ] The Lead's VCL snippet `"random-percentage-" randomint(1, 100)` is described in prose, not reproduced. The draft also quotes no VCL code from Fastly's docs, because their licence is unknown.
- [ ] Cloudflare row: the purge-by-tags page shows no soft purge and says a purge results in MISS. The API endpoint (on a separate page) was not fetched and is not cited.
- [ ] Akamai: the original add-cache-tags URL returned 404, so the draft cites the assign-cache-tags and purge-methods pages. Figures used: 128 tags an object, 128 characters a tag, and only the first Edge-Cache-Tag header respected.
- [ ] Varnish xkey: the 'maintenance mode' status and the pointer to yKey come from the DESCRIPTION block of vmod_xkey.vcc on the master branch.
- [ ] Request-collapsing worked example (50 requests a second, 500 ms fetch, 25 concurrent origin requests) and the stale example (max-age=300, stale-while-revalidate=60, 'up to another 60 seconds') are from Fastly's concepts pages.
- [ ] Frontmatter: added `related: [metastable-failures]`. The body links /distributed-systems/metastable-failures/ in the purge-all section.

**Fact-checker could not confirm:**
- [ ] #purge-tag anchor on the Fastly purging API reference (used twice): the fetched markdown shows no element ids, so the anchor's existence is unverified. Fastly's own Purging with surrogate keys guide links to exactly /reference/api/purging/#purge-tag. Kept; the Author should click it on the Preview.
- [ ] Hook bar: the guide asks for 'a real, sourced moment' that happened to a named system. The Lead's scenario is explicitly imagined. It is now labelled honestly, but the Author decides whether an imagined scenario meets that bar.
- [ ] Shield-POP soft-purge sentence (Practice four) is accurate verbatim in substance, but Fastly presents it under 'Shielding considerations' as a hazard: the edge 'may misinterpret the response headers and cache the stale data with a fresh TTL'. The draft states it neutrally; the Author may want that caveat.
- [ ] 'With it, one' (request collapsing): the page says requests are combined into 'a single request to origin' but does not restate the 50/s example's collapsed figure as one. Read as a fair paraphrase; kept.
- [ ] Lead's combined example key `git-sha-a243ds2` (not a valid hex SHA) and `random-12` (other Lead text uses the `random-percentage-` prefix) are reproduced verbatim from the Lead; inconsistency is the Source's.
- [ ] Versioned-URL paragraph (Not the cache key section) carries no source; it is general reasoning, not marked 'we infer'.

**Self-edit before you verify** ([checklist](../../../docs/editorial/self-edit-checklist.md)), ticked by you while you read the draft:
- [ ] Point: I can say the point in one sentence: ______________________________
- [ ] Point: The piece covers one idea; anything else is a Related link.
- [ ] Top of the page: Title: key term in the first two words, plain words, no pun, under ~65 chars.
- [ ] Top of the page: Description: adds the "so what", has a verb, doesn't repeat the title, <=150 chars.
- [ ] Top of the page: Hook: one real, linked moment (system, number, failure), not a definition or history.
- [ ] Top of the page: Nut graf: the hook's last sentence says what this piece gives the Reader.
- [ ] Top of the page: TL;DR: the answer in plain words; a reader who stops here is not misled.
- [ ] Structure: Read only the headings: do they tell the story in order?
- [ ] Structure: No heading says "Background", "Overview", "Introduction" or "Conclusion".
- [ ] Structure: No question headings outside a Repo Profile FAQ.
- [ ] Structure: Each paragraph has one topic, stated in its first sentence.
- [ ] Structure: Each H2 is under 250 words; cut, don't pad.
- [ ] Sentences: Average about 20 words or fewer; every sentence over ~30 words is split or earns its length.
- [ ] Sentences: Active voice with a named actor ("the client retried", not "requests were retried").
- [ ] Sentences: Hardest parts use the shortest sentences.
- [ ] Words: Every technical term is defined at first use, and kept where it is the right term.
- [ ] Words: One name per thing: the Source's term every time; a synonym appears once, in brackets, only if Readers search for it.
- [ ] Words: No hype or filler word from voice rule 5's banned list (`house-byline-voice.md`), and no "there is/are" openings.
- [ ] Words: At most one analogy, and it says where it stops being true.
- [ ] Words: No idioms or pop-culture references a non-native reader would miss.
- [ ] Teaching: A concrete example comes before the abstract statement.
- [ ] Teaching: At least one worked example with real numbers (Concept, Case Study, Comparison).
- [ ] Teaching: Every "what" has a "why" or a cost.
- [ ] Teaching: The common confusion is named and corrected ("what it is not").
- [ ] Teaching: The text walks the diagram box by box; the diagram is never left to speak alone.
- [ ] Teaching: Code: introduced by a sentence, realistic, under its licence; README commands verbatim.
- [ ] Evidence: Every claim has its link where the claim is made.
- [ ] Evidence: Every number has a unit, a date or version, what it is compared with, and its caveat.
- [ ] Evidence: Quotes are exact, short, credited, and followed by our own analysis.
- [ ] Evidence: Each inference says "we infer" in its own sentence.
- [ ] Our contribution: Name what this Piece adds that no Source says: ____________________
- [ ] Our contribution: Delete every paragraph that only restates a Source.
- [ ] Ending: The last section tells the Reader what they can now do, measure or decide.
- [ ] Ending: No new idea in the last paragraph; no recap of what they just read.
- [ ] Last pass: Read it aloud once. Fix every place you stumbled or got bored.
- [ ] Last pass: Cut big (sections, paragraphs), then small (words). Then cut 10% more.

Minutes spent: __

<details><summary>What the fact-checker changed</summary>

- Fixed: Practice three: Fastly 'rejects' duplicate keys was wrong; the Working with surrogate keys guide says duplicates are collapsed into a single instance. Now 'collapses ... into one', plus a marked 'we infer' that duplicates still spend header bytes.
- Fixed: Practice two: the 'Cache header rule' feature name is not on the source page. The guide's path is Create header, Type Cache, Destination http.Surrogate-Key; now 'a header of type Cache, created in the control panel'.
- Fixed: Akamai table row: Invalidate serves stale only 'when configured to do so' (Purge methods page); added 'when configured'.
- Fixed: Hook: the Lead frames the 1-in-1,000 invalid-JSON deploy as imagined ('hypothetical engineer'); now 'the imagined scenario Thom Shutt opens with'.
- Fixed: Practice one: 'because only the service knows which entities it used' was unsourced reasoning; now marked 'We infer'.
- Fixed: Closing: the Fastly-Debug instruction had no link; now `Fastly-Debug: 1` linked to the Surrogate-Key reference, which states it.
- Fixed: The four links to /guides/concepts/edge-state/cache/purging/ now point at the page's own metadata URL, /guides/full-site-delivery/purging/getting-started-with-purging/ (it resolves, same content). The Sources entry is retitled 'Getting started with purging'.

</details>

### NTP era rollover: why time counters wrap and how NTPv5 fixes it

`content/explainers/apis-networking/ntp-era-rollover.md` · concept · 2450 words · fact-checker: 78 claims checked, 16 fixed, 0 removed

**Fills Gap Day 2026-12-07** (ADR-0012): `published` is that day; `make release` keeps it.

**Drafter asks you to check:**
- [ ] The APNIC Lead was read through a fetch tool that paraphrased parts of it. Check that these quotes are verbatim: 'one fault in one network', 'is not a replacement for NTP or NTS', 'unchanged since RFC 958 in September 1985', 'loops... let every source agree', 'ready for Working Group Last Call', 'not yet an IETF standard', 'seven Roughtime servers tested against eight clients', 'does not encrypt payloads', and 'which client versions and startup states'.
- [ ] Telstra's 1,024 weeks and 'November 2006' come only from the APNIC post. Telstra's own statements (the Senate opening statement and the 2 Sept investigation post) give neither, and the TAP findings PDF could not be read. Check the TAP PDF if you want first-party support.
- [ ] The GPS week-rollover link (1,024 = 2^10, so a 10-bit week counter) is stated as 'we infer' because no Source names it. No first-party GPS page was reachable: gps.gov/support/user/rollover returned 404 and the USNO page failed DNS.
- [ ] 'At 2:50am' comes from the Senate statement, whose footnote revised it from 3:38am. The statement gives no time zone. Check that the wording 'came back online after maintenance and began supplying incorrect timing' matches the footnote.
- [ ] RFC 5905 Figure 4 gives 8 Feb 2036 as 'First day NTP Era 1'. The draft says era 0's last day is 7 Feb 2036, which matches the APNIC post. The RFC gives no time of day.
- [ ] RFC 5905 quote: 'if the client is set within 68 years of the server before the protocol is started, correct values are obtained'. This is from Section 6 as fetched. Confirm the anchor and the lowercase 'if'.
- [ ] NTPv5 Section 3 quotes were read from draft -10, dated 29 Oct 2026. These include 'extends the unambiguous time interval from 136 years to about 35000 years', removed modes 'For security reasons' (paraphrased, not quoted), and 'Support for announcing leap seconds is removed'. Check that -10 is still the current revision.
- [ ] The header row in the text block ('| Timescale | Era | Flags |') is reproduced from the draft's Section 6 figure. Confirm that an excerpt this short is fine under the IETF Trust terms.
- [ ] The NTS-KE round-trip count (3: TCP, TLS 1.3, NTS-KE reply) and the 50 ms RTT are ours. They rest on RFC 8446 Section 2: 'Application Data MUST NOT be sent prior to sending the Finished message'.
- [ ] The worked era examples (seconds field 3,600; a client in 2035 picks era 1; a client with no time lands at 01:00 on 1 Jan 1900) and 7,168 days ≈ 19.6 years are our arithmetic.
- [ ] RFC 10049 details were read from a tool that truncated some sections: Section 5.1 (at least 1,024 bytes over UDP), Section 5.2.5 (RADI at least 3 without leap-second info), Section 8.1 ('not run by the same parties') and Section 8.4.1 (report format). Check the anchors, especially #section-8.1 and #section-8.4.1.
- [ ] Author names and dates for RFC 5905, RFC 8915 and RFC 8446 in the Sources list are from memory, not from the fetches. Check them.
- [ ] The 'Steps 3 and 4' section links the RFC 8915 abstract quote to the RFC page root, which has no anchor. Add #abstract if you prefer.
- [ ] The related: frontmatter key is set to [dnssec-root-key-rollover]. Remove it if the related list should stay empty.

**Fact-checker could not confirm:**
- [ ] The TAP Findings Report PDF (TAPFindingsforTelstraOutage.pdf) could not be read as text, so it is unknown whether it mentions 1,024 weeks, 2006 or a GPS week rollover. 1,024 weeks and November 2006 rest on the APNIC post alone.
- [ ] The Senate statement gives no time zone for 2:50am. The draft gives none either, and we assume Australian local time.
- [ ] We did not check the IETF Trust licence terms for reproducing the one NTPv5 Figure 2 header row in the text block. It is a single attributed row, and the Author should confirm it is acceptable.
- [ ] The #abstract anchors on rfc-editor.org HTML (RFC 10049 and RFC 8915) were not checked as live fragment IDs. The text is confirmed to be in each Abstract.
- [ ] The NTS-KE round-trip count of 3, the 50 ms RTT, the 500 ms total and the worked era arithmetic are our own figures. They are labelled as ours, and the arithmetic was checked: 8 July 2026 minus 7,168 days is 22 November 2006.

**Self-edit before you verify** ([checklist](../../../docs/editorial/self-edit-checklist.md)), ticked by you while you read the draft:
- [ ] Point: I can say the point in one sentence: ______________________________
- [ ] Point: The piece covers one idea; anything else is a Related link.
- [ ] Top of the page: Title: key term in the first two words, plain words, no pun, under ~65 chars.
- [ ] Top of the page: Description: adds the "so what", has a verb, doesn't repeat the title, <=150 chars.
- [ ] Top of the page: Hook: one real, linked moment (system, number, failure), not a definition or history.
- [ ] Top of the page: Nut graf: the hook's last sentence says what this piece gives the Reader.
- [ ] Top of the page: TL;DR: the answer in plain words; a reader who stops here is not misled.
- [ ] Structure: Read only the headings: do they tell the story in order?
- [ ] Structure: No heading says "Background", "Overview", "Introduction" or "Conclusion".
- [ ] Structure: No question headings outside a Repo Profile FAQ.
- [ ] Structure: Each paragraph has one topic, stated in its first sentence.
- [ ] Structure: Each H2 is under 250 words; cut, don't pad.
- [ ] Sentences: Average about 20 words or fewer; every sentence over ~30 words is split or earns its length.
- [ ] Sentences: Active voice with a named actor ("the client retried", not "requests were retried").
- [ ] Sentences: Hardest parts use the shortest sentences.
- [ ] Words: Every technical term is defined at first use, and kept where it is the right term.
- [ ] Words: One name per thing: the Source's term every time; a synonym appears once, in brackets, only if Readers search for it.
- [ ] Words: No hype or filler word from voice rule 5's banned list (`house-byline-voice.md`), and no "there is/are" openings.
- [ ] Words: At most one analogy, and it says where it stops being true.
- [ ] Words: No idioms or pop-culture references a non-native reader would miss.
- [ ] Teaching: A concrete example comes before the abstract statement.
- [ ] Teaching: At least one worked example with real numbers (Concept, Case Study, Comparison).
- [ ] Teaching: Every "what" has a "why" or a cost.
- [ ] Teaching: The common confusion is named and corrected ("what it is not").
- [ ] Teaching: The text walks the diagram box by box; the diagram is never left to speak alone.
- [ ] Teaching: Code: introduced by a sentence, realistic, under its licence; README commands verbatim.
- [ ] Evidence: Every claim has its link where the claim is made.
- [ ] Evidence: Every number has a unit, a date or version, what it is compared with, and its caveat.
- [ ] Evidence: Quotes are exact, short, credited, and followed by our own analysis.
- [ ] Evidence: Each inference says "we infer" in its own sentence.
- [ ] Our contribution: Name what this Piece adds that no Source says: ____________________
- [ ] Our contribution: Delete every paragraph that only restates a Source.
- [ ] Ending: The last section tells the Reader what they can now do, measure or decide.
- [ ] Ending: No new idea in the last paragraph; no recap of what they just read.
- [ ] Last pass: Read it aloud once. Fix every place you stumbled or got bored.
- [ ] Last pass: Cut big (sections, paragraphs), then small (words). Then cut 10% more.

Minutes spent: __

<details><summary>What the fact-checker changed</summary>

- Fixed: Opening: the NTP server 'was brought back online after maintenance and began progressively supplying incorrect timing' (Senate statement and its footnote 2). It is described as keeping Telstra's mobile network in time, not as sitting 'in' it.
- Fixed: Opening: changed to 'A software update had not been applied to the GPS card inside it', matching the Senate statement's wording.
- Fixed: Opening: the APNIC post says the GPS card supplied the 1,024-week (November 2006) date and the server adopted it. The draft had said the server served it.
- Fixed: Telstra's account: 'undocumented design change' changed to 'a design change that had not been properly documented'. Also 'published statements' narrowed to 'two statements', because the TAP PDF could not be read.
- Fixed: APNIC: 'unchanged since RFC 958' changed to 'constant since RFC 958', and 'will still run' changed to 'will be running', to match the post.
- Fixed: RFC 10049: the 'even for clients without any idea of what time it is' quote now links #abstract, where the phrase actually appears, instead of #section-1.
- Fixed: RFC 10049: 'ships with a static list' changed to 'holds a fairly static list' (Section 1). 'Trusting them needs no clock' is now marked 'We infer'.
- Fixed: RFC 10049: 'seconds since 1970' now links Section 4.1.4, where the Unix epoch is defined.
- Fixed: RFC 10049 Section 8.4.1: link text changed to 'a list of response objects, sorted in the order received'. 'Someone lied' and 'anyone can check it' are now marked as our inferences.
- Fixed: RFC 10049 Section 9.4: 'wrong times' changed to 'invalid times'.
- Fixed: RFC 8915: the NTS-KE abstract quote now links #abstract. 'Refuses any TLS version earlier than 1.3' changed to 'must not negotiate' (Section 3).
- Fixed: RFC 8915 Section 8.5: the passage is now framed as one of several mitigations for a certificate that looks expired. It no longer calls it a fallback for clients without Roughtime, which the 2020 RFC never mentions.
- Fixed: APNIC: 'takes control of the clock' changed to 'assumes control of the clock'.
- Fixed: APNIC: the post asks 'Which client versions and startup states should we test?' as a question. The draft had presented it as a list of tests against a server past 2036. Testing past 7 February 2036 is now marked as our suggestion.
- Fixed: Telstra investigation post: 'now tests network changes in a lab' changed to 'introduced more testing of network changes in lab environments'.
- Fixed: APNIC interop table: changed to 'seven Roughtime servers and eight Roughtime clients'. 'About half a second' is now credited to our ledger.

</details>

### vLLM sleep mode: how it frees all but 3 MiB of a GPU for RL

`content/explainers/ai-ml-systems/vllm-sleep-mode-colocated-rl.md` · case-study · 2400 words · fact-checker: did not run

**Fills Gap Day 2026-12-07** (ADR-0012): `published` is that day; `make release` keeps it.

**Drafter asks you to check:**
- [ ] The Source was read through a fetch agent, whose report reworded the text. Check every short quote word for word on the page: "accuracy doesn't change", "In colocated RL, vLLM sleeps between rollouts so the trainer can use the GPUs.", "can only be freed by a checkpoint or a restart" and "What runs on main today is single-node TP without expert parallelism, on driver 610."
- [ ] Section anchors were taken from the post's table of contents (for example #step-1-release-what-vllm-owns--4887-mib and #a-second-model-on-main-minimax-m31-flash). Check that each one resolves.
- [ ] Step 1 gap: the prose frees 3,779 MiB (3,410 MiB of it CUDA contexts on GPU0), but 16,730 to 4,887 MiB needs 11,843 MiB. The piece says the prose does not itemise the other 8,064 MiB (our arithmetic) and points to Figure 2. Check Figure 2 and adjust if the figure itemises it.
- [ ] Our arithmetic, labelled in the piece: +6.4% (3,041 to 3,235 tokens/s), +0.7% (3,235 to 3,257), restart 214–293 s (135–175 + 79–118), weight-copy bandwidth about 64–107 GiB/s and 160–200 GiB/s with NUMA binding, checkpoint adds about 2 s per sleep and 4 s per wake (Step 1 rows against Step 2 rows, cycles 2–3).
- [ ] The Step 1 bullet links vllm#72037 for the cudaHostAlloc backups and calls vllm#72093 (locking) 'still open'. The post lists vllm#72037 as merged and vllm#72093 as open. The PR pages themselves were not read.
- [ ] The Sources list links several GitHub PRs (vllm#67756, #72037, #72093, #64186, #56373, #67899, #67898; aoshen02/vllm#220, #239) using the post's own descriptions. Their pages were not fetched, so confirm the titles and states.
- [ ] Step 3 table: '0 of 88, against 5 of 24 without' (NUMA policy, low pressure) and '3 of 40' (strict binding, most-pressured nodes) come from the Step 3 prose. '0 in 132 samples' is 33 sleeps on two nodes. Check these against the Results tables, which split strict (56 GPUs) and soft (32 GPUs).
- [ ] 'AlanFokCo of Alibaba Cloud built it in vllm#64186' is how the post credits the work (the handle is unlinked there). Confirm the wording.
- [ ] Hardware: 'one GB300 node' and 'four GPUs' (DP4EP4; the post says 'the same four GPUs' for the trainer). The trainer run's GPU type is not stated, and the piece says so.
- [ ] The Grace mechanism is presented as the post explains it. The piece does not expand SAM, because the post does not.
- [ ] Next steps paraphrase the IMEX item as 'validate the driver fix for a lost fabric-memory subscription after Restore'. Check this against the Limits section.
- [ ] Description is about 135 characters. The build passed, but confirm it is within 150.

**Self-edit before you verify** ([checklist](../../../docs/editorial/self-edit-checklist.md)), ticked by you while you read the draft:
- [ ] Point: I can say the point in one sentence: ______________________________
- [ ] Point: The piece covers one idea; anything else is a Related link.
- [ ] Top of the page: Title: key term in the first two words, plain words, no pun, under ~65 chars.
- [ ] Top of the page: Description: adds the "so what", has a verb, doesn't repeat the title, <=150 chars.
- [ ] Top of the page: Hook: one real, linked moment (system, number, failure), not a definition or history.
- [ ] Top of the page: Nut graf: the hook's last sentence says what this piece gives the Reader.
- [ ] Top of the page: TL;DR: the answer in plain words; a reader who stops here is not misled.
- [ ] Structure: Read only the headings: do they tell the story in order?
- [ ] Structure: No heading says "Background", "Overview", "Introduction" or "Conclusion".
- [ ] Structure: No question headings outside a Repo Profile FAQ.
- [ ] Structure: Each paragraph has one topic, stated in its first sentence.
- [ ] Structure: Each H2 is under 250 words; cut, don't pad.
- [ ] Sentences: Average about 20 words or fewer; every sentence over ~30 words is split or earns its length.
- [ ] Sentences: Active voice with a named actor ("the client retried", not "requests were retried").
- [ ] Sentences: Hardest parts use the shortest sentences.
- [ ] Words: Every technical term is defined at first use, and kept where it is the right term.
- [ ] Words: One name per thing: the Source's term every time; a synonym appears once, in brackets, only if Readers search for it.
- [ ] Words: No hype or filler word from voice rule 5's banned list (`house-byline-voice.md`), and no "there is/are" openings.
- [ ] Words: At most one analogy, and it says where it stops being true.
- [ ] Words: No idioms or pop-culture references a non-native reader would miss.
- [ ] Teaching: A concrete example comes before the abstract statement.
- [ ] Teaching: At least one worked example with real numbers (Concept, Case Study, Comparison).
- [ ] Teaching: Every "what" has a "why" or a cost.
- [ ] Teaching: The common confusion is named and corrected ("what it is not").
- [ ] Teaching: The text walks the diagram box by box; the diagram is never left to speak alone.
- [ ] Teaching: Code: introduced by a sentence, realistic, under its licence; README commands verbatim.
- [ ] Evidence: Every claim has its link where the claim is made.
- [ ] Evidence: Every number has a unit, a date or version, what it is compared with, and its caveat.
- [ ] Evidence: Quotes are exact, short, credited, and followed by our own analysis.
- [ ] Evidence: Each inference says "we infer" in its own sentence.
- [ ] Our contribution: Name what this Piece adds that no Source says: ____________________
- [ ] Our contribution: Delete every paragraph that only restates a Source.
- [ ] Ending: The last section tells the Reader what they can now do, measure or decide.
- [ ] Ending: No new idea in the last paragraph; no recap of what they just read.
- [ ] Last pass: Read it aloud once. Fix every place you stumbled or got bored.
- [ ] Last pass: Cut big (sections, paragraphs), then small (words). Then cut 10% more.

Minutes spent: __

### Not drafted

- `mhc5ma4z` shopify-webmcp-storefront-tools: Not drafted, and the file is unchanged. The Source is not the problem: the run stopped before the Source fetch came back. The Source has since been read in full, and it can carry a case study: Yoav Weiss, Shopify Engineering, 1 Dec 2026, https://shopify.engineering/webmcp. It covers three ways agents reach a site (server-side, embedding, co-browsing). It covers the first version that translated the server-side MCP tools, and how Standard Actions fixed the cart drift it caused. It covers add_to_cart duplicate adds and their replacement by UCP create_cart and update_cart, which take the full cart state in and return it out, reject out-of-band changes and make a repeat call change nothing. It also covers consequentialHint on checkout completion, tools reset by navigation with a shared-worker proposal, evals in CI, and the benchmark: 10.3 s vs 27.4 s per attempt, 58% cheaper, 60/60 vs 56/60. Bash is denied in this session, so scripts/daily/check-page.sh cannot run here either. Rerun the drafting task where WebFetch and the check script are available.

<details><summary>Leads the editor rejected</summary>

- `ee43u2y4`: GitHub Actions status page gives a timeline only; it states no cause and promises an RCA later.
- `kilqvk67`: Duplicate of cjppamsp (same Copilot Fusion post via another feed).
- `2sqxap6i`: Security advisory whose only value is the patch action: a Bulletin, none allowed today.
- `w5v2hhfs`: Advisory, action-only: a Bulletin, none allowed today.
- `4esd7ura`: Advisory, action-only: a Bulletin, none allowed today.
- `dwpghu3s`: Advisory, action-only: a Bulletin, none allowed today.
- `igc5ncwh`: Advisory, action-only: a Bulletin, none allowed today.
- `dg5ptoyy`: Advisory, action-only: a Bulletin, none allowed today; no live Explainer teaches LDAP injection.
- `ooxeqosw`: Advisory, action-only: a Bulletin, none allowed today.
- `sm3h7tyt`: Advisory, action-only: a Bulletin, none allowed today.
- `khgnpvts`: Advisory, action-only: a Bulletin, none allowed today.
- `fs2s7tta`: Advisory, action-only: a Bulletin, none allowed today.
- `3zzc7rhr`: Advisory, action-only: a Bulletin, none allowed today.
- `wfd3in7k`: node-tar advisory, action-only: a Bulletin, none allowed today.
- `x2zktldv`: node-tar advisory, action-only: a Bulletin, none allowed today.
- `kwgojedn`: CISA KEV entry, patch action only: a Bulletin, none allowed today.
- `j6ab2cxr`: IETF Last Call deadline, action-only: a Bulletin, none allowed today.
- `emjmkcfa`: Beta release announcement; no design lesson.
- `fmmxfwe6`: Point release; no design lesson.
- `36fmfmcr`: Appointments announcement.
- `i7pjau6n`: Opinion/link roundup.
- `4iatvllj`: Source returned 403; mechanism could not be confirmed.
- `sl7mksht`: AWS page body did not load on fetch (navigation only); mechanism unconfirmed.
- `peyz6esu`: AWS page body did not load on fetch; mechanism unconfirmed.
- `6wrbqxrd`: AWS page body did not load on fetch; could not confirm a genuine comparison.
- `k7cbp2lg`: AWS page body did not load on fetch; mechanism unconfirmed.
- `hed45tzf`: AWS page body did not load on fetch; migration how-to, mechanism unconfirmed.
- `nqqyzfwl`: Part 2 of the same collation how-to; body not loadable on fetch.
- `zw4fvccn`: AWS page body did not load on fetch; mechanism unconfirmed.
- `6o7bdn4h`: AWS customer story; AWS bodies unreadable on fetch.
- `b7qljagp`: AWS customer-success story; AWS bodies unreadable on fetch.
- `fgoelkhl`: AWS customer-success benchmark story; AWS bodies unreadable on fetch.
- `4cvy4r4w`: Price-performance marketing post.
- `p4scdfel`: Opinion piece on hypothetical breaks; no single mechanism taught.
- `qhyzeyrv`: BFCM recap of traffic stats; no mechanism or trade-offs.
- `dnhg25oj`: Roadmap announcement with milestone dates; thin mechanism.
- `cf4iiwcs`: Product announcement; no technical detail.
- `xf7a2eoa`: Stub notice linking to the JEP; no readable content.
- `326afhok`: Solid GPU-kernel deep dive, but ai-ml-systems is the thickest Vertical; held back for balance.
- `sqa6ebbo`: Substantive AI-assisted cryptanalysis, but ai-ml-systems is crowded and the full paper is still pending; held.
- `cuflad4q`: Considered as a Brief but it reports no event; picked as a Case Study instead.

</details>


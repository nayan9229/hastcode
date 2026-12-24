# Daily review queue, 2026-12-24

Drafted by `make daily` (ADR-0009) or `make write` (ADR-0021). Every Piece is `draft: true` and unverified. First tick each draft's self-edit boxes while you read it, before you verify ([the checklist](../../../docs/editorial/self-edit-checklist.md)): they check the writing, not the facts, and the self-edit does not replace verification. Then a Reviewer verifies every claim against its Source and writes their id (site.yaml's `reviewers`) in the draft's `Reviewer: __` line, and the Author releases the drafts each Reviewer verified with `make release REVIEWER=<that id>` (ADR-0012, ADR-0021; while site.yaml lists no Reviewer, the Author verifies and releases without `REVIEWER=`): it sets `verified:`, removes `draft: true` and keeps each Publication Day. Ticked self-edit boxes never stand in for `verified:`. When you finish a draft, replace the `__` in its `Minutes spent: __` line with the whole minutes you spent on it, reading and checking included (Phase 0, ADR-0015; `make minutes` totals them). The Minutes spent line only logs your time: it never stands in for `verified:`.

## Run 20261224-130756

### Cloudflare's TEPD on Workers AI: check the cache before encoding

`content/briefs/cloudflare-workers-ai-tepd-disaggregation.md` · brief · 248 words · fact-checker: 24 claims checked, 5 fixed, 0 removed

**Publish within 72 hours of the Lead's date**, with or after its Explainer: disaggregated-inference, cloudflare-infire-inference-engine

**Aim** ([query-first](../../../docs/editorial/query-first-guide.md)): does the page answer these?

- Primary query: cloudflare tepd disaggregation workers ai
- Follow-up queries:
  - tokenize encode prefill decode disaggregation how it works
  - vision encoder separate gpu pool multimodal llm serving
  - kv cache aware routing before image encoding
  - cloudflare workers ai ttft improvement deepseek v4.1 flash
  - prefill decode disaggregation vs tepd
- Gap: Search for TEPD returns only Cloudflare's older PD and Infire posts and secondary summaries. No result shows the four pools next to each other with their hardware, or the before-and-after production numbers in one place.
- Artifact: Table with one row per stage (tokenizer, encoder, prefill, decode): hardware per replica (CPU, 1xH200, 4xH200, 8xH200), what the stage hands to the next one, and the production before/after figures from the post (p95 TTFT 10.31 s to 4.96 s, p99 prefill queue 4.43 s to 2.20 s, 92.36% of encoder calls skipped), each linked to the post.

**Drafter asks you to check:**
- [ ] Hardware differs from the editor's angle. The post gives 1xH200 encoder, 4xH200 prefill and 8xH200 decode only as its BENCHMARK setup ('both using a single 4xH200 prefill and a single 8xH200 decode pod'; 'four 1xH200 encoder replicas and four CPU-only tokenizer replicas'). For production it says only 'just four single-GPU encoder replicas support our entire production deployment', with no GPU type and no prefill or decode pod size. So the table's column is headed 'Benchmark', and a sentence says that production runs four single-GPU encoders. Confirm that framing.
- [ ] Publication time of 23 December 2026 at 20:11 UTC comes from the page's JSON-LD datePublished (2026-12-23T20:11:04Z). The post shows no visible date or author names.
- [ ] p95 TTFT 'dropped 51.9% from 10.31 seconds to 4.96 seconds' after DeepSeek-V4.1-Flash-1214's production traffic moved to TEPD. The chart caption gives the windows as 'December 9-10' (no year stated): TEPD took 0.8% of requests before cutover and about 89% after. The caption adds 'Traffic mix and fleet size varied between the two windows'; the Brief names that caveat.
- [ ] The p99 prefill queue wait went 'from 4.43 to 2.20 seconds' in production. The table puts it on the Prefill row.
- [ ] The Source's words are 'skipping 92.36% of encodings', placed in the production section. The editor's '92% of encoder calls' is close, but the post does not define the denominator. The table cell reads '92.36% skipped' on the Encode row.
- [ ] The 4.2x request throughput over PD is a benchmark figure: 512 MP-DocVQA questions, warm cache, 32 concurrent requests ('At 32, that grew to 4.2x'). Check that 4.2x means TEPD's request throughput relative to PD.
- [ ] Each 'Hands on' cell needs checking. Tokenizer: 'complete sequence of token IDs' plus 'positions and lengths of the image placeholders', sent to the load balancer. Encoder: embeddings sent directly to the prefill pod's GPU memory via vLLM's EC Connector and Mooncake RDMA. Prefill: KV cache. Decode: 'New tokens' is our wording; the post says decode reuses the KV representations 'to compute attention for each new token'. The post does not describe how KV moves from prefill to decode.
- [ ] The cause sentences paraphrase the post. Encoders 'compete with the language model for GPU resources' and reduce KV cache memory. Tokenization bottleneck: 'GPUs can sit idle as they wait for the CPU'. Scaling coupling: 'scaling any one of them means scaling all of them', including 'the expensive GPUs used for prefill'.
- [ ] The comparison with Infire ('as Infire does with KV pages') is our analogy, drawn from the live Infire Case Study. The TEPD post does not mention Infire, and its encoders run vLLM (--mm-encoder-only). Check that the sentence does not read as a claim that TEPD uses Infire.
- [ ] The 'independently scaled' services claim links the post. The PD pods link goes to Cloudflare's earlier post, high-performance-llms#prefill-decode-pd-disaggregation, which the TEPD post itself cites.
- [ ] The follow-up queries were all answered from the Source; none were dropped. No quote is used. The Source's headline sentences are paraphrased, never reproduced.
- [ ] KV cache and RDMA are not defined inline because of the 250-word cap. The disaggregated-inference and Infire Explainers define them.

**Fact-checker could not confirm:**
- [ ] Publication time 23 Dec 2026 20:11 UTC appears only in the JSON-LD datePublished (2026-12-23T20:11:04.192Z). The page shows no visible date or author.
- [ ] The post does not say what 92.36% is a share of. The table reads '92.36% skipped' on the Encode row, which matches the Source's 'skipping 92.36% of encodings'.
- [ ] Production prefill and decode pod sizes and the production GPU model are not stated. The drafter's framing holds: the table column is labelled Benchmark, and production is described only as 'four single-GPU encoder replicas'.
- [ ] 'New tokens' in the Decode row is our wording. The post says decode reuses the KV representations 'to compute attention for each new token', and it does not describe how KV moves from prefill to decode.
- [ ] 'on prefill pods' is supported by the post's 'running tokenization, encoding, and prefill on the same pod' (monolithic section), but the post never says tokenization ran on the GPUs.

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
- [ ] Our contribution: Name what this Piece adds that no Source says: ____________________ ("Why it matters" is the contribution: our own analysis, never the Source restated.)
- [ ] Our contribution: Delete every paragraph that only restates a Source.
- [ ] Ending: The last section tells the Reader what they can now do, measure or decide.
- [ ] Ending: No new idea in the last paragraph; no recap of what they just read.
- [ ] Last pass: Read it aloud once. Fix every place you stumbled or got bored.
- [ ] Last pass: Cut big (sections, paragraphs), then small (words). Then cut 10% more.

Minutes spent: __
Reviewer: __

<details><summary>What the fact-checker changed</summary>

- Fixed: 'independently scaled' services changed to 'independently scalable', the Source's word ('independently scalable services').
- Fixed: 'skips images the cached prefix covers' changed to 'skips images a cached prefix fully covers' and linked. The Source says 'skip re-encoding images that are fully covered by a reusable KV cache prefix'; the claim had no link before.
- Fixed: Infire analogy changed from 'as Infire does with KV pages' to 'as Infire's prefill writes KV pages into decode's'. It now says what Infire does (the Infire Explainer: prefill writes 64-token FP8 KV pages into decode's GPU memory over RDMA via Mooncake), so it no longer reads as though TEPD uses Infire. The TEPD post never mentions Infire, and its encoders run vLLM --mm-encoder-only.
- Fixed: The table's 'Benchmark' and 'Hands on' headers had no links; both now link the Source. Benchmark: four 1xH200 encoder replicas, four CPU-only tokenizer replicas, one 4xH200 prefill pod, one 8xH200 decode pod. Hands on: token IDs plus image placeholder positions, embeddings, KV cache, attention for each new token.
- Fixed: Trimmed to the 250-word cap after the fixes (the build had failed at 253): 'Hardware is per replica in Cloudflare's benchmark' became 'Benchmark hardware is per replica', and a trailing 'too' was dropped.

</details>

### GitHub secret scanning adds CrowdStrike and GoDaddy detectors

`content/bulletins/github-secret-scanning-crowdstrike-godaddy-detectors.md` · bulletin · 244 words · fact-checker: 22 claims checked, 6 fixed, 2 removed

**Publish within 72 hours of the Lead's date**, by 2026-12-27 00:05 IST (`lead_published` plus 72 hours). A Bulletin is never moved to a Gap Day: past that time it is stale, so delete it (`git rm`) instead of releasing it.

Source: https://blog.github.com/changelog/2026-12-23-secret-scanning-adds-crowdstrike-and-godaddy-detectors/ · beat `cloud-and-developer-tools`

**Aim** ([query-first](../../../docs/editorial/query-first-guide.md)): does the page answer these?

- Primary query: github secret scanning crowdstrike godaddy detector
- Follow-up queries:
  - github secret scanning crowdstrike falcon token
  - github push protection blocked by default new token types december 2026
  - godaddy personal access token secret scanning
  - github secret protection private repositories which plans
  - github push protection enable for organization
- Gap: Searches return only GitHub's generic supported-patterns tables, with no CrowdStrike or GoDaddy rows visible. Nothing separates what is newly detected (alerts) from what push protection newly blocks by default, or says who gets each.
- Artifact: Limits table with these columns: provider, token type id, change (new alert detector or now push-protection default), and coverage (public repos free; private or internal org repos need GitHub Secret Protection). Ten rows, each linked to the 23 Dec 2026 changelog.

**Drafter asks you to check:**
- [ ] Ten secret type identifiers in the table match the changelog's two tables exactly: crowdstrike_cid, crowdstrike_falcon, godaddy_personal_access_token (detectors added); buildkite_user_access_token, cloudflare_access_service_token, docker_swarm_unlock_key, firebase_cloud_messaging_server_key, flickr_api_key, gitlab_pipeline_trigger_token, siemens_code_token (push protection defaults).
- [ ] Provider names per row (CrowdStrike, GoDaddy, Buildkite, Cloudflare, Docker, Firebase, Flickr, GitLab, Siemens) match the changelog's Provider column.
- [ ] Date: the page shows 23 December 2026 with no time; the body says 'from 23 December 2026' with no time zone. lead_published (2026-12-24T00:05:45+05:30 = 18:35 UTC on 23 Dec) comes from the feed, not the page.
- [ ] Coverage: the changelog's availability sentence says free for public repositories, and available for organization-owned private and internal repositories with GitHub Secret Protection. The table cells shorten this to 'Public; private with Secret Protection', and the prose says private/internal 'need' Secret Protection; check that this wording is faithful.
- [ ] 'Push protection now blocks seven existing token types by default, refusing commits that contain them': the source says 'When push protection is enabled, commits that contain these secrets are blocked.' Check 'existing' (the editor's angle; the changelog shows these as default changes, not new detectors).
- [ ] 'Nothing needs doing.' The changelog has no 'no action required' wording; this is our reading of a changelog that names no action. Keep or soften.
- [ ] 'Where push protection is off, we infer nothing is blocked; the new detectors only raise alerts': an inference marked 'we infer'. The changelog does not discuss repositories without push protection.
- [ ] Why it matters is our own analysis: an alert comes after the token reaches Git history, and a block stops the commit; 'we infer some automated commits will now fail'. None of it is stated in the changelog.
- [ ] Follow-up query left out, Source cannot answer it: 'github secret protection private repositories which plans'. The changelog names GitHub Secret Protection but no plans (Team/Enterprise) or prices.
- [ ] Follow-up query left out, Source cannot answer it: 'github push protection enable for organization'. The changelog gives no steps for enabling push protection.
- [ ] The changelog says Partner alerts notify the issuer for public repositories and User alerts notify the repository owner, but it does not mark which alert type each new detector uses; the Bulletin therefore says nothing about Partner vs User alerts.
- [ ] 'CIDs' is left undefined because the changelog does not define it (we believe it is CrowdStrike's customer ID, but that is not sourced). Decide whether to leave it as is.
- [ ] The source was read through a fetch helper that gave the tables word for word but only a paraphrase of the availability sentence. Read the full page in a browser once against the draft.

**Fact-checker could not confirm:**
- [ ] Exact wording of the availability sentence. The fetch helper would only paraphrase it ('free for public repositories and available for organization-owned private and internal repositories with GitHub Secret Protection'). The draft's 'need GitHub Secret Protection' fits that paraphrase, but the Author should read it against the page in a browser.
- [ ] The 'CrowdStrike Falcon tokens' and 'CrowdStrike CIDs' wording came from the helper's paraphrase of the prose. The secret-type identifiers and provider names match the two tables exactly.
- [ ] 'author: tomas-eklund' was kept, even though the brief said 'no author'. The bulletin writing guide and site.yaml map cloud-and-developer-tools to Tomas Eklund, and the build fails (byline-area) on a Bulletin with no author. The Author should settle this conflict.
- [ ] 'Nothing needs doing.' and the two 'we infer' sentences are our own reading. The changelog names no action and does not mention repositories without push protection. They are kept, and the inferences are marked.
- [ ] Why it matters ('alert comes after the token reaches Git history, so it must still be rotated'; 'check that push protection is on, and search CI config') is our own analysis, not sourced. That is allowed in this section.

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

- Fixed: Table 'Coverage' column ('Public; private with Secret Protection') removed: it dropped the source's 'organization-owned' and 'internal'. The prose sentence already gives the availability correctly: free for public repositories; organization-owned private and internal repositories with GitHub Secret Protection.
- Fixed: 'Push protection now blocks seven existing token types by default' changed to 'Where push protection is enabled, it now blocks seven more token types by default'. The source makes blocking conditional on push protection being enabled, and nothing in it supports 'existing'. Now linked to source_url.
- Fixed: '[from 23 December 2026]' changed to '[its changelog said on 23 December 2026]'. The page shows only a publication date, with no effective date, time or time zone.
- Fixed: Identifier sentence (crowdstrike_falcon / crowdstrike_cid) now linked inline to source_url.
- Fixed: Description: 'push protection blocks' changed to 'enabled push protection blocks' to match the source's condition.
- Fixed: Why it matters: added 'where push protection is on' to 'For seven token types, cleanup becomes a refused commit'.
- Removed: 'existing' (unsupported qualifier on the seven push-protection token types)
- Removed: Coverage column of the table (10 cells of unfaithful availability shorthand)

</details>

### Hex's DuckDB execution engine: a Rust Hub and in-process workers

`content/explainers/databases-storage/hex-duckdb-execution-engine.md` · case-study · 2350 words · fact-checker: 58 claims checked, 13 fixed, 0 removed

**Aim** ([query-first](../../../docs/editorial/query-first-guide.md)): does the page answer these?

- Primary query: hex duckdb execution engine architecture
- Follow-up queries:
  - hex 4.0 rust hub duckdb workers arrow cache
  - embedded duckdb vs separate database service for analytics app
  - incremental rerun only affected cells dag notebook engine
  - hex duckdb speedup dataframe loading 90 percent runtime
  - duckdb in process arrow zero copy results
- Gap: Results (The New Stack, Hex's older lazy-dataframes post) describe DuckDB as a caching layer over S3. None shows the 4.0 request path through the Rust Hub to each worker type, or why the old DataFrame-materialising design spent over 90% of runtime loading data.
- Artifact: Mermaid diagram of one project run: the Rust Hub fans independent branches out to DuckDB, warehouse and (only when needed) Python workers, and Arrow results land in the cache and feed downstream steps. Paired with a workload table of the post's four projects with before and after seconds and speedup (EPD KPIs 144 to 35 s, PLG Metrics 180 to 16 s, Agent Usage 180 to 12 s, CFO Dashboard 30 to 6 s).

**Drafter asks you to check:**
- [ ] The duckdb.org and hex.tech pages were read through a fetch tool that returned paraphrase plus short exact quotes, not the full verbatim text. Check every quotation mark against the live pages: 'We're not a database company. We don't want to be a database company,' 'SQL queries, charts, pivots, maps, and spreadsheets all materialized results in the Python kernel's memory,' 'even when the project never used those results in Python,' the Hub sentence ('Written in Rust and heavily multithreaded... caches intermediate results as Arrow'), 'within a couple days', 'upwards of 90% of the total project runtime' (2024 Hex post), the Hex 4.0 lines 'Change a filter and Hex reruns that step and whatever depends on it. Everything else stays cached.' and 'run at the same time instead of waiting in line', and 'zero-copy streaming of data between DuckDB and Arrow and vice versa' (DuckDB 2021 post).
- [ ] Anchor links into the DuckDB post (#removing-python-from-the-mandatory-data-path, #performance-in-practice, #an-execution-engine-without-building-a-database, #stage-one-..., #stage-two-..., #stage-three-..., #where-hex-goes-next) came from the page's 'In this article' nav. Confirm they resolve. The hex.tech posts showed no anchors, so their links point at the page.
- [ ] Speedup mismatch: the DuckDB post's table runs to 15x (Agent Usage Metrics, 180 s to 12 s). Hex's own 4.0 announcement chart (read from the image's alt text) says '4 to 12 times faster on each dashboard, and 5 times faster on the CFO Dashboard'. The piece reports both. Check the chart and its wording.
- [ ] The piece attributes 800 million queries a month to 'Hex's table store', as the DuckDB post does. The post does not say all of those queries run on DuckDB. The piece calls the table store 'Arrow tables in an S3 cache queried by DuckDB' from the 2024 post's figure caption ('our table store'), and says the 2026 post does not tie the 4.0 Hub cache to that store. Check this framing.
- [ ] Inferences labelled 'we infer': the warehouse worker sends SQL to the customer's warehouse; the worker-to-Hub Arrow hop crosses a process boundary and probably copies; the Python worker still builds a pandas DataFrame from Arrow; worker memory must fit the largest intermediate result; Python-heavy projects still gain less in 4.0; the deciding argument for embedding (no network hop, no cluster to run). Check that none of these is stated otherwise in the Sources.
- [ ] The worked filter-change example (orders, revenue_by_day, top_customers, EU to US) and the 2-second/30-second branch numbers are ours and are labelled as ours. The tally (one step rerun, zero warehouse queries, zero Python processes) assumes the cache holds the warehouse result, which Hex's 'Everything else stays cached' supports.
- [ ] 'Caitlin Colgrove, Hex's co-founder and CTO' is taken from the DuckDB post's pull-quote attribution. Confirm the title.
- [ ] The Apache Arrow columnar-format docs link (https://arrow.apache.org/docs/format/Columnar.html) was added for the Arrow definition but not fetched. Confirm the URL resolves.
- [ ] The 2024 Hex post's '5 to 10 times' figure refers to 'certain project types'. The piece says that. Confirm the wording.
- [ ] Tags include a new 'apache-arrow' and 'query-engines'. Confirm they match the site's tag vocabulary. related: lists apache-iceberg-table-format and ducklake-lakehouse-format; the live Atlan Brief is linked inline instead.

**Fact-checker could not confirm:**
- [ ] DuckDB 2026 post anchors (#removing-python-..., #performance-in-practice, #an-execution-engine-without-building-a-database, #stage-one-..., #stage-two-..., #stage-three-..., #where-hex-goes-next) and the 2021 post's #streaming-data-fromto-arrow were confirmed from the pages' 'In this article' TOC hrefs, not from raw HTML id attributes
- [ ] 'The DuckDB post has no figure of the engine': fetch found only byline photos and a header logo with empty alt text; the raw HTML was not inspected
- [ ] Arrow Columnar docs resolve (title 'Arrow Columnar Format'); only the first ~40 KB came back verbatim. The gloss 'each column's values sit together in contiguous buffers' rests on the page's in-memory spec and its contiguous-buffer definitions, with no single sentence saying it
- [ ] 'Neither gives data sizes, hardware, run counts or variance': none found in either page as fetched (absence claim)
- [ ] Hex 4.0 numbers come from the bar chart's alt text ('4 to 12 times faster on each dashboard, and 5 times faster on the CFO Dashboard'); the image itself was not viewed
- [ ] S3 cache = 'table store': the 2024 post says cells write Arrow tables to an S3 cache, and its figure caption says data 'remains in our table store'. Linking the two is a close reading; the piece keeps the caveat that the 2026 post does not tie the 4.0 Hub cache to that store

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
- [ ] Sentences: Average about 20 words or fewer; every sentence over ~40 words is split or earns its length.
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
Reviewer: __

<details><summary>What the fact-checker changed</summary>

- Fixed: Opening: Hub 'routes each step to' -> 'routes requests to' independent Python, DuckDB and warehouse workers (DuckDB post wording)
- Fixed: TL;DR bullet 3: unlinked claim 'reruns only the steps a changed input affects' now linked to #removing-python-from-the-mandatory-data-path
- Fixed: LazyDF 'holding no data' -> 'holding no data at first' (2024 post: 'don't actually contain any data at first')
- Fixed: Embedding section: reason given as 'focus' -> 'expertise' (quote continues 'That's just not our expertise'); added 'rather than run it as a separate database service' from the post
- Fixed: 'In 4.0 ... so a step can run where its data already is' was unlinked and beyond the Source: linked warehouse workers and labelled the rest 'we infer'
- Fixed: 'The Hub names three worker types' -> 'The post names three worker types'
- Fixed: 2021 zero-copy post is about DuckDB-Arrow integration generally; 'Inside the worker ... without being rewritten' now labelled 'We infer'
- Fixed: 'DuckDB powers filtering, app interactivity and CSV exports' -> 'powers much of that work, including filtering, app interactivity and CSV exports' (exact Source scope)
- Fixed: 2024 Python conversion: 'first Python reference ... triggered a full conversion' not in Source -> 'referencing a LazyDF in a Python cell converted it into a real pandas DataFrame'; 'admitted some Python cells took longer than they should' -> 'warned that some Python cells might look slower than they should'
- Fixed: 3.0 'would have taken minutes' was generalised to any interactive filter change; Source caption is about one 4.0 project's live filter changes on hover and click
- Fixed: Hex 4.0 chart called 'the same comparison' as the DuckDB table; chart is of dashboard load times, not shown to be the same measurement -> 'Hex's own 4.0 chart of dashboard load times says 4 to 12 times faster on each dashboard'
- Fixed: MCP: 'with DuckDB running their queries' -> 'with DuckDB handling the queries behind the scenes' (Stage Two wording)
- Fixed: Next steps are possibilities in the post ('could offer', 'could potentially run'): 'Hex's next steps' -> 'The next steps the post sketches'; WebAssembly line -> 'possibly running more work in the browser'

</details>

### Not drafted

- none

<details><summary>Leads the editor rejected</summary>

- `cpm3puio`: APNIC 'DNSSEC with ECDSA P-384' is Geoff Huston's measurement study, not a first-party document of a change, so it is no Bulletin. No live Explainer teaches its lesson, and no zone actually switched algorithms.
- `nhswyca4`: APNIC 'Three of the best' is a roundup post with no single technical change.
- `5id7gopf`: WsgiDAV GHSA: the first-party advisory was published by the maintainer on 27 Jun 2026 with fix 4.3.5; the 23 Dec date is only the Advisory Database re-listing, so the change is six months old, not a fresh Bulletin; no live Explainer teaches symlink containment.
- `wtabcoi3`: GitHub status incident on missing Code Scanning runs gives no cause, only 'rolled back the change', with an RCA promised later.
- `arg2bvft`: Duplicate of the Qubot post (same URL as 52cyoyin, which was picked).
- `x6p76shp`: Kubernetes per-pod PID limits (alpha) qualifies as a Bulletin but is 0.1 h older than the GitHub secret-scanning changelog, and only one Bulletin is allowed. No live Explainer teaches it, so it is no Brief.
- `ph7fvbiq`: Cloudflare Autonomous WAF is a closed-beta launch that only alerts. It could be a Bulletin, but it is not the freshest qualifying Lead, and no live Explainer teaches it for a Brief.
- `u2neaw74`: AWS partition-aware IaC for the European Sovereign Cloud is a how-to architecture post, not a change, and there is no named system with mechanism.
- `jlpg67qo`: ElastiCache autoscaling on custom metrics is a how-to tutorial, not a change or a named system.
- `4j22lqt5`: Fly.io 'A Penny for Your Bots' is a pricing and marketing post with billing arithmetic and no system internals.
- `fzq7zkti`: The Docker Engine insecure-registry advisory was published by moby on 1 Oct 2026 and only re-listed on 21 Dec, so it is not fresh. No live Explainer teaches its fail-open DNS check.
- `5mfyag5p`: The Snowflake drivers workload-identity advisory was first published 10 Sep 2026, so it is stale as a Bulletin, and no live Explainer teaches 'validate the destination before minting a credential'.
- `aqlmrwrx`: Netflix's Real-Time Ads Entity Graph returned HTTP 403 on every URL tried, so its mechanism could not be checked.
- `erdp7bdf`: PEP 853 (CPython JIT API) is a Draft spec with no numbers, and it partly overlaps the live jvm-warmup-and-aot-compilation Concept. The Hex Lead was preferred for the thinner Vertical.
- `rm5eqnyh`: 'Beyond Java's Vector API' on inside.java is only a talk abstract plus a video, with no readable mechanism.
- `lgra265x`: The Aurora database cluster groups post fetched only navigation, with the body truncated, so its mechanism could not be confirmed. It is also a preview announcement.
- `lncw2aws`: The Merck clinical data layer post fetched only navigation, with the body truncated, so its mechanism could not be confirmed.
- `ltwborrm`: 'Highlights from Git 2.98' is a release-feature list, and no live Explainer teaches one lesson from it.
- `rrh3e2da`: Duplicate of 'Highlights from Git 2.98' (ltwborrm).

</details>


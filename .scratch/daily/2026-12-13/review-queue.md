# Daily review queue, 2026-12-13

Drafted by `make daily` (ADR-0009). Every Piece is `draft: true` and unverified. First tick each draft's self-edit boxes while you read it, before you verify ([the checklist](../../../docs/editorial/self-edit-checklist.md)): they check the writing, not the facts, and the self-edit does not replace verification. Then verify every claim against its Source, then `make release` (ADR-0012): it sets `verified:`, removes `draft: true` and keeps each Publication Day. Ticked self-edit boxes never stand in for `verified:`. When you finish a draft, replace the `__` in its `Minutes spent: __` line with the whole minutes you spent on it, reading and checking included (Phase 0, ADR-0015; `make minutes` totals them). The Minutes spent line only logs your time: it never stands in for `verified:`.

## Run 20261213-133258

### Infire: how Cloudflare splits LLM prefill and decode in Rust

`content/explainers/ai-ml-systems/cloudflare-infire-inference-engine.md` · case-study · 2500 words · fact-checker: 100 claims checked, 22 fixed, 5 removed

**Drafter asks you to check:**
- [ ] Attribution of the ~3x p90 drop: the Infire post says it followed Workers AI's move to disaggregated serving. It does not say Infire produced it. The draft says so in the TL;DR and the evidence section, and links the April post (high-performance-llms) for '~100 ms with high variance to 20-30 ms'. Confirm that April section is about the same drop.
- [ ] Cloudflare blog heading anchors were inferred, not seen in the fetched pages: #tuning-for-newer-models-and-gpus, #prefill-decode-pd-disaggregation, #open-sourcing-infire, #try-infire-yourself on the Lead, and #prefill-decode-pd-disaggregation on high-performance-llms. The Lead itself links that last one. GitHub doc anchors #router, #deployment, #kv-transfer, #prefill-and-transfer come from the doc's headings.
- [ ] Quotes were copied from a fetch agent's report, not read in a browser. Check the exact wording and the curly apostrophes in 'we don’t currently plan to use it for new model deployments.' and 'Infire’s disaggregation has no application-layer authentication.'
- [ ] Our arithmetic (labelled): one page = 64 × 61 × 576 = 2,248,704 bytes. The receipt's 17,989,632 bytes = 8 pages, one per decode GPU. The BF16 figures of 4.50 GB and 144 GB come out only if 8k = 8,000, 256k = 256,000 and the cache is fully replicated on all 8 GPUs. 'We infer' marks that replication. The FP8 figures of 2.25 GB/5.6 ms and 72 GB/180 ms are ours.
- [ ] Launch-post numbers: 'up to 7% faster than vLLM 0.10.0 on unloaded H100 NVL' and CPU load 25% vs 140% (ShareGPT, 4,000 prompts, concurrency 200). Check these against the 2025 post's table.
- [ ] Repo docs claims: prefill max batch 16,384 tokens vs decode 4,096; bootstrap defaults to 0.0.0.0; 'PD bootstrap carries raw GPU addresses.'; 'a protocol error, not an identity check.'; H200 only, Kimi K2 only, text-only; 'PD end-to-end validation not established.'; up to four transfer batches in flight. All of these come from docs/disagg-pd.md as fetched on 2026-12-13.
- [ ] README quote 'It isn't production-ready': check the apostrophe style. The README sentence reads 'It isn't production-ready, and it doesn't keep up with every new model or serving feature.'
- [ ] Inferences to check for overreach: the shared seed lets prefill and decode sample one answer; staging through CPU would add two copies; PP adds a per-token stage hop for decode; a host on the network that learns a live request ID could redirect a prompt's KV cache. The link to the GLM-5.3 KV exposure incident is labelled as ours.
- [ ] Author names on the Sources lines (Sven Sauleau; Michelle Chen for the April post; Mari Galicer for the 2025 post) were read from the page sidebars by the fetch agent. Check them.
- [ ] The Kimi K2.5 'early 2026' date and the MLA description come from the Lead, not Moonshot's page. The draft links only the Lead for them.

**Fact-checker could not confirm:**
- [ ] Cloudflare blog heading anchors (#tuning-for-newer-models-and-gpus, #prefill-decode-pd-disaggregation, #open-sourcing-infire, #try-infire-yourself): headings exist with matching text, but id attributes were not visible in the fetched pages. The Lead itself links high-performance-llms/#prefill-decode-pd-disaggregation. Click each once.
- [ ] GitHub doc anchors (#router, #router-proxy, #deployment, #kv-transfer, #startup, #transfer-lifecycle, #decode-bootstrap, #prefill-and-transfer) are derived from the doc's headings as fetched on 2026-12-13, not clicked.
- [ ] Author names (Sven Sauleau; Michelle Chen on the April and KV-exposure posts; Mari Galicer) come from each page's single author card. No page has a byline or a JSON-LD author field, so a second author cannot be ruled out.
- [ ] Quotes were checked through a fetch tool that caps quotations at 125 characters, not read in a browser. All matched, including curly apostrophes in 'we don’t currently plan...' and 'Infire’s disaggregation...' and the straight apostrophe in the README's 'It isn't production-ready'. The full JSON request body and receipt were confirmed field by field, not pasted whole.
- [ ] The Lead's charts are images: 'prefill and decode tokens per second against concurrency, plus time to first token' rests on the captions and surrounding text only.
- [ ] April post: the time-per-token sentence starts 'Similarly' after the TTFT sentence that names the shift to PD disaggregation, so its attribution to the split is implicit.
- [ ] The 2025 post does not say whether the 7% figure and the CPU-load table (25% vs 140%) come from the same run; the draft states them as two separate sentences.
- [ ] mooncake-rs on docs.rs exists ('FFI bindings for Mooncake Transfer Engine', 0.1.8) and the Lead links it, but its publisher or repository was not visible.
- [ ] Our arithmetic still rests on 8k = 8,000, 256k = 256,000 and full replication across 8 GPUs; all are labelled as ours or 'we infer'. The numbers reproduce (4.50 GB, 144 GB, 11.2 ms, 360 ms; page 2,248,704 bytes; receipt = 8 pages).
- [ ] Labelled inferences left as written: shared seed lets both servers sample one answer; CPU staging would add two copies; a pipeline stage hop per decode token; startup registration keeps setup off the request path; the link to the GLM-5.3 incident.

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

- Fixed: Intro: 'why retire it?' -> 'why step back from it?' (Source says only 'we don't currently plan to use it for new model deployments'); TL;DR now says 'does not currently plan'.
- Fixed: TL;DR bullet 3 had no link: linked to the Lead's PD section.
- Fixed: Problem section: 'a model that needed one GPU' was linked only to the 2025 post; the fact is in the Lead ('Llama 3.1-8B only required one'), now linked there.
- Fixed: Step 1: Lead does not say the router forwards 'at once' (it says 'forwards the request to both'). Concurrency now attributed to the docs ('Router sends both requests concurrently', #prefill-and-transfer).
- Fixed: Step 1: router success/502 behaviour lives under 'Router Proxy', not 'Router': added #router-proxy link.
- Fixed: Step 2: '16,384 vs 4,096' is INFIRE_MAX_BATCH_TOKENS, a token budget: reworded 'larger batch' -> 'larger batch token budget'.
- Fixed: Step 3: 'reserves those pages' is not in the Lead; it is in the docs (Decode Bootstrap): linked #decode-bootstrap.
- Fixed: Step 3: mismatch list had wrong anchor (#prefill-and-transfer -> #kv-transfer) and dropped 'unsupported' from 'unsupported rank topology': corrected.
- Fixed: Step 4: Mooncake was called 'a library for data movement and KV cache storage'; repo says 'the serving platform for Kimi' with a Transfer Engine. Reworded; 'written in C++' now attributed to the post, not the Mooncake repo link.
- Fixed: Step 4: 'one whole page for each of the eight decode GPUs' was stated as arithmetic; now labelled 'we infer'.
- Fixed: Step 4: 'up to four batches in flight' had wrong anchor (#kv-transfer -> #transfer-lifecycle); 'one transfer engine per process' linked to #startup; 'batches' -> 'request batches'.
- Fixed: Bytes section: 'So the post counts a full copy on every GPU' stated as fact -> 'The figures match only if a full copy sits on each of the eight GPUs' (inference stays labelled).
- Fixed: Evidence: 'The Infire post reports the same drop' -> quotes 'fell by roughly 3x', links the Lead, and says 'We infer it is the same drop' (the Lead's 3x sentence cites no figure; April post gives ~100 ms to 20-30 ms after 'shifting traffic to our new PD disaggregated architecture').
- Fixed: Evidence: 'Neither post gives ... tokens per second' was broader than checked -> 'Neither result comes with ...'.
- Fixed: Evidence: launch-era 7% was attributed to 'Llama 3.1 8B on one H100 NVL'; the 2025 post names no benchmark model. Now 'unloaded machines with an H100 NVL GPU'.
- Fixed: Cost 1: 'bootstrap listener defaults to 0.0.0.0' -> 'Bootstrap defaults to 0.0.0.0' (Source wording); 'RDMA traffic' -> 'RDMA/RoCE traffic'.
- Fixed: Cost 1 inference overreached: a host that 'learns a live request ID' could not pass the token-count and token-digest checks. Rewritten: nothing proves who is asking; a host whose request ID, token count and digest match is treated as decode.
- Fixed: Cost 2: 'accepts only Kimi K2 models' -> 'asserts a Kimi K2 model' (docs: 'model parsing asserts Kimi K2').
- Fixed: Cost 2: misattributed quote. Source subject is 'squeezing more tokens from a GPU', not 'cheaper inference', and the prompt/review/test/deploy/monitor sentence is about supporting Kimi K3.1 Pro, not the reason for it. Both now quoted as written.
- Fixed: Cost 2: 'Its conclusion is to build on SGLang and vLLM' is not in the Lead; now quotes 'on top of existing open-source engines'. 'may revisit performance work if ... settle' -> 'will revisit where to focus its performance work if ... stabilize'.
- Fixed: Last section: quote 'The latest GPU is not always the best fit for a given workload' ends in a semicolon in the Source: full stop moved outside the quotation marks (same for 'PD end-to-end validation not established', which sits inside brackets in the docs).
- Fixed: Last section: '18 MB minimum transfer' now labelled as our inference; 'variance is what Workers AI's users felt' -> 'Workers AI's problem showed as variance in the tail'.
- Removed: Claim that the 2025 vLLM benchmark ran Llama 3.1 8B (the launch post names no benchmark model).
- Removed: Claim that Cloudflare concluded to 'build on SGLang and vLLM' (the Lead names them only as projects with large contributor communities).
- Removed: Scenario that a host learning a live request ID alone could receive a prompt's KV cache (contradicted by the Source's token-count and digest checks).
- Removed: Description of Mooncake as 'a library for data movement and KV cache storage'.
- Removed: Causal link 'because people still prompt, review, test, deploy and monitor' attached to the agent-experience quote.

</details>

### Not drafted

- none

<details><summary>Leads the editor rejected</summary>

- `ms3lgdpa`: Fetched. Cloudflare reissues P-256 CA certificates as P-384 by 2027-01-15, before browsers reject P-256 on 2027-03-15. That is a deadline-and-action item, so a Bulletin, and none is allowed today. hybrid-post-quantum-key-exchange teaches key exchange, not certificate signatures, so it is not a Brief.
- `nskaocst`: Fetch refused (HTTP 403), so its mechanism could not be confirmed. Reconsider another day.
- `sl7mksht`: Fetch returned only site navigation, so the article body and its mechanism could not be confirmed.
- `peyz6esu`: Part 2 of the parallel-query series. Part 1 could not be read.
- `kce64bmh`: Fetched: a real incident with full mechanism (malicious VS Code extension, stolen CLI OAuth token, about 4,300 repos exfiltrated). No live Explainer teaches supply-chain or token theft, so it is not a Brief. A Case Study or Concept candidate for another day.
- `5qwnqqcq`: Duplicate feed entry of kce64bmh.
- `ayyho6ta`: Fetched GitHub status page: errors for 3 minutes and no cause stated.
- `yrhdqlt6`: Fetched Copilot status page: settings loading caused incomplete model lists, but the underlying cause was still under investigation. Not enough for a Brief.
- `32wwh5sq`: Fetched npm status page: a timeline only, no cause.
- `377t7xvd`: Jira status page with no cause given.
- `4sfa4jg2`: Fetched: solid mechanism, but it largely overlaps the live kueue-job-admission Concept.
- `liyf2hae`: Fetched: a first-party ECC explainer with real mechanism. Held back to avoid stacking crypto after the recent hybrid PQ Piece; a Concept candidate later.
- `qd2bimpg`: Fetched: a talk page with an abstract only and no readable mechanism.
- `llyymk4e`: Fetched: podcast show notes with no transcript.
- `rpd4al6y`: Copilot feature release. Its routing lesson is already covered by the github-copilot-fusion-model-routing Brief, and Bulletins are off.
- `wugjsubs`: Copilot feature release: no live Explainer teaches its lesson, and Bulletins are off.
- `i3gszzed`: Process announcement with no architecture lesson.
- `gxbikcle`: Security fix: no live Explainer teaches DNS cache poisoning, and Bulletins are off.
- `hledo7aq`: Auth bypass advisory: no live Explainer teaches its lesson, and Bulletins are off.
- `ja4zhpdq`: DNS rebinding advisory: no live Explainer, and Bulletins are off.
- `x7ngjinb`: Conference dates announcement.
- `ontitce5`: Product release marketing.
- `iwkwg2f3`: Feature how-to with no system design.
- `3wzhg6v6`: Product launch.
- `ithlf37u`: Already covered by the vllm-kimi-k31-pro-day-0-support Brief.
- `b4tger5j`: Overlaps the live dump-restore-vs-logical-vs-trigger-replication Comparison.
- `r2vtzqqn`: Vendor benchmark. Parallelism is already covered by live Concepts.

</details>


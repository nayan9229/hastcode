# Daily review queue, 2026-12-26

Drafted by `make daily` (ADR-0009) or `make write` (ADR-0021). Every Piece is `draft: true` and unverified. First tick each draft's self-edit boxes while you read it, before you verify ([the checklist](../../../docs/editorial/self-edit-checklist.md)): they check the writing, not the facts, and the self-edit does not replace verification. Then a Reviewer verifies every claim against its Source and writes their id (site.yaml's `reviewers`) in the draft's `Reviewer: __` line, and the Author releases the drafts each Reviewer verified with `make release REVIEWER=<that id>` (ADR-0012, ADR-0021; while site.yaml lists no Reviewer, the Author verifies and releases without `REVIEWER=`): it sets `verified:`, removes `draft: true` and keeps each Publication Day. Ticked self-edit boxes never stand in for `verified:`. When you finish a draft, replace the `__` in its `Minutes spent: __` line with the whole minutes you spent on it, reading and checking included (Phase 0, ADR-0015; `make minutes` totals them). The Minutes spent line only logs your time: it never stands in for `verified:`.

## Run 20261226-174755

### Coupler.io's security incident: user input reached credentials

`content/briefs/coupler-io-transformation-pipeline-breach.md` · brief · 247 words · fact-checker: 28 claims checked, 2 fixed, 0 removed

**Asked for** (`make write`):
- Topic: `cyberattack`

**Publish within 72 hours of the Lead's date**, with or after its Explainer: composio-credential-isolation, netflix-ai-agent-sandbox

**Aim** ([query-first](../../../docs/editorial/query-first-guide.md)): does the page answer these?

- Primary query: coupler.io security incident root cause
- Follow-up queries:
  - coupler.io breach how did the attacker get in data transformation pipeline
  - coupler.io breach how many organizations affected
  - coupler.io security incident timeline utc
  - coupler.io breach which credentials to rotate
  - coupler.io 65.108.206.145 check logs
  - is coupler.io safe to use after the breach
- Gap: Web search returns only Coupler.io's own post and its AMP copy; every other result is an unrelated breach (Klue, Salesloft Drift, Zapier, Coinbase). The answer summaries still repeat the wording from before the 25 December update: root cause under investigation, no affected count. Nothing gives the 15% and 1.5% split, the time between the first credential theft and detection, or the architectural cause: why a flaw in a transformation step yields credentials for systems outside Coupler.io.
- Artifact: The architectural cause named in one sentence and linked to composio-credential-isolation, beside a four-row UTC timeline table from the post's own table: 20 Dec 11:23 to 17:43 pipeline breached and first stored credentials taken; 21 Dec 13:49 first known use of stolen credentials; 21 Dec 17:23 detected; 21 Dec 18:14 patch in production. A last column gives the interval from the theft to each step (about 24 to 30 hours to detection, labelled as our arithmetic). Each row links the post. If the 250-word cap cannot carry the table, keep the cause sentence and the theft-to-detection interval in one sentence.

**Drafter asks you to check:**
- [ ] Quote, exact wording: "restricted what this part of our service can access" (post, "What happened", second paragraph: "We have fixed the weaknesses used in this attack and restricted what this part of our service can access."). The Source was read via the fetch agent in short excerpts, so check this against the live page.
- [ ] Root cause: the post says "We have identified the root cause." and, in the next sentence, "The attacker exploited weaknesses in how our data transformation pipeline handled user input." The Brief joins the two ("puts the root cause ... in how its data transformation pipeline handled user input"). The post does not describe the weakness further.
- [ ] Time: 20 Dec 09:21 UTC, "The attacker registers an account like any regular user." (the Brief says "an ordinary account").
- [ ] Time: 20 Dec 11:23 to 17:43 UTC, attacker "gets through the data transformation pipeline", "starts running commands inside our service, and takes the first stored connection credentials".
- [ ] Time: 21 Dec 13:49 UTC, "The first known use of the stolen credentials is identified from the audit log." The post does not say whose audit log, what the credentials were used for, or against which systems.
- [ ] Time: 21 Dec 17:23 UTC detected ("The incident is detected."; how and by whom is not stated); 21 Dec 18:14 UTC "The patch is delivered to production."
- [ ] Numbers: "about 15% of all organizations registered with Coupler.io" is an estimate "based on our investigation to date"; "about 1.5% of all registered organizations" is where "the files accessed may include stored connection credentials or data". Both are of all registered organizations; the post does not say the 1.5% is a subset of the 15%. Left out for space: "For most of them, this means account information, such as email addresses."
- [ ] Our arithmetic (table, last column), counted from the theft window's end (17:43) and its start (11:23) on 20 Dec: first known use 20 h 06 min to 26 h 26 min (shown 20 to 26); detection 23 h 40 min to 30 h 00 min (shown 24 to 30); patch 24 h 31 min to 30 h 51 min (shown 25 to 31). Rounded to the hour; 24 h 31 min rounds up to 25.
- [ ] Inference (labelled "We infer"): the step that handles user input could reach stored credentials for other companies' systems. Built from the 20 Dec table row and the fix sentence; the post does not say what "this part of our service" could access or how credentials were stored. The Brief says "handles", not "runs": the post does not say the pipeline executes user-supplied code by design.
- [ ] Inference: the links to composio-credential-isolation and netflix-ai-agent-sandbox are ours; the post makes neither. The Netflix sentence carries no "we infer" of its own (it follows the "We infer" sentence, as in deepmind-agent-security-oversight); add one if you want it explicit.
- [ ] Our advice, labelled "we would": start the log search on 20 December. The post says "Check the logs of your connected systems from December 21 until the credentials were revoked." Its H1 and intro date the incident to 21 December while its own table puts the pipeline break-in and first credential theft on 20 December; the post does not explain the difference.
- [ ] Revoke advice: post says "Revoke the credentials used with Coupler.io in each connected system." and "Start with anything that can write or delete data." It names no connected systems or vendors; credential types appear only as examples (API tokens, service account keys, database passwords).
- [ ] IP address 65.108.206.145: the post says the identified activity "involved" this address and that it does not belong to Coupler.io. The Brief gives the address with a link and no description.
- [ ] "Safe to use" is Coupler.io's own claim (25 Dec update banner: "It's safe to use Coupler.io and reconnect your accounts with new credentials."); the Brief attributes it and does not assess it.
- [ ] Link anchor: two links and the 21 December link use #What_you_should_do_now, the on-page anchor the post's own intro links to; check it resolves.
- [ ] Lead age: "First published December 24, 2026", "Updated December 25, 2026"; published field is 26 Dec. Counted from the first post, it is inside 3 days.
- [ ] Left out on purpose: the post's belief that the attack "was carried out using autonomous AI agents"; the EU infrastructure statement; the FBI and police reports; the 22 to 23 Dec pipeline shutdown and restore; SOC 2 and ISO certification.
- [ ] Wording: the Brief uses the Source's term "security incident"; "breach" appears only in the table ("Pipeline breached") and the slug. Title is 62 characters. Tags "credentials" and "coupler-io" are new to the site.

**Fact-checker could not confirm:**
- [ ] Source read limit: fetch tool returns excerpts of 125 chars at most. Two independent reads of the live page agree on every item. The 20 Dec 11:23-17:43 row was confirmed in two overlapping pieces ("After repeated failed attempts and hours of probing, the attacker gets through the data transformation pipeline..." and "starts running commands inside our service, and takes the first stored connection credentials."), not as one continuous string. Author should eyeball that row on the live page.
- [ ] 21 Dec 13:49 row: Source says "The first known use of the stolen credentials is identified from the audit log." Brief reads 13:49 as time of use, not time it was identified. Source wording is ambiguous; time-of-use is the sensible reading because detection is 17:23. Left as is.
- [ ] "puts the root cause ... in how its data transformation pipeline handled user input": Source has two adjacent sentences ("We have identified the root cause." then "The attacker exploited weaknesses in how our data transformation pipeline handled user input."), never one sentence saying the root cause is X. Join kept as fair reading; Author may prefer "traces ... to weaknesses in how ...".
- [ ] Log-search advice is narrower than Source: Brief says search logs for 65.108.206.145; Source says "Look for activity you do not recognize, including from the IP address 65.108.206.145, which does not belong to Coupler.io." Not wrong, so not edited; widening it costs about 4 words and body is at about 247 of 250 by my count.
- [ ] "the gap credential isolation closes": our analysis, not a Source claim. The linked Composio Explainer says a compromised execution runtime still gets plaintext tokens for calls in flight, so "narrows" would match it more closely. Left for the Author's judgement.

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

- Fixed: description: "An attacker ran commands in Coupler.io's transformation pipeline" -> "An attacker got through Coupler.io's transformation pipeline". Source says attacker "gets through the data transformation pipeline" and runs commands "inside our service"; it does not place the commands in the pipeline. Description now 144 chars.
- Fixed: Why it matters, inference label: "we infer" moved into the sentence that makes the inference, per guide. Was: "The step that handles user input could reach stored credentials ... closes. We infer that from the fix: Coupler.io ...". Now: "We infer from the fix that the step that handles user input could reach stored credentials ... closes. Coupler.io [quote] ...". Word count unchanged.

</details>

### Not drafted

- none

<details><summary>Leads the editor rejected</summary>


</details>

## Run 20261226-175108

### Local open-weight vs frontier models for coding agents: lag by task

`content/explainers/ai-ml-systems/laptop-open-models-vs-frontier-models.md` · comparison · 3304 words · fact-checker: 115 claims checked, 20 fixed, 4 removed

**Asked for** (`make write`):
- Topic: `Frontier AI performance arrives in laptop-sized`

**Aim** ([query-first](../../../docs/editorial/query-first-guide.md)): does the page answer these?

- Primary query: local open-weight model vs frontier model for coding agents
- Follow-up queries:
  - how far behind are laptop-sized open models from frontier models
  - best open-weight model for a 48GB MacBook Pro coding agent
  - local LLM tokens per second on M5 Pro vs hosted API
  - does 4-bit quantization lower LLM benchmark scores
  - why small open models score low on SimpleQA factual recall
  - when will a laptop model match Claude Fable 5
- Gap: The top results are practitioner blogs, hardware-tier buying guides and news rewrites of the 11.2-month headline. Their answers to "how far behind" range from 3 to 10 months because they mix every open-weight model, the very large ones included, with the ones that fit a laptop, and none sets the laptop class against the frontier dimension by dimension from one dataset. Missing: the lag by task (Terminal-Bench 4.1 6.4 months, FrontierCode 2.0 5.0 months, CritPt v2 6.7 months, SimpleQA Verified 28.5 months) with which figures are lower bounds; that the average lag widened from 6.3 months in January 2024 to 16.2 months in December 2026 because the under-40B trend gains about 13.5 ECI points a year against the frontier's 17.2; measured generation speed on one 48 GB M5 Pro (38.3 to 157.4 tokens/s) beside the hosted medians Epoch cites (45 and 75 tokens/s), which a search for local against API speed did not find anywhere; the measured cost of 4-bit weights (145.9 to 145.4 and 156.3 to 154.7 ECI); and that factual recall follows parameter count (R² 0.73 across 29 open-weight models), not release date, which no result tests directly. So no result tells a Reader which workloads can move to a laptop today and which still need the frontier model or retrieval.
- Artifact: One trade-off table, a row per dimension and three columns: laptop-sized open model (under 40B parameters, 48 GB Mac), frontier model, and the gap. Rows: overall capability (ECI 156.3 for Muse Glimmer 1.5 against 177.4 for GPT-Ada; 11.2 months average lag, 90% CI 9.8 to 12.2), agentic coding (Terminal-Bench 4.1, FrontierCode 2.0), STEM reasoning (CritPt v2), offline factual recall (SimpleQA Verified, 12.9% against the matched frontier score), generation speed (tokens/s by model and engine against the hosted medians), cost of 4-bit weights (ECI points), usable context (256,000 tokens), hardware (US$3,299 MacBook Pro as of December 21, 2026) and the forecast crossing of Claude Fable 5 (mid-2027, 90% CI May to November 2027). Every cell carries its unit, its as-of date where the Source gives one and a link to the Epoch page; lower-bound lags are marked as such. The Comparison's Mermaid diagram sends one coding-agent task down both paths (local engine with 4-bit weights in unified memory, and a hosted endpoint).

**Drafter asks you to check:**
- [ ] Every quotation was relayed by a fetch agent, not read verbatim by the drafter: check each against the live page. Epoch: "defined as under 40 billion parameters"; "The frontier includes limited-access models, such as GPT-Ada."; "so the matched model is the best one tested at that date, and the lag is a lower bound"; "These measurements come from a single task and are not representative of every workload."; "a third-party QAT build optimized for Splash, for speed benchmarking only"; "a 1.6-point gap that is within the uncertainty of the two scores"; "shows no consistent penalty across the five sampled benchmarks"; "we could see capabilities matching Claude Fable 5 in a laptop-sized open model around the middle of 2027"; "without connecting to an API provider".
- [ ] Quotes from other Sources to check verbatim: Meta "optimized for always-on local agent workflows"; Google "integrates the quantization process directly into training"; Epoch ECI page "combines scores from many different AI benchmarks into a single 'general capability' scale" (inner quote marks changed from double to single) and "Absolute ECI values are meaningless by themselves."; Anthropic "Use Claude Fable 5.2 for demanding reasoning and long-horizon agentic work".
- [ ] Meta's post (10 Aug 2026) covers Muse Glimmer 30B, not 1.5. The piece uses its memory figures (over 55 GB full precision, under 20 GB at approximately 4-bit), Apache 2.0 licence, drafter and 1.8x M5 Max speed-up for 'Muse Glimmer' and never says they hold for 1.5. Confirm that reading is fair, and that the 1.8x figure (from a chart image, K-Quant-17GB with quantized DFlash drafter) is right. Epoch does not say whether a drafter was on in its muse-inference run.
- [ ] Anchors not confirmed in fetched text: research.meta.ai ...#faster-generation-through-speculative-decoding (taken from Epoch's own link), platform.claude.com ...models/overview#latest-models-comparison, ...pricing#model-pricing and #fast-mode-pricing. The Epoch page shows no in-page anchors, so every Epoch link goes to the page root.
- [ ] Our arithmetic, labelled as ours in the text: Muse Glimmer 1.5 (156.3, 18 Dec 2026) vs first frontier record above it, GPT-5.2 Pro (157.2, 11 Dec 2025) = twelve months; 177.4 - 156.3 = 21.1 points; 163.6 - 156.3 = 7.3 points, at 13.5 points a year = about 6.5 months = early July 2027; frontier trend 173.88 on 21 Dec 2026 plus half a year at 17.2 = near 183, about 19 above Claude Fable 5; $3,299 / $40 per million = about 82 million output tokens; 256,000 / 1M = about a quarter.
- [ ] Counts taken from table rows, not Epoch's prose: twelve under-40B record-setters since April 2024 (phi-3-small 116.1 first) and 24 frontier record-setters since January 2024 (GPT-4 Turbo 125.0 first).
- [ ] Speed table: Epoch's Generation TPS is not generated tokens divided by wall clock (33,531 tokens in 3m 56s is about 142 tok/s, not 157.4), and Epoch does not define the columns. The piece reports the columns as labelled and adds our reading that Muse Glimmer 1.5 finished second because it wrote the fewest tokens. Check that reading; also confirm Splash 1.8.2 applies to both Splash rows and that 'native weights' is Epoch's wording for Inkling 2 Mini (bit width not stated).
- [ ] Hosted medians (45 tok/s GPT-6.2 Astra, 75 tok/s Claude Fable 5.2, 5 Dec 2026) are third-party data (OpenRouter endpoint statistics reported by i10x) that Epoch cites 'for reference'. The piece attributes them that way and links only Epoch. Decide whether a figure Epoch relays from another outlet meets the first-party rule.
- [ ] Terminal-Bench 4.1 and FrontierCode 2.0 scores come from Artificial Analysis leaderboards; the lags are Epoch's calculation. Epoch gives no scores for either benchmark, and no description of what they measure, so the piece gives none.
- [ ] Factual recall section: Epoch reports the correlation (r = 0.86, R² = 0.73 for log total parameters; r = -0.13, R² = 0.02 for release date; 29 open-weight models) and no mechanism, and does not mention retrieval or search. 'A newer model of the same size is unlikely to close the gap' and 'the fix is retrieval' are labelled we infer. Neither Epoch page states that SimpleQA Verified runs without tools; the piece does not claim it does, but the Trade-offs row label says 'Offline factual recall', Epoch's phrase.
- [ ] Qwen4 35B-A3B: Epoch gives no ECI, release date or parameter counts for it and it is absent from the record table. The piece says only that it is the best under-40B model on CritPt v2 (21 Dec) and SimpleQA Verified (12.9%).
- [ ] CritPt v2: 'One day after the snapshot, Muse Glimmer 1.5 scored 62.0% and passed it' rests on Epoch's 22 December 2026 figure sourced from Artificial Analysis. 'tests research-level physics problems' paraphrases Epoch's CritPt v2 page.
- [ ] Lag definition: 'runs from the matched model's last day as the best available model to 21 December 2026' is the fetch agent's paraphrase of Epoch's 'last qualifying day' / last-crossing convention. Check it against the Analysis section.
- [ ] Currency: Epoch prints '$3,299' and '$2,499' with no currency code; the piece keeps '$3,299' rather than the aim's 'US$3,299'. Anthropic's pricing page says all prices are in USD. The untested $2,499 Mac Mini is left out.
- [ ] Claude Fable 5.2 is used as the documented hosted example (1M context, 128K output, $8/$40 per million tokens, fast mode up to 2.5x at $16/$80), though the 21 Dec frontier record is GPT-Ada (limited access, no vendor documentation fetched). Anthropic's pages print no as-of date. 'Model IDs for the Claude API, Amazon Bedrock, Google Cloud and Microsoft Foundry' summarises the overview table.
- [ ] Apple specs page: 'M5 Pro: 24GB, 48GB, or 64GB unified memory' was read from a truncated fetch; Apple does not explain unified memory there, so the piece only calls it Apple's term. The 14-inch 16-core-GPU M5 Pro offers 24GB or 48GB only.
- [ ] Definitions written by us, not sourced: quantization 'stores each weight in fewer bits', INT4 as 4-bit integer, FP16 as 16-bit floating point, GGUF as llama.cpp's file format, and 'coding agent' as a program that works through a coding task in steps by calling a model and tools.
- [ ] Epoch's frontier is paraphrased as 'the record-setting model of any kind on the ECI'; the agent reported the page's phrase as 'the overall frontier across all evaluated models'. 'Epoch does not say how good the results were' and 'Epoch makes no recommendation' are absence claims read from the whole page.
- [ ] Title is 67 characters, over the checklist's ~65 and under the guide's ~70. Description is 146 characters. related: [suffix-decoding] was added to frontmatter; the Copilot Fusion Brief is linked inline only.

**Fact-checker could not confirm:**
- [ ] No Source was read directly. Every page came through a fetch agent that capped verbatim quotes at 125 characters, so each Epoch quote is confirmed as a fragment or a short whole sentence, not against the full surrounding text. The Author should check the quotes on the live page.
- [ ] Meta anchor #faster-generation-through-speculative-decoding: not visible in the fetched text (heading ids are stripped). Kept because Epoch's own link to the Meta post uses it.
- [ ] Anthropic pricing anchors #model-pricing and #fast-mode-pricing: both headings exist, but their ids were not visible in the fetched text.
- [ ] Meta's 1.8 times decode speed on M5 Max appears only in the chart's alt text (K-Quant-17GB model with the quantized DFlash drafter). The image itself was not viewed and the body text gives no multiplier.
- [ ] Whether Muse Glimmer 1.5 ships a drafter, and whether one was on in Epoch's muse-inference run: no Source says. The piece now attributes the drafter and the speed-up to the August release only.
- [ ] Terminal-Bench 4.1 and FrontierCode 2.0 lags and the CritPt v2 62.0% rest on Artificial Analysis data. Kept as Epoch's own analysis with its caveat. The Author should decide whether lags Epoch computes from a third-party leaderboard meet the first-party rule; the medians it merely relays were removed.
- [ ] GPT-4o and August 2024: Epoch writes of 'the August 2024 jump to 26.0% (GPT-4o)' and does not say whether that is a release date or a model version.
- [ ] Bit widths in Epoch's speed run: the Qwen4 35B QAT build is 5.2-bit only by the Hugging Face repository name in Epoch's link, and Inkling 2 Mini's native width is not stated.
- [ ] Absence claims rest on the fetch agents' reading of whole pages: 'Epoch does not say how good the results were', 'Epoch makes no recommendation', 'Epoch reports the correlation and offers no mechanism', and Anthropic's overview giving no tokens-per-second figure.
- [ ] Anthropic's pages carry no as-of date. Context window, maximum output, prices and fast mode are as fetched on 26 December 2026.
- [ ] Definitions written by us with no Source: quantization storing each weight in fewer bits, INT4, FP16, GGUF, and 'coding agent'.
- [ ] Counts of 12 under-40B and 24 frontier record-setters are the fetch agent's row counts of Epoch's tables, not Epoch's prose. The individual rows were reproduced and agree.
- [ ] Our arithmetic rechecked against Epoch's tables and holds: twelve months to GPT-5.2 Pro, 21.1 and 7.3 points, about 6.5 months to early July 2027, about 82 million output tokens. Note that Epoch's own trend line crosses 163.6 in late July 2027 (162.80 on 1 July, 163.95 on 1 August), later than our early-July estimate from the record point.

**Self-edit before you verify** ([checklist](../../../docs/editorial/self-edit-checklist.md)), ticked by you while you read the draft:
- [ ] Point: I can say the point in one sentence: ______________________________
- [ ] Point: The piece covers one idea; anything else is a Related link.
- [ ] Top of the page: Title: key term in the first two words, plain words, no pun, under ~65 chars.
- [ ] Top of the page: Description: adds the "so what", has a verb, doesn't repeat the title, <=150 chars.
- [ ] Top of the page: Hook: one real, linked moment (system, number, failure), not a definition or history.
- [ ] Top of the page: Nut graf: the hook's last sentence says what this piece gives the Reader. (the opening's closing question, the one the piece answers, does this job.)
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

- Fixed: Quote 'The frontier includes limited-access models, such as GPT-Ada.': Epoch's sentence runs on after a semicolon, so the full stop moved outside the quotation marks.
- Fixed: Quote 'Absolute ECI values are meaningless by themselves.': Epoch's sentence runs on after a comma, so the full stop moved outside the quotation marks.
- Fixed: Lower-bound quote trimmed to the fragment confirmed verbatim: "the best one tested at that date, and the lag is a lower bound". The lead-in 'so the matched model is' is now our words.
- Fixed: Lag method: 'finds the frontier model that matched it' had the direction reversed. Now follows Epoch's steps: a frontier model is matched when the best laptop-sized model matches or exceeds its score, and the lag runs from the last day a matched model was still the best available to 21 December 2026.
- Fixed: CritPt v2: 'One day after the snapshot, Muse Glimmer 1.5 scored 62.0% and passed it' corrected to Epoch's claim: as of 22 December 2026 it had outscored Qwen4 35B-A3B at 62.0%, and Epoch computes no lag from it because the matching period has no published frontier scores.
- Fixed: SimpleQA Verified: 'Claude 3 Opus scored 12.6% in February 2024, and the August 2024 version of GPT-4o scored 26.0%' implied the scores were measured then and named a version Epoch does not. Now: just above Claude 3 Opus's 12.6% (model from February 2024), well below the 26.0% Epoch dates to GPT-4o in August 2024.
- Fixed: Recall section opener: causal 'because factual recall tracks' softened to 'where factual recall tracks'. Epoch reports a correlation and gives no mechanism.
- Fixed: Artificial Analysis caveat completed: Epoch says the leaderboards may test under different conditions or use undisclosed weight files.
- Fixed: 'The lags in this piece use full-precision scores' narrowed to 'Its ECI scores are for full-precision weights'. The Terminal-Bench and FrontierCode lags rest on third-party leaderboards whose weight files Epoch calls undisclosed.
- Fixed: INT4 sentence in the coding section reworded to 'Epoch's own laptop run used Meta's INT4 weights', so it no longer reads as the source of the benchmark scores.
- Fixed: Forecast section: 'puts the record near 183' corrected to 'puts the trend near 183'. Epoch's trend table gives 173.88 on 21 December 2026 and 182.94 on 1 July 2027.
- Fixed: TL;DR definition: 'run from weights near 4-bit on a 48 GB Mac' replaced by Epoch's definition, 'small enough to fit on a 48 GB MacBook Pro'. Epoch's own runs used INT4, native weights of unstated width, and a third-party QAT build.
- Fixed: Diagram node L3: 'Weights near 4-bit' changed to 'Quantized or native weights', for the same reason.
- Fixed: 'Anthropic's guidance for its current model' changed to 'Anthropic's guidance on choosing a model'. The overview lists four latest models and recommends Opus 5.6 for most workloads.
- Fixed: Drafter sentence: 'Muse Glimmer ships with' changed to 'The August release ships with'. Meta's 10 August 2026 post covers the original 30B model, not 1.5.
- Fixed: Sources entry: 'Latest models comparison' changed to 'Latest models', the page's actual heading. The #latest-models-comparison anchor is one the page itself links to.
- Fixed: Speed section heading changed from 'Local generation speed overlaps the hosted medians' to 'Local generation ran at 38 to 157 tokens per second on one task'. TL;DR bullet 4 and the Trade-offs speed row rewritten to match.
- Fixed: Hosted side of the speed dimension now rests on Anthropic's own pages: the overview gives no tokens-per-second figure and rates Claude Fable 5.2's comparative latency "Moderate"; fast mode offers up to 2.5 times output speed at $16/$80.
- Fixed: Inline Epoch links added where a paragraph made a sourced claim with no link: Claude Fable 5.2 at 172.1, Claude Fable 5 at 163.6, frontier trend 173.9, matched-model rule, Artificial Analysis note, quantization-aware distillation, no data on other precisions.
- Fixed: Coding section trimmed from 253 to under 250 words to clear the section-length warning the edits caused.
- Removed: Hosted medians of 45 tok/s (GPT-6.2 Astra) and 75 tok/s (Claude Fable 5.2), 5 December 2026. Decision: they fail the first-party rule. They are OpenRouter endpoint statistics (an aggregator) reported by i10x (another outlet), which Epoch only relays 'for reference'. Removed from the TL;DR, the side-by-side paragraph, diagram node F4, the speed section and the Trade-offs row, along with the 'overlap' claim built on them.
- Removed: 'searches call them local models': unsourced claim about search usage. Replaced by 'for what the title calls local models'.
- Removed: 'A change in model size or laptop hardware could bring the date forward': Epoch does not say which way the forecast would move. Replaced by its actual statement, that such changes could bring capability to some hardware sooner than others.
- Removed: 'The two sets come from different measurements' and the paragraph attributing the hosted figures to OpenRouter and i10x: gone with the medians.

</details>

### Not drafted

- none

<details><summary>Leads the editor rejected</summary>


</details>

## Run 20261226-175509

### Nix vs nami: local evaluation or a signed catalog lookup

`content/explainers/infrastructure-cloud/nix-vs-nami.md` · comparison · 3325 words · fact-checker: 156 claims checked, 16 fixed, 4 removed

**Asked for** (`make write`):
- Topic: `Nix vs nami`

**Aim** ([query-first](../../../docs/editorial/query-first-guide.md)): does the page answer these?

- Primary query: nix vs nami
- Follow-up queries:
  - how nami installs from nixpkgs without evaluating nix
  - nami vs nix benchmark search and install time
  - is nami safe who signs the nami catalog
  - nami overlays overrides limitations compared to nix
  - use nami with nix installed import flake home-manager
  - when to use nami instead of nix
- Gap: The top results for "nix vs nami" do not answer it at all: they are unrelated Nix comparisons (Homebrew, asdf, npm) or the older txthinking/nami binary downloader. Coverage of this nami is launch summaries that repeat the project's headline numbers and contradict each other on platform support (x86_64 Linux only vs ARM Linux and a macOS preview) and on the config format. None sends the same install through both tools to show where the name-to-store-path step runs, whose signature is trusted at each step (catalog signer vs cache.nixos.org key), what skipping the evaluator gives up (overlays, overrides, waiting for the next catalog), or dates the benchmark and states its caveats (`nix search` evaluates; nix-index and search.nixos.org were not compared; hardware not stated).
- Artifact: One Mermaid diagram sending the same `install ripgrep` through both options, one subgraph each (Nix: evaluate nixpkgs, derivation, store path, signed narinfo and NAR from cache.nixos.org, /nix/store, new generation; nami: signed catalog lookup, store path, the same narinfo and NAR checks, /nix/store, new change), plus the Trade-offs table with one row per dimension: name resolution, who you trust, search / three-tool install / project restart time and install size with units (1.3 s vs 11 ms, 8.4 s vs 4.3 s, 0.07 s vs 8 ms, 114 MB vs 33 MB; Nix 2.35.6 vs nami 0.18.7, measured 2026-11-19), customisation, building what the cache lacks, rollback, and platforms and status by version.

**Drafter asks you to check:**
- [ ] All Sources were read through a fetch tool that returns converted text, not raw HTML (direct curl was blocked). Quotes were requested verbatim, but check each short quote against its page. Straight apostrophes are used where the Sources print curly ones ("mostly can't", "cache.nixos.org's is built in").
- [ ] Lead heading anchors could not be confirmed, so every link to the blog post goes to the page, not a section.
- [ ] The 'what each row ran' paragraph (ripgrep, jq, htop; nami update plus nami install against one nix profile add; third run of nix shell / nami run; Nix's closure in the nixos/nix image against the nami binary; 'catalog fetch included') rests on tests/bench/nami-vs-nix.sh as it stands on main on 26 Dec 2026. That script may differ from what ran on 19 Nov: 0.18.7 predates the public repository, and the script fetches the newest nami release and nixos/nix:latest.
- [ ] The script's header says the published numbers live on the site's front page under 'nami and Nix', but the namios.dev home page fetched today has no such table. The Piece cites only the blog's table.
- [ ] 'About 118 times' (1.3 s / 11 ms) and 'about 2 times' (8.4 s / 4.3 s) are our arithmetic. 'Warm figure' for the 0.07 s restart row is our inference from eval-cache defaulting to true plus the row being a third run; the nix shell manual page returned 404 at both 2.35 and latest, so no manual sentence ties nix shell to the evaluation cache.
- [ ] First-party Sources disagree on Mac status: CHANGELOG 0.22.4 (2026-11-28) says 'nami is no longer a preview on a Mac', while the namios.dev home page still shows '(Mac preview)'. The Piece follows the changelog.
- [ ] v0.18.7 has no tag or release in the repository (tag URL 404; CHANGELOG starts at 0.19.0). Dates and wording for 0.21.0, 0.22.4, 0.22.7, 0.22.8, 0.40.0 and 0.41.1 come from CHANGELOG.md one-liners; the GitHub Releases page lists only 0.40.0 and 0.41.0, so 0.41.1 is in the changelog alone.
- [ ] Catalog signer: no Source names the organisation behind 'the publisher' or gives a key fingerprint; the Piece says so. SECURITY.md says nami's own catalogs are 'made and signed on GitHub's runners'; what signed catalogs before 0.22.8 (so at the measured 0.18.7) is not stated. Two inferences to check: the catalog key can re-point a name but cannot forge a cache.nixos.org archive; for locally built unfree packages the signer vouches for the build definition as well as the name.
- [ ] Left out on purpose: the docs say a signed catalog can name its own binary caches for apps outside nixpkgs and that this 'adds no trust'. It bears on the trust section; add it if you want it.
- [ ] Nix manual is cited at the versioned 2.35 manual (titles itself Nix 2.35.6). Not found in the pages read: a sentence saying each nix profile add creates a new profile version (the diagram's Nix box 'New generation of the profile' rests on the Lead's 'which Nix calls a generation' and the versioned profile layout), and a sentence saying Nix checks a NAR against NarHash (the Piece claims the hash check for nami only). 'Old versions stay until you delete them' is our inference from the garbage-collector roots.
- [ ] require-sigs was returned in two fragments ('any non-content-addressed path added or copied to the Nix store' / 'must have a signature by a trusted key'); check the full sentence. The default trusted-public-keys value is taken as the single cache.nixos.org-1 key.
- [ ] Nixpkgs manual: overlay and override wording was read from the manual's source on NixOS/nixpkgs master (doc/using/overlays.chapter.md, overrides.chapter.md), because the rendered stable page was too large to read through. The Piece links the rendered stable anchors (#chap-overlays, #sec-pkg-override, #sec-pkg-overrideAttrs): check they resolve and the wording matches stable. 'override changes the arguments passed to its function' paraphrases 'It is used to override the arguments passed to a function.'
- [ ] Glosses not taken from a fetched Source: 'the nixpkgs package collection' (opening), 'unfree packages, those without a free licence', 'derivation (its build recipe)'.
- [ ] The narinfo hash quote uses the docs wording ('Each archive must match the hash in the narinfo.') with the docs link; the blog words it 'each archive must match the hash in its narinfo'.
- [ ] nami behaviour beyond the Lead comes from docs read today at 0.41.x, not the 0.18.7 era: ARM and Mac build limits, extends and replace, clean-up at 30 days keeping the current and 3 newest generations, read-only store staying off when Nix is installed, the import mapping. Three 'not described' claims rest on reading whole sections: a free package missing from the cache on x86_64 Linux, no export from nami files back to Nix, and no catalog publication interval.
- [ ] README claim is paraphrased as 'does not depend on Nix or the Nix language'; check the exact README wording. Note that with Nix installed nami does call nix-store, which the coexistence section says.
- [ ] The 'is nami safe' follow-up is answered as who signs what; the Piece gives no safety verdict because no Source supports one.
- [ ] The internal link and related: entry to redis-github-actions-credential-breach are our editorial link on the risk of a signing key on CI runners. No Source reports an incident at nami; confirm the link genuinely teaches the step.
- [ ] Title is 56 characters; description is 137 characters. Page size leaves 573 bytes under the 51,500 limit, so an added paragraph may overflow.

**Fact-checker could not confirm:**
- [ ] The fetch tool capped quotes at 125 characters, so sentences longer than that were confirmed clause by clause, not as one string. Every short quote in the Piece matched its page; apostrophes are straight where the Sources print curly.
- [ ] Anchor #set-up-the-program-with-its-package on namios.dev/docs/nami/packages is inferred from the site's slug pattern (the heading exists; the fragment was not shown). Nix manual fragments (#gloss-*, #conf-*, #nix-language, #input-addressing-derivation-outputs, #transparent-sourcebinary-deployment, #atomic-upgrades-and-rollbacks, #filesystem-layout, #description, #supported-platforms) were confirmed as headings or settings, not as resolving fragments; only #narinfo-format was seen as an anchor.
- [ ] Nixpkgs manual: the rendered stable page was truncated (first 40K of 675K characters). Its table of contents shows Overlays (#chap-overlays), <pkg>.override and <pkg>.overrideAttrs; the quoted wording was confirmed against the nixos-26.11 branch source, where the anchor ids match. The rendered page was reported as titling itself 'Version 26.11pre-git'.
- [ ] The 'what each row runs' paragraph and the Trade-offs cells 'catalog fetch included', '(third run)', 'Nix's closure' and 'one binary' rest on tests/bench/nami-vs-nix.sh as it stands on main today. The Lead names that script, but 0.18.7 predates the public repository, so the script that ran on 19 November could differ.
- [ ] The restart row in the script times `bat --version` through `nix shell <flake>#bat` and `nami run`, third run each. That 0.07 s is a warm figure remains our inference; no manual sentence ties `nix shell` to the flake evaluation cache.
- [ ] Mac status: first-party Sources still disagree. CHANGELOG 0.22.4 says 'no longer a preview on a Mac' and the docs and README never say 'preview', but the installer script printed on the namios.dev home page still carries the tagline '(Mac preview)'. The Piece follows the changelog.
- [ ] The bench script's header says the published numbers are on the site's front page under 'nami and Nix'; the home page fetched today has no such table (it shows nami 0.41.0). The Piece cites only the blog's table.
- [ ] Three absence claims rest on whole-section reads and cannot be proved: no catalog publication interval, no export from nami files back to Nix, and no description of a free package missing from the cache on x86_64 Linux.
- [ ] Clean-up: the docs say the current generation and the 3 newest 'are always kept', but also describe low-disk deletion 'regardless of age' and `nami gc --old` ('keep only the current change'). Whether the 3 newest survive those two paths is not stated.
- [ ] What signed catalogs before 0.22.8, so at the measured 0.18.7, is not stated in any Source. No Source names the organisation behind 'the publisher' or prints a key fingerprint; SECURITY.md gives only a path, packaging/catalog-keys.
- [ ] The how-it-works page ties 'ed25519' to the signature ('one ed25519 signature covers all of them'); the Lead and SECURITY.md say the catalog is signed with an ed25519 key. The Piece's 'ed25519 key' follows the Lead.
- [ ] Glosses not taken from a fetched Source: 'the nixpkgs package collection', 'unfree packages, those without a free licence', 'derivation (its build recipe)'.
- [ ] nami behaviour beyond the Lead (ARM and Mac limits, extends, replace, clean-up, read-only store, import mapping) is from docs at 0.41.x, not the 0.18.7 that was measured; the Piece says the measured version predates these.
- [ ] `replace` 'without rebuilding them' is explicit in how-it-works#building ('Swaps a library in the packages that use it, without rebuilding them') but only implied on the linked packages page ('Only the library is built'). Link left as drafted.

**Self-edit before you verify** ([checklist](../../../docs/editorial/self-edit-checklist.md)), ticked by you while you read the draft:
- [ ] Point: I can say the point in one sentence: ______________________________
- [ ] Point: The piece covers one idea; anything else is a Related link.
- [ ] Top of the page: Title: key term in the first two words, plain words, no pun, under ~65 chars.
- [ ] Top of the page: Description: adds the "so what", has a verb, doesn't repeat the title, <=150 chars.
- [ ] Top of the page: Hook: one real, linked moment (system, number, failure), not a definition or history.
- [ ] Top of the page: Nut graf: the hook's last sentence says what this piece gives the Reader. (the opening's closing question, the one the piece answers, does this job.)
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

- Fixed: Who signs what: 'archives carry the same cache.nixos.org signature that Nix checks' was wrong on mechanism. The Lead puts the signature on the .narinfo and matches the archive by hash; it says the bytes are 'vouched for by cache.nixos.org's key, the same key Nix checks'. Reworded to that.
- Fixed: Who signs what: the trust inference understated the catalog signer. The docs (how-it-works#channels-and-pins) say a signed catalog can also name its own binary caches and that this "adds no trust, because the catalog's signer already determines what every name installs". Added that sourced sentence with its link; kept 'cannot forge an archive that cache.nixos.org signed' as the labelled inference.
- Fixed: Benchmark caveats: 'an evaluation cache' corrected to 'a flake evaluation cache'. The Nix 2.35 manual describes eval-cache as 'the flake evaluation cache' (default true). The 'warm figure' reading stays labelled 'we infer'.
- Fixed: Building: 'Nix can build any path it cannot download' and 'when nix-store --realise cannot substitute a path, it runs the derivation's builder' were too broad. The manual runs the builder only when given a store derivation, and says realisation fails otherwise. Corrected the intro sentence, the Nix paragraph and the Trade-offs cell.
- Fixed: Customisation: the quote "can only rebuild the catalog's current version" is verbatim but sat behind the how-it-works#building link, where it does not appear. It is on the Custom packages page under 'Set up the program with its package'; linked it there.
- Fixed: Customisation: the `extends` link pointed at the packages page for a sentence ('starts from its build definition in the catalog') that page does not print. Moved the link to the intro sentence, reworded to the page's 'rebuilds a nixpkgs package with modifications'; the build-definition sentence is now covered by how-it-works#building. 'Inputs stay the nixpkgs paths' changed to the docs' 'keep their nixpkgs paths'.
- Fixed: Rollback: 'nami's daily clean-up ... always keeping' was incomplete. The docs say clean-up runs with the daily update and on next use, and that old generations are deleted regardless of age when free disk space is below 10% or 5 GB. Dropped 'daily' and added the low-disk rule.
- Fixed: Diagram and its prose: Nix box 'Store derivation for ripgrep' changed to 'Derivation for ripgrep' (the Lead's wording); Nix box 'New generation of the profile' changed to 'Versioned profile', because no Nix manual page read says nix profile add creates a new version; prose 'a new generation of the profile' changed to 'the profile'. The nami box keeps 'New generation of the profile (a change)', which the Lead states.
- Fixed: Nix section: 'So Nix must first instantiate' softened to 'So Nix needs the derivation first. The manual's word is instantiate'. The glossary defines the term; no Source says a store derivation must be written before the path is known.
- Fixed: Benchmark: 'The install size was 114 MB against 33 MB' now uses the Lead's row label, 'What you install', in the prose and the Trade-offs table.
- Fixed: Benchmark script paragraph: 'its official image' changed to 'the `nixos/nix` image' (the script's default NIX_IMAGE); 'says what each row ran' changed to 'runs', since the script is read as it stands today.
- Fixed: nami section: 'registers paths' changed to the docs' 'records paths in its database'; 'nixpkgs binaries' changed to the Lead's 'nixpkgs programs' (the Lead lists shebangs as well as ELF files).
- Fixed: Platforms: 'Nix's list is one line of its manual' corrected to two lines (the manual has one bullet for Linux and one for macOS). 'The changelog's entry for 26 December' corrected to 'newest entry, dated 26 December': 0.40.0, 0.41.0 and 0.41.1 all carry that date.
- Fixed: When to use: 'one file that describes a machine' changed to the Lead's word, 'computer'.
- Fixed: Sources: added 'channels and pins' and 'the store' to the How it works sections cited (both are linked in the body).
- Fixed: Who signs what: trimmed 14 words and recast one sentence to clear the section-length (261 words) and sentence-length warnings the edits raised.
- Removed: 'the read-only store that nami 0.41.0 added': the docs give 0.41.0 only as when namiOS's store becomes read-only, and the changelog's 0.41.0 line does not say 'read-only'. Version attribution removed; the 'not locked when Nix is installed' fact stays.
- Removed: 'it could point a name at a different, validly signed path' (inference): replaced by the docs' own statement about catalog-named binary caches.
- Removed: 'change one nixpkgs package at a time': no Source says 'one at a time'.
- Removed: The claim that an install through Nix makes a 'new generation of the profile' (diagram box and prose): not found in the Nix 2.35 pages read.

</details>

### Not drafted

- none

<details><summary>Leads the editor rejected</summary>


</details>


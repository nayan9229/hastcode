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

## Run 20261226-173808

### IETF's RPKI-to-Router version 2: ASPA waits on its slowest hop

`content/briefs/rpki-rtr-version-2-last-call.md` · brief · 246 words · fact-checker: 27 claims checked, 1 fixed, 2 removed

**Publish within 72 hours of the Lead's date**, with or after its Explainer: aspa-bgp-route-leaks

**Aim** ([query-first](../../../docs/editorial/query-first-guide.md)): does the page answer these?

- Primary query: rpki-to-router protocol version 2 aspa
- Follow-up queries:
  - draft-ietf-sidrops-8210bis changes from rfc 8210
  - rpki rtr version 2 aspa pdu
  - rpki rtr version negotiation version 1 version 2
  - rtr fatal error flush cache data unsupported protocol version
  - draft-ietf-sidrops-8210bis last call end date
  - which routers wait on rtr version 2 for aspa
- Gap: The top results are the draft's own revisions, several of them stale (-11 to -23); none says in one sentence why ASPA on routers waits on RTR version 2, or sets the version 1 rules beside the version 2 rules (ASPA PDU, error scope, Error Code 4, the 65,535-octet PDU cap, new Error Codes 9 to 11) with the Last Call date.
- Artifact: The architectural cause in one sentence, linked to aspa-bgp-route-leaks, backed by a four-row old-rule (RFC 8210, version 1) against new-rule (8210bis-32, version 2) table: ASPA PDU, what a fatal error flushes, whether Error Code 4 is fatal, maximum PDU size in octets, each row linked to the draft section (1.2, 5.12, 7, 12).

**Drafter asks you to check:**
- [ ] How the Sources were read: no direct fetch tool was available, so each page was read through a fetch agent that returned exact quotes of at most 125 characters plus paraphrase. Every table cell and linked claim rests on such a short quote; please read the full sentences in the draft and RFC 8210 before setting verified.
- [ ] Dates: Datatracker history shows 'The following Last Call announcement was sent out (ends 2027-01-07)' on 2026-12-24, and the state 'In Last Call (ends 2027-01-07)'. The announcement says comments 'no later than 2027-01-07'. No time zone is stated anywhere, so the Brief gives dates only, not UTC times.
- [ ] Section numbers differ from the aim: in -32 Error Codes are Section 13, not 12; Section 12 is 'Races, Ordering, and Transactions' and the ordering mandate is 12.2. The 65,535-octet rule is linked to Section 5.1 ('This length MUST NOT exceed 65,535 octets'); Section 1.2 also states it.
- [ ] Error code count differs from the aim: Section 1.2 names codes 9, 10 and 11 by number, but Section 13 and the Section 16 registry also define 12 (Cache Restart, non-fatal) and 13 (Cache Shutdown, fatal). The Brief names only Ordering Error (code 11, fatal) and gives no count.
- [ ] Table, version 1 column (RFC 8210): 'None' for an ASPA PDU rests on the Section 14 registry listing types 0-10 and 255 only, and the string 'ASPA' not appearing in the RFC; 'Drops the session' and code 4 'Fatal' rest on Section 12; 'None stated' rests on Section 5.1 defining Length as a 32-bit unsigned integer with no maximum. Note RFC 8210 Section 5.1 does require a flush on a Session ID mismatch; the draft's own Section 1.2 says 'In [RFC8210], only the session was dropped.'
- [ ] Table, version 2 column: ASPA PDU is type 11 (Section 5.12 figure and Section 16 registry: '0-1 11 Reserved', '2 11 ASPA'); fatal errors flush (Section 13 preamble); '4: Unsupported Protocol Version (non-fatal)' with 'data previously learned need not be flushed' (Section 13).
- [ ] The one quote: "expected after RTR v2 is finalized" is from draft-ietf-sidrops-aspa-verification-34 (17 December 2026), Section 9, the BIRD entry (side branch mq-aspa). Our own Explainer says this entry lags, citing APNIC's July 2026 post that counts BIRD among routers with good support. Decide whether to keep the sentence; it is attributed to the draft, not stated as current fact.
- [ ] The Lead's Source names no router at all: its Section 17 lists only openrtrd (beta RTR v2 cache) and APNIC's rpki-rtr-demo (proof of concept). So 'which routers wait on RTR version 2' is answered only by that BIRD entry from the ASPA verification draft, not from 8210bis.
- [ ] 'The signed provider lists networks already publish' rests on the linked Explainer (its ASPA profile draft and APNIC sources), not on the Lead's Source. The Brief says 'over RTR'/'RTR carries' on purpose: it does not claim RTR is the only way a router can obtain ASPA data.
- [ ] Inferences, each marked 'we infer': (1) the cause sentence, that RTR is ASPA's slowest hop; (2) a mixed-version pair 'connects cleanly and carries no ASPA' (Section 7 says the new features 'will not be available' after a downgrade; that no error is raised is our reading); (3) a router with one cache has a single point of failure under the flush rule. The draft sets no required number of caches; Section 4 lets a router hold a list of caches by preference.
- [ ] Section 7 nuance compressed in the Brief: the downgrade happens only when the cache supports the router's lower version ('the cache MUST establish the session at protocol version Q'); otherwise it sends Error Code 4 and disconnects.
- [ ] Link anchors: the fetch confirmed #section-1.2, #section-5.12, #section-7 and #section-13 in the -32 HTML. Please click #section-3, #section-5.1, #section-12.2 and #section-16 there, #section-9 in aspa-verification-34.html, and #section-5.1, #section-12 and #section-14 in rfc8210.html on rfc-editor.org.
- [ ] Context left out, yours to add if wanted: this is a repeat Last Call (history shows -31 leaving Last Call on 2026-12-03 for IESG Evaluation, then 'Last call was requested' again on 2026-12-23 for -32); the IESG telechat is listed for 2027-01-21; the draft says 'Updates: 6810, 8210 (if approved)', intended status Proposed Standard.
- [ ] Lead age: the Last Call announcement is dated 2026-12-24 and published is 2026-12-26T23:18:53+05:30, inside the 3-day window; a Gap Day move by make daily could push it past 72 hours.
- [ ] Three sources were added to the optional sources: frontmatter (8210bis-32 HTML, RFC 8210, aspa-verification-34). ASPA is glossed at its second mention (with the Explainer link), not its first, to keep 'What happened' to what the Source states; IESG and RPKI are not expanded for lack of words (246 of 250 used).

**Fact-checker could not confirm:**
- [ ] Full sentences: the fetch tool caps quotes at 125 characters, so every Source sentence was confirmed as consecutive fragments, not read whole. All fragments match the Brief; the Author should still read the full sentences in 8210bis-32 Sections 1.2, 3, 5.1, 7, 12.2, 13, 16 and RFC 8210 Sections 5.1, 12, 14.
- [ ] Link anchors not click-tested (fetch returns text, not HTML ids): #section-1.2, #section-3, #section-5.1, #section-5.12, #section-7, #section-12.2, #section-13, #section-16 on 8210bis-32.html and #section-5.1, #section-12, #section-14 on rfc8210.html. Section numbers and headings are confirmed from the table of contents.
- [ ] BIRD staleness rests on BIRD's 3.0 user guide, BIRD's homepage and the APNIC post; BIRD's NEWS file returned HTTP 403, so the release version and date that shipped ASPA are not established.
- [ ] Three inferences are ours and marked "we infer": RTR as ASPA's slowest hop; a downgraded pair connects cleanly and carries no ASPA; one cache is a single point of failure. Section 12.4 nuance for the third: a client MAY verify ordering and send Error Code 11, so an Ordering Error is optional for the router to raise; Section 13 marks it fatal once raised.
- [ ] Title and description ("ASPA waits on its slowest hop", "Until both ends upgrade, RTR carries no ASPA") state the inference without "we infer"; they follow from Section 16 (type 11 reserved in versions 0-1) plus Section 7 (session fixed at the lower version). Left as written.
- [ ] Context not added: this is a repeat Last Call (history shows the document leaving "In Last Call" on 2026-12-03, then "Last call was requested" again on 2026-12-23 for -32). "issued an IETF Last Call" is true as written; "another" would be more exact. The earlier 2026-11-12 rows were read as summary only.
- [ ] Table cell "Fatal error: Drops the session" for RFC 8210 matches its Section 12, but RFC 8210 Section 5.1 does require a flush on a Session ID mismatch. 8210bis-32 Section 1.2 itself says "In [RFC8210], only the session was dropped." Left as written.
- [ ] "What happened" runs five sentences; the guide says two to four. Not a build rule; not changed.
- [ ] No time zone or clock time is given for the Last Call end on either Datatracker page, so the Brief's dates-only wording stands (guide asks for UTC).
- [ ] Lead age: Last Call dated 2026-12-24, published 2026-12-26T23:18:53+05:30, inside 72 hours; a Gap Day move by make daily could push it past.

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

- Fixed: What happened: reworded "mandates a payload PDU ordering for caches" to "requires caches to send payload PDUs in a set order". The old wording was a six-word run lifted unquoted from 8210bis-32 Section 1.2 ("mandating a payload PDU ordering for caches"). Meaning unchanged; Section 12.2 link kept ("caches MUST use the ordering defined in this section").
- Removed: Why it matters: the BIRD sentence and its quote "expected after RTR v2 is finalized". The quote is verbatim in aspa-verification-34 Section 9, but the entry is stale: BIRD's own 3.0 user guide documents RTR `max version` default 2 and ASPA received over it, APNIC's 9 July 2026 post says "There is good support in open source software routers, such as BIRD and OpenBGPD", and our own Explainer says the entry lags. Left in, it tells the Reader BIRD's ASPA is unreleased. The Brief now has no quote.
- Removed: Frontmatter sources: the draft-ietf-sidrops-aspa-verification-34 entry, since the body no longer cites it. Its title was also suspect: the fetch reported the -34 title as "BGP AS_PATH Validation Based on...", not "Verification".

</details>

### vLLM 0.36.0 breaking changes: gRPC Render removed, EPLB+LoRA fails

`content/bulletins/vllm-0-36-0-removals-deprecations.md` · bulletin · 245 words · fact-checker: 31 claims checked, 5 fixed, 0 removed

**Publish within 72 hours of the Lead's date**, by 2026-12-28 15:51 IST (`lead_published` plus 72 hours). A Bulletin is never moved to a Gap Day: past that time it is stale, so delete it (`git rm`) instead of releasing it.

Source: https://github.com/vllm-project/vllm/releases/tag/v0.36.0 · beat `ai-platforms`

**Aim** ([query-first](../../../docs/editorial/query-first-guide.md)): does the page answer these?

- Primary query: vllm 0.36.0 breaking changes
- Follow-up queries:
  - vllm 0.36.0 deprecations chat_template ChatTemplateConfig
  - vllm eplb lora fails at startup
  - vllm 0.36 grpc render service removed rust frontend
  - vllm 0.36.0 dependency versions transformers flashinfer nccl
  - vllm 0.36 kv cache checksums prefill decode disaggregation
  - vllm cp311-abi3 wheels python version
- Gap: Search returns only coverage of v0.35.0 and vLLM's deprecation policy page; nothing lists v0.36.0's removals, new startup and HTTP failures and pinned dependency versions in one place with the pull request that made each.
- Artifact: One table: change, kind (removed, deprecated, now fails at startup, now returns HTTP 400 or 422), what to do, pull request link; rows for #71801 (gRPC Render), #73329 (chat_template), #72374 (EPLB with LoRA), #71095 (oss-harmony), #71639 (nixl-cu12), #73517 (gptq_gemm and ExllamaLinearKernel replaced by Humming), #63916 and #71061 (HTTP 422 and 400), #61283 (cp311-abi3 wheels).

**Drafter asks you to check:**
- [ ] Release date and time: published_at 2026-12-25T10:21:27Z, written as '25 December 2026 at 10:21 UTC' (matches lead_published 15:51:27+05:30).
- [ ] '1,055 commits': notes' opening line reads 'This release features 1,055 commits from 427 contributors (107 new)!'.
- [ ] gRPC Render: notes say 'The gRPC `Render` service is removed from the Rust frontend (#71801).' No replacement is named; the table's 'Stop calling it' is our inference.
- [ ] chat_template: notes say '`LLM(chat_template=...)` is deprecated in favor of `ChatTemplateConfig` (#73329).' Confirm the notes give no removal version or date anywhere (fetch agent found none).
- [ ] EPLB with LoRA: notes say 'Combining EPLB and LoRA now fails fast at startup (#72374).' The expansion 'expert-parallel load balancing' is ours, not the notes'; check it against the linked Explainer /ai-ml-systems/expert-parallelism/.
- [ ] oss-harmony: notes say the dependency 'is dropped in favor of the native Rust Harmony parser (#71095)'. The editor's angle ties it to CUDA 13 images; the notes tie only nixl-cu12 to CUDA 13 release images (#71639), and the draft follows the notes. 'Retest Harmony parsing' and 'Check NIXL connectors' are our inferences.
- [ ] Humming: notes say 'Legacy `gptq_gemm` and `ExllamaLinearKernel` are replaced by Humming (#73517).' The notes do not define Humming or name affected models; 'Retest quantized models' is our inference.
- [ ] HTTP codes: 422 for unreachable media URLs after retries (#63916); 400 for out-of-range `top_k` / `stream_interval` (#71061). The notes do not say what these returned before, and the draft does not either.
- [ ] cp311-abi3: notes say 'Wheels are now tagged `cp311-abi3` (#61283).' Follow-up query 'vllm cp311-abi3 wheels python version' is NOT answered: the notes give the tag but never say which Python versions it installs on, so the draft leaves that out. 'Update pinned filenames' is our inference.
- [ ] Dependency versions as the notes write them, with no verb or operator for two of the three: '`transformers 5.25.1` (#71120)', '`flashinfer-python==0.7.6.post1` (#71868)', '`NCCL 2.32.3` in Docker images for multi-segment VMM IPC (#73672)'. The draft says the notes 'list' them, not that they are minimums or pins.
- [ ] KV checksums: notes say 'Connector-agnostic KV checksums for P/D disaggregation with Mamba, PCP, and DCP support (#72296, #72933, #72934, #73434)', under Large Scale Serving. The notes do not say what the checksums do, and do not expand 'P/D'; '(prefill/decode)' is our expansion, linked to /ai-ml-systems/disaggregated-inference/.
- [ ] 'They list more changes, including Mamba and Rust frontend validation': Breaking Changes & Deprecations also lists #72081 (Mamba prefix_cache_retention_interval), #73321 (mixed page sizes), #73338, #73036, #73696 (Rust frontend) and deprecation #67535. The table is not the complete list.
- [ ] Nine pull request links (71801, 73329, 72374, 71095, 71639, 73517, 63916, 71061, 61283): a fetch agent reported each resolves, is merged and has a title matching its row. Open each once; the links were built from the numbers in the notes, which write them as bare '#NNNNN'.
- [ ] The whole 'What to do' column is inference, flagged in the body by 'We infer the last column; the notes give no steps.' Decide whether each cell is advice you stand behind.
- [ ] Why it matters: the claim that the 422, the 400 and the removed gRPC service surface only per request or per client call is our inference (marked 'We infer'), not the notes' wording.
- [ ] Title is 66 characters (guide: under about 70; self-edit checklist: under ~65). Body and title say 'vLLM 0.36.0'; the tag is 'v0.36.0'.
- [ ] Table has three columns (byline guide's limit), not the four in the aim: the pull request link is the Change cell's link.

**Fact-checker could not confirm:**
- [ ] Frontmatter `author: anjali-subramanian` KEPT, against the task's 'no author' limit. docs/editorial/bulletin-writing-guide.md, site.yaml (bylines.bulletins.ai-platforms) and build rule byline-area all require it; removing it fails the build. Author to confirm which rule is current.
- [ ] Description is two sentences (guide says one); 142 characters, facts confirmed (notes give no removal date for either deprecation, #73329 or #67535). Left unedited as style, not fact.
- [ ] 'What to do' column is our inference throughout (flagged in body). Linked PRs support or narrow some cells, but those are not the one document: #71801 says HTTP render routes are unchanged; #73329 gives `LLM(chat_template_config=ChatTemplateConfig(chat_template=...))`; #71639 says `nixl-cu12` was unused and `nixl-cu13` stays, so 'Check NIXL connectors' is low-stakes; #73517 limits ExllamaLinearKernel to fp16 compressed-tensors W4A16/W8A16 with group sizes Marlin lacks and drops `exllama` from `--linear-backend`, so 'Retest quantized models' is broader than the PR. Author to decide whether to stand behind each cell.
- [ ] 'EPLB with LoRA stops the server at startup, so any deployment catches it' is a paraphrase, not marked 'we infer'. Notes: 'Combining EPLB and LoRA now fails fast at startup (#72374)'; PR: rejected at configuration validation 'before worker startup or weight loading'. Left as is.
- [ ] 'Wheels tagged `cp311-abi3`' row comes from the notes' Build section, not from 'Breaking Changes & Deprecations', while the title says 'breaking changes'. Notes give no action for it. PR #61283 (not the notes) says previous tag was cp38-abi3.
- [ ] PR #71095 is merged, but into branch `bz/harmony-native-renderer`, not `main`, per the API; its merged_at was not captured (HTML shows Dec 2, 2026). PR text says 'Harmony unified parser', the notes say 'native Rust Harmony parser'; draft follows neither phrase, row says only 'Removed'.
- [ ] 'P/D (prefill/decode)' expansion is not in the release notes. Confirmed only from vLLM docs (NIXL connector page: 'Prefill (P) ... Decode (D)'; expert-parallel deployment page: 'Prefill/Decode Split'). Our disaggregated-inference Explainer does not use 'P/D'.
- [ ] Fetch tool capped quotes at 125 characters, so the Breaking Changes section was confirmed bullet by bullet in short exact quotes, not read as one verbatim block. Publish time taken from API published_at 2026-12-25T10:21:27Z; HTML showed '25 Dec 10:21'.
- [ ] Confirmed against the notes, no edit needed: 0.36.0 tag, 1,055 commits (427 contributors), gRPC `Render` removal (#71801), `chat_template` deprecation (#73329), no removal version or date, 422 after retries (#63916), 400 for `top_k`/`stream_interval` (#71061), Humming replacement (#73517), `oss-harmony` drop (#71095), `transformers 5.25.1`, `flashinfer-python==0.7.6.post1`, NCCL 2.32.3 in Docker images. All nine PR links resolve as merged pull requests with titles matching their rows. No quotes, no Mermaid. Both Explainer links point at live Pieces under content/explainers/ai-ml-systems/ and match `explainers:`. lead_published to published is 31.5 hours.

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

- Fixed: EPLB expansion: '(expert-parallel load balancing)' -> '(Expert Parallel Load Balancer)'. Release notes never expand EPLB; vLLM docs heading (the anchor our expert-parallelism Explainer links) reads 'Expert Parallel Load Balancer (EPLB)'.
- Fixed: KV checksums: 'It also adds' -> 'They also list'. Notes bullet under Large Scale Serving has no 'new/added/now'; it only names the feature (#72296, #72933, #72934, #73434).
- Fixed: Table row label: '`nixl-cu12`, CUDA 13 images' -> '`nixl-cu12` in CUDA 13 images'. With Kind 'Removed' the old label read as if CUDA 13 images were removed; notes say '`nixl-cu12` is dropped from CUDA 13 release images (#71639)'.
- Fixed: 'They list more changes, including Mamba and Rust frontend validation' -> 'They list more, including Mamba and Rust frontend changes'. Rust frontend bullet has three clauses (#73338 Python fallback for Mistral tokenizers, #73036 refuses positive --video-pruning-rate, #73696 nemotron_v3 auto-select); only #73036 is validation.
- Fixed: Why it matters: smoke-test sentence joined to the 'We infer' sentence ('...reaches them, so a smoke test that only starts the server misses all three'), so the inference flag covers it. 33 words, under the 40-word warning.

</details>

### Netflix Ads Entity Graph: how 245 GraphQL types reach Neptune

`content/explainers/distributed-systems/netflix-ads-entity-graph.md` · case-study · 2700 words · fact-checker: 112 claims checked, 17 fixed, 3 removed

**Aim** ([query-first](../../../docs/editorial/query-first-guide.md)): does the page answer these?

- Primary query: netflix ads entity graph how it works
- Follow-up queries:
  - netflix ads entity graph neptune gremlin mergeV mergeE idempotent upsert
  - federated graphql cross-service query graph mirror
  - amazon neptune single writer upserts per second limit
  - cdc to graph database pipeline flink deterministic vertex ids
  - netflix ads entity graph freshness p50 p99 latency
  - graph mirror reconciliation iceberg neptune
- Gap: Results are a syndicated copy of the post, Netflix's separate Real-Time Distributed Graph series and AWS Neptune customer posts; none draws the write path end to end with its numbers (245 entity types, about 65M vertices and 100M edges, up to 8k upserts/s, 3 s P50 and 10 s P99) or explains the capacity formula and what the single Neptune writer limits.
- Artifact: A sequence diagram of one entity change (CDC key, Flink GraphQL enrichment, Data Mesh Avro record, Iceberg sink and Neptune sink, 30-minute reconciliation) plus a table of what each guarantee does: deterministic URN ids make replays safe, per-sink field ownership makes arrival order irrelevant, stub vertices never overwrite, reconciliation catches drift, each with its number and Source link.

**Drafter asks you to check:**
- [ ] SOURCE ACCESS: the article page (netflixtechblog.com/building-a-real-time-ads-entity-graph-68e747e53371) returned HTTP 403 to a direct fetch. The Lead was read in full through the publisher's RSS feed (https://netflixtechblog.com/feed, content:encoded), via a fetch tool that reports short quotes and paraphrase. Check every quote and number against the published page; feed text can differ (the Titus lesson).
- [ ] QUOTES to check word for word against the post: "cannot be expressed in GQL today, because the schema only points downward."; "technically possible"; "human coordination overhead"; "implied hidden layer contracts"; "prohibitively expensive"; "typically landing within ~3s end to end rather than hours"; "add, change or retire an entity type without touching the rest"; "highly aligned and loosely coupled"; "replaying it from the start emits every key at least once"; "has no understanding of the AdAccount that references it"; "One enrichment feeds two sinks, so Iceberg and Neptune receive identical records." (Figure 3 caption); "Because IDs are deterministic, writes are idempotent: replaying an event changes nothing."; "Each record becomes one idempotent Gremlin request built from mergeV and mergeE, so replays need no coordination."; "if it does not already exist"; "without touching the account"; "a deterministic health check"; "compositional symmetry"; "leeway for inflight deltas"; "must scale vertically"; "fits our current workload and future forecast"; "the same authorization rigor as the source of truth systems"; "The trade-off is the graph becomes a shared dependency, and Neptune's single writer is something we will keep an eye on."; "a slow sink can limit throughput as much as a slow API" (Figure 4 caption).
- [ ] NUMBERS to check: 245 entity types; ~65M vertices, ~100M edges, ~165M elements; ~100M relationships; ~3 s typical; 3 s P50 and 10 s P99 for one example entity; up to ~8k element upserts/s; ~130k graph elements/s on r8g.24xlarge at batch size 50; ~21 minutes rebuild (0 upsert contention, 0 sink overhead); 30-minute default reconciliation; at least 4 service calls vs 1; Figure 5: 22.8 events/s peak, 24.5 max, 19.6 safe (80%), 24 hours; 15 read replicas; URN format urn:nflx:uda:<domain>:<entity type>:<encoded key values> and example urn:nflx:uda:bfg_adscampaigns:Campaign:c-1; authors (Gerard Taylor, George Pesmazoglou, Alejandro Quesada, Nathaniel Navarro) and date 21 December 2026.
- [ ] GLOSS: the piece says ~8k element upserts/s is 'in production'. The post's words are that the graph is 'absorbing up to ~8k element upserts a second across all entities'; it does not say peak, sustained or production. Figure 5's 24.5 and 19.6 are read as events/s from Figure 4's definition of C; the caption states the unit only for 22.8.
- [ ] OUR ARITHMETIC (labelled as ours in the text): 130k / 8k is about 16 times; 80k / 130k is about 60%, conditional on the '10x' growth meaning upsert rate, which the post does not say; 22.8 / 24.5 is 93%.
- [ ] INFERENCES labelled 'we infer', none stated by a Source: a key-only event means a duplicate costs one more read; the record holds state at fetch time, not change time; delivery is at-least-once (the post names no exactly-once mechanism); stubs exist because mergeE cannot create an edge to a missing vertex (AWS and TinkerPop say the vertices must exist; the post does not link the two); reconciliation catches faults after the fan-out but not before it; repair is a replay of affected keys; a backlog becomes a safety question where a reader treats the mirror as current; ledger cells 'one owning sink' and 'keyspace-complete' as conditions.
- [ ] FOLLOW-UP QUERY only partly answerable: 'amazon neptune single writer upserts per second limit'. The AWS pages read state no upserts-per-second figure. The section answers with AWS's one-primary-instance rule, 15 read replicas, and Netflix's own 8k and 130k figures, and says plainly that AWS gives no limit. Not answered from any other source.
- [ ] PARAPHRASES to check against the post: @primaryKey added because a type can have several keys; CDC key, enrichment argument and Neptune ids all derive from it; enrichment query expands value types inline and stops at keyed types; UDA lifts each service schema into a domain model from which the query, Iceberg Avro schema and graph elements derive; Iceberg sink stores history for warehouse analysis and audits; value-type id from parent and position or content hash in a list; edge named by endpoints and label; each sink rewrites only what it owns, so a delete removes only what that pipeline wrote; triage of gaps should start with the Neptune sink; t0 to t5 walk; 'a question's cost no longer grows with the number of services it crosses'; a second post will cover a natural-language query layer; reads come from many services and agents.
- [ ] ABSENCE CLAIMS to confirm (the post is silent on): CDC technology and datastores; ordering of two changes to one key; enrichment-call failure handling; retries; what reconciliation compares, its tolerance and what follows a gap; what a batch of 50 counts; production instance type; how access control is enforced; measurement period for the latency figures; query latency, cost, count of reconciliation gaps; writer failure.
- [ ] OUR GLOSSES, not from a Source: Flink as 'the stream processor'; Data Mesh as 'Netflix's data movement platform' (from the linked post's title slug); Avro as 'a record format with a schema'; sink as 'a store the pipeline writes to'; CDC as 'a feed of changes read from a datastore'; N+1 query definition; URN expansion; Gremlin as 'the graph query language Netflix uses with Neptune'; labeled property graph as 'vertices and edges, each with a label and properties'.
- [ ] AWS AND TINKERPOP: check anchors #gremlin-upserts-vertices, #gremlin-upserts-edges, #feature-overview-primary-instance, #feature-overview-read-replicas, #scenario-1-occasional-cme and #mergeedge-step. AWS quotes: 'reuses a vertex or edge if it already exists, or creates it if it doesn't'; 'All vertices referenced by mergeE() must exist for the step to create the edge.'; 'typically transient and safe to retry' (AWS scopes this to ConcurrentModificationException appearing infrequently during short, simple updates). 'Can force transactions to roll back' paraphrases the upsert page intro (concurrent modifications to the same part of the graph). Engine version 1.2.1.0 or later. The TinkerPop link uses /current/, read at version 3.8.3; only the MergeEdge section was read verbatim.
- [ ] NOT ADDED: the Lead links Netflix's earlier posts on GraphQL federation, Data Mesh and UDA. Those pages returned 403 and were not read, so they are named in the text but not linked or listed in Sources. Add them if you can read them.
- [ ] DIAGRAM: step numbers 1 to 6 are ours (Netflix's t0 to t5 label a different example, used only in the stub section). Flink-to-sink arrows are labelled 'through Data Mesh'; the Neptune writer is drawn as its own participant; the alt branch (first delivery vs the same record again) is drawn from 'replaying an event changes nothing'. Check it against the post's Figure 3.
- [ ] FRONTMATTER: related: [durable-execution, apache-iceberg-table-format] added (both live, both linked inline). Lead URL is written without the ?source=rss tracking parameter, as in the other published Netflix pieces. Title is 61 characters; description 144.
- [ ] LENGTH: about 2,700 words of prose by a rough count, above the 2,400 advised for page size but inside the guide's 2,000 to 2,800; page bytes 50,498. A hypothetical worked example of the capacity formula was cut for length; the worked numbers left are Netflix's Figure 5 and our arithmetic on the writer.

**Fact-checker could not confirm:**
- [ ] Published page not read: netflixtechblog.com article URL returned HTTP 403. Every Netflix claim was checked against two feed copies (netflixtechblog.com/feed and medium.com/feed/netflix-techblog, content:encoded), which agreed with each other. The Author should compare quotes with the page as published (the Titus lesson).
- [ ] Fetch tool capped quotes at 125 characters. Quotes longer than that were confirmed phrase by phrase, not as one end-to-end string: Figure 3 caption sentence, the mergeV/mergeE sentence, the 'shared dependency ... keep an eye on' sentence (feed has a curly apostrophe in Neptune's), 'cannot be expressed in GQL today, because the schema only points downward.'
- [ ] Figure images not read (only captions and body text). Mermaid diagram matches the text and Figure 3 caption; Figure 3's arrows, and the chart values in Figures 5 and 6, are unchecked.
- [ ] Figure 5: the caption gives events/s only for 22.8; 24.5 and 19.6 are read as events/s from Figure 4's definition of C. The 93% figure is our arithmetic on that reading.
- [ ] 'the writer' in the benchmark sentence ('In benchmarks the writer, on an r8g.24xlarge instance type, reached about 130k graph elements/s ... batch size of 50') is ambiguous: Neptune's writer instance or the Neptune sink's writer. The piece keeps the post's wording, but the diagram participant 'Neptune writer', the 16x and 60% arithmetic and the 'write ceiling' heading read it as Neptune's writer.
- [ ] The 'at least 4 service calls' and '1 call' figures sit in the closing section beside the question worded 'at risk of under-delivering this quarter', which the post calls its 'initial exemplar question'. The piece attaches them to the intro wording ('pacing behind plan this quarter'). Left as is.
- [ ] Earlier Netflix posts (GraphQL federation part 1, Data Mesh, UDA) not read: same host refuses fetches. Not linked, not in Sources. The Data Mesh gloss is supported by the Lead's own Figure 3 caption ('Netflix's platform for data movement and processing pipelines').
- [ ] Possible remaining close paraphrase, unquoted: value-type id rule and 'An edge is named by its two endpoints and its label' (the latter matches the post word for word). Left as short linked statements of fact; the Author may prefer quotation marks.
- [ ] Inferences labelled 'we infer' are ours and no Source states them: key-only event semantics, state at fetch time, at-least-once delivery, stubs exist because mergeE needs both vertices (AWS and TinkerPop 3.8.3 confirm the mergeE rule; the post does not link the two), check boundary before the fan-out, repair by replay, ledger conditions.
- [ ] 10x growth: post says 'we anticipate it will grow 10x' with no measure; the 80k/s and 60% line stays conditional and labelled as our arithmetic.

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

- Fixed: Title: '245 GraphQL types' -> '245 entity types' (post counts entity types; value types are GraphQL types too and are not in the 245)
- Fixed: Fault model: 'The post expects four faults' -> post lists none; now 'we infer four faults from what its design handles'. 'It assumes' keyspace-complete -> 'The post requires'
- Fixed: ~100M relationships: was attached to the advertiser > account > campaign > line item chain; post gives it across 245 entity types. Chain wording moved to the post's ('buys through', 'break down into')
- Fixed: N+1: link text 'N+1 queries and multi-hop navigation' was not in the post ('multi-hop' never appears). Now quotes "the N+1 associated with the query engine"
- Fixed: Options section: 'The post argues against three designs' -> post has no list of alternatives; names three in passing (temporal batches and the monolithic job are contrasts, not argued rejections)
- Fixed: 'It judges the sum "prohibitively expensive"' -> post hedges: 'In many cases ... "can make this prohibitively expensive"'. 'several hops apart' -> 'hops apart'
- Fixed: 'absorb additional complexity' was pinned on schema references; post says it of the inverse question in the closing section. Sentence split so the tenet quote stays with schema references and the link sits on the right claim. 'asks each owner for' a key stream -> 'needs one thing per entity type' (post does not say who supplies the CDC source)
- Fixed: Step 2: 'turns each key into a full record' -> 'fills in each key with source-of-truth data' (post: 'hydrates'; query stops at keyed types)
- Fixed: AWS id gloss: 'optimizes concurrent upserts around ids' -> 'optimizes upserts for highly concurrent use around ids' (AWS wording)
- Fixed: Step 6: 'Netflix reconciles' -> 'Netflix checks' (post calls it a health check, never reconciliation; no repair described). Same word dropped from the evidence section
- Fixed: Writer section: 'The writer "must scale vertically"' -> subject in the post is Neptune ('Neptune has a single-writer architecture so it must scale vertically')
- Fixed: '16 times the production figure' -> '16 times the 8,000 figure'
- Fixed: Figure 5: 'Netflix tested the model' -> 'measured one entity against the model'. 'one event expands into several graph elements' (unsourced 'several') -> caption quote "expands to N graph elements (vertices and edges)"
- Fixed: 'no query latency' -> 'no latency for graph queries' (Figure 6 charts GQL enrichment-call latency P50/P90/P99)
- Fixed: Unquoted near-verbatim sentence 'A question's cost no longer grows with the number of services it crosses' -> quoted and credited with the post's full wording ('..., or teams, it crosses')
- Fixed: Unquoted verbatim lines reworded: ownership/delete sentence, Flight-as-vertex, stub-vertex definition, triage-starts-with-Neptune-sink, backlog sentence, 'reads come from many services and agents at once'
- Fixed: Authorization: 'Netflix flags one such case' (of a reader treating the mirror as current) -> post calls it a challenge of the mirror and does not tie it to lag; sentence split to clear the 40-word warning
- Removed: 'in production' on the ~8k element upserts/s figure (post: 'absorbing up to ~8k element upserts a second across all entities'; no production, peak or sustained)
- Removed: 'so write throughput grows only by making that instance bigger' from the AWS-linked sentence (AWS cluster page says no such thing; the claim now rests only on Netflix's 'must scale vertically' quote)
- Removed: 'multi-hop navigation' (not in the post)

</details>

### ElastiCache auto scaling on a custom metric: network, not CPU

`content/explainers/databases-storage/custom-metric-target-tracking.md` · concept · 2500 words · fact-checker: 150 claims checked, 6 fixed, 1 removed

**Fills Gap Day 2026-12-25** (ADR-0012): `published` is that day; `make release` keeps it.

**Aim** ([query-first](../../../docs/editorial/query-first-guide.md)): does the page answer these?

- Primary query: elasticache auto scaling custom metric
- Follow-up queries:
  - target tracking custom metric must change inversely with capacity
  - elasticache scale on network bandwidth not cpu
  - elasticache auto scaling scale in 75 percent of target
  - elasticache target tracking cooldown scale out 20 percent shards
  - elasticache resharding time under load
  - elasticache serverless vs auto scaling large values cost
- Gap: The top results are the AWS post and AWS documentation split across policy definition, target tracking and best-practice pages; none shows the control loop as one path with its timings (1-minute Lambda, 3-minute alarm, 300 s and 900 s cooldowns, 15 to 20 minutes of resharding) or sets predefined metrics, a custom metric, scheduled actions and Serverless side by side.
- Artifact: A control-loop diagram from node metric to shard count (NetworkBaselineUsageOutPercentage per node, Lambda every minute, custom CloudWatch metric, target tracking alarm, Application Auto Scaling, resharding) annotated with each delay in seconds or minutes, plus a workload trade-off table of the four scaling options: what each tracks, what it misses, cost and reaction time.

**Drafter asks you to check:**
- [ ] The Lead was read from the AWS Database Blog RSS feed copy (content:encoded), because the live page returned only navigation to the fetcher. Check the live page says the same, including author (Rajan Timalsina) and date (23 December 2026, from the feed pubDate).
- [ ] Lead section anchors (#step-4-generate-load-and-validate-scale-out, #publish-a-single-value-for-the-cluster, #step-3-..., #step-5-observe-scale-in, #walkthrough, #best-practices, #solution-overview, #prerequisites, #conclusion) come from heading ids in the feed HTML; confirm they resolve on the live page.
- [ ] Lead quotes were returned by the fetch agent as fragments under 125 characters; check each quoted fragment word for word, especially "A total across all primaries doesn’t meet this rule" (curly apostrophe), "can take 15–20 minutes under load" (en dash), "the status changes to modifying and the shard count updates right away, before the new shards are ready", "a hot shard can be overloaded while the average stays near the target", "for example 130 percent of the target for 15 minutes", "intentionally low", "well below 100 percent", "can cost more".
- [ ] Value size: the post's prose says "100 kilobytes (KB)" and "about 2 gigabytes (GB)", but its sample output prints "Writing 20000 keys of 102400 bytes" (100 KiB). The Piece writes 100 KB, as the prose does.
- [ ] Our arithmetic, labelled as such in the Piece: about 18 minutes from first reading above target (17:39) to halved metric (17:57); about 13 minutes from scale-out start (17:42:21) to the script's first four-shard line (17:55:02); about 2.4 times baseline (2,226 Mbps against 0.937 Gbps); a target of 50 lets traffic double before baseline; about 100 ECPUs for one 100 KB read. The post's sample output elides rows between 17:40 and 17:55 with "...", so "every reading shown in that window is above 100" covers only the rows printed.
- [ ] The post gives no engine CPU figure for the test run; the Piece says so and rests "CPU stays low" on the post's description. It also does not state when or in which Region the test ran: sample output is stamped 2026-11-18, and the Piece says "stamped 18 November 2026".
- [ ] Valkey 9.1: the post says the template runs "Valkey 9.1 or Redis OSS 7.1" and the walkthrough deploys Engine=valkey; the Piece says the cluster is on Valkey 9.1. Confirm.
- [ ] "Each removed one shard" (two scale-in activities at 18:25:20 and 18:52:20) comes from the post's Conclusion as paraphrased by the fetch agent; check the wording there.
- [ ] Scale-in threshold wording differs inside the ElastiCache docs page: "below 75 percent of your defined Target" versus the example "less than or equal to 45 percent" for a target of 60. The Piece uses "below 75 percent".
- [ ] Resharding time under load: only the post gives a duration ("can take 15–20 minutes under load"); the ElastiCache scaling and online-resizing pages give none. The 13-minute figure is our arithmetic from the sample output.
- [ ] Serverless vs auto scaling cost for large values: the Sources give no dollar comparison. The Piece carries only the billing rule (1 ECPU per KB transferred), the post's "can cost more" and what node-based clusters keep. The Serverless speed cell (Valkey 8.0 can double supported requests per second every 2 to 3 minutes) is from the Scaling-serverless docs page.
- [ ] Trade-off table: the alarm timing for predefined metrics is not published in the docs read; the cell says so and quotes "a sustained period of several minutes". The 3-minute and 15-minute alarm periods are stated only by the post, for its custom-metric policy.
- [ ] Default cooldowns were left out of the Piece because AWS pages disagree: ElastiCache "Auto Scaling policies" says 600 s scale-out and 900 s scale-in; the Application Auto Scaling overview says "a default value of 600 for ElastiCache"; the ElastiCache "Defining a scaling policy" example uses ScaleIn 600 and ScaleOut 300. The Piece states only the post's 300 s and 900 s.
- [ ] "We infer" sentences to judge: the general recipe (per-unit percentage, or load divided by capacity); the tension between AWS's off-peak resharding advice and a reactive policy; that the script's random reads spread load evenly across shards. The sentence "The function's average across shards keeps that property in the one series a policy needs" joins two sourced facts and is not marked as inference.
- [ ] Baseline bandwidth figures (0.937 Gbps large, 1.876 Gbps xlarge) are the post's, stated for the M7g and R7g types its template allows; the hook applies 0.937 Gbps to cache.m7g.large, the template default.
- [ ] Sources list uses descriptive link text for AWS documentation pages, not verified page titles. The repository licence (MIT-0) is from its README; the LICENSE file itself was not opened.
- [ ] Internal links and related: /distributed-systems/hash-vs-range-vs-directory-sharding/ (also in related:) and /distributed-systems/workload-skew-in-load-tests/. Confirm each teaches the step it is linked for.
- [ ] Policy table values (TargetValue 20, namespace Custom/ElastiCache, dimension ReplicationGroupId = ec-autoscale-demo, Average, Percent, 300 s, 900 s, DisableScaleIn false, capacity 2 to 4) are from the post's Step 2 and Step 3; only the Step 3 anchor is linked.

**Fact-checker could not confirm:**
- [ ] Live Lead page: the fetcher gets 9,637 characters of navigation and no article body, at every offset. Title, author (dc:creator Rajan Timalsina), date (pubDate Wed, 23 Dec 2026 21:01:31 +0000), all text and all nine heading ids used as anchors are confirmed against the RSS feed copy only. Whether the anchors resolve on the live page is not confirmed.
- [ ] The Lead was read through a fetch tool that caps quotes at 125 characters. Every quoted fragment in the Piece matched word for word (curly apostrophe and en dash included); longer context came back as consecutive fragments, not as a raw page.
- [ ] Valkey 9.1: the post says the template runs "Valkey 9.1 or Redis OSS 7.1" and its deploy command passes Engine=valkey with no EngineVersion; Prerequisites asks for a Region with ElastiCache for Valkey 9.1. The template file itself was not opened.
- [ ] 0.937 Gbps for cache.m7g.large: the post gives 0.937 Gbps for "the large ones" and 1.876 Gbps for xlarge among the M7g and R7g types, and its deploy command passes CacheNodeType=cache.m7g.large. It calls that "the default node type" without defining a template default.
- [ ] "A shard (a node group, in the API) is a primary node and its replicas" has no link of its own. It agrees with the post's NodeGroups scalable dimension and "one replica per shard"; no page read states the definition in those words.
- [ ] Two hook sentences (the 0.937 Gbps baseline; predefined metrics track CPU and memory) carry no link of their own. Both are confirmed in the post, and the paragraph links the Lead three times. Left unlinked for the byte budget.
- [ ] Some Lead links point at a parent section, not the most specific heading: the baseline figures sit under the Step 1 h3 (linked #walkthrough), and the best-practices items sit under their own h3s (linked #best-practices). The parent anchors exist; left for the byte budget.
- [ ] TL;DR bullet 4 links the ElastiCache docs for "below 75 percent of the target"; the "for 15 minutes" in the same bullet comes from the post (linked in the body), not from that docs page.
- [ ] "some degradation in performance" is on the linked scaling page, in its introduction under "Performance Impact of Scaling", not under the #redis-cluster-resharding-online anchor the sentence links.
- [ ] The diagram label ("scale-out: 15 to 20 min under load") and the closing paragraph ("15 to 20 for resharding") still give the post's figure without "can". Left as planning figures.
- [ ] "About 13 minutes until four shards served reads" rests on the script's first "4 shards" line at 17:55:02, where Mbps per primary halved. The post does not say when the cluster status returned to available. Labelled our arithmetic in the Piece.
- [ ] Repository licence: the GitHub sidebar and the README both say MIT-0; the LICENSE file was not opened. The post itself names no licence.
- [ ] Default cooldowns stay out of the Piece. The Application Auto Scaling page gives "a default value of 600 for ElastiCache"; the ElastiCache pages read state no default (the example uses ScaleIn 600, ScaleOut 300).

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

- Fixed: Lead anchor on the quote "A total across all primaries doesn’t meet this rule": #publish-a-single-value-for-the-cluster changed to #solution-overview. In the feed copy the sentence sits under the Solution overview h2, before the Publish h3.
- Fixed: 130 percent alarm bullet: the Piece listed it as a guardrail for a silent function and said it was "sent to a person". The post says it shows when the cluster is at maximum capacity and the policy stops adding shards, and routes it to Amazon SNS; it names no person. Bullet now reads "For a cluster at maximum capacity: an alarm above the target, ..., routed to Amazon SNS." and the lead-in drops "for this".
- Fixed: "The load stopped at 18:07:37." changed to "The load stopped after the script's 18:07:37 line." The post gives no stop time; 18:07:37 is the last sample line before "Load stopped."
- Fixed: H2 "Resharding takes 15 to 20 minutes under load" changed to "Resharding can take ...", matching the post's "can take 15–20 minutes under load". Same change in the trade-off table cell ("3 min alarm; resharding can take 15 to 20 min").
- Fixed: Added "We infer that" to "the function's average across shards keeps that property in the one series a policy needs". The post states the inverse-proportion rule for the per-node metric and shows the published average halving in one run; it does not state the general claim.
- Fixed: "It bills by data transferred" changed to "It bills reads by data transferred" (and "a workload that reads" to "a workload reading" to stay under the 250-word section guide). The post says Serverless bills data stored plus ECPUs, with simple reads and writes at 1 ECPU per KB transferred.
- Removed: ", chosen for the demo" after the "intentionally low" quote. The post calls the target of 20 intentionally low and gives production advice, but states no reason for the value.

</details>

### Cloudflare Realtime UDP flood protection: an eBPF socket filter

`content/explainers/apis-networking/cloudflare-realtime-udp-flood-protection.md` · case-study · 2700 words · fact-checker: 112 claims checked, 20 fixed, 3 removed

**Fills Gap Day 2026-12-25** (ADR-0012): `published` is that day; `make release` keeps it.

**Aim** ([query-first](../../../docs/editorial/query-first-guide.md)): does the page answer these?

- Primary query: cloudflare realtime udp flood protection how it works
- Follow-up queries:
  - stun turn ddos protection ebpf socket filter
  - why socket filter bpf instead of xdp after routing
  - turn allocation state ebpf map userspace sync
  - stun amplification factor binding response
  - shared rate limit budget per udp service one source
  - cloudflare realtime 2025 turn incident root cause
- Gap: Results are Cloudflare's post, a syndicated copy and short rewrites of it; none traces one packet hop by hop (anycast, Unimog, Linux routing, socket, filter, TURN server) with what is checked at each hop, or explains why the filter sits after routing instead of in XDP and what the shared budget did in the 2025 incident.
- Artifact: A hop-by-hop diagram of one STUN binding request and one TURN media packet from anycast edge to the userspace server, marking each drop point, plus a table of the three checks (STUN/TURN message structure, allocation lookup in the eBPF map, per-user rate limit): where each runs, what it stops and what state it needs.

**Drafter asks you to check:**
- [ ] How the Lead was read: WebFetch was not available directly, so every page came through a fetch agent that returns paraphrase plus short exact quotes, never the full text. Check each quoted fragment verbatim against https://blog.cloudflare.com/dos-protection-stun-turn/: "was not from our media services themselves, but the architecture of our edge servers"; "the rate limit budget is shared by every source"; "is 50% bigger than the request"; "would be the perfect hook for the job"; "on the order of nanoseconds, but nanoseconds matter at this level"; "right after Linux routes a packet to a socket, just before the packet reaches userspace"; "drops traffic from very high-rate sources"; "hundreds of thousands of invalid packets over a 72-hour period"; "around 20,000 invalid packets per second"; "nothing comparable to what happened during the 2025 incident"; "should reduce the load on the egress path".
- [ ] Date and byline of the Lead: the page shows no visible date or author; "22 December 2026" is the JSON-LD datePublished (2026-12-22T18:28:16Z). Confirm before it stands in the hook and in Sources.
- [ ] November 2026 figures do not agree in scale: the post says stun.cloudflare.com received "hundreds of thousands of invalid packets over a 72-hour period" (a total, as printed) against a usual "around 20,000 invalid packets per second". The Piece flags this, shows 20,000/s x 259,200 s = about 5.2 billion (our arithmetic) and says "We infer the post means a rate per second". Decide whether to keep that inference or only report the mismatch.
- [ ] Amplification arithmetic is ours: bare Binding request 20 bytes (RFC 8489 s5, s6.1); success response with only XOR-MAPPED-ADDRESS over IPv4 = 20 + 4 + 8 = 32 bytes, 1.6 times. The 8-byte value is derived from the field widths in s14.1/s14.2 (the RFC does not print the total). Cloudflare's own figure is 1.5 and the post shows no packet sizes; check you are content to print 1.6 beside it.
- [ ] The 2025 incident: the Lead gives only the year, that TURN video was throttled, and the root cause. No month, duration, packet rate or flood target. The sentence "a flood pushed the service past a generic limit ... and the limit dropped Realtime's outbound packets" is labelled "we infer"; the Lead states the pieces (DoSD threshold, "dropping egress packets if the limit is crossed", shared budget) but not that exact chain.
- [ ] "Cloudflare's DoS team built the threshold to mitigate it [amplification]": based on the Lead's "To mitigate this, the DoS team built a threshold". Confirm "this" refers to amplification attacks in the Lead's paragraph.
- [ ] Inferences to check, each marked "we infer" in the text: (1) structure check runs first inside the filter; (2) the per-end-user limiter runs in the same eBPF program (Lead does not say where); (3) the map key is built from the TURN 5-tuple (Lead gives no key, type or size); (4) an Allocate request passes under the structure check and rate limit (Lead silent on the cold path); (5) the socket filter runs after tubular's sk_lookup hook; (6) the objection to XDP is that the XDP chain (l4drop, Unimog) is shared by every product; (7) well-formed binding requests from many spoofed sources still draw on the shared budget; (8) a per-source limit caps traffic to a spoofed victim, only if the limiter keys on source address; (9) the socket filter is not the defence against raw volume.
- [ ] XDP paragraph: "Cloudflare's hardware supports it, and it performs best of eBPF's packet filtering techniques" paraphrases the Lead's "because our hardware infrastructure supports it and it has the best performance of all the packet filtering techniques available with eBPF". The Lead names no other rejected hook; the Piece says so.
- [ ] Unimog post (https://blog.cloudflare.com/unimog-cloudflares-edge-load-balancer/): only about the first 65% was read verbatim. The publication date "9 September 2020" in Sources came from a summarised part and no author was visible: verify or drop the date. Verbatim-backed claims used: layer 4 load balancer, runs on every server, XDP, 4-tuple hash into a forwarding table, attack mitigation runs before Unimog in a chain of XDP programs.
- [ ] 2018 benchmark (https://blog.cloudflare.com/how-to-drop-10-million-packets, Marek Majkowski, 6 July 2018): 512 kpps for a BPF filter on a socket (classic BPF via SO_ATTACH_FILTER; the post says classic and eBPF perform similarly), 175 kpps dropping in the application, 10 Mpps for XDP, kernel 4.14, one CPU. Used only to show the order of the hooks; "about twenty times as many" is our arithmetic. Check the trailing-slash-less URL resolves.
- [ ] Realtime TURN docs (https://developers.cloudflare.com/realtime/turn/): the #limits anchor is assumed from the "Limits" heading, not verified. Docs print "(>5-10 kpps)"; the Piece writes "a packet-rate limit of 5,000 to 10,000 a second". Quotes used: "to each TURN allocation independently" and "will result in packet drops". The Lead does not say whether these per-allocation limits are the new limiter; the Piece says that.
- [ ] RFC citations to spot-check: RFC 8489 s5 (20-byte header, top two bits zero, magic cookie 0x2112A442, length's last two bits zero), s6.1, s6.3.1.1, s14, s14.2, s16.1.2 ("as a reflector"); RFC 8656 s2 (allocation; 5-tuple "uniquely identifies the Allocation on the server"), s3.2 (10-minute default lifetime), s3.4, s5 (non-Allocate messages with no allocation: 437 for requests, indications and ChannelData silently ignored; all TURN messages except ChannelData are STUN-formatted). Kernel docs: networking/filter.html, bpf/maps.html#usage-notes, bpf/prog_sk_lookup.html#hooks.
- [ ] Steps section: "TURN also listens on port 443, which firewalls rarely block" and "That server's TURN process holds the allocation in its memory" paraphrase the Lead ("stored in the memory of the userspace TURN server"); "Unimog keeps one client's requests on the same server" is from the 2024 TURN-and-anycast post (Renan Dincer, 25 September 2024). The glosses for anycast and 4-tuple are ours.
- [ ] Our own numbers, labelled as ours: the 100,000 packets-a-second budget and 50-packet caller (illustration only); one in 4.3 billion for a random payload matching the 32-bit cookie.
- [ ] ebpf.io is cited for the one-line eBPF definition, as the live Fly.io 6PN piece does; the tubular post showed no author, so Sources lists none.
- [ ] Coverage of the aim: all six follow-up queries have a section. Two are answered only as far as the Source goes: the 2025 root cause (no incident detail beyond the year) and the allocation-state sync (no key, map type, size, or lag). Nothing was answered from non-first-party coverage.
- [ ] Title is 63 characters and departs from the Lead's; description is 144 characters. Body is about 2,700 words including two tables, inside the guide's 2,000 to 2,800 range but above the 2,400 preferred for size; page bytes are 49,875.

**Fact-checker could not confirm:**
- [ ] Lead date: '22 December 2026' is confirmed only from JSON-LD datePublished (2026-12-22T18:28:16.314Z). The page shows no visible date or author
- [ ] TURN docs anchor #limits: a 'Limits' heading exists, but the fetched text exposes no heading ids, so the anchor itself is not confirmed
- [ ] Lead figures are images with no alt text or captions (message structure, the 2025 chart, two November charts). Their contents could not be read, so the Piece's 'no fields / no figures' statements are now limited to the post's text
- [ ] 2018 benchmark: the post does not say whether conntrack was still disabled when the BPF socket filter measured 512 kpps (step 4 says it was 'already' disabled). Both application figures, 175,000 and 333,000, are now printed
- [ ] Quotes were checked through a fetch agent that caps each quoted fragment at 125 characters. All 17 quoted fragments in the Piece were reported as exact matches, but I did not see the raw page text myself (direct fetch was denied)
- [ ] Authors: Renan Dincer and Marek Majkowski appear only in footer/sidebar author blocks, not as bylines; Omer Yoachimik in an author card. Unimog and tubular posts show no author, and Sources lists none
- [ ] The Cloudflare blog posts from 2018 to 2024 carry dateModified 2026-07-15 in JSON-LD; the Piece cites the text as it reads now
- [ ] '1.6 times' beside Cloudflare's 1.5 is left in, labelled as our arithmetic from RFC field widths. The Author's call whether to print it
- [ ] The Piece's nine remaining 'we infer' statements (limiter in the filter, structure check first, map key from the 5-tuple, Allocate passes, filter after sk_lookup, XDP-chain objection, spoofed sources still draw on the budget, per-source limit caps a victim, filter not the volume defence) are correctly labelled, and the Lead neither confirms nor contradicts them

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

- Fixed: Root cause: 'We infer the chain...' replaced with what the Lead states outright, quoted: the incident "was caused by a shared DoS-protection limit on the egress path"; a traffic spike exceeded the limit and packets were dropped
- Fixed: Generic limit attributed to DoSD as fact in six places (TL;DR, diagram note, root-cause section, shared-budget section, check-three section, costs). The Lead introduces DoSD and the generic protection in consecutive sentences without linking them: now 'the generic limit' throughout, with one labelled 'we infer the generic limit is DoSD's'
- Fixed: 2021 DDoS post: 'DoSD runs on every server' corrected to 'The system it powers runs on every server' (the post's subject is 'This system', powered by dosd)
- Fixed: Limit 'stays' / 'still applies' / 'Done and kept' stated as fact in heading, diagram note, options list and check-three section. The Lead only says the limit was increased: heading now '...which is why the limit exists', diagram note now 'the generic per-service packet limit (since raised)', the rest labelled 'we infer'
- Fixed: Rate limiter placed inside the eBPF filter as fact in hook, TL;DR and diagram step 6a while the body said 'we infer': hook and TL;DR now say it separately and label the inference, and the paragraph under the diagram says step 6a is our inference
- Fixed: 'its first test is structural' (order is not in the Lead) changed to 'one of its tests is structural'
- Fixed: 'The post lists no fields' corrected: the Lead shows the message structure in an image (no alt text) and its text names no fields; same qualifier on 'does not say which'
- Fixed: 'no numbers from 2025' and 'gives the year and little else' qualified to the post's text: the Lead has a chart from the 2025 incident and compares the November dashboard against it
- Fixed: Evidence: 'Its claim for the limiter is an expectation' was incomplete. Added the Lead's stronger conclusion from the charts, quoted verbatim: the protection "truly relieves some pressure on the egress path"; 'should reduce the load on the egress path' kept for the limiter and noise filter
- Fixed: 'no latency numbers' qualified to 'for the filter' in TL;DR and the evidence heading: the Lead does print one latency figure, 4.2 ms time to first byte, unrelated to the filter
- Fixed: 2018 benchmark: 175,000 (application drop, conntrack on) was compared with 512,000 unfairly; added the post's 333,000 with connection tracking off
- Fixed: RFC 8656 citation: section 3.4 names Send indications and 'channels', not ChannelData (that is section 3.5). Sentence reworded to 'two mechanisms' and a section 3.5 link added
- Fixed: RFC 8489 citation: the 32-bit address width is in section 14.1, not 14.2. The 8-byte value now cites both sections and says the arithmetic is summed from the RFC's field widths
- Fixed: Kernel docs anchor: the syscall/helper sentences sit in the page intro, not under 'Usage Notes'. Link changed from maps.html#usage-notes to maps.html
- Fixed: Verbatim runs used as link text without quotation marks now quoted: "needed a smarter, protocol-specific protection" and "added a per-end user rate limiter on every STUN/TURN request"
- Fixed: 'Cloudflare's first move was to raise' changed to 'Cloudflare raised' (the Lead gives no ordering)
- Fixed: 'The post names three options' changed to 'Three options appear in the post' (the Lead does not present raising the limit as a weighed option)
- Fixed: 'video calls' / 'TURN calls' changed to the Lead's 'video communication' / 'video over TURN' in hook and TL;DR
- Fixed: Step 3 router sentence aligned to the Unimog post's wording: the router 'can send the packet to any server'
- Fixed: Sources: TURN docs entry retitled to the page's own title, 'TURN Service', Cloudflare Docs
- Removed: 'We infer the post means a rate per second' (November figures): speculation about what the Source meant. Now only the mismatch is reported: 'The post does not reconcile the two'
- Removed: 'A client over a limit gets no error': no Source says this. Replaced with 'Neither source describes an error for the client'
- Removed: 'it does not name the flood's target': the Lead's sentence ties the 2025 flood to TURN servers as attack targets, so the clause was cut

</details>

### Not drafted

- none

<details><summary>Leads the editor rejected</summary>

- `lc5kjdl7`: Short summary of a Devoxx talk: five proposed features named, no JEP numbers, status or design detail; not a technical change and no mechanism.
- `3ac3w77g`: First-party changelog and a valid technical change, but no live Explainer teaches it and the one Bulletin goes to the fresher vLLM v0.36.0; thin on specifics (no cron syntax, limits or versions).
- `rbt42qo6`: Rust 1.101.0 stabilises build.profile, #[optimize], trim-paths and SyncView; no live Explainer teaches its lesson (nothing on the parallel frontend), and the one Bulletin goes to a fresher Lead.
- `cpm3puio`: Measurement study, not an event, so no Brief; a sound Comparison (P-256 vs P-384 vs RSA for DNSSEC signing) left out by the four-Explainer cap, with apis-networking already holding a stronger pick.
- `nhswyca4`: Roundup of earlier posts.
- `5id7gopf`: Security fix with a mechanism, but no live Explainer teaches symlink containment; a Bulletin, and not the freshest (the repository advisory dates from 27 June 2026).
- `u2neaw74`: Strong mechanism for a Concept on AWS partitions, but infrastructure-cloud is the thickest Vertical and four stronger or thinner-Vertical picks fill the cap.
- `x6p76shp`: No live Explainer teaches it and the Bulletin slot is taken; a possible Concept in the thickest Vertical, over the cap, and the article body was read only through a summary.
- `bxyzwlan`: Strong mechanism (CRI PullSecurityProfile, profile intersection) but infrastructure-cloud is the thickest Vertical; over the four-Explainer cap.
- `4j22lqt5`: Pricing explainer for Sprites with worked bills; marketing, no system internals.
- `ph7fvbiq`: Beta product announcement; stage chain is clear but model internals and vote combining are not reconstructible, and a stronger Cloudflare pick already takes apis-networking.
- `52cyoyin`: Real mechanism (nightly query library, weekly log review) but the idea overlaps the live agent-memory Concept and gives one number; ai-ml-systems is already thick.
- `arg2bvft`: Duplicate Lead of 52cyoyin (same URL).
- `aplud5a5`: Clear pipeline but no measured numbers against embedding baselines; ai-ml-systems is thick and a stronger Concept took its slot.
- `hieeppzt`: Strong mechanism and numbers, but a second vLLM pick in the thick ai-ml-systems Vertical; activation sparsity is the cleaner single idea.
- `tnvjthac`: Customer story, mostly narrative; no data sizes or query latencies.
- `rm5eqnyh`: Talk abstract pointing to a video; about 150 words, no mechanism in readable text.
- `6mw3wmuh`: RFC with a clear REST API, but past the 72-hour Bulletin window; as a Concept it sits in thick apis-networking and falls outside the cap.
- `wtabcoi3`: Status page names no cause beyond a rolled-back change; root-cause analysis still pending.
- `gufiu2kj`: Release announcement with one-line feature bullets; no mechanism.

</details>

## Run 20261226-181527

### Bag of heuristics: how LLMs do arithmetic without an algorithm

`content/explainers/ai-ml-systems/llm-arithmetic-bag-of-heuristics.md` · concept · 2720 words · fact-checker: 136 claims checked, 15 fixed, 3 removed

**Asked for** (`make write`):
- Topic: `How LLMs Really Do Arithmetic`

**Aim** ([query-first](../../../docs/editorial/query-first-guide.md)): does the page answer these?

- Primary query: llm arithmetic bag of heuristics
- Follow-up queries:
  - how do LLMs do arithmetic internally
  - llama 3 arithmetic circuit attention heads mlp neurons
  - arithmetic heuristic neurons range modulo pattern
  - do LLMs memorize arithmetic or learn an algorithm
  - why do LLMs get arithmetic wrong
  - can activation steering fix LLM arithmetic
- Gap: The top results are the paper's own arXiv, ICLR and Hugging Face pages, summaries that restate its abstract and the 1.5% headline (PromptLayer, MarkTechPost, a Medium post, the data-processing.club post this request is named after), and rival papers (digit-by-digit circuits, symbolic learners, elementary addition) that answer engines list side by side as an unsettled question. None follows one prompt through the circuit with its layer and head numbers (which head moves which token, which layers write the answer). None puts the five heuristic types in one table with their parameter grids and an example neuron each. None states the conditions behind the numbers: model, single-token limit (1,000 or 520), operands 0 to 300, four-token prompt, 100 prompts per operator, 0.6 match threshold, 91% of top neurons classified. And none separates what the paper measured from what summaries add: wrong answers came from a weaker push on the right token, not from missing heuristics, and on fixes the paper says only that they may need training or architecture changes rather than steering. The steering query returns no result about arithmetic at all.
- Artifact: One Mermaid `flowchart LR` following `226-68=` (answer 158) through Llama3-8B, edge labels naming what moves: the four token positions (first operand, operator, second operand, `=`); MLP0 turning each number token into numeric features; heads L16H21 (first operand), L2H2 (operator) and L15H13 (second operand) copying to the `=` position; MLP layers 16 to 32, about 200 neurons per layer, each adding to the logits of the number tokens its pattern fits (for example neuron 24.12439, subtraction results 150 to 180); the summed logits; token 158. With it, one table of the five heuristic types (range, modulo, pattern, identical operands, multi-result): what the neuron fires on, operand or result, the parameter grid (range lengths 10, 30, 50, 100, or 2, 10, 100 for division; moduli 2 to 9, 11, 13, 15; three-digit patterns; result sets of 2 to 4), the operators it applies to, and one example neuron from the paper's Tables 4 to 7, every cell linked to its section of the paper.

**Drafter asks you to check:**
- [ ] Word count is an estimate (wc -w 3,067 on the file minus frontmatter, Mermaid and table pipes, about 2,720 with headings, table cells and Sources): near the guide's 2,800 ceiling.
- [ ] ICLR 2025: the arXiv HTML and abs pages carry no venue line. The claim rests on the authors' GitHub README ("accepted to ICLR 2025"); OpenReview returned a browser check and could not be read.
- [ ] Every quotation came through a fetch tool that caps quotes at about 125 characters. Check each verbatim against the paper: "200 neurons (roughly 1.5%) per layer" / "only 200 neurons (roughly 1.5%) per layer" (3.1); "using neither robust algorithms nor memorization" (abstract); "a combination of independent heuristics" (4); "each heuristic only slightly boosts the correct answer logit" (4.2); "an average drop of 29% out of 95% average pre-ablation accuracy" (4.2); "which causes some inaccuracies" (App. E); "account for an average of 79% of the total heuristics' contribution to accuracy at each checkpoint" and "ablating 25 heuristic neurons per layer is enough to cause near-zero accuracy in all stages of training" (5); "the primary reason for the bag of heuristics failure on certain prompts is poor promotion of correct answer logits" and "on average, incorrect prompts have more heuristic neurons associated with them than correct prompts" (4.3); "may require fundamental changes to training and architectures", "rather than post-hoc techniques like activation steering", "potentially overfitting to early simple strategies", "it is unclear if regularization can improve this", "a combination of many memorized rules" (7); "may not be employing a single, cohesive algorithm" and "memorizing all possible inputs and outputs" (1); "we claim this is only a partial view" (6).
- [ ] Layer range: the piece says "layers 16 to 32" as the paper writes [16,32], but the paper also counts "200 per layer across 16 layers" and its highest example neuron is in layer 31. Confirm the wording you want.
- [ ] Faithfulness: Section 2.1 gives 0.96 averaged over four operators; Table 1's per-operator values (0.97, 0.98, 0.90, 0.96) average about 0.95. The piece cites both without comment.
- [ ] "29% out of 95%": the paper does not say whether this is percentage points or which prompt group it covers. The TL;DR paraphrases it as "costs 29% out of 95% accuracy on average"; the body quotes it and says the paper gives no separate number per group.
- [ ] Table 3 accuracies (Llama3-8B 97% addition, 96% subtraction, 84% multiplication, 92% division; Pythia-6.9B 30% addition, 4% subtraction): the fetched table's average column did not match the row means, so check each cell.
- [ ] Prompts row of the conditions table follows Section 2.1 (100 per operator to find the circuit, 100 to evaluate, correct completions only). Appendix G is reported to say circuit faithfulness was evaluated on all prompts with operands in [0,300].
- [ ] Head roles and counts: L16H21 to the first operand, L2H2 to the operator, L15H13 to the second operand (Appendix B.2); six heads in the subtraction circuit and 20 for multiplication (Table 2).
- [ ] MLP0: "treats it as part of the embedding" paraphrases the paper's effective-embedding description; the example neurons (above 100; congruent to 8 mod 10) are from Appendix B.1, and the statement that 226 and 68 fit them is ours, marked "we infer".
- [ ] Neuron 24.12439: "raises the logits of the tokens from 150 to 180" is cited to Section 1 and the activation pattern to Section 3.2; "30 other integers" is our arithmetic on an inclusive 150 to 180.
- [ ] Heuristic-types table: example neurons and labels were read from Tables 4 to 7 as rendered text (31.9208 range result [240, 270]; 29.1647 result ≡ 0 mod 8; 31.2919 pattern "result .6." read as tens digit 6; 30.8806 identical operands; 24.9306 multi-result {1, 2, 7, 8}). The Operators cells for modulo and pattern say only which tables show examples; the paper states no rule there. Operand-or-result is folded into the "Fires when" column rather than its own column.
- [ ] The neuron that fires for most even first operands but not for 226-68= is cited to Section 4.3; it may sit in 4.2.
- [ ] Wrong answers: the paper gives no counts in its text (Figure 9 only), and the fetch described the logit gap as slight. The piece says "lower" and notes the 100-prompt sample.
- [ ] Steering: "the paper tests no fix" and "does not test activation steering on arithmetic" rest on the conclusion being the only mention found; confirm no steering experiment elsewhere. The Turner et al. quote defines "activation engineering" in their abstract. The paragraph on why one steering direction would not fit this mechanism is ours, marked "we infer".
- [ ] Other "we infer" sentences to judge: the partial knockout drop is what a bag predicts; the finding describes the few prompts the smaller models get right; the practical reading in the last section.
- [ ] Training section: checkpoints "from 23K training steps to the final 143K, 10K steps apart"; "vestigial" is given as the paper's word without quotation marks.
- [ ] "Roughly 45%" of each operator's important neurons are unique (Section 3.1); Appendix D reports an average IoU of 54%, a different measure that the piece does not cite.
- [ ] Anchors used were reported as seen in the page's links, not opened one by one: #abstract1, #S1, #S2.SS1, #S2.SS2, #S2.F2.sf2, #S3.SS1, #S3.SS2, #S4, #S4.SS1, #S4.SS2, #S4.SS3, #S5, #S6, #S7, #S8, #A1.T1, #A2.SS1, #A2.SS2, #A2.T2, #A5, #A6, #A7, #A8.T3, #A9, #A10, #A10.T4 to #A10.T7.
- [ ] Conditions table says "not reported" for larger operands, multi-token numbers and written-out steps: the fetch found none of these in the paper.
- [ ] Diagram: MLP0 is drawn as one box feeding the three heads, a simplification (the heads read each position's state after layers 1 to 15); the paper's own drawing is linked as Figure 2b.
- [ ] Sources line names the repo owner as "technion-cs-nlp on GitHub"; give it the lab's proper name if you prefer.

**Fact-checker could not confirm:**
- [ ] FRONTMATTER CHANGED DURING THIS RUN, NOT BY ME: between my first read and first edit, `draft: true` disappeared, `verified: 2026-12-27` appeared, `published` moved from 2026-12-26T23:52:15+05:30 to 2026-12-15T23:52:15+05:30, and `reviewed` became 2026-12-27T00:14:44+05:30. Six other Pieces carry the same `verified: 2026-12-27` (rpki-rtr brief, vllm bulletin, cloudflare-realtime, custom-metric, netflix-ads, nix-vs-nami) and five of them the same `reviewed` stamp, so it looks like `make release`. I did not write or revert these fields. My body fixes landed after that change: the `verified:` stamp does not cover them, and a release commit, if one was made, probably holds the pre-fix body. I ran no git, so I could not confirm what was committed.
- [ ] ICLR 2025 rests only on the GitHub README ("accepted to ICLR 2025"). The arXiv abs page has no Comments field, the HTML has no venue line, and OpenReview was not read.
- [ ] The paper never says outright that Llama3-8B outputs 158 for `226-68=`. Section 2.1 calls it the running example among correctly completed prompts and Section 4 gives "the result token, r=158". The opening sentence and "on a prompt the model still gets right" rest on that.
- [ ] Layer range: the paper writes "[16,32]" yet counts 16 layers. The piece now says "from layer 16 on"; the Author may prefer the paper's notation.
- [ ] Faithfulness: Section 2.1 says 0.96 on average; Table 1's four values (0.97, 0.98, 0.90, 0.96) average 0.9525. The piece cites both without comment.
- [ ] "29% out of 95%": the paper samples "correctly completed" prompts yet reports 95% pre-ablation accuracy, and does not say percent or points, or which prompt group. The piece quotes it and says no per-group number is given.
- [ ] Table 3: every cell the piece cites matches (Llama3-8B 0.97, 0.96, 0.84, 0.92; Pythia-6.9B 0.30, 0.04). The table's Average column (0.95 for Llama3-8B) is not the mean of its row (0.92); the piece does not cite it.
- [ ] Match threshold: Appendix F's text says "larger than the threshold t=0.6", Algorithm 1 says "score ≥ t". The piece says "0.6 or more".
- [ ] Zhou et al. (2024): Section 6 says "In pre-trained LLMs"; Section 1 says models "fine-tuned on arithmetic data". The piece follows Section 6.
- [ ] Neuron 31.2919's printed label is `pattern_result.6.` (and `.64`); "result's tens digit is 6" is our reading of the pattern, consistent with its top tokens (164, 163, 464, 363). The paper does not define the dots. Table 7 calls 24.9306's type "multi-value"; Appendix E calls it multi-result.
- [ ] "Roughly 45%" unique neurons (Section 3.1) is verbatim; Appendix D reports an average IoU of 54% between operator circuits, a different measure the piece does not cite.
- [ ] Figures were not seen (images): claims about Figures 7, 8, 9 and the Appendix I figures rest on captions and text. Appendix I says Figure 8 is for Llama3-70B while its caption says the effect "occurs across model sizes"; the piece says only that the numbers are in Figure 8.
- [ ] Anchors (#abstract1, #S1 to #S8, #S2.SS1, #S2.SS2, #S2.F2.sf2, #S3.SS1, #S3.SS2, #S4.SS1 to #S4.SS3, #A1.T1, #A2.SS1, #A2.SS2, #A2.T2, #A5 to #A10, #A8.T3, #A10.T4 to #A10.T7) were seen as link targets in the fetched markup, not opened in a browser.
- [ ] "We infer" sentences left for the Author's judgment: 226 and 68 fitting the MLP0 example neurons; why one steering direction would not fit this mechanism; the smaller-models reading; the practical reading in the last section.
- [ ] Turner et al.: the paper cites "Turner et al., 2023" beside Subramani et al., 2022 after "activation steering"; I did not open the paper's reference list to confirm it resolves to arXiv 2308.10248 (now titled "Steering Language Models With Activation Engineering", v5, 10 Oct 2024). The quoted definition and author list match that abs page.
- [ ] Sources line: GitHub shows only the handle "technion-cs-nlp", no display name. The README says "Official code for experiments" of the paper; the piece says "the paper's official code".
- [ ] Method limit: pages were read through the web-fetch agent (HTML converted to text, long sentences returned in pieces under 120 characters); curl was denied, so I did not read the raw pages myself.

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

- Fixed: Partial knockout drop: draft said "We infer that this is what a bag predicts". Section 4.2 states the reasons itself (some heuristics have low recall; each prompt relies on several unrelated heuristic types, so others still contribute). Now attributed to the paper and linked to #S4.SS2.
- Fixed: Neuron 24.12439 "raises the logits of the tokens from 150 to 180" was cited to Section 1 as fact. Section 1 describes "one heuristic (Figure 1b)" with no neuron number; Section 3.2 names 24.12439 only for its activation pattern. Now worded as the introduction's description plus "We infer it is this neuron: both passages cite Figure 1 and the same range."
- Fixed: Mermaid diagram: edge label "neuron 24.12439 raises 150 to 180" changed to "one heuristic raises 150 to 180" (what Section 1 says); node "MLPs, layers 16 to 32" changed to "MLPs from layer 16 on".
- Fixed: "layers 16 to 32" changed to "from layer 16 on" in the TL;DR and the layer-16 section. The paper writes "[16,32]" but counts "200 per layer across 16 layers" and numbers MLPs from 0 (MLP0), so 16 to 32 inclusive contradicts the piece's own "16 layers".
- Fixed: "One neuron can match several heuristics" linked #A7 (Appendix G). The statement is in Appendix F ("This method allows a single neuron to be classified as several heuristics"). Anchor now #A6.
- Fixed: Conditions table, Prompts row: said only correctly completed prompts throughout. Appendix G says faithfulness evaluation does not filter to correct prompts and uses all prompts with operands in [0,300]. Row now says so, linked to #A7.
- Fixed: "Llama3-70B shows a stronger knockout effect" read as stronger than Llama3-8B. Appendix I says most similar to Llama3-8B, "with a more pronounced knockout effect compared to the other two models". Now: "comes closest, with a stronger knockout effect than the other two."
- Fixed: Failure analysis: "total logit contribution ... was lower on the failed prompts" omitted the size. Section 4.3 says "a slight advantage" for correct prompts; added as a short linked quote.
- Fixed: "Every number here comes from one setup" (Llama3-8B) was false for the piece's own Pythia-6.9B training numbers and Table 3 cells. Now "The main numbers come from one setup".
- Fixed: "Neuron 24.12439 serves every subtraction whose result falls between 150 and 180" overstated Section 3.2 ("shows high activation values for subtraction prompts with results between" 150 and 180; 4.2 says heuristics have low recall). Now "fires on subtractions whose results fall between 150 and 180".
- Fixed: Heuristic matching: "the k prompts it fires on most" changed to "the k prompts the neuron contributes to most" (Appendix F: "the top-k prompts that are most contributed to by the neuron").
- Fixed: Multi-result row: "a set of unrelated values" changed to "a small set of distinct values" (Appendix E: "a minimal set of 2 to 4 distinct result values"; "unrelated" not found).
- Fixed: Linear probe sentence: added "with high accuracy" (Section 2.2: "the answer can only be extracted with high accuracy from the final position").
- Fixed: Opening: the running example and four-token prompt are in Section 2.1, not Section 1; link moved from #S1 to #S2.SS1, and 158 now links #S4 ("the result token, r=158"). "each fire on one coarse number pattern" changed to "a coarse number pattern" (a neuron can match several heuristics).
- Fixed: Cross-model paragraph: "The analysis uses only prompts a model completes correctly" narrowed to "The circuit search and the knockouts" (faithfulness is the exception). "the few prompts they get right" changed to "only the prompts they get right, a minority outside division" (Table 3: Pythia-6.9B division 0.75, GPT-J 0.64).
- Removed: "on purpose" from "The grid is coarse on purpose": Appendix E says the parameters are sub-sampled to cover most observed possibilities and states no intent to be coarse.
- Removed: "all of" from the TL;DR's "The authors measured all of it on ... operands from 0 to 300": Appendix G gives that range "Unless otherwise specified".
- Removed: The unmarked assertion that neuron 24.12439 raises the 150-to-180 logits (from the body and from the diagram edge label); kept only as a marked inference in the body.

</details>

### Not drafted

- none

<details><summary>Leads the editor rejected</summary>


</details>


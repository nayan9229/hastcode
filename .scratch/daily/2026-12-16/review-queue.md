# Daily review queue, 2026-12-16

Drafted by `make daily` (ADR-0009) or `make write` (ADR-0021). Every Piece is `draft: true` and unverified. First tick each draft's self-edit boxes while you read it, before you verify ([the checklist](../../../docs/editorial/self-edit-checklist.md)): they check the writing, not the facts, and the self-edit does not replace verification. Then a Reviewer verifies every claim against its Source and writes their id (site.yaml's `reviewers`) in the draft's `Reviewer: __` line, and the Author releases the drafts each Reviewer verified with `make release REVIEWER=<that id>` (ADR-0012, ADR-0021; while site.yaml lists no Reviewer, the Author verifies and releases without `REVIEWER=`): it sets `verified:`, removes `draft: true` and keeps each Publication Day. Ticked self-edit boxes never stand in for `verified:`. When you finish a draft, replace the `__` in its `Minutes spent: __` line with the whole minutes you spent on it, reading and checking included (Phase 0, ADR-0015; `make minutes` totals them). The Minutes spent line only logs your time: it never stands in for `verified:`.

## Run 20261215-184622

### ChatGPT Skydive usage limits: 2.7 to 25 hours a week on Mac

`content/bulletins/openai-skydive-chatgpt-mac-computer-use.md` · bulletin · 249 words · fact-checker: 26 claims checked, 5 fixed, 0 removed

**Asked for** (`make write`):
- Topic: `Everyday AI & Agents`

**Publish within 72 hours of the Lead's date**, by 2026-12-17 13:30 IST (`lead_published` plus 72 hours). A Bulletin is never moved to a Gap Day: past that time it is stale, so delete it (`git rm`) instead of releasing it.

Source: https://openai.com/index/meet-skydive/ · beat `ai-platforms`

**Aim** ([query-first](../../../docs/editorial/query-first-guide.md)): does the page answer these?

- Primary query: chatgpt skydive usage limits
- Follow-up queries:
  - how does openai skydive work live video feed
  - skydive default vs fastest speed pro 500
  - who can use chatgpt skydive eea uk business premium
  - skydive action review stop escape safety
  - does skydive store screen recordings
  - skydive windows release date
- Gap: Top results either mix Skydive up with unrelated products or give conflicting coverage on plans (some say Plus gets it later; OpenAI's page lists only Pro and Business Premium). OpenAI's Pro help pages give no hours. Nothing puts the per-plan weekly Skydive hours, the speed tier each plan gets, and the region and platform limits in one table from the first-party page.
- Artifact: Limits table with one row per plan (Pro 100, Pro 200, Pro 500 Default, Pro 500 Fastest, Business Premium). Columns: speed tier, Skydive hours per week if the whole allowance goes to it (5 / 10 / 25 / 2.7 / 5 h/week), and availability (macOS only; Pro excluded in EEA/UK/Switzerland; Business Premium global). Each value is linked to openai.com/index/meet-skydive/.

**Drafter asks you to check:**
- [ ] Date: the page shows only 'December 14, 2026', with no time or time zone; lead_published 2026-12-14T13:30:00+05:30 kept as given, and the body says '14 December 2026' only.
- [ ] Weekly hours per plan if the whole allowance goes to Skydive: Pro 100 = 5, Pro 200 = 10, Pro 500 Default = 25, Pro 500 Fastest = 2.7, Business Premium = 5 (the page's usage list).
- [ ] Tier per plan: the page says all users with access get Default and Pro 500 also gets Fastest; Default for Pro 100, Pro 200 and Business Premium is read from that.
- [ ] Speeds: 17x faster on Default and 26x on Fastest, compared with GPT-6.1 Terra on the Fast tier in existing computer use.
- [ ] Availability: rolling out in the ChatGPT desktop app for macOS to all Pro users outside the EEA, UK and Switzerland, and to all Business Premium users globally; Windows and Pro users in those regions get it 'soon' (the one quote), with no date.
- [ ] Usage draws on the existing ChatGPT and Codex limits 'when taking an action or while it's listening'; the linked Help Center article (help.openai.com/articles/20001745) was not read, so how listening time is counted is left out.
- [ ] Stop and review: on-screen stop button, Escape twice, or the start shortcut; pauses for review before actions such as sending a message or permanently deleting files.
- [ ] Data: the page says screen images, video and audio are never stored, and also that a transcript, a text summary of the screen and an action record may be kept if safety checks flag a concern; the draft reports both, so check the wording.
- [ ] We-infer line: Fastest uses Pro 500 hours about nine times faster than Default (25 / 2.7 = 9.3).
- [ ] Action: 'update your ChatGPT desktop app for Mac to the latest version'.
- [ ] Plus is not on the page and the draft does not mention it.
- [ ] No Explainer linked: content/explainers/apis-networking/skydive-network-topology-analyzer.md is a different product.

**Fact-checker could not confirm:**
- [ ] check-page.sh not run: Bash permission denied in this session; word count (~249) and build checks unverified
- [ ] Brief said 'no author' but bulletin guide/site.yaml map ai-platforms to anjali-subramanian (byline-area fails without it); author kept
- [ ] Source shows date only ('December 14, 2026'), no time or zone; lead_published time kept as given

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
- [ ] Our contribution: Name what this Piece adds that no Source says: ____________________ ("Why it matters" is the contribution: our own analysis, never the document restated.)
- [ ] Our contribution: Delete every paragraph that only restates a Source.
- [ ] Ending: The last section tells the Reader what they can now do, measure or decide.
- [ ] Ending: No new idea in the last paragraph; no recap of what they just read.
- [ ] Last pass: Read it aloud once. Fix every place you stumbled or got bored.
- [ ] Last pass: Cut big (sections, paragraphs), then small (words). Then cut 10% more.

Minutes spent: __
Reviewer: __

<details><summary>What the fact-checker changed</summary>

- Fixed: description: 'spends shared ChatGPT and Codex limits' -> 'draws on existing ChatGPT and Codex limits' (Source: 'existing ChatGPT and Codex usage limits'; no shared pool stated)
- Fixed: What changed: 'spends shared ChatGPT and Codex usage limits' -> 'draws on existing ChatGPT and Codex limits'
- Fixed: Why it matters: 'Skydive and Codex share one allowance' -> 'Skydive spends Codex's limits too' (Source does not say one pool)
- Fixed: Who is affected: the retention sentence ('may keep a transcript, screen summary and action record') was unlinked; now links the Source
- Fixed: Trimmed two words to hold the 250-word cap after the edits (~249 by builder counting rules)

</details>

### Not drafted

- none

<details><summary>Leads the editor rejected</summary>


</details>

## Run 20261215-184512

### AI training power oscillations: how datacenters smooth them

`content/explainers/infrastructure-cloud/ai-training-power-stabilization.md` · concept · 2700 words · fact-checker: 72 claims checked, 22 fixed, 0 removed

**Asked for** (`make write`):
- Topic: `AI Infrastructure & The Power Crunch`

**Aim** ([query-first](../../../docs/editorial/query-first-guide.md)): does the page answer these?

- Primary query: AI training power oscillations datacenter grid how power smoothing works
- Follow-up queries:
  - why does synchronous AI training make datacenter power swing
  - AI training load oscillation frequency Hz generator torsional resonance
  - GPU power smoothing minimum power floor ramp rate GB200
  - GPU power smoothing energy overhead percent
  - rack-level energy storage vs GPU power smoothing vs software secondary workload
  - utility ramp rate and dynamic range specification for AI datacenters
- Gap: Top results are the paper itself, NVIDIA's GB300 power-shelf post, Oracle's software heartbeat post, NVML parameter docs and grid-side arXiv studies. Each covers one layer or one side of the problem. None puts the training iteration's swing (MW, Hz) next to the grid bands it must stay out of, then shows what each mitigation covers, what it wastes and where it runs out. For example, a 90% MPF on GB200 leaves at least 20% of TDP as dynamic range, so it cannot meet a 10% spec on a 100 MW job, and it costs 10.5% energy in the paper's simulation.
- Artifact: One trade-off table, every cell linked to its paper section (#S2–#S4, Table I #S4.T1). Its rows are the three mitigations: software fill (Firefly), GPU power smoothing, and rack-level energy storage. Its columns are mechanism, what it suppresses (ramp, swing amplitude, frequency band), energy cost (under 5% primary overhead; 10.5% at a 90% floor; storage wastes none), its hard limit (100 ms counters too slow for 20 Hz; 90% MPF cap; capacitance for ramps), and where the paper places it in the combined design. Above the table, a row of reference bands from the paper: training swing 0.2–3 Hz, inter-area oscillation under 1 Hz, closely coupled sources 1–2.5 Hz, shaft torsional modes 7 Hz to above 100 Hz.

**Drafter asks you to check:**
- [ ] The aim called Firefly's '<5%' an energy overhead. The paper (#S4.SS1) says it is the performance overhead on the primary workload. The paper gives no energy figure for Firefly; Table I rates its energy 'High', and #S4.SS4 says software and hardware have 'similar energy overheads'. The draft says this. Check the wording.
- [ ] The follow-up query on utility ramp rate and dynamic range: the paper defines the terms and gives units only (MW/s, sub-second, IEC 61000-3-3). It gives no numeric ramp-rate value, and the draft says so. The one numeric range is the paper's illustration of 10 MW on a 100 MW job (10%).
- [ ] The paper's band bullets (#S3.SS2) are labelled only '<<1Hz', '1Hz to 2.5Hz' and '7 Hz to >>100 Hz'. They do not use the word 'inter-area'; that term appears in #S2.SS5. The table labels the first band 'Long transmission lines' and renders '<<1Hz' as 'well below 1 Hz'. Confirm.
- [ ] Anchors are at subsection level (#S2.SS3, #S4.SS2 and so on). No paragraph ids were visible. Links pin v2 (arxiv.org/html/2508.14318v2); confirm v2 is current and that the anchors resolve.
- [ ] Affiliations: the paper's HTML labels author groups Microsoft, OpenAI and NVIDIA by layout. The first group's label was not confirmed, and the NVIDIA blog calls the paper 'from NVIDIA, Microsoft, and OpenAI'. Check the Sources line.
- [ ] The 20% dynamic range: the paper says max MPF is 90% of TDP and 'a minimum EDP of 1.1× of TDP', leaving 'at least 20%'. The draft explains it as 0.9 to 1.1 × TDP. Confirm that reading of EDP (EDP peaks, #S3.SS3).
- [ ] Meta's post: confirm '30-40% within the cluster', and that the subject of that sentence is GPUs moving between compute and communication in unison. Meta's own wording is 'more than tens of megawatts in just seconds'; the draft paraphrases it without quotation marks.
- [ ] NVIDIA GB300 post: the intro says 'up to 30%' and the measured section says 'reduced by 30%' (Megatron LLM). The draft uses the measured section's figure. Also confirm 65 J per GPU, electrolytic capacitors, 'about half' of shelf volume, and the anchors #power_smoothing_in_gb300_nvl72 and #measured_benefits_and_results.
- [ ] Our arithmetic, labelled in the text: 2,400 MWh × 10.5% ≈ 252 MWh a day on a 100 MW job (applies the simulated overhead as an illustration). 65 J at an illustrative round 1 kW = 65 ms.
- [ ] Our inferences, labelled 'we infer': NVML ramp-down hysteresis equals the paper's stop delay; web fleets average out because their requests are independent; 65 J cannot carry a multi-second ramp; the backstop should page a person; the boundary between capping and smoothing; a lower floor needs more rack storage.
- [ ] The nvidia-smi Power Smoothing section has no anchor; the link goes to the page root. The NVML link uses #power-smoothing-information.
- [ ] The fetcher read the paper with 125-character quote limits. Quoted fragments ('close to the idle power', 'does not waste energy', 'can require very large capacitance', 'will maximize the energy burn', and others) should be checked word for word against the HTML.

**Fact-checker could not confirm:**
- [ ] arXiv and NVIDIA blog anchors exist as links in each page's contents list; the HTML ids themselves were not seen
- [ ] NVML calls the floor parameter 'Percent temperature floor' and names no base; the draft's 'floor as a percentage' is literally true but may not be the paper's power floor
- [ ] nvidia-smi: 'shows the active profile's values' is backed only by the changelog's power_smoothing.curr_profile.* fields (the section text came back as a summary, not verbatim); no section anchor, so the link stays on the page root
- [ ] Quotes were capped at 125 characters, so a few long Source sentences were checked in pieces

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
Reviewer: __

<details><summary>What the fact-checker changed</summary>

- Fixed: Opening: DGX-H100 sentence now linked to #S1.F1
- Fixed: TL;DR: 'tens of MW' oscillation hedged 'In extreme cases' per #S2.SS3
- Fixed: 'power oscillation' now linked to #S1
- Fixed: 'of a server' -> 'at the server level' (#S2.SS3)
- Fixed: Removed unsourced 'below the grid's own 50 or 60 Hz' (#S2.SS5 gives no grid frequency)
- Fixed: Band table: 'Interconnection-wide oscillation along long lines' -> 'Natural characteristics of long transmission lines' (#S3.SS2)
- Fixed: 'fatigue or failure' -> 'mechanical fatigue or shaft failure' (#S2.SS4)
- Fixed: NVIDIA: 65 J/GPU and 'about half' moved to #measured_benefits_and_results; half of the power supply's volume, not the shelf's
- Fixed: IEC 61000-3-3: 'cited' -> 'tolerances often informed by'
- Fixed: EDP: 'about 50 ms' -> 'a 50 ms time scale' (paper: (50ms))
- Fixed: Firefly: 'secondary workload' -> 'secondary workloads' (plural, as in the paper)
- Fixed: MPS failure-domain sentence now linked to #S4.SS1
- Fixed: Stop delay: 'performance impact against energy burn' -> 'trade-off between performance impact and energy burn'
- Fixed: EDP: 'EDP peaks up to 1.1x TDP' -> 'minimum EDP of 1.1 times TDP'; the 0.9-1.1x band is now labelled 'we infer'
- Fixed: Storage peak reduction hedged: 'could potentially even reduce peak power needs'
- Fixed: Storage properties: the paper's 'best-case' design; 'measures the load directly' -> 'can directly measure the load'
- Fixed: 'Ramps at job start and stop' -> 'Ramp-up and ramp-down'
- Fixed: 'optimal for wasted energy, cost and space' -> 'optimal from wasted energy, cost, and space perspectives'
- Fixed: 'must communicate' -> 'should be able to communicate' regarding state of charge
- Fixed: BESS: 'adds long-duration battery storage' -> 'long storage battery systems (BESS) should also be considered', now linked to #S4.SS4
- Fixed: Backstop: 'run with the site's own infrastructure logic' -> 'executed with site-specific infrastructure logic'
- Fixed: TL;DR: 10.5% marked 'in simulation'

</details>

### Not drafted

- none

<details><summary>Leads the editor rejected</summary>


</details>


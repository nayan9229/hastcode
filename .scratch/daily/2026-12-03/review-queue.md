# Daily review queue, 2026-12-03

Drafted by `make daily` (ADR-0009). Every Piece is `draft: true` and unverified. First tick each draft's self-edit boxes while you read it, before you verify ([the checklist](../../../docs/editorial/self-edit-checklist.md)): they check the writing, not the facts, and the self-edit does not replace verification. Then verify every claim against its Source, then `make release` (ADR-0012): it sets `verified:`, removes `draft: true` and keeps each Publication Day. Ticked self-edit boxes never stand in for `verified:`. When you finish a draft, replace the `__` in its `Minutes spent: __` line with the whole minutes you spent on it, reading and checking included (Phase 0, ADR-0015; `make minutes` totals them). The Minutes spent line only logs your time: it never stands in for `verified:`.

## Run 20261203-120119

### Atlan's DuckDB move: the table lives in files, not a server

`content/briefs/atlan-spark-to-duckdb-migration.md` · brief · 247 words · fact-checker: 18 claims checked, 3 fixed, 0 removed

**Publish within 72 hours of the Lead's date**, with or after its Explainer: apache-iceberg-table-format

**Drafter asks you to check:**
- [ ] Date: 'On 1 December' comes from the post's date, 2026-12-01 (JSON-LD 00:00 UTC).
- [ ] Byline: the post is by Mustafa Khan, Geertjan Wielenga and Tim Cox. Only Khan is captioned with an affiliation ('senior software engineer, Atlan'), so the Brief says 'co-written by Atlan engineer Mustafa Khan'.
- [ ] #processing-metadata-on-spark: 'Until 2024 all of that processing ran on Apache Spark with Delta Lake', and pipelines 'regularly failed with out-of-memory errors' (the Brief says 'often').
- [ ] #how-the-pipelines-run-today: DuckDB runs in-process in Python workers on Kubernetes pods and in Temporal workflows. Each worker reads the Parquet files it needs from S3 and writes results back to object storage.
- [ ] #replacing-starrocks-and-clickhouse: 'In October it shut down its StarRocks clusters.' The post gives no year, and the Brief adds none.
- [ ] 40% figure: the opening paragraph says 'a DuckDB service on ephemeral compute has replaced StarRocks at about 40% lower cost', and the body says 'Costs fell by about 40%'. The post gives no baseline or time period. The Brief links the post's top and adds 'the post says'.
- [ ] Per-tenant: the post gives 'an isolated instance per tenant rather than a shared cluster' as what Atlan wanted. It does not say how the service is deployed. The Brief uses it only as something the engine makes possible ('It can start per job, or as an isolated instance per tenant, then stop').
- [ ] 'Other engines can read the same files': the post says the data stays 'in open formats, Parquet and Iceberg, that other engines can read as well'.
- [ ] 'The post publishes no benchmarks': the only performance claims are unmeasured ('faster than the Spark versions', 'faster on Atlan's workload').
- [ ] Labelled inference: when files hold the table's state, the engine has nothing to keep between jobs, so it can start and stop per job or tenant and be swapped without moving the data. The post does not make this link.
- [ ] 'That works because no server owns the table' and 'a catalog keeps only a pointer to the current version' are grounded in the Iceberg Explainer ('No process owns the table'; the catalog holds one pointer). Note that Atlan's AI registry does use an Iceberg REST catalog.
- [ ] The maintenance claim links https://iceberg.apache.org/docs/latest/maintenance/ (compact data files, expire snapshots).
- [ ] The section anchors (#processing-metadata-on-spark, #how-the-pipelines-run-today, #replacing-starrocks-and-clickhouse) came from the post's 'In this article' list, not the raw HTML. Click each one on the Preview.
- [ ] The Lead is dated 2026-12-01T00:00Z, so publish before 2026-12-04T00:00Z.

**Fact-checker could not confirm:**
- [ ] Section anchors #processing-metadata-on-spark, #how-the-pipelines-run-today and #replacing-starrocks-and-clickhouse appear in the post's 'In this article' list, but the actual heading id attributes were not visible: click each one on the Preview.
- [ ] The Iceberg maintenance page's compaction sentence ('combine small files into larger files') came from a summary, not verbatim text. The headings 'Compact data files' and 'Expire Snapshots' were verbatim. The page files compaction under 'Optional Maintenance'; 'becomes jobs you own' is our own analysis.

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

- Fixed: 'often failed with out-of-memory errors' changed to 'regularly failed', the post's word (#processing-metadata-on-spark).
- Fixed: 'That works because no server owns the table' changed to 'We infer why: no server owns the table.' The post never says the cluster became unnecessary because of S3 or open formats; its only 'because' there is about customers keeping data in their own cloud account.
- Fixed: Added the missing link on 'the engine stopped being a cluster you keep running' to #how-the-pipelines-run-today ('Atlan does not need to size a cluster or keep a coordinator running').

</details>

### Neki differential tests: how PlanetScale uses Postgres as oracle

`content/explainers/databases-storage/planetscale-neki-differential-testing.md` · case-study · 2500 words · fact-checker: 78 claims checked, 11 fixed, 2 removed

**Drafter asks you to check:**
- [ ] The Lead was read only through a fetch agent, which paraphrased all but short quotes. Check every quotation-marked phrase word for word on the live page, especially the four-modes quote in Step 6 and "spent most of the test run on the bench".
- [ ] Test data row counts '9 rows in order_tracking and 4 in warehouses' (problem section) came from the agent counting the collapsed 'Show the example data' tables; the post may not state them. Confirm or cut.
- [ ] Section anchors (#the-query, #planning-a-query, #testing-the-plan-variants, #plans-from-sharding-differently, #one-bug, #every-way-a-client-can-send-a-query, #beyond-the-one-query, #what-would-postgres-do) came from the page's table of contents as the agent reported it. Confirm that each claim's anchor is the section that states it; 9,800 / 37,000 / 'not a simple ratio' were placed under #plans-from-sharding-differently.
- [ ] '18 different execution plans' (deep planner) vs 'seventeen other plans' vs the diagram's '9 different plans': the draft says 'A test that runs only one of them leaves 17 unchecked' (our arithmetic). Check that the post's 17 means 18 minus the test-data plan.
- [ ] TPC-H Q8: the draft says 'more than 4,000 plan variants and more than 1,000 genuinely different plans' and notes that the post does not define the difference. Check the wording.
- [ ] The fuzzer's 'more than 70 bugs since March': the post gives no year, and the draft says so. The draft paraphrases the claim as 'found and fixed with the fuzzer alone' inside link text.
- [ ] CTE bug: the draft paraphrases Postgres's rule as 'materializes a CTE ... when it is used more than once or holds a volatile expression' and glosses materializing as 'computing it once and keeping the rows'. The post gives the reason but not how Neki's router handled the CTE.
- [ ] The binary count shown as `00 00 00 00 00 00 00 02` is our own rendering of 'eight big-endian bytes' for a count of 2, and the draft labels it as ours.
- [ ] The bisection worked example (nested loop at 100 rows, hash join at 100,000, about 17 halvings) uses our numbers and is labelled as ours. log2(99,900) ≈ 16.6.
- [ ] Router-join quotes come from 'The lifecycle of a sharded Postgres query'. The agent found no author or date for that post, so its Sources line has none. The '#joining-across-shards' anchor was not used.
- [ ] Architecture post #router: the draft gives 'between nested-loop, hash and merge joins based on cost estimations' without the serial comma, as unquoted link text. The source has 'hash, and merge'.
- [ ] The Picasso page (dsl.cds.iisc.ac.in) failed TLS when fetched. The draft links it only as the name PlanetScale credits, and sources the 'changed predicate selectivity' claim to the Lead.
- [ ] Introducing Neki: 'platform preview on 10 September 2026' is from that post. The Lead's site banner now says Neki 'is now available', which may mean a later GA. Decide whether to update the line.
- [ ] 'TPC-H is a standard decision-support benchmark' and 'the SQL files in Postgres's own source tree' are our glosses and are not linked to a TPC page.

**Fact-checker could not confirm:**
- [ ] Picasso project page (dsl.cds.iisc.ac.in) fails TLS with a self-signed certificate; kept because the Lead links the same URL
- [ ] Section anchors of 'The lifecycle of a sharded Postgres query' (#a-better-topology, #joining-across-shards) could not be seen; links left without anchors. The page shows no author or date
- [ ] Neki availability: site banner 'is now available' is undated with no general-availability statement; kept 'platform preview on 10 September 2026'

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

- Fixed: TPC-H Q8: draft said the post does not say what separates a variant from a genuinely different plan; post says some differed only in the order of tables in the FROM clause of SQL sent to shards, and exploration was still finding new ones. Corrected.
- Fixed: 'The two tables sit in different shard groups' is stated only in the post's figure, not prose; reworded to 'The post's figure puts the two tables in different shard groups' linked to #the-query.
- Fixed: 'which the post calls deliberately bad' replaced with the post's words, quoted and linked: "we also shard badly on purpose" (#plans-from-sharding-differently).
- Fixed: Options section: 'each loses to one idea' did not fit the Picasso bullet; changed to 'the first two lose to one idea'.
- Fixed: Architecture-post join list was near-verbatim unquoted text; paraphrased to 'a nested-loop, hash or merge join by estimated cost'.
- Fixed: Added missing link for 'final grouping happens on the router' (#the-query).
- Fixed: Added missing link for the test data, 9 and 4 rows and the result (#the-query; prose 'nine rows and four warehouses' also in #testing-the-plan-variants).
- Fixed: User-log gloss reworded to the post's 'anonymized queries with no data' and linked (#beyond-the-one-query).
- Fixed: Added link for the term 'data topology' (#plans-from-sharding-differently).
- Fixed: Quote "we wrote none of the expected results" was unlinked; linked to #what-would-postgres-do.
- Fixed: TPC-H gloss: dropped 'standard', linked 'decision support benchmark' to tpc.org/tpch and added TPC-H to Sources.
- Removed: 'The post does not say what separates a variant from a genuinely different plan' (false)
- Removed: 'standard' from the unsourced TPC-H gloss

</details>

### Pressure Stall Information: measuring how long work waits

`content/explainers/infrastructure-cloud/pressure-stall-information.md` · concept · 2250 words · fact-checker: 78 claims checked, 15 fixed, 0 removed

**Fills Gap Day 2026-12-02** (ADR-0012): `published` is that day; `make release` keeps it.

**Drafter asks you to check:**
- [ ] Quotes from the Lead came from its raw Markdown via a fetch tool; check word for word: "almost all the time, some loop was waiting for a CPU.", "about 0.51 of its two CPUs, leaving three quarters idle", "I wouldn't pick a universal PSI threshold."
- [ ] Run C: the kubectl top table shows 517m (12%) while Ware's prose says about 0.51 of two CPUs; the draft uses both.
- [ ] Run B pod-level PSI (69%, 99.73%, 99.79%) is a single last reading, not the 12-reading average, and the post does not map values to pods.
- [ ] Setup details (worker pinned to two CPUs, 12 samples 10 s apart, Ware reads some avg10) came partly from a model-extracted rendering of the post.
- [ ] The ~75% explanation is our inference, marked 'we infer': a 500m quota per 100 ms period, used up by two loops in a quarter of each period. The 100 ms default is cited from sched-bwc's cgroup v1 defaults block (#management); the cgroup v2 cpu.max default was not confirmed verbatim.
- [ ] 'Throttled waiting counts as pressure' rests on run C's measured 75.23%, not on a kernel doc statement.
- [ ] These Kubernetes docs passages came back only as summaries and are paraphrased, not quoted: CPU limit as 'hard ceiling', requests as weighting, avg10 vs avg300 as 'a more serious, lasting issue', /metrics/cadvisor metric names. Check them and their anchors #how-pods-with-resource-limits-are-run, #meaning-of-cpu, #understanding-psi-metrics, #observing-cpu-pressure, #requirements.
- [ ] GA post (12 May 2026): the history (alpha v1.33, beta v1.34, GA v1.36) is in Acknowledgements. The kubelet overhead '0.1 cores or 2.5%' on 4-core machines sits beside a separate 'around 2.5 cores' fragment. Kernel overhead is 0.037–0.125 cores with one 0.225-core spike. The Windows-omission link has no anchor.
- [ ] systemd-oomd: we infer its 'all tasks ... delayed' 10-second metric is PSI's full line. Defaults are 60% and 30 s (oomd.conf anchors include '=').
- [ ] Android lmkd: Android 10+; 'more accurate detection' and 'often included false positives' paraphrase the page.
- [ ] Netflix Titus PSI gate claim follows our verified case study (netflix-single-tenant-titus); the Netflix post was not re-read for this draft.
- [ ] kind 'runs each Kubernetes node as a container' links kind's home page, which was not fetched; the Lead's appendix says the kind worker is a container.
- [ ] cAdvisor Sources entry is titled 'Prometheus metrics documentation' because the doc's real title was not confirmed; the container_pressure_* metrics are not in that doc and are cited to the Lead and the Kubernetes docs instead.
- [ ] Kernel PSI doc: 'dated April 2018' and the under-use/overcommit trade-off are paraphrased with links.
- [ ] The editor's angle said 'two nodes'; the Source is one node in two runs, and the draft says so.

**Fact-checker could not confirm:**
- [ ] Netflix Titus claim (benchmark run counts only once PSI shows stalling): netflixtechblog.com and the Medium copy both returned 403. The claim rests on our own Netflix case study, which the Author verified, but that case study's PSI sentence links the kernel doc, not the Netflix post. Netflix post title, authors and date also unchecked.
- [ ] Android lmkd page title 'Low memory killer daemon': no H1 or <title> in the fetched text
- [ ] GA post 'below 100% CPU' sentence: the live post literally reads 'XX% (below 100%)'. The draft's paraphrase 'below 100%' matches; the placeholder is an error in the post itself.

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

- Fixed: TL;DR: 75.23% was credited to the pod; it is the node's some avg10. Now: 'With one pod held by its own 500m limit, the node showed 75.23% with three quarters of its CPU idle'
- Fixed: Setup: 'Each reading averages 12 samples' changed to 'Each figure is the average of 12 readings taken 10 seconds apart' (Ware: 12 readings, then averaged)
- Fixed: Run A: 'each loop always finds a free CPU' changed to 'almost always' (Ware: 'The loops almost never had to wait')
- Fixed: Run B: pod-level pressure (69%, 99.73%, 99.79%) now linked; phrased as the three pods' last reading, not paired with each pod's kubectl top value
- Fixed: H2 'on an idle node' changed to 'on a mostly idle node' (run C used a quarter of the CPU)
- Fixed: Run C: 1905 throttled-periods figure now linked to #low-utilization-high-pressure
- Fixed: 100 ms default re-cited from sched-bwc #management (cgroup v1 only) to cgroup-v2.html#cpu-interface-files (cpu.max default 'max 100000'); 'Control Group v2' added to Sources
- Fixed: 'a hard ceiling enforced this way' (implied Kubernetes names CFS bandwidth control) changed to 'which the kernel enforces by making the container wait', per the Kubernetes docs
- Fixed: Walkthrough: 'on either path counts toward some' now linked to Lead run C, which credits run C's pressure to the CPU limit
- Fixed: Prometheus memory/I/O metric versions re-linked from #observing-cpu-pressure to #observing-memory-pressure and #observing-i-o-pressure
- Fixed: Windows omission link given anchor #getting-started of the GA post
- Fixed: Android: 'Android 10 and later run lmkd on PSI monitors' changed to 'From Android 10, lmkd has a mode that uses PSI monitors to detect memory pressure' (page: 'Android 10 and higher support a new lmkd mode')
- Fixed: Limits section: 'keeps one pod from taking CPU its neighbours need' (unsourced) now marked 'we infer'; request-weighting sentence lost 'only' and gained a link to #how-pods-with-resource-limits-are-run
- Fixed: 'more nodes, changes nothing' changed to 'would not reduce the pressure' (Ware's wording)
- Fixed: Sources: Facebook entry retitled 'Getting Started with PSI'; cAdvisor entry retitled 'Monitoring cAdvisor with Prometheus'

</details>

### Fenced writes: lock safety that does not depend on the clock

`content/explainers/distributed-systems/lease-fenced-writes.md` · concept · 2641 words · fact-checker: 84 claims checked, 22 fixed, 3 removed

**Fills Gap Day 2026-12-02** (ADR-0012): `published` is that day; `make release` keeps it.

**Drafter asks you to check:**
- [ ] Lead text came through a fetcher that would only quote short excerpts. Check every Brooker quote word for word against the post: 'a distributed lock client backed by Aurora DSQL or DynamoDB', 'without the messiness of the real world', 'a refinement proof in Lean which links the abstract Veil model and the model Aeneas extracted from the code', 'No, that seems unlikely.'
- [ ] The Rust snippet (is_valid / store.fenced match) was rebuilt from the fetcher's copy of the post. Check the comments, indentation and `.await` placement against the post. It is quoted under the post's CC BY 4.0 licence, credited beside the block.
- [ ] 10,198,126 unique states: the post says the instance is 'two clients, three, steps, three writes' (sic). The README describes it as 2 clients, time ≤ 3, versions ≤ 2, 3 writes. The draft says only 'a small two-client instance' / 'two clients and three writes'.
- [ ] The hook and the model-checking bullet rest on the README table row 'P2, P3, P5 with no waiting at all (waitMin = 0) | no violation: fencing needs no timing assumption'. That run explored 17,895,192 states, a number the draft leaves out. Check that the quoted cell text is exact.
- [ ] Worked numbers come from the README Configuration section: lease 20 s, heartbeat 5 s, max_pause 2 s, 1,000 ppm, hold 17.96 s. The 2 s / ~40 ms split of the 2.04 s gap and the claim that 'each extra second of max_pause takes about a second off' are our arithmetic from the formula (H+1)/(1−ρ)+δ ≤ (L−1)/(1+ρ), and the draft says so.
- [ ] 'Under 2 s, the timing check holds. Past it, only the fence protects the data.' This is our reading of A3 (≤ δ between check and effect). Confirm the wording is fair.
- [ ] Simulation figures (200 seeds of 60 s, 5,488 acquisitions, 19,795 fenced writes, 1,299 holder crashes, 1,476 writes applied without acknowledgement) are from the README 'What is tested' section. The '15 rare protocol transitions' figure is from the post. The draft keeps them in separate sentences because the Sources do not say they are the same runs.
- [ ] 'Inductive invariants prove some properties at every size' is our gloss on the post's 'prove (via inductive invariants) some of the temporal properties' and its 'real proofs' versus the bounded model check. The cvc5 link text paraphrases 'adds a cvc5 to our trusted compute base'.
- [ ] P5 is described as 'the liveness property that a client does not wrongly conclude it lost the lock'. The spec defines it as not concluding loss on a Conflict caused by the client's own write. Check this simplification.
- [ ] Kleppmann paraphrase: 'a lock-expiry check before the write does not fix the problem'. His sentence is 'You cannot fix this problem by inserting a check on the lock expiry just before writing back to storage.' Also check the quotes 'have sometimes been known to last for several minutes' and 'approximately 90 seconds', and the 33/34 sequence. The page shows no heading anchors, so the links have none.
- [ ] The etcd Jepsen claim is reused from our verified etcd Explainer and was not re-fetched for this draft: 'only safely guarantees mutual exclusion inside etcd's own keyspace and transactions with revision checking'.
- [ ] AWS Sources page titles were not confirmed, so the DynamoDB transactions, optimistic locking and DSQL concurrency pages are listed with lowercase descriptive link text. The DSQL anchors #dsql-transaction-conflicts and #dsql-transaction-snapshots were reported by the fetcher.
- [ ] GitHub anchors on the README and spec headings (e.g. #relying-on-the-lock, #p3-fenced-effects-are-totally-ordered-unconditional--v-t, #13-the-abstract-store-interface) were built from the heading text the fetcher reported. Click through on the Preview.
- [ ] Inferences are marked 'we infer': a fence-checking resource needs a CAS of its own; a recreated lock record would restart fences lower; optimistic locking versus fencing; a store without linearizable reads and strict-serializable CAS cannot carry a fence. Chubby sequencers and Gray & Cheriton's lease paper were left out because no readable first-party copy could be fetched.

**Fact-checker could not confirm:**
- [ ] Definitions of compare-and-swap, linearizable and strict serializability (Practice one and 'What it is not') are standard textbook definitions with no linked Source. The Author should accept them as background or link a first-party definition.
- [ ] Publication date 30 November 2026 rests on the post's URL path. The post body shows no date.
- [ ] Code snippet: lines and relative indentation match the post. The fetch reported a uniform extra 4-space indent on the fenced block, likely a markdown artifact. Compare against the rendered post.
- [ ] Rendering of GitHub heading anchors (#holding-the-lease, #p3-…--v-t, #p9-…--a-one-waiter-local-time-t, #13-the-abstract-store-interface, #dsql) was computed from the verified heading text, not clicked through. Check them on the Preview.
- [ ] The spec's '(H + 1)/(1 - ρ) + δ <= (L - 1)/(1 + ρ)' and its rough form H ≈ (1−ρ)(L/(1+ρ) − δ) − 2 ms both give 17.96 s. The 2 s / ~40 ms split and 'about a second per second of max_pause' are our arithmetic, already marked as such.
- [ ] The hook's 'the fenced properties still held' groups P5 (no spurious loss) with the fence properties, as the README's table row does. Kept as is.
- [ ] Fetches went through an agent that capped quotes at 125 characters. Two long quotes were confirmed as matching but not reproduced in full: README 'Send `lease.fence()` … largest it has seen.' and the spec's 'does not conflict with a concurrent steal' sentence.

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

- Fixed: Diagram + worked example: B took the lock 'at fence n+1'. Renewals bump the version (README How it works; spec 3.2), and a takeover's fence is the observed version + 1 (spec 3.1), so B's fence is larger than n, not n+1. Changed to 'larger fence m' in the Mermaid and the text.
- Fixed: TL;DR bullet 3 offered 10,198,126 states (the run with timing) as evidence that a fence needs no clock. Replaced it with the run that has no waiting at all: '17,895,192 states and found no violation', linked to README #what-is-model-checked.
- Fixed: P5 was called a 'liveness property'. The Sources do not classify it, and it reads as a safety statement. Now: P5, "no spurious loss" (a client does not wrongly conclude it lost the lock over a conflict with its own write).
- Fixed: 'spec labels each property timing-dependent or unconditional': only P1-P3 carry those labels. Changed to 'its first three properties'.
- Fixed: DSQL 'each transaction reads from a snapshot taken when it begins': the AWS page says this of explicit transactions, at BEGIN. Changed to 'an explicit transaction reads from a snapshot taken at its BEGIN'.
- Fixed: DynamoDB 'serializable with one another and with single-item writes': the page states serializable isolation against standard writes. Changed to 'with standard writes such as PutItem and UpdateItem'. 'caps the size of one fenced write' is now marked 'we infer'.
- Fixed: Kleppmann's 'packets delayed for approximately 90 seconds' is secondhand. GitHub's own post says traffic was 'blocked for roughly a minute and a half', so the sentence now quotes GitHub and links its post (final redirect URL). The post is added to Sources.
- Fixed: etcd: the verbatim phrase was link text without quotation marks. It is now quoted, with the page's curly apostrophe and credited to the project's post. The Sources title is corrected to 'Latest Jepsen Results against etcd 3.4.3', by Xiang Li, 30 January 2020.
- Fixed: awslabs lock client: the verbatim 'never stores absolute times in DynamoDB' is now paraphrased ('only the relative lease duration … never an absolute time'). Added an inline link on the timer/RVN claim.
- Fixed: P9: the sentence now says the spec 'states' the bound, and adds that the spec's own analysis comes out one or two RPC timeouts higher.
- Fixed: Wrong README anchors fixed: 'grows with every new holder' → #how-it-works; 'stays the same across renewals' → #holding-the-lease.
- Fixed: 'Under 2 s' changed to 'Up to 2 s' (A3 is at most δ), with an A3 link added.
- Fixed: 'Brooker's post shows the two calls side by side': the post has them in separate blocks with prose between. Now reads 'in separate blocks'.
- Fixed: 'Aeneas translates the Rust into Lean': per the lock-core README, Charon and Aeneas translate the core crate. Corrected and linked.
- Fixed: Practice two: 'compare in the same atomic step as the write' was unsourced. It is moved into the 'we infer' sentence, and 'remember the largest fence it has seen' is linked to the README.
- Fixed: Closing line 'Any store with a strictly serializable CAS can give it to you' overclaimed. It is now 'We infer … linearizable reads and a strictly serializable compare-and-swap … for the data it holds'.
- Fixed: 'Asked whether the code is bug-free' changed to 'Brooker asks whether the code is bug free' (it is his own question).
- Fixed: 'Brooker's post is about how much checking a client like this deserves' changed to 'lays out layers of checking for low-level code like this client', linked to the post.
- Fixed: Added inline links for previously unlinked claims: hook 'two ways to act' (README #relying-on-the-lock), 'take over once the record goes quiet' (#how-it-works), and the two settings (#configuration).
- Fixed: The quote 'The fencing token' is now credited in the sentence ('in the spec's words').
- Fixed: Sources: the AWS link text now uses the confirmed page titles ('Amazon DynamoDB Transactions: How it works', 'Optimistic locking with version number', 'Concurrency control in Aurora DSQL').
- Fixed: Split one sentence of more than 30 words (P9) and the 33-word Aeneas sentence the check flagged.
- Removed: Kleppmann-sourced 'network packets delayed for approximately 90 seconds' (replaced by GitHub's own first-party wording)
- Removed: 'with one another' from the DynamoDB serializability claim
- Removed: The 10,198,126 figure from the TL;DR (it is still in the model-checking bullet, where it is correctly attributed)

</details>

### Not drafted

- none

<details><summary>Leads the editor rejected</summary>

- `ixr7zfhq`: GitHub Webhooks/Actions incident: status page states only a 'database-related cause' and a 'cascading failure', too thin for an architecture lesson; wait for the availability report.
- `ye5rsuvn`: Copilot model-provider disruption: cause is tentative ('initial findings suggest' uncached input tokens), 28-minute blip; too thin to ground a Brief.
- `imqjsde6`: Copilot disruption caused by upstream provider throttling; no mechanism and no live Explainer teaches the lesson.
- `7gnsxi5g`: GitHub status disruption with no cause stated.
- `xnokdobn`: Notifications latency incident with no cause stated.
- `ja6zjnxq`: Release downloads incident: symptom only, no cause stated.
- `zz6xpw34`: Copilot Connectors degradation blamed on an upstream provider, no mechanism.
- `n4hbgcgq`: OpenFGA advisory: value is the upgrade to 1.23.0 (a Bulletin, none allowed today); no live Explainer teaches cached results from cancelled evaluation.
- `fnib3wib`: Pion DTLS shared session store: advisory first published Oct 16; value is the upgrade (a Bulletin, none allowed today); no live Explainer teaches session-resumption role confusion.
- `j7xb3nbk`: GitHub platform limits from 2027-01-05: an action with a date (a Bulletin, none allowed today); names no incident or cause.
- `ngbd5mem`: pull_request_target enforcement: action/deadline only (a Bulletin, none allowed today).
- `vqnwvl2k`: OAuth redirect URI fragment deprecation: action only (a Bulletin, none allowed today).
- `dcyoqxyh`: Cloudflare's PQ-is-still-safe post comments on research papers; no system change and no live Explainer on post-quantum cryptography.
- `tepea7vp`: websocket-driver memory exhaustion advisory: patch-only value (a Bulletin, none allowed today); no live Explainer teaches it.
- `u6xk5ker`: OpenTelemetry Collector zstd pre-auth memory exhaustion: patch-only value (a Bulletin, none allowed today); no live Explainer teaches it.
- `i6ccwti6`: node-tar advisory series: patch-only value (a Bulletin, none allowed today); no live Explainer on backpressure or archive parsing.
- `mhc5ma4z`: Shopify WebMCP: strong mechanism, but left out by the four-Explainer cap; agent-tooling topics are already well covered.
- `ya4qypeh`: Copilot code review multi-agent post: AI/ML is the thickest Vertical, overlaps meta-thin-orchestrator and meta-jittesting, and doubles as a tier announcement.
- `l4dxebkm`: Duplicate of ya4qypeh (same URL via another feed).
- `n3y5l4ep`: RFC 10088 proxy PvDs: valid Concept but niche; APIs & Networking already well fed with recent RFC Concepts; left out by the cap.
- `x55woizx`: RFC 10102 on RPKI states in BGP attributes: largely covered by aspa-bgp-route-leaks and rpki-trust-anchor-tiebreaking.
- `evyvmrrg`: Java Next: Devoxx talk page with about 100 words and no transcript.
- `ntmpi62r`: JVM memory troubleshooting with LangChain4j: talk abstract only, no mechanism.
- `yzzdkhw3`: Shopify BFCM skate game: browser rendering and game client, outside the six Verticals.
- `2l44aosu`: vLLM Semantic Router v0.5: release announcement.
- `fnpy7giz`: Amazon Ergo day-0 on vLLM: day-0 model support, a pattern recent vLLM Briefs already cover.
- `cf4iiwcs`: DuckDB Scales / Athena: announcement.
- `2isbhuwc`: TorchCodec 1.0: release announcement.
- `c7rcr4rp`: Hono on Fastly Compute: product tutorial/marketing.
- `xcolbf6z`: Varlock joining Cloudflare: acquisition.
- `wosmcavu`: GitHub 'build securely when AI writes code': opinion piece.
- `2akcockp`: Duplicate of wosmcavu; opinion piece.
- `hxblwyd3`: EU nudification-app ban: regulation outside the Reader's systems; no architecture lesson.
- `dt5xhpop`: Node.js 24.23.0: point release list.
- `l4rnwkl7`: Node.js 26.14.0: point release list.

</details>


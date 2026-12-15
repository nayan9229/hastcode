# Daily review queue, 2026-12-15

Drafted by `make daily` (ADR-0009) or `make write` (ADR-0021). Every Piece is `draft: true` and unverified. First tick each draft's self-edit boxes while you read it, before you verify ([the checklist](../../../docs/editorial/self-edit-checklist.md)): they check the writing, not the facts, and the self-edit does not replace verification. Then a Reviewer verifies every claim against its Source and writes their id (site.yaml's `reviewers`) in the draft's `Reviewer: __` line, and the Author releases the drafts each Reviewer verified with `make release REVIEWER=<that id>` (ADR-0012, ADR-0021; while site.yaml lists no Reviewer, the Author verifies and releases without `REVIEWER=`): it sets `verified:`, removes `draft: true` and keeps each Publication Day. Ticked self-edit boxes never stand in for `verified:`. When you finish a draft, replace the `__` in its `Minutes spent: __` line with the whole minutes you spent on it, reading and checking included (Phase 0, ADR-0015; `make minutes` totals them). The Minutes spent line only logs your time: it never stands in for `verified:`.

## Run 20261215-171248

### vLLM Ascend on Atlas 950: wider expert parallelism, faster decode

`content/briefs/vllm-ascend-deepseek-v41-flash-atlas-950.md` · brief · 240 words · fact-checker: 26 claims checked, 4 fixed, 1 removed

**Publish within 72 hours of the Lead's date**, with or after its Explainer: expert-parallelism

**Aim** ([query-first](../../../docs/editorial/query-first-guide.md)): does the page answer these?

- Primary query: vllm ascend deepseek v4.1 flash atlas 950 superpod expert parallelism
- Follow-up queries:
  - deepseek v4.1 flash DEP64 vs DEP8 throughput per NPU
  - why wider expert parallelism speeds up MoE decode
  - vllm ascend 950DT HBM bandwidth decode step time
  - MegaMoE W4A4 vs W4A8 speedup ascend
  - how many experts per NPU deepseek v4.1 flash 384 routed experts
- Gap: Search returns only vLLM Ascend tutorials for Atlas A2/A3 and 950DT setups; nothing on the Atlas 950 SuperPoD or DEP64, and nothing explains why spreading 384 experts over 64 NPUs nearly doubles per-device decode throughput.
- Artifact: Table DEP8 vs DEP64: parallel layout, physical experts per NPU, tok/s/NPU at 32 requests per NPU, mean step time (ms), each from the vLLM post, with the architectural cause in one sentence linked to expert-parallelism.

**Drafter asks you to check:**
- [ ] Date: the post is dated 14 December 2026 with no time, so 'What happened' gives the date only, not a UTC time. Check the Lead is under 72 hours old at publish.
- [ ] Byline wording: the page credits 'The Ascend Team on vLLM'. The draft says 'vLLM's Ascend team'.
- [ ] Numbers against #what-dep64-delivers and the Wide EP table: +93.7%; 3,409.63 vs 6,604.65 output tok/s/NPU; mean step 30.13 vs 15.80 ms; MegaMoE 18.16 vs 5.06 ms/step; 49 vs 7 experts per NPU; all at 32 requests per NPU.
- [ ] DEP8 layout: the page gives DP64/EP64/TP1 only for DEP64. It never breaks down DEP8 or states its NPU count, so the table says 'not broken down'. The editor's 'from 8 to 64 NPUs' is only implied (256 requests at 32 per NPU); the draft does not state it.
- [ ] Experts per NPU: seven at DEP64 is 384/64 = 6 plus one redundant expert per NPU (Measurement setup and Where wider EP saves time). The table's 49 for DEP8 also includes the redundant one.
- [ ] Caveat: 'EP8 used CPU offload for Engram'; EP16 to EP64 kept it in HBM. The page never defines Engram, so the draft leaves it undefined.
- [ ] 'about 95% of the step time saved from EP16 to EP64': the page says MegaMoE was 5.39 ms of a 5.66 ms net step-time cut, about 95%.
- [ ] Hardware: 96 GB HBM and 4.0 TB/s peak HBM bandwidth per Ascend 950DT (#ascend-950dt-compute-and-memory). 'a cabinet of 64 NPUs' is from the cabinet section.
- [ ] W4A4 vs W4A8: 1.065x at batch 128 to 1.276x at batch 1,024 is a MegaMoE kernel benchmark at EP64 with matching per-rank batch sizes. It is not an end-to-end decode speedup, and the draft does not claim one.
- [ ] MegaMoE described as 'the fused stage from dispatch to combine': paraphrased from the page's dispatch, GMM1/GMM2 and combine sections and its Figure 7 caption ('Fused MegaMoE routed and shared expert data paths').
- [ ] Inference to check: 'expert parallelism is a memory-bandwidth lever here'. The vLLM post never says decode is memory-bound. Support is DeepSeek's System Design Principles bullet: 'each GPU processing only a small subset of experts (reducing memory access demands), thereby lowering latency'.
- [ ] Anchors came from the page's table of contents, not the rendered ids: #what-dep64-delivers, #where-wider-ep-saves-time, #scaling-decode-with-wider-expert-parallelism, #ascend-950dt-compute-and-memory, #ep64-kernel-measurements-at-equal-input-sizes. Check they resolve.
- [ ] Follow-up query 'vllm ascend 950DT HBM bandwidth decode step time': partly answered. The bandwidth (4.0 TB/s) and step times are given, but the Source does not link the two, so the draft draws no link between them.
- [ ] The closing advice (measure the expert layers' share of each decode step; a wider group may shorten it) is our analysis, not the Source's.
- [ ] Table cells have no per-number links; the linked header cell points to the Wide EP sweep section that holds them.

**Fact-checker could not confirm:**
- [ ] Anchors: the five vLLM anchors and #inside-atlas-950-superpod match the page's table-of-contents hrefs, but the rendered HTML id attributes were not seen. #system-design-principles was worked out from GitHub's heading rules, not opened on the rendered page
- [ ] 'which gives each NPU whole experts' (the EP definition) is general knowledge from the Explainer, not from the vLLM post
- [ ] Opening sentence of Why it matters ('Wider EP cut the decode step because each NPU had fewer experts to run') has no link of its own; the next sentence's link to #where-wider-ep-saves-time supports it
- [ ] Word count about 239 by hand (about 201 without the table); under 250 but not checked by the build
- [ ] Lead freshness: post dated 14 December 2026, published set to 2026-12-15T22:48+05:30. The Author must confirm the Lead is still under 72 hours old at publish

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
Reviewer: __

<details><summary>What the fact-checker changed</summary>

- Fixed: Byline: 'vLLM's Ascend team' changed to the page's credit, 'the Ascend Team on vLLM'
- Fixed: 'Atlas 950 SuperPoD, a cabinet of 64 neural processing units (NPUs)' was wrong: the page says 64 Ascend 950DT NPUs per compute cabinet, not that the SuperPoD is one cabinet, and never spells out NPU. Now reads 'whose compute cabinets each hold 64 Ascend 950DT NPUs', linked to #inside-atlas-950-superpod
- Fixed: 93.7% link moved from #what-dep64-delivers, which does not contain the figure (that section covers DEP32 to DEP64, +10.29%), to #scaling-decode-with-wider-expert-parallelism, where the sentence is
- Fixed: Table, Engram placement for DEP8: 'CPU' changed to 'CPU offload', the page's wording
- Removed: 'the fused stage from dispatch to combine' as a description of MegaMoE: no sentence on the page says this. 'Fused MegaMoE routed and shared expert data paths' is only an image label, and the 'Fusing' section covers GMM1 to GMM2 only

</details>

### GitHub Copilot cloud sandboxes add port forwarding and Tailscale

`content/bulletins/github-copilot-cloud-sandbox-port-forwarding-tailscale.md` · bulletin · 242 words · fact-checker: 24 claims checked, 2 fixed, 0 removed

**Publish within 72 hours of the Lead's date**, by 2026-12-18 21:12 IST (`lead_published` plus 72 hours). A Bulletin is never moved to a Gap Day: past that time it is stale, so delete it (`git rm`) instead of releasing it.

Source: https://blog.github.com/changelog/2026-12-15-new-ways-to-build-and-test-with-copilot-in-the-cloud/ · beat `cloud-and-developer-tools`

**Aim** ([query-first](../../../docs/editorial/query-first-guide.md)): does the page answer these?

- Primary query: github copilot cloud sandbox port forwarding tailscale
- Follow-up queries:
  - COPILOT_TAILSCALE_AUTH_KEY agents secret setup
  - copilot cloud sandbox port forwarding who can open the url
  - copilot cloud sandbox terminal and file browser availability
  - copilot cloud sandbox tailscale grants private network access
  - copilot cloud sandbox port forwarding rollout data residency
- Gap: Search finds only the general cloud-sandbox docs (firewall allowlist, Azure Container Apps); nothing on port forwarding, the Tailscale secret, who can reach a forwarded port, or the rollout scope.
- Artifact: Limits table: feature, availability (GA or phased December rollout), who can access it (owner-only URL, Tailscale grants), setup required (Agents secret name), each linked to the changelog.

**Drafter asks you to check:**
- [ ] Date: the changelog shows 15 December 2026 with no time. The body gives the date only, not a UTC time; lead_published 2026-12-15T21:12:40+05:30 is left as given.
- [ ] GA scope: the changelog says "These capabilities are now generally available" about all four (filesystem access, terminal, port forwarding, Tailscale). Port forwarding alone is "rolling out in December in phases". Check that the table's 'Generally available' for file browser, terminal and Tailscale, and 'Phased rollout in December' for port forwarding, match.
- [ ] Port forwarding access: the URL is private and only the session owner can open it, after signing in with their GitHub account (table: 'Session owner only').
- [ ] Rollout scope: port forwarding reaches all Copilot plans, including enterprises on GitHub Enterprise Cloud with data residency. The changelog gives no dates for the phases.
- [ ] Surfaces: file browser in the Copilot App, VS Code and github.com; terminal from github.com, GitHub Mobile and the Copilot App. Check both table cells.
- [ ] Tailscale setup: the COPILOT_TAILSCALE_AUTH_KEY Agents secret goes on the repository, or is set at org level and applied to selected repositories. Use Tailscale grants to control which resources agent sessions can reach. Check the secret name character by character.
- [ ] Tailscale reach: private package registries and staging environments are the changelog's own examples.
- [ ] Wording check: 'The changelog names no setup for the file browser, terminal or port forwarding' reports what the page leaves out; it does not claim those features need no setup.
- [ ] Our wording: 'Tailscale grants, its access rules' defines the term in our own words, not the changelog's.
- [ ] Inference, marked 'we infer': an org-level secret gives every selected repository's sessions the same network reach. The changelog does not state this.
- [ ] Follow-up queries partly unanswered: the changelog gives no Settings path for Agents secrets, no Tailscale key type (ephemeral, reusable or tagged) and no grant syntax. These were left out, not answered from elsewhere.
- [ ] No Explainer linked: none of the live Copilot pieces teaches private-network access for agents, so explainers: is omitted.
- [ ] Tags: github-copilot, ai-agents, tailscale follow the beat tag. Check they suit the site's tag set.

**Fact-checker could not confirm:**
- [ ] The page check did not run. Bash was denied in don't-ask mode, so scripts/daily/check-page.sh was never executed. The build result, word count and page_bytes are not verified.
- [ ] Word count is a hand count: about 248 with headings, against the 250 cap. Bulletin-length could fail if the counter also counts '##' or table separators. Confirm with check-page.sh.
- [ ] author: tomas-eklund was kept, which conflicts with the brief's 'no author'. The bulletin guide and site.yaml (bylines.bulletins: cloud-and-developer-tools: tomas-eklund) require the beat's house byline, and the build fails a Bulletin with no author (byline-area). The Author should decide.
- [ ] The date is 15 December 2026 with no clock time on the changelog. lead_published 21:12:40+05:30 was kept as given and cannot be checked against the Source.
- [ ] The file browser's VS Code surface was confirmed only as 'Visual Studio Code' in the Source. 'VS Code' is our abbreviation.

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

- Fixed: Table, Port forwarding access: 'Session owner only' became 'Only you can open it'. The changelog says "You're the only one who can open it, after signing in with your GitHub account" and never uses the words 'session owner'.
- Fixed: Description: 'Owner-only port forwarding' became 'Private port forwarding', for the same reason.

</details>

### Python abi3 vs abi3t vs version-specific wheels in 3.15

`content/explainers/languages-runtimes/python-abi3-vs-abi3t-vs-version-specific-wheels.md` · comparison · 2509 words · fact-checker: 62 claims checked, 10 fixed, 0 removed

**Aim** ([query-first](../../../docs/editorial/query-first-guide.md)): does the page answer these?

- Primary query: python abi3 vs abi3t
- Follow-up queries:
  - what is abi3t python 3.15 stable abi free-threaded
  - why the stable abi does not work on free-threaded python
  - abi3.abi3t wheel tag how installers choose
  - pep 803 source changes needed for extensions PyObject layout
  - how many wheels to build for free-threaded python
- Gap: Top results are PEP 803 itself and long Discourse threads; none sets the three build choices side by side with what each promises, which builds it loads on, the source changes it needs and the wheel count per release.
- Artifact: One Mermaid diagram sending one extension through each option to the interpreters it loads on (3.15 GIL, 3.15t, 3.16), plus a trade-off table: ABI promise, builds supported, source changes, wheels per release, wheel tag.

**Drafter asks you to check:**
- [ ] Worked wheel-count example (80 / 60 / 20 wheels for 3.15 and 3.16 on 20 platforms) is our own arithmetic. It borrows MarkupSafe's 20-platform figure from the Lead and assumes every platform has both GIL and free-threaded builds; the draft labels it 'our arithmetic' and states the assumption.
- [ ] Python Insider quotes were captured through a fetch tool capped at 125-character quotes. Check the exact wording of: "instead of a Stable ABI, we now have _two_ Stable ABIs", "its promise now only applies to _non-free-threading_ builds", "we technically broke the promise. Sorry for that!", "even before Python 4.0", "Stable ABI's biggest wart", "for another decade or two", "essentially unchanged since 1990", "needed to change, which means the Stable ABI would break", "will work with 3.13, 3.14, 3.15, and any later version", "can (and usually does) break with every 3.x.0 release".
- [ ] Python Insider paraphrases to check: PyObject is two 8-byte fields on 64-bit (refcount and type); extension types expect their data at a 16-byte offset; module definitions had a fixed PyObject-based layout; '3.16 can expand it with new APIs' (the draft says 3.16 can expand the Stable ABI with new APIs).
- [ ] Blog anchors: only #cpythons-abi was confirmed. Other blog links point at the post URL without a fragment. The Sources line names the post's sections 'PyObject internals', 'The new Stable ABI', 'The future' from its heading list.
- [ ] Version-specific section: the quote 'possibly reducing performance' and the inlining claim come from the 3.15 stable.html #stable-abi-scope-and-performance section; check the context.
- [ ] PEP 803 anchor choices: '3.15 or higher' and the cp315-abi3.abi3t 3.15/3.16 example were linked to #recommendations-for-build-tools; the thread-safety quote to #new-api; EXTENSION_SUFFIXES lists to #the-abi3t-wheel-and-filename-tags. The draft says a GIL 3.15 lists .abi3.so and .abi3t.so among its suffixes, and 3.15t lists only .abi3t.so (it also lists .cpython-315-... and .so).
- [ ] The C before/after code block is our own illustrative sketch (CounterObject/CounterData), not copied from the HOWTO. Confirm '.basicsize = -sizeof(CounterData)' and 'PyObject_GetTypeData(self, cls)' match the HOWTO's guidance, and that 'never Py_TYPE for a subclassable type' is a fair gloss of its warning.
- [ ] Module export hook: the draft says PyModExport_<name> returns a slot array that must include Py_mod_abi, and that PyModule_GetDef() becomes PyModule_GetToken(). This comes from the HOWTO #module-export-hook and #associated-pymoduledef; the slot array is a PySlot array per PEP 820.
- [ ] Alex Gaynor quote: PEP 803 #cryptography introduces him as 'Cryptography maintainer Alex Gaynor', and the blockquote speaks 'from the PyCA maintainers perspective'. The draft quotes only 'as long as we have O(1) builds, that's ok' and paraphrases the O(n) sentence.
- [ ] TL;DR and 'Which to reach for' recommendations are labelled inference. 'Reasonable down to 3.12' for preprocessor conditionals is from the HOWTO #why-not-do-this.
- [ ] Every follow-up query was answerable from first-party Sources, so none was dropped. One gap: the Sources do not say how specific installers (pip, uv) implement abi3.abi3t selection today. The draft states only PEP 803's recommendation to installers and the 'older installers' rationale.

**Fact-checker could not confirm:**
- [ ] Blog post anchors other than #cpythons-abi (links left fragment-less)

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

- Fixed: PyModExport slot array 'must include Py_mod_abi' -> 'includes the new Py_mod_abi slot' (HOWTO only implies it)
- Fixed: 3.15t 'lists only .abi3t.so' -> 'lists .abi3t.so but not .abi3.so' (it also lists .cpython-315-*.so and .so)
- Fixed: Stable ABI disables 'inlined access to Python's data structures' -> C API functions inlined or replaced by macros (stable.html wording)
- Fixed: PyModuleDef_Init 'print an informative message' -> 'emit' (PEP 803 wording)
- Fixed: '3.16 can expand it' -> 'can expand abi3t' (post's referent is abi3t)
- Fixed: Added link for 'since Python 3.2' (stable.html #stable-application-binary-interfaces)
- Fixed: Added link for Py_RELATIVE_OFFSET (HOWTO #custom-type-definitions)
- Fixed: Linked Viktorin's promise/sorry quotes to the post
- Fixed: Anchored the 'will work with 3.13...' quote to #cpythons-abi
- Fixed: Sources: added PEP 803 Abstract and Rationale; HOWTO 'Why not do this' and 'Associated PyModuleDef'

</details>

### GitHub Nx Console breach: how one extension reached 4,300 repos

`content/explainers/infrastructure-cloud/github-nx-console-token-breach.md` · case-study · 2400 words · fact-checker: 64 claims checked, 11 fixed, 0 removed

**Fills Gap Day 2026-12-13** (ADR-0012): `published` is that day; `make release` keeps it.

**Aim** ([query-first](../../../docs/editorial/query-first-guide.md)): does the page answer these?

- Primary query: github nx console breach how it happened
- Follow-up queries:
  - github may 2026 security incident root cause oauth token
  - how github detected the nx console compromise
  - which secrets were exposed github actions workflow logs deleted
  - github internal repositories copied 4300 vs 3800
  - github response to vs code extension compromise sha pinning token revocation
- Gap: Results are news coverage with conflicting repo counts (3,566 vs 3,800 vs 4,300) and the Nx postmortem; none walks GitHub's own failure chain from extension update to token to workflows to detection with UTC times and what each control did.
- Artifact: Failure-chain sequence diagram (extension auto-update, token theft, workflow pushes, log deletion, detection signals, containment) with a table of each control and whether it held, every number linked to GitHub's update post.

**Drafter asks you to check:**
- [ ] Quotes from GitHub's update were taken from a fetch that could return only short fragments, not the full page. Check each quoted string character for character against the post: 'the extension updated automatically to the malicious version.', 'the attacker used the token to push GitHub Actions workflows to internal GitHub repositories.', 'developer tools and editor extensions run with the same access as the developer.', 'Audit-log records of the secrets passed to each workflow run allowed us to identify exactly which secrets were exposed.', 'about 85 minutes after the initial compromise', 'approximately 4,300 GitHub-internal repositories', 'We revoked the stolen token and bot credentials first, then rotated remaining secrets in order of privilege.', 'We are building automatic revocation of tokens…', 'We have pinned third-party Actions to full commit SHAs across about 1,950 internal repositories', and the Slack 'reinstall' quote, which keeps the post's curly quotes.
- [ ] The 'about eight hours' quote in the Containment section is linked to #timeline. The fetch put 'about eight hours' in the Credentials bullet (#how-we-responded); the timeline row may read differently. Confirm the wording and the anchor.
- [ ] The timeline table is our paraphrase of the post's rows, and the gap column is our arithmetic. Check the times: 15:21, 16:45, 16:48–17:47, 17:58/18:03, 19:57–22:55, 19:58, 01:25, 18:57, 20:27, 03:13. 15:21 to 16:45 is 84 minutes; the post says 'about 85'. The draft gives both.
- [ ] Our arithmetic: 3,566 archives in 59 minutes is about 60 a minute; the deploy pause from 18:57 to 03:13 is 8 h 16 min; 15:21 to the 19:58 revocation is 4 h 37 min.
- [ ] The Nx advisory gives the Marketplace upload at 12:30 UTC and the unpublish as registered at 12:48. The Nx postmortem's TL;DR says the release was live '~11 minutes', which conflicts with its own timeline (12:30–12:47). The draft uses the advisory's times and says nothing about the length of the window. 28 installs is the postmortem's Microsoft telemetry figure (#install-numbers).
- [ ] We infer that the update arrived inside the 12:30–12:48 window and that the token was read later, at 15:21, on activation. No Source states this sequence for GitHub's laptop.
- [ ] The Nx postmortem's anchors (#install-numbers, #what-the-malware-does, #what-we-have-changed) were reported by the fetch, not checked in a browser.
- [ ] We infer that the CLI token carried the employee's normal write access. GitHub does not name the token's scopes, so this follow-up angle stays partly unanswered.
- [ ] The 'Held?' column of the controls table is our verdict, labelled as ours. So are 'by our reading' (SHA pinning would not have stopped this chain) and 'we infer' (automatic revocation moves the 19:58 decision to the system).
- [ ] The Sources entry for the earlier GitHub post says only 'May 2026'. GitHub's timeline links the 20 May initial post and the 26 May update to the same URL, so it may be one post that was updated. The exact date and title were not checked.
- [ ] The detection section's 'control plane' framing is ours (byline move). The post states only that it found no evidence of access to customer enterprises, organizations or repositories.
- [ ] Follow-up queries: all five are answered in sections. Partial answers: 'which secrets were exposed' (the post does not list the secrets or their count, and the draft says so) and 'root cause oauth token' (token scopes are not given).

**Fact-checker could not confirm:**
- [ ] Expanding 'CSIRT' as 'GitHub's incident response team' is our gloss. The Source never expands the acronym
- [ ] 'In operator terms, the stolen token hit the control plane' is our framing and is not labelled as ours. The Source says only that it found no evidence of access to customer enterprises, organizations or repositories
- [ ] 'as the bulk download began' (Detection section) is our gloss. The alert fired at 16:45 on bulk archive downloads, but the timeline row puts the bulk download at 16:48 to 17:47
- [ ] No fetch returned the full page verbatim, only quotes of 125 characters or fewer. Every quoted string was confirmed one by one against the post, but the paraphrased prose was checked against condensed answers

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

- Fixed: Audit-log quote: the Source continues with a comma (', despite the deleted logs'), so the period now sits outside the quotation marks
- Fixed: 'about eight hours' quote: the anchor was #timeline and is now #how-we-responded. The exact phrase appears only there; the timeline row says 'about 8 hours'
- Fixed: Root cause: 'wider supply-chain attack on the Nx ecosystem' now reads 'broader supply-chain attack against', the Source's wording
- Fixed: Root cause: 'Pulling a release does not reach copies already installed' was an unlabelled claim with no Source. It is now part of the 'We infer' sentence
- Fixed: Malware: 'read gho_ tokens from ~/.config/gh/hosts.yml' now reads 'harvested GitHub tokens, gho_ among them, from places including hosts.yml'. The Nx postmortem lists ghp_/gho_/ghs_ tokens from several locations and has not established the exact read method
- Fixed: Repeat workflows: 'first with the original token and then with compromised bot-account credentials' now follows the Source: 'using the original token and bot-account credentials obtained from the first workflows'
- Fixed: 3,800 bullet: the May post never 'published' 3,800 as GitHub's count. It said the attacker's claims of ~3,800 were 'directionally consistent with our investigation so far'. The bullet now says this, with that quote
- Fixed: Customer info: 'mostly operational and administrative' now reads 'primarily', the Source's word
- Fixed: Third-party firm link: the bare URL now has the #how-we-responded anchor
- Fixed: Sources: the May post's real title is 'Investigation update: GitHub Enterprise Server signing key rotation', Alexis Wales, 20 May 2026, updated 26 May 2026
- Fixed: May-post links: github.blog (a 301 redirect) now points at the final host, blog.github.com

</details>

### Roofline bound checks: testing a profiler's blame on all-reduce

`content/explainers/ai-ml-systems/profiler-roofline-bounds.md` · concept · 2350 words · fact-checker: 70 claims checked, 14 fixed, 1 removed

**Fills Gap Day 2026-12-14** (ADR-0012): `published` is that day; `make release` keeps it.

**Aim** ([query-first](../../../docs/editorial/query-first-guide.md)): does the page answer these?

- Primary query: profiler blames all-reduce roofline bound check
- Follow-up queries:
  - how to compute an all-reduce lower bound from bytes and bandwidth
  - profiler trace attribution vs cause gpu idle host gaps
  - hip graph capture incomplete cpu contention vllm
  - decode arithmetic intensity memory bound roofline llm
  - tp4 vs tp8 per-gpu throughput moe serving
- Gap: Results are AMD all-reduce kernel benchmarks and generic ROCm profiling advice; none shows how to bound a kernel from bytes and bandwidth and use that bound to reject a trace's attribution.
- Artifact: Latency budget table (all-reduce transfer bound, cross-rank stagger, host gaps, decode and prefill against peak, each in ms or % of peak) plus a Mermaid flow from trace attribution to bound check to control run to real cause.

**Drafter asks you to check:**
- [ ] The editor's angle says fixing the host gaps raised throughput from 42.9 to 53.3 req/s. The Source does not say that. It reports two back-to-back runs of the same serving command, 53.3 and 42.9 requests/s (about 24%), with GPU compute within 0.7%; the slow run had the 130–160 ms gaps. The draft states it the Source's way and never calls 53.3 a post-fix number.
- [ ] Units in the post: 4,096 × 2,880 × 2 bytes = 23.6 MB (decimal); the post writes about 22.5 MB, which is MiB, then uses 39 MB and 150–240 GB/s in decimal. The draft keeps the post's figures and adds our own decimal arithmetic (41.3 MB on the wire, 0.17–0.28 ms, 28–46× below 7.81 ms). Check the wording and the arithmetic.
- [ ] The rendered page drops the math in 'Bound the transfer component' (payload, the 2(p−1)/p factor, 1.75). Those values come from the post's Markdown source on GitHub, which is listed in Sources. Confirm against the live page.
- [ ] 2,880 is not named as the hidden size in the post. The draft says '2,880 values' and does not call it the hidden size.
- [ ] The post never says whether its 150–240 GB/s 'effective bandwidth' is bus bandwidth or algorithm bandwidth in nccl-tests' sense. If it is algorithm bandwidth, applying the 1.75 factor again would be double counting. The draft cites the post's own method and does not reconcile the two.
- [ ] Anchors to confirm: the quote 'The profiler attribution was correct—time elapsed inside the all-reduce range.' and 'The blocking collective exposed the arrival-time skew.' are linked to #bound-the-transfer-component. The Figure 1 caption (seven ranks wait about 6–8 ms, rank 0 passes in 0.17 ms) and the Figure 2 caption (collectives about 14% of decode kernel time in a clean run) are linked to #when-the-profiling-trace-blamed-all-reduce. Exact section placement was not confirmed.
- [ ] The TL;DR says the trace showed 'QuickReduce cost nearly half of the prefill time', but the body says 'collective ranges accounted for roughly half of the profiled step' (a different denominator). The draft uses the body's wording.
- [ ] Our arithmetic in the budget table: host gaps are about 50× the 2.7 ms worst quiet gap (48–59×). Decode ceiling: 3.8 FLOP/byte × 8 TB/s = 30.4 TFLOP/s, and 22.9 TFLOP/s is 75% of it, against the post's 'about 76%' (the post may use measured bytes).
- [ ] The post marks the 7.81 → 0.017 ms stagger as a profiled-window metric, not end-to-end (footnote 2). The draft says so. The post's TL;DR 'up to 63% / 48%' are actually geomeans (1.63× / 1.48×), so the draft uses 'geometric mean', not 'up to'.
- [ ] Roofline's originators (Williams, Waterman, Patterson) are not cited: the Berkeley PDF could not be read in this session. The definition comes from the post's own roofline models section. Add the paper if a quote can be verified.
- [ ] The vLLM CUDA Graphs design doc (eager fallback when no captured graph fits) is the 'latest' developer-preview page and does not mention ROCm. The draft marks the link to the post's eager path as 'we infer'.
- [ ] The MI355X spec roofs (5.0 PFLOP/s, 8 TB/s) are cited from the post. The AMD product page timed out and could not be checked.
- [ ] Follow-up 'hip graph capture incomplete cpu contention vllm': the post never names the competing CPU workload or the capture-size setting behind 'widegraph'. The draft leaves both out.
- [ ] Internal links: /ai-ml-systems/decode-context-parallelism/ (for tensor parallelism), /ai-ml-systems/disaggregated-inference/, /ai-ml-systems/expert-parallelism/; related: [expert-parallelism, disaggregated-inference].

**Fact-checker could not confirm:**
- [ ] Whether the post's 150–240 GB/s is bus or algorithm bandwidth (possible double counting of the 1.75 factor); the post does not say
- [ ] MI355X roofs 5.0 PFLOP/s and 8 TB/s cited from the post only; AMD product page not checked
- [ ] vLLM CUDA Graphs doc never mentions ROCm/HIP; the link stays marked 'we infer'
- [ ] TP8 at concurrency 4 (0.93×, 0.95×) appears only in the Figure 6 caption, not body text
- [ ] DP2×TP4 'higher aggregate throughput per GPU' is asserted by the post with no DP2×TP4 measurement shown
- [ ] 61% expert-GEMM strong-scaling efficiency has no supporting data in the post; footnote 8 doesn't give it
- [ ] Section anchors inferred from the post's table-of-contents hrefs; id attributes not directly visible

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

- Fixed: Quote 'The profiler attribution was correct…' re-anchored to #fix-incomplete-hip-graph-coverage-plus-cpu-contention (was #bound-the-transfer-component)
- Fixed: Quote 'The blocking collective exposed the arrival-time skew.' re-anchored to the Fix section
- Fixed: Figure 1 facts (0.17 ms; seven ranks wait 6–8 ms) re-anchored to #tldr, where Figure 1 sits (table row and body)
- Fixed: Setup table intro now also links #end-to-end-results and #benchmark-disclaimer (EPYC 9575F, ROCm 7.2, AITER 0.1.16, vLLM build, 56 configs are there, not in experimental settings)
- Fixed: 6.11→3.97 s, 1.54× re-anchored to the Fix section (1.54× and 22.5% are not in the ablation table)
- Fixed: 22.9 TFLOP/s linked to #footnotes (footnote 7 only)
- Fixed: TL;DR 'Fixing the host side cut…' changed to 'The post's two-part fix cut…' (AITER kernel path + widegraph)
- Fixed: Our arithmetic: '28 to 46 times either range' corrected to '28 to 46 times our range, and 30 to 49 times the post's' (matches Figure 1 caption's 30–49×)
- Fixed: nccl-tests paraphrase: 2(n−1) transfers per element over n links (was 'over n ranks', 'per-rank bandwidth'); sentence split for length
- Fixed: All-reduce three-step derivation also links the Markdown source, since the live page drops the math
- Fixed: 'That split is why some systems run prefill and decode on separate GPUs' marked 'We infer' (unsourced causal link)
- Fixed: 'Smaller tiles pad more' corrected to 'A smaller K pads more'
- Fixed: Unlinked TP-cost paragraph (61% scaling, router 200→411 µs, ~73 collectives, 4,363/4,466 µs) now links #what-a-higher-tp-degree-costs-smaller-k-and-more-padding
- Fixed: 'KV-cache need' changed to the post's 'KV-cache requirement'
- Removed: Per-rank all-reduce CSV link and claim it is 'enough to recompute the stagger and the imbalance' (URL returns HTTP 404), in body and Sources

</details>

### Cloudflare post-quantum origin TLS: how each hop upgrades

`content/explainers/apis-networking/cloudflare-post-quantum-origin-tls.md` · case-study · 2300 words · fact-checker: 72 claims checked, 19 fixed, 0 removed

**Fills Gap Day 2026-12-14** (ADR-0012): `published` is that day; `make release` keeps it.

**Aim** ([query-first](../../../docs/editorial/query-first-guide.md)): does the page answer these?

- Primary query: cloudflare post-quantum origin connection how it works
- Follow-up queries:
  - cloudflare automatic key exchange origin probe X25519MLKEM768
  - cloudflare ml-dsa authenticated origin pulls private ca
  - cloudflare post-quantum hybrid enforcement 525 error
  - cloudflare tunnel post-quantum origin that cannot upgrade
  - cloudflare post-quantum deadlines 2027
- Gap: Results split the story across Cloudflare docs and older posts and say there is no origin-specific deadline; none traces one request hop by hop showing which leg is key-agreement-PQ, which is authentication-PQ, which stays classical, and the dated 2027 steps.
- Artifact: Hop-by-hop request diagram (visitor to edge, edge to origin direct, edge to cloudflared to origin) annotated with key agreement, signature algorithm and failure mode at each hop, plus a dated table of the January to March 2027 changes.

**Drafter asks you to check:**
- [ ] The editor's angle said probes lead with the 'origin's preferred group'. The Automatic key exchange docs say otherwise: Cloudflare picks one key share per zone, the group with the most traffic over the last 24 hours wins, and it sends that share first. The draft follows the docs' wording.
- [ ] The editor's angle paired 'over 30% of 45 billion daily origin connections'. The post gives two separate numbers: over 30% of traffic to origins uses post-quantum encryption, and Automatic key exchange covers 'more than 45 billion connections' a day. It never relates them, and the draft keeps them apart and says so.
- [ ] The post has no byline at its top. Sharon Goldberg and Alex Krivit appear only in its footer, so Sources lists no authors. Add them if you confirm them.
- [ ] No Source says what Post-quantum hybrid mode does to a TLS 1.2 origin. The draft says so and labels as 'we infer' that a TLS 1.2 handshake is not covered, drawn from the docs' advice to make the origin accept only TLS 1.3.
- [ ] Two features were due after the post and their status was not checked: the key exchange group in Rulesets and Workers (week of 13 December 2026), and the visitor setting that refuses non-post-quantum clients ('before the end of December'). Check the Changelog.
- [ ] The Tunnel run parameters and Tunnel overview URLs are the canonical forms under /cloudflare-one/networks/connectors/cloudflare-tunnel/; the old connect-networks paths served the same content. The anchors #outbound-only-connections and #post-quantum were not confirmed in the HTML.
- [ ] The '20 ms at a 20 ms RTT' figure for the extra HelloRetryRequest round trip is our number and is labelled as ours.
- [ ] The docs page fetch reported only the anchors #post-quantum-key-agreement, #post-quantum-signatures, #hybrid-key-agreement, #three-connections-in-the-life-of-a-request and #key-exchange-compliance-requirements as seen on the pages; the post's own link to #compliance-requirements is not used in the draft. Confirm the five anchors used resolve.
- [ ] Library minimum versions (Go 1.24+, Node.js 24.5.0+, Caddy 2.10.0+, Traefik 3.4.2+, OpenSSL 3.5) come from the PQC support page, dated 2026-06-24.
- [ ] In the 2027 table, the February 2027 default for post-quantum certificates in Tunnel comes from the post's phrase 'by default in February'; the year 2027 is inferred from the sentence before it, which dates the flag January 2027.
- [ ] The '14 times faster' P-384 signing figure is BoringSSL's benchmark against its own generic implementation, and the change is still under upstream review.

**Fact-checker could not confirm:**
- [ ] radar.cloudflare.com/post-quantum returned HTTP 403; content not verified
- [ ] Anchors #post-quantum, #outbound-only-connections, #hybrid-key-agreement, #post-quantum-key-agreement, #post-quantum-signatures, #key-exchange-compliance-requirements: matching headings exist (most also linked from their own pages), raw HTML ids not seen
- [ ] Visitor-side setting refusing non-PQ clients: no entry in main Changelog by 15 Dec 2026; SSL/TLS product changelog not checked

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

- Fixed: Description: 'each origin's key share' -> 'each zone's origin key share' (one preference per zone)
- Fixed: Intro: 'over 30%' -> 'more than 30%' (post wording)
- Fixed: Evidence: 'over 30% ... use X25519MLKEM768' -> 'more than 30% ... use post-quantum encryption'
- Fixed: 'Chrome, Apple, Edge and Windows then set' -> 'have set' (no sequence in Source)
- Fixed: 'The post lays out four routes' -> 'We group the post's options into four routes' (post never says four), linked to #your-to-do-list-and-the-dates
- Fixed: 'TLS 1.3 signs the handshake transcript' -> 'stops an attacker forcing a non-PQ algorithm' (post body wording)
- Fixed: Scan 'does not check certificates' -> 'does not check the origin certificate's validity'
- Fixed: Rollout steps: added 'usually' (docs say intermediate steps vary)
- Fixed: Dashboard path sentence now linked to post
- Fixed: OpenSSL check sentence now linked to post
- Fixed: Support list: named versions qualified as turning the group on by default
- Fixed: ML-DSA origin requirement: OpenSSL 3.5.0 is an example, not a requirement; reworded
- Fixed: 'Signature type: mldsa44' qualified as output with the docs' example certificates
- Fixed: Tunnel fallback 'classical' -> 'non-PQ' (run-parameters wording)
- Fixed: Tunnel default 'February': added 'we infer 2027'; table row marked '(year inferred)'
- Fixed: 'That is why the post asks you to check load balancers' -> 'The post also asks you to check load balancers, WAF appliances and other middleboxes' (no causal link in Source), linked
- Fixed: 'Cloudflare Radar tracks the first two' -> 'the post cites Cloudflare Radar for the first two' (Radar unreachable)
- Fixed: Post-launch features: Rulesets (11 Dec) and Workers (15 Dec 2026) Changelog entries cited; visitor-side PQ-only setting reported as not found
- Fixed: Sources: added authors Sharon Goldberg and Alex Krivit; added the two Changelog entries

</details>

### Not drafted

- none

<details><summary>Leads the editor rejected</summary>

- `prgqnnns`: Bulletin rejected: the network-ai GHSA was published by the maintainer on 2026-07-05 and only indexed today, so the document is months old; the package is also niche.
- `nhmhuleo`: Bulletin rejected: the tedious advisory (CVE-2026-150442) was published in the repo on 2026-11-21, more than 72 hours ago, and only indexed 2026-12-14.
- `rwl4rol5`: Copilot Fusion energy post: a live Brief (github-copilot-fusion-model-routing) already covers Fusion, and this is a product blog, not a Bulletin document. Duplicate of vrykwhf4.
- `vrykwhf4`: Duplicate of rwl4rol5. Fusion is already covered by a live Brief.
- `2mpwthml`: Technical change tied for freshest, but it gives no limits, versions or action. The build-and-test changelog (yekin3t2), equally fresh, has more substance and took the one Bulletin.
- `epz2mfbp`: Tied freshest changelog with minor sharing and tool features. The one Bulletin went to yekin3t2.
- `pctyuivi`: Invitation-only technical preview of a new workspace product. The one Bulletin went to yekin3t2.
- `pjvbpzqa`: Mixes GA status with a holiday discount (a deal, out of scope). The one Bulletin went to yekin3t2.
- `r47fj5iv`: Tied freshest feature changelog. The one Bulletin went to yekin3t2.
- `svpnu7ov`: Tied freshest public-preview changelog. The one Bulletin went to yekin3t2.
- `3t5ggyyd`: Technical change, but older than the chosen 1.5h changelog and minor. No live Explainer teaches it.
- `d4w7otb7`: npm bypass-2FA deprecation is a strong Bulletin, but at 21h it is not the freshest qualifying Lead, and at most one Bulletin is allowed.
- `j764g3cc`: Technical change, but not the freshest. No live Explainer teaches it.
- `okr7p4hx`: GitHub webhooks incident states a cause (degraded reads in one region of a cloud database provider), but no live Explainer teaches cross-region read failover. It is not the freshest Bulletin either.
- `aa5xre2x`: Jira status page gives no cause.
- `yaeubwbw`: PgBouncer 1.26.2 announcement names no vulnerability or mechanism, just a security point release. Not the freshest Bulletin.
- `utvoyitr`: Talk recording page with no release. Leyden AOT is already covered by jvm-warmup-and-aot-compilation and the jdk-28-aot-code-compilation Brief.
- `5qwnqqcq`: Duplicate of kce64bmh (same GitHub incident post), picked as a Case Study.
- `nskaocst`: Netflix post returned HTTP 403, so its mechanism could not be read.
- `ojjpsdan`: Meta privacy-vulnerability pipeline is thin: five stages and one 76% figure, no architecture or numbers.
- `braomef3`: Cov-EPLB has rich mechanism, but ai-ml-systems is the heaviest Vertical and already has a profiler Concept today. Gains are modest and the PRs are unmerged.
- `23iwr47w`: DuckDB AccessMRF: clear pipeline but no query latency or bytes fetched, promotional framing. DuckLake is already covered.
- `4sfa4jg2`: Kueue capacity-aware admission largely overlaps the live kueue-job-admission Concept. Alpha feature with no measurements.
- `hzcrbaqf`: Not fetched. KV cache attention backends overlap several live ai-ml-systems Pieces in the heaviest Vertical.
- `xsdrs445`: Contribution policy and opinion, not a technical change or architecture.
- `crloipex`: PlanetScale Insights Agent is product marketing.
- `b4tger5j`: Postgres major-upgrade options overlap the live dump-restore-vs-logical-vs-trigger-replication Comparison.
- `kmd7xj3h`: Product GA launch with no live Explainer to teach it. Not the freshest Bulletin.
- `a4s6o4fw`: Privacy policy and terms update: policy, out of scope.
- `xzcyz6wr`: Analyst award marketing.
- `lu3gcnku`: Call for papers.
- `z6gqebt7`: Government-forced withdrawal: policy story, out of scope.
- `ysihiw5c`: Patroni point releases with bug fixes only.

</details>

## Run 20261215-175537

### Windows Insider builds drop Legacy BIOS: UEFI only from January 2027

`content/bulletins/windows-insider-builds-drop-legacy-bios.md` · bulletin · 221 words · fact-checker: 16 claims checked, 4 fixed, 1 removed

**Asked for** (`make write`):
- Keyword: `microsoft dropping legacy bios 2027`

**Publish within 72 hours of the Lead's date**, by 2026-12-17 05:30 IST (`lead_published` plus 72 hours). A Bulletin is never moved to a Gap Day: past that time it is stale, so delete it (`git rm`) instead of releasing it.

Source: https://blogs.windows.com/windows-insider/2026/12/14/announcing-new-builds-for-11-december-2026/ · beat `os-browsers-and-runtimes`

**Aim** ([query-first](../../../docs/editorial/query-first-guide.md)): does the page answer these?

- Primary query: windows insider builds legacy bios uefi only january 2027
- Follow-up queries:
  - how to check if my pc uses legacy bios or uefi msinfo32 bios mode
  - hyper-v generation 1 vm windows insider builds stop
  - does legacy bios removal affect current windows 11 versions
  - windows insider legacy bios devices no longer offered new builds
  - keep receiving windows insider builds uefi or generation 2 vm
- Gap: Coverage from the same day mixes up the January 2027 Insider-only step with claims about a named next release (27H2) that the Source never makes. It also does not say clearly who is affected when: released versions are untouched. Searches turn up nothing that links the Gen1 VM check and the msinfo32 BIOS Mode check to this change. No top result has one table covering each machine type: whether it is still offered new builds, how to check it, and what to do.
- Artifact: An 'am I affected' table with one row each for: physical PC with BIOS Mode Legacy, physical PC with BIOS Mode UEFI, Hyper-V Generation 1 VM, Hyper-V Generation 2 VM, and a machine running a released Windows version. Columns: offered new Insider builds from early January 2027 (yes/no), whether new builds start on it, how to check (msinfo32 BIOS Mode, VM generation), and the action (none; move to a UEFI device; use a Generation 2 VM). Every cell is linked to the Windows Insider Blog post of 14 December 2026.

**Drafter asks you to check:**
- [ ] Date: the post says only "Starting in early January 2027". No exact day is given, so none appears in the Piece.
- [ ] Effects: check the exact wording that Legacy BIOS devices "will no longer be offered new builds" and that "new builds will not start up on these devices". Hyper-V Generation 1 VMs are named as included.
- [ ] Check: msinfo32 BIOS Mode "Legacy" means the device is affected. The post does not say what BIOS Mode reads on a UEFI device, so that row says "PC with UEFI firmware" and quotes no msinfo32 value.
- [ ] The Yes/Yes cells for UEFI PCs and Generation 2 VMs come from the post's advice to keep flighting on a UEFI device or a Generation 2 VM. The post never says in so many words that new builds are offered to and start on them. Confirm you accept that reading.
- [ ] Left out, Source silent: how to see a Hyper-V VM's generation (for example in Hyper-V Manager) is not in the post. So 'how to check' for the VM rows is only the generation named in the row.
- [ ] Left out, Source silent: what happens to an Insider build already installed on a Legacy BIOS machine after January. The post says nothing, and the Piece claims nothing.
- [ ] Left out, Source silent: the BIOS notice names no Insider channel (Canary, Dev, Beta and so on). The Piece says only 'Windows Insider Preview builds'.
- [ ] Released versions: the Piece says "Released versions of Windows are not affected" as the post does. Why it matters quotes "applies to future Windows releases only", the Piece's one quote, and says the post names no release. 27H2 does not appear in the post and is not mentioned.
- [ ] Table shape: the table has 4 columns (Machine, Offered builds, Builds start, Action). Kenji Hallberg's style guide allows 3 at most, and the aim asked for a separate how-to-check column. As a compromise, the check is folded into the row labels (BIOS Mode Legacy, UEFI firmware, VM generation). Decide whether to keep 4 columns or merge further.
- [ ] Why it matters has two inferences, each marked 'we infer' or worded as our analysis: that the cost falls on test labs, and that the machines to replace are older compatibility-test PCs and Generation 1 VM templates.
- [ ] Metadata: the post's URL slug reads '11-december-2026', but its title and date say 14 December 2026. source_url and lead_published (2026-12-14T05:30:00+05:30) are kept as given. Confirm the post's own timestamp.
- [ ] Title is 68 characters, a little over the checklist's ~65. Tags after the beat: windows, uefi, hyper-v.

**Fact-checker could not confirm:**
- [ ] lead_published time 05:30+05:30 (00:00 UTC): the post shows 'published December 14, 2026' but the fetch returned converted text with no machine-readable timestamp, so the hour and offset could not be checked. Kept as given. The 14 December date and the H1 'Announcing new builds for 14 December 2026' are confirmed; the URL slug's '11-december' is the post's own.
- [ ] The brief said 'no author', but the bulletin guide and site.yaml bylines.bulletins map os-browsers-and-runtimes to kenji-hallberg, and the build fails without it (byline-area). author: kenji-hallberg is kept as written by make lead. The Author should confirm.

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

- Fixed: Table cut from 4 columns to 3 (Machine | From early January 2027 | Action), as Kenji Hallberg's style guide allows at most 3. This also drops the unsourced Yes/Yes cells for UEFI PCs and Generation 2 VMs.
- Fixed: The UEFI PC and Generation 2 VM rows are merged into one row that says 'Keeps flighting'. That follows the post's own wording: 'To keep flighting after the change, use a device that starts up with UEFI firmware or a Generation 2 VM.' It does not assert that builds are offered and start, which the post never says.
- Fixed: Legacy BIOS and Generation 1 cells now read 'Not offered; new builds will not start', which matches the post's 'will no longer be offered new builds' and 'new builds will not start up on these devices'.
- Fixed: Why it matters: 'The cost lands in test labs, not production fleets' was an inference stated as fact. It now opens with 'We infer'. The two inferences are merged into one sentence, and the release-naming point is joined to the quote sentence, so the section has 3 sentences as the guide asks.
- Removed: Separate Yes/Yes 'Offered builds' and 'Builds start' cells for UEFI PCs and Hyper-V Generation 2 VMs: the post does not state them.

</details>

### Not drafted

- none

<details><summary>Leads the editor rejected</summary>


</details>

## Run 20261215-175438

### Skydive network topology analyzer: how agents build one graph

`content/explainers/apis-networking/skydive-network-topology-analyzer.md` · case-study · 2350 words · fact-checker: 62 claims checked, 14 fixed, 2 removed

**Asked for** (`make write`):
- Keyword: `skydive`

**Aim** ([query-first](../../../docs/editorial/query-first-guide.md)): does the page answer these?

- Primary query: skydive network topology analyzer how it works
- Follow-up queries:
  - skydive agent vs analyzer architecture
  - skydive gremlin topology query
  - skydive flow capture types afpacket ebpf sflow dpdk
  - skydive topology probes netlink ovsdb kubernetes
  - skydive capture interfaces that don't exist yet etcd
  - skydive elasticsearch topology history
- Gap: Top results are forks, mirrors, a 2016 slide deck, the Red Hat OpenStack 14 guide and Ansible module docs. None of them traces how a host's netlink and OVSDB events become nodes and edges in the analyzer's global graph, how a capture stored in etcd and matched by Gremlin starts on an interface that appears later, or why the graph's full history lets you troubleshoot interfaces that no longer exist. None states the project's current status (not archived, v0.28.0 latest, last commit July 2024).
- Artifact: A Mermaid diagram of the path from host to graph: agent probes (netlink, OVSDB, Docker, NetNS, LLDP) and flow capture (AFPacket, PCAP, eBPF, sFlow, DPDK, OVS mirroring) feed the agent's in-memory graph and flow table. Notifications go over WebSocket to the analyzer's global graph, which adds origin and destination to flows. The analyzer writes to the Elasticsearch history store. Captures live in etcd, which agents watch. Gremlin, API and web UI readers sit on top (UI on :8082). Each hop is labelled with what crosses it, linked to the docs' Architecture section.

**Drafter asks you to check:**
- [ ] Status facts came from the GitHub API and need checking by hand: archived false; latest release v0.28.0 published 2021-08-17; newest commit a4452f2 (merge of PR #2448, OCP template apiVersion) dated 2024-07-17. The repo's pushed_at is 2025-09-19, which conflicts with that commit date. Check the commits page on master before relying on 'July 2024'.
- [ ] Agent-to-analyzer WebSocket: the docs say only 'Graphs expose notifications over WebSocket connections.' The /ws/agent/topology path comes from code. agent/agent.go#L176 calls pod.NewPod(..., "/ws/agent/topology", g, ...). analyzer/server.go calls hub.NewHub(..., "/ws/agent/topology", ...) at about line 334; the count may be off by one, so that link has no line anchor. That the analyzer merges agents' graphs into one global graph is marked 'we infer'.
- [ ] Flow transport (WebSocket /ws/agent/flow or UDP via flow.protocol) and the 'batch of one flow for UDP so raw packets fit' comment come from flow/client/flow_client.go, read without line numbers. Verify the comment's wording ('set it to 1 for udp to ensure that the flow can be sent even with rawpackets').
- [ ] Flow enhancer fields: NodeTID, ANodeTID and BNodeTID are taken from the Gremlin docs' Has keys. flow.proto defines NodeTID but not ANodeTID or BNodeTID. Reading ANodeTID/BNodeTID as origin and destination is marked as our inference. Confirm the Gremlin page really lists all three.
- [ ] Ports in the ledger come from the docs' examples: OVSDB 6640 (SKYDIVE_OVSDB_REMOTE_PORT, devstack, deployment page), etcd 12379 (devstack and RBAC curl, deployment page), Elasticsearch 9200 (getting-started config), analyzer 8082 (README). The sFlow 6343 example is linked to cli#flow-capture, but I am not sure which page states it. Confirm the page, or drop that cell.
- [ ] Probe lists: agent probes Docker, Ethtool, LibVirt, LLDP, LXD, NetLINK, NetNS, Neutron, OVSDB, Opencontrail, runC, Socket Information and VPP; analyzer probes Istio, Kubernetes (k8s) and OVN. Check these against #topology-probes-supported. The quote 'from a remote global entity' comes from the docs' 'Probes which extract topological information from a remote global entity are analyzer probes.'
- [ ] Capture types and their descriptions come from cli#flow-capture. The docs' spellings are kept (eBPF, sFlow). Confirm the CLI flag values match, since the CLI may expect lower case.
- [ ] The Gremlin code block uses three expressions copied verbatim from the Gremlin docs: G.V().Has('Name', 'br-int', 'Type', 'ovsbridge').Out(), G.V().Has('Name', 'br-int').Flows() and G.At('-1m').V(). G.V().Has('Type', 'ovsbridge') is our own expression in the documented syntax. The docs site carries a 2017 Red Hat copyright and its licence was not confirmed; the repo is Apache-2.0. Decide whether these short expressions need a licence note.
- [ ] 'At() takes a Unix timestamp, an RFC 1123 date or a Go duration' paraphrases the docs' At section. The At anchor was not confirmed, so the link points to the Gremlin page itself.
- [ ] Release notes: v0.27.0 'Bump to elasticsearch v7' and v0.28.0 'Introduce Web UI v2' are cited to the releases pages.
- [ ] The following are labelled as ours or as inferences: agents need elevated host privileges; the cost differences between capture types; the analyzer writes captures to etcd (hop 5); the container-crash times 10:01/10:02 and the new-hypervisor example. The docs give no retention setting and no benchmark, overhead or scale numbers.
- [ ] The case-study template's 'options weighed' H2 was left out because the Source names no rejected alternatives. The 'problem' section states this.
- [ ] Internal link /apis-networking/cilium/ and related: [cilium] point to the live Cilium Repo Profile (Hubble flow visibility). Check that the comparison sentence is fair.

**Fact-checker could not confirm:**
- [ ] Anchor ids could not be read from raw HTML; fetches returned converted markdown. These come from the pages' own nav links: #architecture, #topology-probes-supported, #flow-probes-supported, #flow-capture, #topology-requests, #history-and-datastore, #openstackdevstack, api#capture, api#topologyflow-request. cli#pcap-files is not in any nav. It is consistent with kramdown auto-ids (a '### PCAP files' heading exists) but unverified.
- [ ] getting-started#openstackdevstack: the agent placed the SKYDIVE_OVSDB_REMOTE_PORT=6640 line in the DevStack parameter list. Confirm it sits under that heading.
- [ ] v0.28.0 year (2021) and v0.27.0 year (2020) come from the GitHub releases API (published_at). The release HTML pages show only day and month.
- [ ] analyzer/server.go hub.NewHub(..., "/ws/agent/topology", ...) is at line 333 by the fetch agent's count; the link is left without a line anchor. agent.go L176 (pod.NewPod) and L195-196 (flow.update/expire) are also agent counts from raw text.
- [ ] The `eBPF` and `sFlow` capture-type spellings follow the docs' list. Whether the CLI accepts or requires lower case was not tested.
- [ ] The README's 'central agent' read as the analyzer is now marked 'we infer'. The Author may want to confirm or reword it.
- [ ] Cilium comparison: the /apis-networking/cilium/ Piece exists and is live. It sources Hubble flow visibility and current releases (1.20.x), so the sentence looks fair.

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

- Fixed: TL;DR: the Source says 'aims to provide', not 'aims to give'. Linked the probes bullet to #architecture. 'Both reach the analyzer over WebSocket' corrected: flows go over WebSocket or UDP (flow_client.go).
- Fixed: TL;DR: 'newest commit' changed to 'newest commit on master'. a4452f2 (2024-07-17) is confirmed newest by the commits page and the API, even though pushed_at is 2025-09-19.
- Fixed: Ledger, OVSDB 6640: the deployment page doesn't mention it. It is in the DevStack parameters (SKYDIVE_OVSDB_REMOTE_PORT=6640), so the link now points to getting-started#openstackdevstack.
- Fixed: Ledger, 6343: it appears only as the `--target 127.0.0.1:6343` of an ovssflow capture on cli#flow-capture. Cell relabelled 'sFlow target on 6343'.
- Fixed: API links now go to the specific anchors api#capture and api#topologyflow-request.
- Fixed: Agent probe spelling: LXD changed to the docs' 'Lxd'.
- Fixed: sFlow capture type: removed the 'sent by a switch or bridge' gloss. The docs say only 'Socket reading sFlow frames'.
- Fixed: flow.update/flow.expire link anchored at agent.go#L195-L196. Added that the docs point to the config file.
- Fixed: Step 3: the README says agents forward 'to a central agent for further analysis' and never names the analyzer. Rewrote it as a short quote plus 'We infer that central agent means the analyzer'. The list of the analyzer's roles is now linked to #architecture and the README.
- Fixed: Step 3: the UDP batch comment is now quoted verbatim ('to ensure that the flow can be sent even with rawpackets') and linked. Removed the 'still fits' gloss and added that the batch is larger for WebSocket.
- Fixed: Step 4: the CLI docs' example is 'all OpenvSwitch whatever the number of Skydive agents you will start', not 'all OVS bridges'. Replaced with a short credited quote. The capture create --gremlin/--type claim is now linked to cli#flow-capture.
- Fixed: Step 5: the v0.27.0 Elasticsearch v7 link now goes to the release tag, dated December 2020 (API published_at 2020-12-10). Added it to Sources.
- Fixed: Step 6: the skydive.network docs repo has no licence (API license:null, LICENSE 404), so the three expressions copied from the Gremlin page were replaced with our own, labelled as ours, in the documented syntax. The `Out()` description is aligned to the docs: OpenvSwitch ports of a bridge. The At() formats claim (timestamp, RFC1123, Go duration) is now linked. `skydive client query` is linked to cli#topology-requests.
- Fixed: Costs: commit a4452f2 changed two OpenShift templates, not one.
- Removed: The 'sent by a switch or bridge' wording on the sFlow capture type (not in Source).
- Removed: Three Gremlin expressions copied verbatim from skydive.network/documentation/api-gremlin. That repo has no licence, so they were replaced with our own expressions.

</details>

### Not drafted

- none

<details><summary>Leads the editor rejected</summary>


</details>

## Run 20261215-180207

### iOS 27.3 features: Siri AI app intents and daily usage limits

`content/bulletins/ios-27-3-siri-ai-app-intents-usage-limits.md` · bulletin · 248 words · fact-checker: 30 claims checked, 8 fixed, 2 removed

**Asked for** (`make write`):
- Keyword: `ios 27.3 features`

**Publish within 72 hours of the Lead's date**, by 2026-12-17 13:30 IST (`lead_published` plus 72 hours). A Bulletin is never moved to a Gap Day: past that time it is stale, so delete it (`git rm`) instead of releasing it.

Source: https://support.apple.com/en-us/149076 · beat `os-browsers-and-runtimes`

**Aim** ([query-first](../../../docs/editorial/query-first-guide.md)): does the page answer these?

- Primary query: ios 27.3 features
- Follow-up queries:
  - ios 27.3 siri ai usage limits icloud+
  - ios 27.3 siri ai supported devices and countries
  - ios 27.3 siri ai new languages
  - ios 27.3 safari vertical tabs adaptive dark mode
  - ios 27.3 developer changes app intents neurlfilter storekit
- Gap: The top results are third-party feature roundups, and their Siri AI usage-limit figures come from betas and disagree (a base of 20 requests in one, multipliers up to 20x in another). None puts each shipped 27.3 feature next to the devices it needs, the regions where it is unavailable (the EU and mainland China) and whether the server-model daily cap applies. None separates what an iPhone owner gets from what a developer must change.
- Artifact: One table, each row an iOS 27.3 change (Siri AI app intents, 1,000-item requests, multi-accessory Home control, new languages, usage limits, Safari Vertical Tabs and Adaptive Dark Mode, Health redesign, iPhone Duo unlock options). Its columns: required devices, regions where it is unavailable, whether the daily usage limit applies, and the action; each cell linked to Apple's iOS 27.3 page, with the usage-limit row linked to support.apple.com/en-us/127901.

**Drafter asks you to check:**
- [ ] Follow-up query 'ios 27.3 developer changes app intents neurlfilter storekit' is left out. The 149076 page has no developer.apple.com link, and neither 149076 nor 127901 mentions PIR shard counts, NEURLFilter Info.plist keys or StoreKit. Add it only if you cite Apple's iOS 27.3 developer release notes yourself (that would be a second document).
- [ ] Date: the page shows 'Published Date: December 14, 2026' with no time or time zone, so the body gives the date only. lead_published (2026-12-14T13:30:00+05:30) was kept as given; please check the time.
- [ ] Devices: Siri AI, the Siri AI actions in Safari and the Health app headings read 'All iPhone 16 models and later, iPhone 15 Pro, iPhone 15 Pro Max'. The body shortens this to 'an iPhone 15 Pro, 15 Pro Max, or iPhone 16 and later'.
- [ ] Regions: 149076 says 'Siri AI is not available in the EU or mainland China' and 'The redesigned Health app is not available in mainland China.' The iCloud+ boost exclusion in 127901 reads 'China, Brazil, the EU, UK, or South Korea' (it says China, not mainland China). The table cell uses 127901's wording.
- [ ] Safari Vertical Tabs, Adaptive Dark Mode and the iPhone Duo items have no device or region qualifier on 149076. The table says 'None named' for Safari and 'iPhone Duo' for Duo. Only the general note 'Some features may not be available in all regions or on all iPhone models' applies.
- [ ] 'Can apply' and 'Not listed' in the Daily limit column are our reading. 127901 lists Siri AI as a limited category and does not list Safari, Health or iPhone Duo. Neither page says which individual Siri AI features use server-side models.
- [ ] Before/after: the iOS 27.2 section footer says 'Usage limits may apply for some Apple Intelligence features' (linked to apple.com/apple-intelligence). The 27.3 footer says 'Daily usage limits apply for some Apple Intelligence and Siri AI features' (linked to support.apple.com/148587). Check the paraphrase.
- [ ] iCloud+ multipliers from the 127901 table: 200 GB up to 2X, 2 TB up to 5X, 6 TB up to 10X, 12 TB up to 20X of the Standard Device Limit; 50 GB and Free get the standard limit. The body gives only 2x at 200 GB and 20x at 12 TB.
- [ ] 127901 lists 'third-party apps using Apple Foundation Models in Private Cloud Compute' among the limited categories. The body says 'Apps using Apple Foundation Models on Apple's servers (Private Cloud Compute) also have daily limits'. 'Apple's servers' is our gloss of Private Cloud Compute.
- [ ] New languages per 149076: Chinese (Traditional), Vietnamese, Turkish and Norwegian.
- [ ] '1,000-item requests' paraphrases 'up to 1,000 emails, messages, photos, and files in one request'. 'Multi-accessory Home control' paraphrases controlling multiple smart home accessories and scenes in one request. 'iPhone Duo unlock options' covers Unlock with Front Camera and Close to Lock (Reachability is also listed, but it is not an unlock option).
- [ ] Why it matters has a 'we infer' sentence about a feature failing later in the day. The claim 'neither page says what an over-limit request returns' is a statement about both pages; please confirm it.
- [ ] The fetch tool converted the pages to markdown, so the quoted wording above may differ slightly from the live pages. Check it there.
- [ ] Description is about 148 characters by hand count; please confirm it is 150 or fewer.

**Fact-checker could not confirm:**
- [ ] lead_published 2026-12-14T13:30:00+05:30: page shows only 'Published Date: December 14, 2026', no time; kept as given
- [ ] author: kenji-hallberg kept despite 'no author' instruction: site.yaml bylines.bulletins maps os-browsers-and-runtimes to kenji-hallberg and byline-area fails without it
- [ ] 'Update to iOS 27.3' action implied by update notes page, not stated as an instruction
- [ ] 'Can apply'/'Not listed' Daily limit cells are our reading of 127901's category list
- [ ] Quotes came through a fetch agent capped at 125 chars per quote; some long 149076 bullets were read in pieces, not whole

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

- Fixed: Why it matters: false 'neither page says what an over-limit request returns' replaced; 127901 says user notified, Siri AI advanced requests paused, reset around midnight local time; now 'we infer' + reset time, notes only app's response unstated
- Fixed: Why it matters/description: unsupported 'server-side models metered daily' removed; description now 'sets daily limits on some AI features' (148 chars)
- Fixed: Custom app intents: 'in Messages, Mail and Safari' -> 'in apps such as Messages, Mail and Safari' (source: 'apps like')
- Fixed: iPhone Duo: 'unlock options' -> 'lock and unlock options' (Close to Lock is a lock setting), body and table
- Fixed: 'daily limits' link moved from 148587 (never says 'daily') to 149076, whose 27.3 footer says 'Daily usage limits apply'
- Fixed: Health row 'Siri AI iPhone' -> 'Same iPhones as Siri AI; not mainland China'
- Fixed: 'Apple's servers (Private Cloud Compute)' -> 127901 wording 'Third-party apps using Apple Foundation Models in Private Cloud Compute'
- Fixed: 27.2 vs 27.3 limits sentence reworded: 'Where iOS 27.2 said usage limits may apply, 27.3 says daily limits apply'
- Removed: Sentence '200 GB iCloud+ plan raises the daily limit up to 2x; 12 TB, up to 20x' (accurate, cut for 250-word cap; table keeps 'Up to 20x with iCloud+')
- Removed: 'custom' dropped from description to fit 150 chars

</details>

### Not drafted

- none

<details><summary>Leads the editor rejected</summary>


</details>

## Run 20261215-181600

### Merkle Tree Certificates: how issuing by logging shrinks TLS

`content/explainers/apis-networking/merkle-tree-certificates.md` · concept · 2300 words · fact-checker: 72 claims checked, 14 fixed, 1 removed

**Asked for** (`make write`):
- Topic: `post-quantum cybersecurity`

**Aim** ([query-first](../../../docs/editorial/query-first-guide.md)): does the page answer these?

- Primary query: merkle tree certificates how they work
- Follow-up queries:
  - merkle tree certificates vs x.509 certificate chain
  - landmark-relative vs standalone merkle tree certificate fallback
  - post-quantum ML-DSA certificate size tls handshake bytes
  - merkle tree certificates cosigner mirror role
  - merkle tree certificates chrome quantum-resistant root store 2027
- Gap: The top results are the IETF PLANTS drafts (several versions with differing terms) and academic papers. None sets out, in one place and in plain terms, what each form of certificate puts on the wire and who signed it. That covers a classical X.509 chain with SCTs, a post-quantum ML-DSA chain, a standalone MTC and a landmark-relative MTC. Nor do they say when a client must fall back from the small form to the large one, or that the server's ML-DSA public key and handshake signature remain.
- Artifact: One table, one row per form: classical ECDSA chain with two SCTs, ML-DSA X.509 chain with two SCTs, standalone MTC, landmark-relative MTC. Columns: signatures carried, who signs each, what the client must already hold (roots, landmarks), bytes of authentication overhead, and when that form is used or falls back. Every byte count carries its unit and links its Source: the draft's 7,260 and 9,927 bytes for ML-DSA-44 and ML-DSA-65, and Cloudflare's under 1 kB inclusion proof and about 40x larger signatures.

**Drafter asks you to check:**
- [ ] Our arithmetic, not stated by any Source: 192 bytes for the classical row (3 × Cloudflare's 64-byte ECDSA-P256 figure; real DER ECDSA signatures run about 70–72 bytes). 5,224 bytes for a standalone MTC (384-byte proof + 2 × 2,420), which assumes the CA cosigner key is also ML-DSA-44. 3,732 bytes for the server's ML-DSA-44 key + CertificateVerify, marked 'we infer'.
- [ ] Chrome QR Root Program policy details came partly from a fetch summary, not verbatim text: 'Mirroring Cosigner Keys MUST be ML-DSA-44' (§3.1 anchor #31-mirroring-cosigner-key-generation-and-use). Verbatim: the Introduction quote and the §2.4 'MUST provide both Standalone and Landmark-relative' quote. Check every anchor ID on googlechrome.github.io/chromerootprogram/cqrp/policy/. The old /cqrp/draft-policy/ URL now redirects there.
- [ ] The 'at least two cosignatures' rule is cited to Cloudflare's post, which quoted Chrome's draft policy. Confirm policy 1.0.0 still says this.
- [ ] Cloudflare Lead has no visible byline (the sidebar shows Mari Galicer). Sources credits 'Cloudflare'. Confirm the author.
- [ ] Lead heading anchors were not checked, so Cloudflare links have no #fragment. Draft-09 anchors (#section-1-2, #section-6.5-5/6/7, #section-6.4.2-3, #section-8.2-1/5/6, #section-8.2.1-8/10, #section-10.4-1/2, #section-10.1.2-2, #section-5.2-6, #section-3-1, #section-3-9.3.1, #section-3-9.4.1, #section-3-4.3.2.2.1, #section-6.2-4/5, #section-2.1-2.2.1, #section-12.2-1, #appendix-C) came from the fetch: spot-check them.
- [ ] The bootstrap-mtc post title renders as 'Keeping the Internet fast and secure- introducing Merkle Tree Certificates'. We normalised it to a colon. Its authors (Valenta, Gonçalves, Westerbaan) come from the author sidebar.
- [ ] RFC 9954 §1.2/§1.3 quote and link were reused from the live hybrid-post-quantum-key-exchange Piece, not re-fetched in this session.
- [ ] '9% faster' at median: Cloudflare does not say which time it measured (handshake vs TTFB). The Piece says so. The caveat that most of the gain came from intermediate elision is a paraphrase.
- [ ] The experiment's start date was not found. The hook says only that Cloudflare wound it down in August 2026 ('began winding down … last month (August 2026)').
- [ ] The Lead links two draft names (draft-ietf-plants-merkle-tree-certs and draft-ietf-transcert-merkle-tree-certs). The Piece cites plants-09 (2 Dec 2026, in WG Last Call).
- [ ] The draft gives no figure for how long browsers take to receive new landmark subtrees. The Piece says so rather than estimating it.

**Fact-checker could not confirm:**
- [ ] Cloudflare Lead (pq-ca-with-mtcs) author: only name in the author block is Mari Galicer, but there is no visible byline and the JSON-LD has no author field; Sources still credits 'Cloudflare'
- [ ] Cloudflare blog heading anchor ids not exposed by the fetch; Cloudflare links remain without #fragment
- [ ] 5,224-byte standalone figure assumes the CA cosigner key is ML-DSA-44; Chrome policy mandates ML-DSA-44 only for mirroring cosigner keys
- [ ] bootstrap-mtc title renders 'secure- introducing'; Piece normalises it to a colon
- [ ] Diagram's 'Update service (browser vendor)' participant is our framing; the draft says only that landmark subtrees are predistributed in the background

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

- Fixed: Hook: 'wound down in August 2026' -> 'began winding down in August 2026' (Cloudflare: 'began winding down the experiment last month (August 2026)')
- Fixed: Hook: unlinked CA-signs-checkpoint clause linked to Cloudflare; 'A cosigner countersigns that checkpoint' -> linked 'Cosigners then vouch for the log' (draft #section-3-1)
- Fixed: Glossary: removed unsupported claim that Cloudflare calls a cosigned checkpoint a 'cosigned tree head' (post never equates them)
- Fixed: Glossary: Cosigner and Inclusion proof definitions aligned to draft #section-2.1 wording ('signs views of an issuance log, to assert correct operation'; 'sequence of hashes that ... proves some entry is contained in some checkpoint or subtree')
- Fixed: MTCProof fields: added missing 'extensions' field (draft #section-6.2-8)
- Fixed: 'signatures ... nothing in a landmark-relative one' -> landmark-relative 'can omit them', linked #section-6.4-1 (draft says MAY include cosignatures)
- Fixed: Landmark allocation: 'at most once per interval' -> 'at most once per time interval' linked #section-6.4.2-2.4.1
- Fixed: Standalone MTC size: '5,224 bytes' -> 'about 5,224 bytes' (our arithmetic omits cosignature framing)
- Fixed: Mirroring cosigner: 'keeps its own copy' linked to C2SP tlog-mirror; 'only appends' -> view consistency linked #section-5.3.2-3; 'at lower cost' (not in #section-10.1.2-2) -> 'comparable, if not cheaper' linked #section-10.2-2
- Fixed: Two-cosignature rule: re-cited from Cloudflare's summary of the draft policy to Chrome policy 1.0.0 #245-criteria-for-chrome-usability, scoped to standalone certificates; Cloudflare 'plans to run a cosigner' -> 'will implement its mirroring cosigner' (post wording)
- Fixed: #section-8.2-6: 'We infer the reason' replaced by the draft's own stated GREASE reason, quoted short and verbatim
- Fixed: 'Renewing early leaves time for the next landmark...' marked 'We infer' (no Source states it)
- Fixed: 'A CT log accepts certificates from anyone and returns a signed promise per entry' (unsupported) -> linked draft facts #section-1-3 and #section-1-1
- Fixed: Sources: RFC 9954 entry given title, authors and date (Hybrid Key Exchange in TLS 1.3, Stebila/Fluhrer/Gueron, July 2026)
- Removed: Parenthetical: Cloudflare's post calls a cosigned checkpoint a 'cosigned tree head' (not supported)

</details>

### Not drafted

- none

<details><summary>Leads the editor rejected</summary>


</details>

## Run 20261215-181653

### Composio OAuth tokens: envelope encryption after the May breach

`content/explainers/infrastructure-cloud/composio-credential-isolation.md` · case-study · 2450 words · fact-checker: 78 claims checked, 15 fixed, 3 removed

**Asked for** (`make write`):
- Topic: `Composio`

**Aim** ([query-first](../../../docs/editorial/query-first-guide.md)): does the page answer these?

- Primary query: composio oauth token security envelope encryption
- Follow-up queries:
  - composio may 2026 breach what happened
  - composio proxy execute how it works
  - composio api keys hashed what if leaked
  - composio customer managed kms credential proxy
  - composio ip allowlist api key 403
  - envelope encryption per-tenant key kms oauth tokens
- Gap: The top results split in two. Third-party write-ups of the May 2026 incident give counts and a timeline but no design, and Composio's own pages list the controls one by one. None shows in one place where the plaintext provider token exists on each path: default Composio Cloud, Proxy Execute, customer-managed KMS, and BYOC. None says which control limits what when a Composio API key leaks, when the token store is copied, or when the execution runtime is compromised, and none states what no control stops: an agent misusing scopes it legitimately holds, or a deleted connection that is not revoked at the provider.
- Artifact: A Mermaid control-plane vs data-plane map of one tool call from app → Composio API → execution runtime (decrypt with per-org key unwrapped by KMS KEK) → provider API. It marks where the token is plaintext, and has a dashed branch for the customer-managed KMS proxy in the customer's cloud. Beside it, a blast-radius table: rows for leaked Composio API key, copied token store, compromised runtime, and agent misusing granted scopes; columns for what the attacker gets and the control that limits it (hash-only keys + IP allowlist with 403, AES-256-GCM envelope encryption + KMS KEK, customer-managed KMS, session scopes/approval). Each cell is linked to the Source. The Source's figures (≈0.3% of active connections, 5,001 GitHub connections, 5,241 API keys) are kept with the post's caveat that these are different categories.

**Drafter asks you to check:**
- [ ] Anchors on the Lead (#envelope-encryption, #hashed-api-keys, #proxy-execute, #customer-managed-kms, #ip-allowlisting, #appsecure-verification) and on the incident page (#v-2026-05-27-17-26-*, #credential-access-and-encryption, #independent-review) came from in-page link targets. Confirm each one resolves.
- [ ] Several claims that link only once per paragraph or section are covered by that link, not repeated, to keep the page under the size cap. These include the blast-radius table, which links only its last row and says its Sources are in the sections above. Check each claim against its paragraph's Source.
- [ ] Our arithmetic: GitHub is 5,001 of 5,042 connections in the bulletin's per-toolkit table (about 99%). The 5,042 is our sum of the table rows as read through a fetch tool. Recount it on the live page (May 27 copy, 'Who is impacted').
- [ ] 5,241 API keys: the Lead says 'potentially exposed'; the May bulletin says an auxiliary cache service the attacker likely had access to 'had 5,241 API keys during the breach window'. The draft uses both, credited separately. Check the wording.
- [ ] Key deletion times are given as the bulletin states them ('11:00 PM PST', 22 and 23 May). In May that is really PDT, and the page's own UTC conversion (6:00 AM UTC) matches PDT. We did not convert. 'The response left customers one day' is our reading of the two times.
- [ ] 'Gmail OAuth tokens of Composio employees': the bulletin says 'certain Composio employees' in the May 25/27 copies and 'a certain Composio employee' in the May 23 copies.
- [ ] 'The attacker's 24 IP addresses' comes from the IOC section count as read through a fetch tool. Recount it.
- [ ] BYOC: the Lead never names BYOC. The BYOC row and paragraph rest on docs.composio.dev/docs/security/token-custody#deployment-options (Enterprise; AWS, Google Cloud or Azure; credentials stored and decrypted in the customer's account). The docs do not say who holds BYOC key material, and the draft says so.
- [ ] The architecture post (Brendan O'Leary, 9 Sep 2026) is the Source for: the runtime retains no credential afterward; one container per execution; the KEK 'rotates on its own schedule'; raw tokens 'would bypass Composio's execution logs and policies'; master-key revocation kills every credential; '?revoke_on_delete=true' defaults to false. Its section anchors other than #question-one-can-your-staff-read-our-tokens were not visible, so those claims link the bare URL.
- [ ] Inferences labelled in the text: Proxy Execute plaintext sits in the same runtime; which service calls KMS; the IP check runs at the edge; a per-organization key limits one unwrapped key to one organization; the customer proxy attaches the token itself; master-key revocation also stops healthy connections.
- [ ] The diagram omits the refresh-token decrypt location (orchestration does 'token refresh'; no Source says where it is decrypted). The text says so.
- [ ] Proxy Execute permission names ('Session tool execution' / 'Proxy execute (Legacy)', Write only) come from the permissions docs. The 403 for toolkits with tool lists or hint filters is ToolRouterV2_ProxyExecutionDisabled per the Proxy Execute docs.
- [ ] Approval settings are described as experimental, per docs/sessions/tool-access. The architecture post says 'Human approval is yours to build'; the draft follows the docs.
- [ ] NIST SP 800-38D URL (csrc.nist.gov/pubs/sp/800/38/d/final) was not fetched. It is cited only to define GCM. Confirm it resolves.
- [ ] The June 4 changelog (docs.composio.dev/reference/changelog#2026-06-04) returned 404, so the draft gives no dates for when token redaction, scoped keys or allowlisting shipped.
- [ ] Every follow-up query is answered from first-party Sources; none was dropped. 'Envelope encryption per-tenant key kms oauth tokens' is answered for Composio's design only, with GCM defined from NIST.
- [ ] related: lists github-nx-console-token-breach and bee-zero-operator-access, both live. The Nx Console piece is also linked inline in the close.

**Fact-checker could not confirm:**
- [ ] DOM ids for the architecture post's #question-one-can-your-staff-read-our-tokens and the Lead's six anchors: the fetch tool strips id= attributes. The heading slugs match, and the Lead's own in-page links use these targets. Check them in a browser.
- [ ] Bulletin anchors (#v-2026-05-27-17-26-*, #credential-access-and-encryption, #independent-review) were confirmed as in-page link targets, not as DOM ids. The bulletin fetch was cut at about 40K of 110K characters, though the whole May 27 block was read word for word.
- [ ] The May 23 and May 25 bulletin wording on Gmail (singular or plural 'employee') was not in the part read. The draft now follows the May 27 copy.
- [ ] The bulletin says '11:00 PM PST' with a UTC conversion (6:00 AM UTC) that only matches PDT. The draft keeps the bulletin's 'PST' as written.
- [ ] 'One container per execution' and the edge handling 'authentication' come from the architecture post's text diagram. They are cited to the bare post or the #question-one anchor.
- [ ] NIST SP 800-38D resolves and calls GCM 'authenticated encryption with associated data'. 'Detects tampering' is our gloss, not NIST's words.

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

- Fixed: Proxy Execute section: replaced the made-up quote "A `readOnlyHint` filter is not a read-only policy for proxy calls" (on none of the four docs pages) with the docs' real reason, quoted: "A proxy request names an endpoint, not a tool". Also dropped the wording that hint filters 'do not reach' proxy calls. The docs say such calls are refused.
- Fixed: IP allowlisting: removed 'Today it is opt-in' (no Source says it). The two-weeks restriction now links the bulletin's 'Things we have done so far' (May 27 copy). 'Customers still need to configure restrictions for their workloads' now links the Lead's #ip-allowlisting.
- Fixed: API-key connections: 'must be rotated at the provider, because Composio cannot revoke them' changed to the bulletin's wording: Composio 'cannot revoke for you', advice to revoke and rotate at the provider. Link moved to #v-2026-05-27-17-26-recommendations.
- Fixed: Key deletion: 'deleted from 11:00 PM PST on 23 May' changed to 'at'. 'Projects without new keys broke' changed to 'production projects that did not rotate to new keys would break', linked to the Recommendations section. 'Left customers one day' is now labelled as our reading.
- Fixed: Gmail: 'Gmail OAuth tokens of Composio employees' changed to 'the Gmail OAuth token of certain Composio employees', as the May 27 copy has it.
- Fixed: Intro: the claim that the app and model never receive the token is now limited to the default Composio Cloud, as the Lead says, and linked to #envelope-encryption.
- Fixed: Description: 'only in a per-call runtime' changed to 'only at execution time'. It was wrong for the customer-managed-key proxy.
- Fixed: TL;DR: 'Proxy Execute reaches any endpoint' changed to 'endpoints that have no predefined tool'. Calls are limited to the connection's domain.
- Fixed: Hashed keys: 'which Composio must decrypt to call providers' changed to the Lead's 'must use to authenticate provider requests', with a link.
- Fixed: 'The project is the isolation boundary' (no Source) replaced with the token-custody statement that a key for one project cannot use another project's connected accounts, with a link.
- Fixed: Edge or control-plane placement of the IP check is now labelled 'we infer', with a link to the architecture post.
- Fixed: Envelope section: removed a near-verbatim, unquoted Lead sentence. The ciphertext and KMS-unwrap reasoning is now labelled 'we infer'.
- Fixed: Proxy Execute section: the near-verbatim, unquoted Lead sentence is now paraphrased. Same for the action-permissions bullet on unfiltered toolkits.
- Fixed: Added the missing links: the FAQ fix (no IP restriction), the 5,241 cache-service claim (#who-is-impacted), the 'four layers' quote (action-permissions page, where the quote actually sits), and the August 2026 whitepaper.
- Fixed: Split one 32-word sentence (sentence-length warning).
- Removed: 'Today it is opt-in.' (IP allowlisting): no Source
- Removed: The made-up quote "A `readOnlyHint` filter is not a read-only policy for proxy calls."
- Removed: 'the project is the isolation boundary' (replaced with sourced wording)

</details>

### Not drafted

- none

<details><summary>Leads the editor rejected</summary>


</details>


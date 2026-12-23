# Daily review queue, 2026-12-23

Drafted by `make daily` (ADR-0009) or `make write` (ADR-0021). Every Piece is `draft: true` and unverified. First tick each draft's self-edit boxes while you read it, before you verify ([the checklist](../../../docs/editorial/self-edit-checklist.md)): they check the writing, not the facts, and the self-edit does not replace verification. Then a Reviewer verifies every claim against its Source and writes their id (site.yaml's `reviewers`) in the draft's `Reviewer: __` line, and the Author releases the drafts each Reviewer verified with `make release REVIEWER=<that id>` (ADR-0012, ADR-0021; while site.yaml lists no Reviewer, the Author verifies and releases without `REVIEWER=`): it sets `verified:`, removes `draft: true` and keeps each Publication Day. Ticked self-edit boxes never stand in for `verified:`. When you finish a draft, replace the `__` in its `Minutes spent: __` line with the whole minutes you spent on it, reading and checking included (Phase 0, ADR-0015; `make minutes` totals them). The Minutes spent line only logs your time: it never stands in for `verified:`.

## Run 20261223-041854

### iOS 27.3.1 fixes exploited MobileBackup flaw CVE-2026-145459

`content/bulletins/ios-27-3-1-mobilebackup-zero-day.md` · bulletin · 249 words · fact-checker: 24 claims checked, 8 fixed, 0 removed

**Asked for** (`make write`):
- Topic: `apple hacked`

**Publish within 72 hours of the Lead's date**, by 2026-12-24 13:30 IST (`lead_published` plus 72 hours). A Bulletin is never moved to a Gap Day: past that time it is stale, so delete it (`git rm`) instead of releasing it.

Source: https://support.apple.com/en-us/150281 · beat `security`

**Aim** ([query-first](../../../docs/editorial/query-first-guide.md)): does the page answer these?

- Primary query: iOS 27.3.1 MobileBackup zero-day CVE-2026-145459
- Follow-up queries:
  - CVE-2026-145459 am I affected
  - iOS 27.3.1 CVE-2026-145459 fixed version
  - does iOS 18.7.13 fix CVE-2026-145459
  - CVE-2026-145443 Private Relay IP leak WebKit iOS 27.3.1
  - CVE-2026-145459 how to check if compromised
- Gap: Coverage (BleepingComputer, The Hacker News, Yahoo, CyberInsider) reports the zero-day but never reconciles the release lines Apple shipped on 21 Dec 2026. The iOS/iPadOS 27.3.1 advisory (150281) is the only one listing CVE-2026-145459. iPadOS 26.7.5 (150282), iOS/iPadOS 18.7.13 (150283) and iPadOS 17.7.12 (150284) list only the boringssl CVE-2026-114015. macOS Golden Gate 27.3.1 (150285) lists WebKit and boringssl but has no MobileBackup entry. So a reader on an older line cannot tell from coverage whether the exploited bug is fixed for them. Apple's exploitation note is scoped to versions before iOS 27.3, and coverage does not say that. Apple gives no compromise check, and the Bulletin must say so rather than answer from other sites.
- Artifact: An affected-to-fixed table by release line (iOS/iPadOS 27.3.1, iPadOS 26.7.5, iOS/iPadOS 18.7.13, iPadOS 17.7.12, macOS Golden Gate 27.3.1). Columns: CVE-2026-145459 (MobileBackup, exploited), CVE-2026-145443 (WebKit Private Relay) and CVE-2026-114015 (boringssl). Each cell says listed or not listed, and links that line's Apple advisory with its 21 Dec 2026 date.

**Drafter asks you to check:**
- [ ] Apple's advisory 150281 gives the date only ('Released December 21, 2026'), with no time or time zone. The body says '21 December 2026' with no zone. Check that lead_published 2026-12-21T13:30:00+05:30 matches when the page went up.
- [ ] Exploitation wording: Apple's note says this issue 'may have been exploited' in an extremely sophisticated attack against specific targeted individuals on versions of iOS before iOS 27.3. Check the paraphrase: the body keeps 'specific targeted individuals' and 'before iOS 27.3' and drops 'extremely sophisticated'.
- [ ] Table, 150281: CVE-2026-145459, CVE-2026-145443 and CVE-2026-114015 are all listed.
- [ ] Table, 150282 (iPadOS 26.7.5), 150283 (iOS/iPadOS 18.7.13) and 150284 (iPadOS 17.7.12): only CVE-2026-114015 (boringssl) is listed.
- [ ] Table, 150285 (macOS Golden Gate 27.3.1): CVE-2026-145443 and CVE-2026-114015 are listed, CVE-2026-145459 is not. Check that the row name 'macOS Golden Gate 27.3.1' matches Apple's spelling.
- [ ] All five advisories show 'Released December 21, 2026'.
- [ ] Devices: 150281 is available for iPhone 11 and later and iPad Pro 12.9-inch (4th gen+), iPad Pro 11-inch (2nd gen+), iPad Air (4th gen+), iPad (9th gen+) and iPad mini (6th gen+). The body names iPhone 11 and later and links Apple's list for the iPads.
- [ ] Why it matters names the iPhone XS as an 18.7.13 device. 150283 lists iPhone XS, XS Max, XR and iPad (7th generation). The fleet-report point is marked 'we infer'.
- [ ] MobileBackup fix description: Apple says it restricted the folders where SQLite databases are processed during backup. The body paraphrases this.
- [ ] Impact wording to check: the WebKit flaw let 'A website may be able to determine a user's IP address with Private Relay turned on' (WebKit Bugzilla 336615). boringssl: an attacker in a privileged network position may be able to intercept network traffic (certificate validation).
- [ ] Follow-up query 'CVE-2026-145459 how to check if compromised': the advisories give no check and no indicators. The body says only that Apple gives no way to check, and answers nothing from other sites.
- [ ] Follow-up query 'does iOS 18.7.13 fix CVE-2026-145459': the answer is that the advisory does not list it, so it does not say whether that line carries the flaw. Not answered beyond that.
- [ ] The title and body avoid 'zero-day', which the Nadia Okafor style guide bans in our own voice. The title uses 'exploited' for the primary query.
- [ ] The only quote is 'may have been exploited', from 150281.
- [ ] No Explainer is linked: none on HastCode teaches this flaw class, so explainers: is left out.
- [ ] Tags: security (beat), ios, ipados, webkit.
- [ ] The two action bullets (update eligible devices to 27.3.1; install the older-line updates for boringssl) are inferred from the advisories' scope. Apple's pages give no explicit instruction.

**Fact-checker could not confirm:**
- [ ] lead_published 2026-12-21T13:30:00+05:30: all five advisories give the date only ('Released December 21, 2026' / 'Published Date: December 21, 2026'), with no time or zone, so the 13:30 IST time is unsourced. Kept as given, as instructed.
- [ ] author: nadia-okafor kept: the brief says 'no author', but site.yaml maps bylines.bulletins.security to nadia-okafor, and the bulletin guide says the build fails byline-area without it. The Author should decide.
- [ ] The body's date '21 December 2026' has no time zone, but the guide and the Nadia Okafor style guide (UTC) ask for one. Apple gives none, so none can be added.
- [ ] Table layout: it shows which CVEs each advisory lists rather than the byline guide's affected/fixed-in shape. All 15 cells are confirmed correct, so it was left unchanged.
- [ ] Word count about 243 is a hand count only. The builder's bulletin-length count was not run.
- [ ] Doc mismatch for the Author: site.yaml has bulletins_enabled: true, but bulletin-writing-guide.md says it is false. draft: true is kept and no verified: was added.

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

- Fixed: Title: 'fixes exploited MobileBackup flaw' changed to 'fixes possibly exploited MobileBackup flaw'. Apple (150281) says only that the issue 'may have been exploited'.
- Fixed: Description: 'fix an exploited MobileBackup flaw ... Update to 27.3.1.' changed to 'fix a MobileBackup flaw Apple says may have been exploited; its same-day older-line updates do not list it.' Apple gives no update instruction.
- Fixed: MobileBackup impact: 'can run arbitrary code' changed to 'may lead to arbitrary code execution', as 150281 words it.
- Fixed: WebKit impact (CVE-2026-145443): 'a WebKit flaw that let a website learn your IP address' changed to 'a WebKit flaw through which a website may learn a user's IP address'. Apple says 'A website may be able to determine a user's IP address with Private Relay turned on'.
- Fixed: Who is affected: 'You need 27.3.1 on an iPhone 11 or later, or an iPad Apple lists for it' changed to '27.3.1 is for iPhone 11 and later and the iPads Apple lists'. The old wording was an instruction Apple does not give.
- Fixed: Action bullets: the line 'Apple gives no instruction; we infer two:' was added before them. Apple's advisories give no update instruction, so the actions are our inference.
- Fixed: Why it matters: 'never mentions the exploited flaw' changed to 'never mentions the MobileBackup flaw', so exploitation is not asserted in our voice.
- Fixed: Word cap: the 18.7.13 sentence became 'The 18.7.13 advisory is silent on whether that line carries CVE-2026-145459.' and the closing line became 'This week, flag every device not on 27.3.1, grouped by release line.' This keeps the body under 250 words (about 243 by hand count) with no facts lost.

</details>

### Not drafted

- none

<details><summary>Leads the editor rejected</summary>


</details>

## Run 20261223-042945

### DeepMind's agent security oversight: check actions, not the model

`content/briefs/deepmind-agent-security-oversight.md` · brief · 246 words · fact-checker: 22 claims checked, 7 fixed, 1 removed

**Publish within 72 hours of the Lead's date**, with or after its Explainer: prompt-injection, netflix-ai-agent-sandbox

**Aim** ([query-first](../../../docs/editorial/query-first-guide.md)): does the page answer these?

- Primary query: google deepmind ai agent security oversight prompt injection
- Follow-up queries:
  - deepmind agent oversight how it works deterministic checks llm judge
  - antigravity auto mode security oversight allow ask deny
  - deepmind agent oversight 4x fewer attacks than ai monitor
  - why llm judge alone cannot stop prompt injection
  - agent action provenance tracking multi-step attack
- Gap: Top results cover DeepMind's June 2026 AI Control Roadmap, third-party reports of Antigravity prompt-injection issues, and generic vendor or preprint guardrail designs. None walks the Dec 21, 2026 pipeline, from proposed action through deterministic checks, the LLM judge and state tracking to a verdict, with its numbers. None explains why the deterministic layer comes first: the judge reads the same untrusted text the attacker controls.
- Artifact: One row per stage, in order (proposed action, deterministic checks including the deps.dev lookup, LLM-as-judge, state and provenance tracking, verdict): what each stage sees, what it can decide, and what injected text can and cannot change there. A last row gives DeepMind's reported results with their Source links: 4x fewer successful attacks than an AI-only monitor, nearly 3x fewer successful injections in Gray Swan evaluations, nearly 99% of live internal actions passed.

**Drafter asks you to check:**
- [ ] Date: post shows 'December 21, 2026' with no time or time zone; Brief gives date only, no UTC time.
- [ ] Allow / Ask / Deny verdict wording appears only in the flowchart image alt text on the DeepMind post, not in its prose.
- [ ] Stage order (deterministic checks, then LLM-as-judge, then 'additional checks', with continuous state tracking) is from the flowchart alt text; the 'additional checks' stage is omitted because the blog does not describe it.
- [ ] Open Source Insights (deps.dev) is called 'as needed' per the blog; placing it in the deterministic-checks row is our placement, the blog does not sequence it.
- [ ] Follow-up query 'how it works deterministic checks llm judge': the blog says AI is invoked for 'targeted tasks' and most decisions are made in code; it does not say the judge gets 'narrow questions' or what the judge sees.
- [ ] Follow-up query 'why llm judge alone cannot stop prompt injection': the blog never says why deterministic checks come first; answered as our analysis plus the quote 'get misled by hidden instructions' (verify exact wording).
- [ ] Antigravity Auto mode docs describe safe, reversible commands running unprompted and high-risk ones pausing for confirmation; the docs do not name DeepMind's oversight agent or Allow/Ask/Deny. The tie to the oversight agent rests on the blog's rollout sentence.
- [ ] 4x: 'attacks went through 4x less often than with a purely AI-based monitor', using an external open-source attack framework.
- [ ] Nearly 3x: Gray Swan AI evaluations on an agent using Gemini 3.8 Flash; the new system paired with existing safeguards vs those safeguards alone. Linked to DeepMind's post, not Gray Swan's page.
- [ ] Nearly 99%: 'of actions across Google's live internal workflows pass without interruption'; no baseline or timeframe given. The blog calls the results 'an early assessment', hence the 'Early results' row label.
- [ ] Table column 3 and the first sentence of the last paragraph are our inference (labelled 'we infer').
- [ ] Netflix line ('draws that line at the operating system') rests on the netflix-ai-agent-sandbox Explainer, not on the DeepMind Source.
- [ ] Technical paper https://deepmind.google/documents/63/SecurityOversightAgent.pdf was not read (PDF could not be read in this session); it may carry stage detail the Brief lacks.
- [ ] Run scripts/daily/check-page.sh on this file: it was not run (Bash denied); the word count of ~246 is a manual count.

**Fact-checker could not confirm:**
- [ ] scripts/daily/check-page.sh was NOT run: Bash permission denied in this session. Word count (~247/250) is manual; build rules brief-length, brief-explainer-link, sentence-length and banned-word not machine-checked.
- [ ] Technical paper https://deepmind.google/documents/63/SecurityOversightAgent.pdf not read; stage detail (including the omitted 'additional checks' stage) is not checked against it.
- [ ] The 'LLM-as-judge' term and the 'Allow, Ask or Deny' verdict appear only in the flowchart image alt text on the DeepMind post, not in its prose; kept as sourced from that page.
- [ ] Inference column of the table and the closing inferences are labelled 'we infer'; the Netflix 'operating system' line rests on the netflix-ai-agent-sandbox Explainer (OS sandbox plus proxy), not on the DeepMind Source.
- [ ] What happened gives a date only, with no UTC time: the post shows 'December 21, 2026' with no time.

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

- Fixed: What happened: 'checks each AI agent action before it runs' -> 'checks AI agent actions before they run' (rollout starts with 'key actions'; 'each' not stated)
- Fixed: Why it matters, sentence 1: 'An LLM judge alone cannot reliably stop prompt injection' was our analysis stated as fact; now 'We infer an LLM judge alone…' (Source only says standalone AI monitors can 'get misled by hidden instructions')
- Fixed: Table, State tracking row: 'to catch multi-step attacks' -> 'to help catch' (Source: 'to help catch multi-step attacks'); stage relabelled 'State tracking (continuous)' because the flowchart alt text says 'supported by continuous state tracking', so it is not a step between the judge and the verdict
- Fixed: Table, Deterministic checks row: the unlinked 'Code rules' is now linked: '[Code makes most decisions](DeepMind post)'
- Fixed: Table, Early results: the Gray Swan figure now says it was the new system 'with existing safeguards' compared with 'those alone' (Source: 'pairing it with existing safeguards… nearly 3x compared to those safeguards alone')
- Fixed: Table, Early results: 'nearly 99% of live internal actions pass' -> 'pass without interruption' (Source wording)
- Fixed: Word count: the fixes took it to about 252; trimmed 'that', 'the design's point,' and 'paired' to bring it to about 247 (manual count, headings and table included)
- Removed: Open Source Insights claim ('[Open Source Insights](https://deps.dev/) blocks known malicious code') in the Deterministic checks row: the DeepMind post says the agent calls it 'as needed' to 'help block' known malicious code and does not place it in any stage, so putting it in the deterministic-checks row was unsupported; it also linked to deps.dev, which does not support the DeepMind claim

</details>

### Go vs Rust: where each pays for memory safety and concurrency

`content/explainers/languages-runtimes/go-vs-rust-runtime-costs.md` · comparison · 2926 words · fact-checker: 68 claims checked, 11 fixed, 1 removed

**Aim** ([query-first](../../../docs/editorial/query-first-guide.md)): does the page answer these?

- Primary query: go vs rust under the hood memory concurrency
- Follow-up queries:
  - go garbage collector vs rust borrow checker latency
  - goroutine vs tokio task memory per task
  - go vs rust compile time and binary size
  - why not write postgres extensions in go
  - go escape analysis moved to heap explained
  - when to choose go or rust for backend services
- Gap: Top results (LogRocket, Better Stack, JetBrains, roadmap.sh, Encore) are qualitative "when to use" lists, plus DEV posts with unreproducible benchmarks. None puts the two runtimes' per-unit costs side by side with sources: 2 KB goroutine stack vs 2 MB thread vs a few hundred bytes per Tokio task, GOGC heap at about 2x live, the cited build-time and per-request numbers. None explains the mechanism behind the embedding limit, where fork() copies only the calling thread.
- Artifact: A Mermaid diagram that sends one request handler through both pipelines: source to rustc borrow check, LLVM and a bare binary; source to Go's cmd/compile, escape analysis and a binary with the runtime bundled; then runtime memory and scheduling for each. Beside it, a trade-off table with the dimensions as rows (compile step, what ships in the binary, memory reclamation, cost per concurrent task, how a data race is caught, embedding in a C host). Every number carries its unit and its Source link, and cited third-party figures (Laravel, Discord, Anthropic) are marked as cited.

**Drafter asks you to check:**
- [ ] Follow-up 'go vs rust compile time and binary size' is only half answered. No first-party Source gives a Rust binary size, so the size number was left out; the Go side uses the Go FAQ (C hello world about 750 kB, Go 'a couple of megabytes').
- [ ] 'About 2x live heap by default' is PlanetScale's figure. The GC guide gives the formula but does not state the default GOGC=100, so the draft attributes 2x to PlanetScale and never claims GOGC=100. A first-party line for the default (e.g. the runtime package docs) would strengthen it.
- [ ] '4 GB live needs about 8 GB' and '10,000 goroutines start at about 20 MB' are labelled our arithmetic. Check that the framing reads right.
- [ ] Laravel build times: the draft uses Laravel's own post (median of 100 cold builds on Laravel Cloud: Go 1 min 4 s, Rust 3 min 1 s; local medians 8.7 s and 19.4 s) and its 'intentionally simple' caveat. 2.8x is our ratio; PlanetScale rounds it to 3x. Laravel's post describes the local machine two different ways (M4 MacBook Pro vs Apple M4 Pro 24 GB).
- [ ] Anthropic: only the body-text figure, 'about 70% less CPU per request', is used. The 'over 80% memory' figure appears only in a figure caption, so it was left out.
- [ ] Discord: the 2020 post (Jesse Howarth, 4 Feb 2020) says the graphs are from Go 1.9.2 and that spikes came 'roughly every 2 minutes'. Its text gives no Rust latency, CPU or memory numbers, so none are quoted.
- [ ] TIN and Lead: their own announcement posts do not say Rust or pgrx. 'Written in Rust' is attributed to the Go vs Rust Lead (#when-to-pick-which). The same applies to Vitess and Neki being Go: vitess.io and the Vitess README do not state the language.
- [ ] Postgres docs say the supervisor 'spawns' a backend per connection and never use the word 'fork'. 'Forks' is attributed to PlanetScale. The step from 'runtime threads missing after fork' to 'GC and scheduling can stall' is labelled we infer.
- [ ] Tokio: the tutorial's '64 bytes' and PlanetScale's 'a few hundred bytes' are reconciled as our inference (task overhead plus the future's state). Check the wording.
- [ ] GC latency: the 'usually under a millisecond' initial pause comes only from PlanetScale. The 25% mark-phase CPU and GC assists come from the GC guide #Latency.
- [ ] Anchors not confirmed in the fetched text, because go.dev rendered without visible ids: go.dev/doc/faq#goroutines, #stack_or_heap, #Why_is_my_trivial_program_such_a_large_binary; gc-guide #GOGC, #Latency, #Eliminating_heap_allocations. Click each one in the Preview.
- [ ] The `-gcflags=-m` and 'moved to heap: s' output come from the Lead. The GC guide shows `-gcflags=-m=3`.
- [ ] related: set to parallel-compiler-frontend, planetscale-neki-differential-testing and structured-concurrency (all live). Only parallel-compiler-frontend is linked in the body. Confirm the other two belong in related.

**Fact-checker could not confirm:**
- [ ] go.dev/doc/faq anchors #goroutines, #stack_or_heap and #Why_is_my_trivial_program_such_a_large_binary: the quoted text is confirmed verbatim, but the fetched markdown shows no ids. Click each one in the Preview
- [ ] go.dev/doc/gc-guide #Where_Go_Values_Live: inferred from the page's id pattern (#GOGC, #Latency and #Eliminating_heap_allocations are linked in-page). Click it in the Preview
- [ ] laravel.com/blog/laravel-rust-benchmark#build-times: the 'Build times' heading exists, but its id was not visible
- [ ] Laravel cloud build times of 1 min 4 s and 3 min 1 s: confirmed only in PlanetScale's text. Laravel says its chart dots are medians, but the values are only in interactive charts. Read them off the chart in a browser
- [ ] pkg.go.dev c-shared: 'builds a C shared library' confirmed verbatim. Not re-checked whether the #hdr-Build_modes anchor resolves
- [ ] proc.go forcegcperiod (2*60*1e9 ns) and stack.go stackMin = 2048 were read from master at fetch time. The links point at master, which can change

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

- Fixed: Opening: 'borrow checker rejects unsafe code' -> 'rejects code that could break memory safety' (borrow checker does not reject `unsafe`)
- Fixed: Opening: 'its Postgres extensions in Rust' -> 'its Postgres search extensions in Rust' (PlanetScale names only TIN and Lead)
- Fixed: Shared baseline: 'most of the speedup over interpreted languages' -> 'a big part of the speedup in Anthropic's rewrite and Laravel's benchmarks' (PlanetScale wording); linked the byte-offset/one-instruction claim to PlanetScale #the-shared-baseline-compiled-and-static
- Fixed: rustc dev guide: 'borrow checking runs on MIR' -> 'borrow checking uses MIR' (guide: 'MIR is used for borrow checking')
- Fixed: Laravel build times: Laravel's text does not state 1 min 4 s / 3 min 1 s or call them medians (values only in interactive charts). Now attributed to PlanetScale's reading of Laravel's 100 cold builds per framework on Laravel Cloud; 2.8x labelled 'by our arithmetic'
- Fixed: GC guide 'escape to the heap' is under 'Where Go Values Live', not 'Eliminating heap allocations': link anchor and Sources entry changed to #Where_Go_Values_Live
- Fixed: GC guide quote: the source capitalises 'User goroutines...'; quote now starts at 'assisting the GC in response to a high allocation rate'
- Fixed: Cost per task: 20 GB is PlanetScale's figure, not ours; sentence now says 'the 20 GB of reserved thread stacks PlanetScale gives below'
- Fixed: E0499 gloss: 'a value borrowed' -> 'a variable borrowed' (error index wording)
- Fixed: When each wins: 'as at Discord' moved so it attaches to the p99-tracks-GC sign (Discord's problem was latency spikes, not heap headroom)
- Fixed: When each wins: linked 'PlanetScale's conditions' to #when-to-pick-which
- Removed: Laravel local build medians '8.7 s and 19.4 s': not found in Laravel's page text (charts only) or PlanetScale

</details>

### Not drafted

- none

<details><summary>Leads the editor rejected</summary>

- `valzu6cb`: mcp-shell-server git -c bypass: a real fix with a mechanism, but the advisory is from Jul 18, 2026 (only the GHSA database entry is new), and no live Explainer teaches why command allowlists fail on their argument surface. It would be a Bulletin; none are allowed today.
- `5mfyag5p`: Snowflake drivers send a workload-identity token before validating the host: a real fix, but first published Sep 10, 2026, so stale for a Brief. It would be a Bulletin; none are allowed today.
- `zgaxsy6y`: OpenClaw message.action spoofed requester: an authorization fix first published Sep 11, 2026, and no live Explainer teaches its lesson. It would be a Bulletin; none are allowed today.
- `3fr7aurm`: OpenClaw OpenShell TOCTOU race: first published Sep 11, 2026, no live Explainer on TOCTOU races, and the advisory doesn't describe the fix. It would be a Bulletin; none are allowed today.
- `owex3iob`: Another OpenClaw advisory in the same Sep 2026 batch. No live Explainer teaches the lesson. It would be a Bulletin; none are allowed today.
- `t56vfq4h`: Another OpenClaw advisory in the same batch. No live Explainer teaches the lesson. It would be a Bulletin; none are allowed today.
- `pmzdffqh`: Another OpenClaw advisory in the same batch. No live Explainer teaches the lesson. It would be a Bulletin; none are allowed today.
- `wtabcoi3`: GitHub status page: it names only "internal errors" and a change it rolled back, with the root-cause analysis still pending. A status page that gives no cause isn't enough for a Brief.
- `ltwborrm`: Git 2.98 highlights is a release list. The incremental connectivity check and the reftable fsync fix are real mechanisms, but no live Explainer teaches either lesson. It would be a Bulletin; none are allowed today.
- `rrh3e2da`: Duplicate of ltwborrm (Git 2.98 highlights).
- `j6hyxzjd`: RFC 10095 (BCP 249, credentials over HTTP-to-HTTPS redirects) is a specification change, and no live Explainer teaches HSTS or credential exposure on redirect. It would be a Bulletin; none are allowed today.
- `diujdja4`: Apple iOS CVE-2026-145459 is already drafted as the Bulletin ios-27-3-1-mobilebackup-zero-day.
- `v4izjwvu`: ServiceNow KEV entry: a CVE record with no mechanism and no live Explainer. It would be a Bulletin; none are allowed today.
- `rwbv52in`: chrome-devtools-axi DNS rebinding: no live Explainer teaches DNS rebinding. It would be a Bulletin; none are allowed today.
- `fzq7zkti`: Docker insecure-registry DNS fallback: no live Explainer teaches the lesson. It would be a Bulletin; none are allowed today.
- `ph7fvbiq`: Cloudflare Autonomous WAF is a product launch with no live Explainer on WAFs. It would be a Bulletin; none are allowed today. As an Explainer it reads as marketing.
- `aqlmrwrx`: Netflix real-time ads entity graph: a promising distributed-systems Case Study, but the Source returned 403 and couldn't be read to judge its mechanism. Reconsider on another day.
- `lncw2aws`: AWS Merck clinical data layer: the fetch returned only site navigation, so the mechanism couldn't be judged.
- `rm5eqnyh`: Inside Java Vector API: the page is a talk abstract with no mechanism or numbers. The content is in a video.
- `2dc7yuhp`: QyrusAI on Bedrock AgentCore: a customer-success story on a vendor blog.
- `3tj26vxx`: Cloudflare's lessons on AI-powered attacks: opinion and threat overview, not one system's mechanism.
- `uyusxerf`: Fastly resiliency by design: opinion and marketing.
- `tnvjthac`: DuckDB Ziran ADI: a customer or product story, thin on mechanism.
- `52cyoyin`: GitHub Qubot analytics agent: an internal agent story. Distributed-systems and AI picks were already strong today.
- `arg2bvft`: Duplicate of 52cyoyin.
- `g3yiqvoh`: APNIC "Three of the best" is a link roundup.
- `i5zp4zdy`: ITU PP-26 outcomes: governance and policy.
- `kiy523ww`: curl 2026 unwrapped: yearly statistics, not an architectural idea.
- `bjhcojid`: Martin Fowler Fragments: link and opinion notes.
- `7e4govjg`: RoCE on a single switch is already covered by the live small-gpu-cluster-inference-network.
- `lrj5wuhe`: AS 0 ASPA objects are already covered by the live aspa-bgp-route-leaks.
- `uqu4hs2t`: vLLM Ascend EPLB is largely covered by expert-parallelism and the vLLM Ascend Brief, and ai-ml-systems is the thickest Vertical.
- `n7m6f4dn`: vLLM-GR at TikTok is already covered by the live vllm-gr-generative-recommendation.
- `f5dlkie2`: Netflix isolating AI agents is already covered by the live netflix-ai-agent-sandbox.
- `yjqgk4m2`: Copilot Fusion is already covered by the Brief github-copilot-fusion-model-routing.
- `zg7olzfc`: Fly.io app-deletion connection exhaustion is already covered by the Brief fly-io-database-connection-exhaustion.

</details>


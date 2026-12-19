# Daily review queue, 2026-12-19

Drafted by `make daily` (ADR-0009) or `make write` (ADR-0021). Every Piece is `draft: true` and unverified. First tick each draft's self-edit boxes while you read it, before you verify ([the checklist](../../../docs/editorial/self-edit-checklist.md)): they check the writing, not the facts, and the self-edit does not replace verification. Then a Reviewer verifies every claim against its Source and writes their id (site.yaml's `reviewers`) in the draft's `Reviewer: __` line, and the Author releases the drafts each Reviewer verified with `make release REVIEWER=<that id>` (ADR-0012, ADR-0021; while site.yaml lists no Reviewer, the Author verifies and releases without `REVIEWER=`): it sets `verified:`, removes `draft: true` and keeps each Publication Day. Ticked self-edit boxes never stand in for `verified:`. When you finish a draft, replace the `__` in its `Minutes spent: __` line with the whole minutes you spent on it, reading and checking included (Phase 0, ADR-0015; `make minutes` totals them). The Minutes spent line only logs your time: it never stands in for `verified:`.

## Run 20261219-153443

### Rattle: how Anthropic's verified language carries proofs to x86

`content/explainers/languages-runtimes/anthropic-rattle.md` · case-study · 2500 words · fact-checker: 72 claims checked, 18 fixed, 2 removed

**Asked for** (`make write`):
- Topic: `anthropic rattle programming language`

**Aim** ([query-first](../../../docs/editorial/query-first-guide.md)): does the page answer these?

- Primary query: anthropic rattle verified programming language how it works
- Follow-up queries:
  - rattle requires ensures contracts antt proof
  - rattle compiler MIR verified backend x86 executable
  - rattle trusted base threat model what is not verified
  - rattle verified zlib vs libdeflate benchmark
  - rattle vs rust compile speed and safety
  - antt proof assistant cubical type theory kernel
- Gap: Searches on the mechanism (trusted base, MIR, verified backend, the zlib benchmark) return nothing about Rattle. The launch coverage repeats 'a Rust-like language that proves AI-written code correct' and never shows the chain from contract to machine code. It leaves out which links are proved, which are trusted and which are only tested against the real x86 and Linux. It also skips the README's limits: one userspace process only, x86-64 Linux without glibc, preliminary numbers, not audited.
- Artifact: One Mermaid diagram of the pipeline from source to running process: Rattle source → frontend (trusted) → MIR with formal semantics (contracts lifted to proof obligations, checked by the AnTT kernel) → verified backends (each proves semantics preserved) → x86-64 Linux executable → x86/Linux model (match tested, not proved). Each box is marked proved, trusted or tested, and side boxes show C calls taken as axioms and the AnTT kernel, serializer and Rust toolchain as trusted. Every label is linked to the README line that states it.

**Drafter asks you to check:**
- [ ] The GitHub pages were read through a fetch tool that would only quote up to 125 characters at a time and paraphrased the rest. Check every quoted phrase against the raw README files word for word, especially: 'has no bounds check, since each caller proves that the index is in bounds.'; 'the frontend's compilation of Rattle source to MIR is trusted'; 'each backend has to prove that it preserves the original program's semantics'; 'whose match with the real ones is tested, not proved.'; 'Calls to C take their declared contract as an axiom, and no theorem covers the resulting executable.'; 'not security audited'.
- [ ] The `at` example is described in prose, not copied: `&self`, `index: usize` returning `&T`, requires `index < length self.now`, ensures `specs.IsAt self.now index result.now`, an `unsafe` pointer-offset body and `#[total]`. Check the exact syntax against the README's Overview.
- [ ] The draft applies the zlib README's definition of `#![total]` (proven to terminate and never panic) to the `#[total]` attribute on `at`. Check that the two attributes mean the same thing.
- [ ] The 1,000-element bounds-check model is our own illustration and is labelled as such. Anthropic publishes no number for the saving from dropping bounds checks.
- [ ] The zlib 1.5x figure is from the top README. The zlib example README gives no numbers in its text, only plots (plots/compression.svg, plots/decompression.svg), which were not read. Check that the plots support 'about 1.5x as fast as libdeflate' for whole-file decompression on the EPYC 9R45 with the 42-file held-out set.
- [ ] Anchors are inferred from GitHub's slug rule and need checking on the rendered pages: #rattle-1, #the-formal-x86-processor-model, #acknowledgments, rattle/README.md#how-it-works, THREAT_MODEL_DETAILS.md#known-bugs-in-the-front-end, THREAT_MODEL.md#what-is-trusted, x86-model/README.md#validation, CLAIM.md#linux-itself, zlib README #what-is-trusted, #performance-preliminary and #a-verified-zlib-in-rattle.
- [ ] 'AnTT kernel, serializer, Rust toolchain' as trusted comes from the AnTT README's Trusted base list (fast kernel; serializer; caches from earlier runs; native extensions; the crates libc, num-bigint and mimalloc; the Rust toolchain). The threat model itself does not mention a serializer.
- [ ] The threat model is dated by its own text (AnTT written December 2026). Its front-end bug claims ('silently miscompiles some programs') and 'no person has read the kernel line by line' may change; check them against the current files.
- [ ] Two scope facts come from two different documents. CLAIM.md (the Linux model) covers threads and child processes. The top README says Rattle 'currently verifies a single userspace Linux process'. The draft attributes 'one process' to the README only.
- [ ] Not covered, because no first-party page answers it: measured compile speed against rustc. The README states only a goal ('10x faster debug builds than Rust', edit-to-binary under 100 ms). The draft presents it as a goal and adds the measured toolchain build time (4 to 6 hours on 12 cores, 32 GiB) from rattle/README.md.
- [ ] Not covered: a benchmark for the 'competitive with LLVM O3' claim, and the names of the industry ray tracers. Neither page publishes them, and the draft says so.
- [ ] The 'related' frontmatter links parallel-compiler-frontend (for rustc's check time) and agentic-development (harness guides and sensors). Check that both links genuinely teach a step.
- [ ] The opening defines Rattle before giving the bounds-check fact, so that the first 60 to 80 words answer the primary query. Check this against the hook line in the self-edit checklist.

**Fact-checker could not confirm:**
- [ ] CLAIM.md Linux model facts (Linux 6.18.63/6.18.66, at least 50,000 calls, skips about half of threaded programs) and #linux-itself anchor: past the fetch tool's verbatim limit, summary only
- [ ] Top-README anchors derived from raw headings, not checked on the rendered GitHub page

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

- Fixed: zlib decompression: plot shows 1,880 vs 1,179 MiB/s (~1.6x); kept README's 1.5x, added our plot reading + link; added lean-zip to benchmark list
- Fixed: #[total] vs #![total]: README doesn't define #[total]; now 'we infer', anchor -> zlib #the-top-level-theorem
- Fixed: Frontend miscompiles: link moved to THREAT_MODEL.md#known-bugs-in-the-front-end; 'verdicts stay valid' -> 'can still be verified'
- Fixed: Frontend 'not correct' -> 'trusted, not proved, to be correct'
- Fixed: 'not security audited' and 'not maintained' links -> #rattle (opening section, not Security considerations); added 'or malicious'
- Fixed: Intel/AMD manuals claim link -> #acknowledgments; 'synthesis of observed experimental data'
- Fixed: AnTT 'built with' -> 'uses' the Rust toolchain, linked #security-considerations
- Fixed: 'Its theorems' -> 'Theorems about the compiler' do not carry over; 'statically links'
- Fixed: Open questions: composing theorems across languages is a question, not a stated absence; Bazel 'monorepo-like'
- Fixed: zlib reference decoder: 'cannot be proven, so it is tested against zlib' per What is Trusted; streaming/preset now linked
- Fixed: Ray tracer: README names Intel Embree 4.4 with results; added with link and Sources entry
- Fixed: 'Anthropic's proof assistant' -> 'the proof assistant in the same repository'
- Fixed: 'single commit on main' -> 'main branch'
- Fixed: 'three verified demos' -> 'three Rattle demos'
- Fixed: 'matters as LLMs write most code' -> 'a critical technology when language models write most code'
- Fixed: 1,000-element model labelled 'our numbers, not Anthropic's' + 'we infer'; /proc sentence 'we infer'
- Fixed: Diagram table header credits 'a Source' (one row from AnTT README)
- Fixed: 'compiler writes many proofs itself' -> 'handles the routine proofs itself'
- Removed: Claim that the repo is a single commit on main
- Removed: Claim that no ray tracers are named

</details>

### Not drafted

- none

<details><summary>Leads the editor rejected</summary>


</details>


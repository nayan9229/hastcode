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

## Run 20261219-155856

### RIPE NCC's RPKI trust anchor outage: the root had no fallback

`content/briefs/ripe-ncc-rpki-trust-anchor-outage.md` · brief · 249 words · fact-checker: 24 claims checked, 7 fixed, 1 removed

**Publish within 72 hours of the Lead's date**, with or after its Explainer: rpki-trust-anchor-tiebreaking

**Aim** ([query-first](../../../docs/editorial/query-first-guide.md)): does the page answer these?

- Primary query: RIPE NCC RPKI trust anchor outage November 2026 Routinator
- Follow-up queries:
  - RIPE NCC trust anchor certificate not yet valid what happened
  - Routinator RFC 10097 trust anchor tiebreaking support
  - RPKI validator fails open Invalid prefixes become NotFound
  - should I reject RPKI NotFound routes
  - RPKI validation state in BGP communities RFC 10102 BCP 250
- Gap: Searches for the event return only the 2020 RIPE invalid-certificate incident and the 2023 AFRINIC 'not yet valid' thread, with nothing on 18 November 2026. Nothing shows the minute-level timeline (publication 14:10:02 UTC, validity 14:25:43 UTC) or why Routinator dropped the whole TA while rpki-client (patched since 9.1, June 2024) did not. No result shows what that did to routes: Invalid turned NotFound and became visible, and Valid prefixes were lost where NotFound is rejected. RFC 10097 pages explain the rule in the abstract, not this failure.
- Artifact: A route-state table by RP behaviour: RFC 10097-compliant RP (rpki-client ≥ 9.1) vs non-compliant RP (Routinator), with columns for the TA certificate kept, VRPs under the RIPE TA, the effect on an Invalid prefix (rejected vs NotFound, accepted, 'thousands' visible at RIS) and the effect on a Valid prefix (Valid vs NotFound, at most 85 invisible where upstreams drop NotFound). A UTC timeline row sits above it (14:10:02 publication, 14:25:43 notBefore, up to 15 min window). Every cell is linked to the Cloudflare/RIPE Labs post or RFC 10097 §2.

**Drafter asks you to check:**
- [ ] Lead freshness: the Cloudflare post's datePublished is 2026-12-18T16:45Z, but it is a repost of a RIPE Labs article (labs.ripe.net/author/next-hopself/observing-bgp-during-the-november-rpki-incident/) whose date we could not read. Check that the original is within the 3-day window.
- [ ] Times: the post says the certificate 'entered the publication process at 14:10:02 UTC' and had a validity 'starting at 14:25:43 UTC on November 18'. The gap is 15 min 41 s, but the draft follows the post's own 'up to 15 minutes'.
- [ ] 'Routinator, the most used validator' paraphrases the post's 'has the biggest market share'. 'had not yet implemented RFC 10097' is the post's wording, qualified 'at the time of the incident'. The post gives no Routinator version.
- [ ] rpki-client: the post says only that it 'had been patched since version 9.1, released in June 2024'. It does not say that rpki-client users kept validation on 18 November. That table row is labelled 'we infer'.
- [ ] RFC 10097 §2 says the RP uses the cached TA when the fetched object fails to validate as a 'current, validly self-signed' certificate. The RFC does not name the not-yet-valid case. The draft reads 'not current' as covering it, and the Author should confirm that reading. The RFC 10097 cell 'Cached one kept' rests on it.
- [ ] The table's 'None valid' and 'All gone' cells (Routinator) rest on two statements in the post: Routinator 'failed to retrieve a valid RIPE TA certificate', and 'everything under that trust anchor disappears from the validation result', which the post states in general terms.
- [ ] 'at most 85 invisible': the post says 'At most, 85 Valid prefixes became invisible when they entered the NotFound state.' The draft's claim that these prefixes sat behind networks rejecting NotFound is labelled 'we infer'.
- [ ] 'thousands of extra Invalid prefixes became visible at RIPE RIS' and 'failed open, as designed' come from the post ('thousands of additional Invalid prefixes suddenly become visible to RIS route collectors'; 'as designed when there is an RPKI outage').
- [ ] The one quote, 'the only object in RPKI for which no such behavior was defined', is from the post. Check that it is exact.
- [ ] The RFC 10102 (BCP 250) link goes to the Cloudflare post, which recommends it ('stop storing RPKI state in routes propagated to eBGP neighbors'). We did not read RFC 10102 itself.
- [ ] Frontmatter: an optional `sources` entry was added for RFC 10097 (rfc-editor.org). The comment line from make lead was rewritten without the TODO(author) marker.

**Fact-checker could not confirm:**
- [ ] RFC 10097 s2 'current, validly self-signed' does not define 'current' nor mention not-yet-valid certs; 'Cached one kept' cell rests on that reading plus the post's general statement (labelled 'we infer')
- [ ] Post does not say what rpki-client 9.1's patch changed; 'RFC 10097 (rpki-client 9.1+)' row label is inference
- [ ] 'Any client trusting every fresh fetch of its root shares this flaw' is HastCode generalisation, not sourced
- [ ] Source is a Cloudflare repost of a RIPE Labs article (dated 17 Dec 2026, Lead fresh) by Cloudflare + RIPE NCC authors; Author to judge first-party status
- [ ] Word count (~244) counted by hand; check-page.sh not run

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

- Fixed: 'RIPE NCC published ... at 14:10:02 UTC' -> 'a renewed RIPE NCC RPKI TA certificate entered publication at 14:10:02 UTC' (body says 'entered the publication process'; 'RIPE NCC published' appears only in page meta description)
- Fixed: Removed 'up to 15 minutes later': contradicted the stated times (gap is 15 min 41 s) and was redundant
- Fixed: Linked unlinked claim 'RPKI validation broke for many networks running it' to the post ('RPKI validation was broken for many networks using the software')
- Fixed: Linked 'closes that gap' to the post, which says RFC 10097 mitigates 'not-yet-valid certificates breaking RPKI validation'
- Fixed: 'Cloudflare and RIPE NCC measured Routinator's row' (unlinked, overstated) -> '[Cloudflare and RIPE NCC authors report] Routinator's row'
- Fixed: 'We infer the 85 lost prefixes sat behind networks that reject it' -> stated and linked: post says they were 'filtered out by an upstream network that rejects routes in the NotFound state'
- Fixed: Credited the one quote ('the authors write'); quote confirmed verbatim
- Removed: 'up to 15 minutes later' (inconsistent with 14:10:02 -> 14:25:43)

</details>

### ChromeOS 16868.42.0 security update fixes CVE-2026-155242

`content/bulletins/chromeos-16868-42-security-fixes.md` · bulletin · 225 words · fact-checker: 14 claims checked, 3 fixed, 1 removed

**Publish within 72 hours of the Lead's date**, by 2026-12-22 02:03 IST (`lead_published` plus 72 hours). A Bulletin is never moved to a Gap Day: past that time it is stale, so delete it (`git rm`) instead of releasing it.

Source: https://chromereleases.googleblog.com/2026/12/stable-channel-update-for-chromeos_0949362430.html · beat `security`

**Aim** ([query-first](../../../docs/editorial/query-first-guide.md)): does the page answer these?

- Primary query: ChromeOS 16868.42.0 security update
- Follow-up queries:
  - CVE-2026-155242 ChromeOS FileAPI use after free fixed version
  - ChromeOS 16868.42.0 Chrome 158.0.8127.138 am I affected
  - ChromeOS December 2026 stable update CVE list
  - how to check ChromeOS platform build version
  - ChromeOS Flex 16868.42.0 update
- Gap: Search finds nothing on 16868.42.0 or CVE-2026-155242. Third-party coverage stops at the 2 December build 16868.37.0 (Chrome 158.0.8127.123), takes its build numbers from one outlet, and warns that the Chrome version alone does not confirm the update. No result pairs each M158 Stable build with its browser version and says which one carries this fix set.
- Artifact: An affected-to-fixed table for the M158 Stable line. Earlier Stable builds each link to their own Chrome Releases post and are marked affected; 16868.42.0 / Chrome 158.0.8127.138 is marked fixed. A severity count follows (1 Critical, the High count, 1 Medium, 1 Low, the drafter counting the full list in the post), and the Critical CVE is named with its component. Every row is linked to the Chrome Releases post.

**Drafter asks you to check:**
- [ ] Severity count: the editor's angle says 1 Critical, but the full list has 2. They are CVE-2026-155242 (use after free in FileAPI, bug 589815779) and CVE-2026-147984 (out of bounds read in CSS, bug 590287812). Recount all 34 entries in the post: 2 Critical, 30 High, 1 Medium (CVE-2026-155256), 1 Low (CVE-2026-155257).
- [ ] The post page would not show its body when fetched. Every fact came from the post's entry in https://chromereleases.googleblog.com/feeds/posts/default/-/ChromeOS?alt=rss. Check them against the post as rendered in a browser.
- [ ] Post time: the feed pubDate is Fri, 18 Dec 2026 20:33:17 +0000, which the draft gives as 20:33 UTC and which matches lead_published 02:03:17+05:30. The page itself shows only the date.
- [ ] The quoted words "most ChromeOS devices" come from the sentence 'The Stable channel is being updated to OS version 16868.42.0 (Browser version 158.0.8127.138) for most ChromeOS devices.'
- [ ] Table rows: check each linked post's version sentence. 16868.29.0 / 158.0.8127.98 is at .../2026/11/stable-channel-update-for-chromeos_01679457768.html (23 Nov). 16868.37.0 / 158.0.8127.123 is at .../2026/12/stable-channel-update-for-chromeos.html (2 Dec). 16868.39.0 / 158.0.8127.135 is at .../2026/12/stable-channel-update-for-chromeos_01698210247.html (9 Dec).
- [ ] 16868.24.0 / 158.0.8127.65 (18 Nov) is left out of the table. Its version sentence was read from the feed, but its URL could only be inferred (likely .../2026/11/stable-channel-update-for-chromeos_01891834105.html). Add the row if you confirm it. Whether it was the first M158 Stable build was not established either.
- [ ] 'Every earlier 16868 Stable build is affected' is our inference ('we infer'): the post names no affected range. Confirm you accept it, and confirm the Affected marks in the table rest on it.
- [ ] Left out, because the Source does not answer it: 'how to check ChromeOS platform build version'. The post gives no steps (no About ChromeOS path). The action says only to check the OS build, not the browser version.
- [ ] Only partly answered: 'ChromeOS Flex 16868.42.0 update'. The post's title and labels name ChromeOS Flex, but the body says only 'most ChromeOS devices' and lists no models or Flex details. The draft says exactly that.
- [ ] The Blink wording from the angle is left out: the post names components (DOM, Layout, Preload and others) but never says 'Blink'. The draft does not use the per-class figure of 21 of 34 entries being use-after-free.
- [ ] The Bulletin links three earlier Chrome Releases posts inline, for the table rows. The guide allows other cited pages inline, but confirm this fits 'one first-party document'.
- [ ] The optional explainers/hero comment lines were removed from the frontmatter. No live Explainer teaches use-after-free in browsers, so no Explainer is linked.

**Fact-checker could not confirm:**
- [ ] The rendered post never showed its body, so I checked every fact against the post's entry in the ChromeOS RSS feed (a fetch agent read it). The title, labels and date match the rendered page. Confirmed there: OS 16868.42.0 with Browser 158.0.8127.138; pubDate 'Fri, 18 Dec 2026 20:33:17 +0000', which is 20:33 UTC; CVE-2026-155242, a Critical use after free in FileAPI; CVE-2026-147984, a Critical out-of-bounds read in CSS; 34 fixes in total, 2 Critical, 30 High, 1 Medium and 1 Low; the quote "most ChromeOS devices", verbatim; and Flex appearing only in the title and labels. The Author should still recheck these against the rendered post in a browser.
- [ ] I accept the 'we infer' line that every earlier 16868 Stable build is affected: the post names no affected range and gives no steps for updating or checking the version.
- [ ] Conflict in the brief: it says 'no author', but the writing guide, the template and site.yaml bylines.bulletins.security all require author: nadia-okafor for the security beat, and the build fails without it (byline-area). I kept the line; the Author should decide.
- [ ] Word count was estimated by hand at about 215 of 250, not run through the build. Unchanged: published, lead_published, source_url, draft: true and the tags. No verified: field and no Explainer link.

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

- Fixed: Who is affected: changed 'the post lists these fixes as new' to 'the post lists these fixes for 16868.42.0'. The post never calls them new. The sentence still says 'We infer'.
- Fixed: Action bullet: 'Check the OS build, not the browser: all four builds report Chrome 158.' became 'Check the OS build, not the Chrome major version.' The 'all four builds' claim relied on the table I removed.
- Fixed: Why it matters: 'shows all four builds as current' became 'The fix ships inside Chrome 158, not a new major version, so we infer a fleet report ... can show an unpatched device as current.' This no longer relies on version numbers from other posts, and the inference is now labelled.
- Removed: The 4-row build table (16868.29.0/158.0.8127.98, 16868.37.0/158.0.8127.123, 16868.39.0/158.0.8127.135, 16868.42.0/158.0.8127.138) and its Affected/Fixed marks. The three earlier rows took their versions from three other Chrome Releases posts, which breaks the rule that a Bulletin's versions come from its one document. Two of those rows also couldn't be confirmed: the 16868.29.0 version sentence came only from a model summary of the feed, not verbatim text, and the feed link for the 16868.37.0 post was not visible. Only 16868.39.0 was confirmed word for word. The 16868.42.0 row repeated What changed. I did not add the 16868.24.0 row the drafter mentioned, for the same reason.

</details>

### Not drafted

- none

<details><summary>Leads the editor rejected</summary>

- `ysn7elj6`: Strong Brief: Go's TLS defaults move off X25519/P-256 toward P-384 and PQ, which hybrid-post-quantum-key-exchange teaches. But the Lead's 72-hour window closes 2026-12-20T00:00Z, before the Author's next release, so it would expire as a draft.
- `zg7olzfc`: The Fly.io post is dated 'December 7', not the Lead's 17 December, so the event is well outside the 72-hour window. The lesson (pools exhausted by unbounded job fan-out) also repeats the live Brief fly-io-database-connection-exhaustion.
- `bzfpcwau`: GitHub status (18 Dec): push/LFS errors after a network change to curb abusive traffic, rolled back. Cause too thin, and no live Explainer teaches change rollback.
- `cmmqf2nl`: GitHub status (17 Dec): 'transient database infrastructure failure', 8 minutes. No mechanism, no Explainer lesson.
- `ltth7jmw`: GitHub status (16 Dec): Docker Hub authentication failure on hosted runners. The cause is a third party's and unexplained, and no Explainer teaches it.
- `onnrpmky`: Bulletin rejected: the maintainer published the TerriaJS GHSA on 2026-11-11 and GitHub only indexed it on 18 Dec, so the document is over a month old.
- `l32a5p2c`: Bulletin rejected: the maintainer published the zserio-runtime GHSA on 2026-07-08 (NVD 2 Dec), so the document is months old. Also niche.
- `kf5zfi6a`: A Bulletin candidate (Copilot model deprecation, first-party changelog), but older than the ChromeOS Lead picked, and one Bulletin a day.
- `ued56ezp`: A Bulletin candidate (GitHub Apps OIDC workload federation, public preview), but older than the ChromeOS Lead, and no live Explainer teaches workload identity federation for a Brief.
- `rqza5qzi`: Kubernetes v1.38 workload-aware scheduling: a release-stage update ('less about new concepts'), feature gates off by default. kueue-job-admission is adjacent but does not teach the change; a Bulletin, but not the freshest.
- `o5uesblx`: PlanetScale Neki external shards is a product launch announcement. As a Brief it is rejected as an announcement, and it has no Bulletin beat.
- `3dkl2gou`: Netflix semantic-ID generative recommendation is an engineering post, not an event or product change. A good future Case Study, but Explainers are capped at 0 today.
- `mni7b6jg`: Google's post on the EU search data-sharing mandate is government policy: out of scope for a Brief and a Bulletin.
- `p4m56obo`: Node.js V8 JSON parser use-after-free advisory: no live Explainer teaches it, and it is older than the Bulletin picked.
- `2s6iolea`: vLLM zero-mismatch RL: a technique post with no live Explainer on trainer/inference numerical mismatch; vllm-sleep-mode-colocated-rl is only adjacent.
- `7e4govjg`: APNIC small-GPU-cluster RDMA: an opinion/explainer post, not an event. The idea is already covered by the live small-gpu-cluster-inference-network.

</details>

## Run 20261219-161441

### Post-quantum migration priority: rank each use by its attack

`content/explainers/infrastructure-cloud/post-quantum-migration-levels.md` · concept · 2250 words · fact-checker: 78 claims checked, 19 fixed, 2 removed

**Asked for** (`make write`):
- Topic: `post-quantum migration`

**Aim** ([query-first](../../../docs/editorial/query-first-guide.md)): does the page answer these?

- Primary query: post-quantum cryptography migration prioritization
- Follow-up queries:
  - harvest now decrypt later which systems to migrate first
  - post-quantum migration levels PQ-ready vs PQ-enabled
  - post-quantum signatures migration priority hard to patch keys
  - cryptographic inventory automated discovery for post-quantum migration
  - ML-KEM-768 vs ML-KEM-512 and ML-DSA-65 vs ML-DSA-44 which to use
  - hybrid vs replacement post-quantum migration
- Gap: Top results are vendor checklists (HashiCorp, Entrust, OWASP) and maturity models that score a product or an organization as a whole (PKI Consortium PQCMM, consultancy ladders). They disagree on how urgent signatures are. None maps each kind of cryptographic use to the quantum attack it faces, how patchable it is, the priority that follows and the parameter set to move to. None measures readiness per use case by time to react rather than by a single score.
- Artifact: One table, one row per cryptographic use (public-key encryption and key exchange; signatures with keys baked into hardware; signatures that ship in software; symmetric crypto with weak parameters). Columns: the attack it faces (offline store-now-decrypt-later, online forgery once a quantum computer exists, Grover), Meta's priority tier (High; Medium-high; Medium-low; Low), the target algorithm and parameter set (ML-KEM-768, or 512 when 768 costs too much; ML-DSA-65, or 44; larger symmetric parameters) and the integration path (hybrid first). Every cell is linked to the section of Meta's post that states it.

**Drafter asks you to check:**
- [ ] Meta's post was read through a fetch tool that gave only paraphrase and quotes of 125 characters or less, not the full text. Check every paraphrase of Meta's framework (tiers, levels, guardrails, dependencies, algorithm guidance) against the live page.
- [ ] Anchors: I assumed #prioritization, #inventory, #dependencies, #components and #guardrails exist because Meta's own table of contents links to them; I did not see the ids. Check that each one resolves. #components is taken to be section D, 'Design PQC-Secure Components'. Meta's link for section F uses '#PQC components', which contains a space and probably does not resolve, so the hybrid and integration cells use a text fragment instead.
- [ ] Text-fragment links (#:~:text=...) are a first for this repo. They point at the level definitions, the 'shorter the time to react' line, the 'each one of its applications and use cases' line, the hybrid line, SIKE and 'at least as secure'. The fragment words came from the fetch tool's converted text. Check each one highlights in a browser, since curly quotes or dashes may break a match. If any fails, fall back to the bare URL.
- [ ] Exact quotes to check against the page: 'within 10–15 years', 'target timeframes (including 2030)', 'Susceptible to attacks that can be initiated now', 'Susceptible to attacks that can only be initiated', 'Medium-high risks are hard to patch', 'inherently challenging', 'The shorter the time to react to a relevant quantum event the better.', 'the platinum standard', 'takes years of phased work across protocols, products, and infrastructure'.
- [ ] TLS worked example: the sum 1,184 + 300 + 200 = 1,684 bytes against the 1,440-byte MSS, and 1,300 with Kyber512, is ours. Meta gives the parts: a PSK of 200–300 bytes, 'up to 200 bytes' of other fields, and the MSS. It leaves out the X25519 share and header overhead. Check the framing 'Our sum from Meta's figures' is fair.
- [ ] The 40% CPU figure: the TLS post says 'a roughly 40 percent increase in CPU cycles' for X25519_kyber768 at first rollout, and does not say what the base is. The draft does not say either. It repeats Meta's reading that Kyber768 alone is faster than X25519.
- [ ] The hook says Meta wrote the rule 'two years after acting on it' (April 2026 against May 2024). The TLS rollout predates May 2024, so check the wording is acceptable.
- [ ] Parameter sizes and claimed NIST levels come from the Open Quantum Safe liboqs pages (#parameter-set-summary), not FIPS 203/204 directly, because the NIST PDFs could not be read. liboqs gives ML-DSA-44 as level 2, and Meta's post gives no level for ML-DSA. Check against FIPS 203 Table 3 and FIPS 204 Table 2 if you prefer NIST as the Source.
- [ ] The NIST Kyber-512 FAQ PDF could not be read. The draft only repeats Meta's TLS post: Kyber512 is 'still being considered secure by NIST'.
- [ ] Inferences marked 'we infer': the low tier's fix is adequate, larger parameters, with no primitive to combine (Meta names no target for symmetric crypto). Hardware keys must ship post-quantum before the attack exists. Outside dependencies cap a use at PQ-Ready or PQ-Hardened. Tier and level read together as a grid. The guardrails' cost is reviewer attention. The diagram's arrows between levels are labelled as our reading; Meta defines only the levels.
- [ ] Crypto Visibility post: the page carries '(updated: 12/12/2025)'. The facts used here are FBCrypto used by 'the majority of our core infrastructure services', no sampling, Scribe to Scuba and Hive, finding call sites of weakened algorithms, and negligible compute impact. Check them against the current page.
- [ ] Dependencies bullet: 'Post-quantum X.509 certificates and PKI are not finished' and 'most Meta products rely on TLS' paraphrase Meta's section C. FIPS 205 is named but not linked: only FIPS 203/204 pages were fetched.
- [ ] Gap noted for the Reviewer: no first-party Source here compares Meta's per-use levels with other maturity models (PKI Consortium PQCMM and others), so the 'what it is not' section contrasts the levels only with a whole-organization score, without naming any model.
- [ ] Related: hybrid-post-quantum-key-exchange (linked inline) and cloudflare-post-quantum-origin-tls are both live. Check that related accepts slugs from another vertical.

**Fact-checker could not confirm:**
- [ ] Fragment ids #prioritization, #inventory, #dependencies, #components and #guardrails: Meta's own table of contents links all five (and #components is section D by order, though its TOC label reads 'Implement PQC Components'), but WebFetch returns converted Markdown, so the heading id attributes were not seen. Check in a browser.
- [ ] Text-fragment links (#:~:text=...): every start string appears in the converted page text, but the exact code points (curly quotes, non-breaking hyphens) could not be checked. Check that each one highlights in a browser.
- [ ] Meta's post was readable only as quotes of 125 characters or less plus paraphrase. The 9 exact quotes were each confirmed verbatim within that limit.
- [ ] ML-KEM/ML-DSA sizes and NIST levels are confirmed against the OQS liboqs tables, not against FIPS 203 Table 3 or FIPS 204 Table 2 directly.
- [ ] The 'related' slugs are in apis-networking while this Piece is in infrastructure-cloud. Both files exist and are verified, and check-page reported no error, so related appears to accept slugs from another vertical.
- [ ] Page bytes are 51,490, only 10 under the 51,500 limit. Any added text needs an offsetting cut.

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

- Fixed: Shor's algorithm: Meta says only that quantum computers will 'eventually break' public-key crypto; changed 'recover the private key' to 'the quantum attack on conventional public-key cryptography'
- Fixed: Grover: changed 'speeds up brute-force search against symmetric keys' (unsourced) to 'the quantum attack left for symmetric crypto'; TL;DR 'slow search' changed to 'inefficient search' to match Meta's word
- Fixed: SNDL sentence was unlinked; linked it to Meta's post
- Fixed: 'an expert estimate' changed to 'experts who estimate' (Meta: 'experts estimate')
- Fixed: 'Four kinds of use get four tiers': Meta has three tiers (High, Medium, Low), and Medium splits into Medium-high and Medium-low; changed to 'three tiers, the middle one split in two'
- Fixed: Gheorghiu and Mosca: 'casts doubt on its feasibility' changed to 'raises doubts that the attack will ever be feasible' (Meta's wording)
- Fixed: Hardware vendors: Meta says it works 'closely with its hardware vendors on community-vetted, standardized PQC strategies', not on HSM/CPU support; corrected
- Fixed: Crypto Visibility: key name, method and algorithm are examples ('we log more fields'), and 'in memory' is not stated; changed to a count per unique event, keyed by fields such as those three
- Fixed: 'negligible compute cost' changed to 'negligible impact on compute performance'; the post gives no cost claim
- Fixed: 'a flush thread runs on every host' changed to 'a background flush thread runs on each client host'; linked the short-term/long-term store claim
- Fixed: PQ-Hardened: Meta says protections are 'implementing', not 'deployed'; corrected in prose and in the Mermaid node label
- Fixed: PQ-Hardened text fragment shortened to 'Organizations succeed by implementing all' so a possible non-ASCII hyphen in 'post-quantum' cannot break the match
- Fixed: ML-KEM-512: 'an exception teams must be granted' changed to 'can be granted' (Meta: 'exceptions can be granted')
- Fixed: Hybrid: 'less bandwidth and less code' changed to 'reduces bandwidth and complexity' (Meta's words); 'last step of its plan' changed to 'last step in its list'
- Fixed: Guardrails: 'Each is a warning, not a wall, and Meta says so' overstated, since Meta says build rules 'prevent the usage' and qualifies only key generation ('wouldn't fully prevent'); rewritten to say what Meta says about each check, including its condition of a centrally managed repository with a tightly controlled build system
- Fixed: Dependencies: linked the X.509/PKI and hardware bullets to #dependencies; linked FIPS 205 (verified final, 13 August 2024) and added it to Sources
- Fixed: Hook: 'two years after acting on it' changed to 'after acting on it' (the TLS rollout predates the May 2024 post, so the gap is not exactly two years)
- Fixed: TLS sum now says 'at the top of each range' (300-byte PSK, 200 bytes of other fields)
- Fixed: OQS parameter table: each row now links once, on the parameter-set name, instead of linking each cell, with a note that sizes and levels come from that row's OQS link (to fit the byte budget)
- Removed: 'also called harvest now, decrypt later': not in any cited Source
- Removed: 'A session recorded this year is exposed on the day a quantum computer arrives, whatever you change after.': unlinked analysis that restates the SNDL point; cut to fit the byte limit

</details>

### Not drafted

- none

<details><summary>Leads the editor rejected</summary>


</details>


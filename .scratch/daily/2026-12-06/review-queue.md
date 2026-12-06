# Daily review queue, 2026-12-06

Drafted by `make daily` (ADR-0009). Every Piece is `draft: true` and unverified. First tick each draft's self-edit boxes while you read it, before you verify ([the checklist](../../../docs/editorial/self-edit-checklist.md)): they check the writing, not the facts, and the self-edit does not replace verification. Then verify every claim against its Source, then `make release` (ADR-0012): it sets `verified:`, removes `draft: true` and keeps each Publication Day. Ticked self-edit boxes never stand in for `verified:`. When you finish a draft, replace the `__` in its `Minutes spent: __` line with the whole minutes you spent on it, reading and checking included (Phase 0, ADR-0015; `make minutes` totals them). The Minutes spent line only logs your time: it never stands in for `verified:`.

## Run 20261206-122230

### Copilot code review: how GitHub combines several AI reviewers

`content/explainers/ai-ml-systems/github-copilot-code-review-ensemble.md` · case-study · 2350 words · fact-checker: 78 claims checked, 11 fixed, 1 removed

**Drafter asks you to check:**
- [ ] Source text was read through a fetch agent. It paraphrased most of the post and quoted short phrases exactly. Check every quoted phrase against the live page: the thesis fragment, 'We start to see diminishing returns after the third run.', 'Each model also has biases shaped by its training,', 'Findings with fewer votes than a set threshold are suppressed', 'The challenge is choosing the right threshold, which can vary between pull requests.', 'produced higher-quality findings', 'It's worth using it where a missed bug would typically cost more than the review.' (the page uses a curly apostrophe), and 'a snapshot of where the tiers stand today'.
- [ ] The Fig 1 caption reportedly says 'an estimated gain of 4.70 percentage points', but the body text gives 61.3% to 66.2% (4.9 points). The draft reports both. Confirm both figures on the page.
- [ ] Model names as the post spells them: GPT-6.1 Sol, Claude Opus 5.5, GPT-5.6 Luna, GPT-6 Astra. The tier configurations and the count of 'eight reviewers on three models' are our sum of 4+2+2.
- [ ] The draft says only Max's panel mixes providers. That assumes GPT-6 Astra and GPT-6.1 Sol come from the same provider and Claude Opus 5.5 from another. The post does not name providers per model.
- [ ] Dates of the online experiments: Lite and Balanced ran on 1.4M PRs from 16 September to 7 October, and Max on 30K internal reviews from 2 to 7 October. The year is not stated, so the draft omits it. The post's byline date is 30 November 2026, but it links a changelog dated 28 October 2026.
- [ ] The online results table labels a row 'High-severity findings per review', while the severity rubric says critical/moderate/low. The draft uses 'high-severity' for the table row and 'critical' for the addressed rates (59.9%, 70.0%, 76.3%). Check that those rates are for critical findings.
- [ ] The 'GitHub says an aggregator could drop the false alarm and keep both real bugs' paraphrase in Step 2b. The phrase 'without anyone choosing a threshold' is ours.
- [ ] Mean costs ($0.27, $1.50, $9.27) and p90 times (7.3, 7.8, 20.0 min) were read from figure captions or alt text, not the body text. Medians (3.8, 3.9, 12.4 min) are also from the figure.
- [ ] The docs' estimated consumption figures (averages $0.25/$1.50/$10, Max range $1.50 to $25), 'Balanced is the default', and 'Adaptive in public preview' come from the docs page. The docs heading says AI credits but the values are shown in USD.
- [ ] Changelog claims: Max in public preview on 28 October 2026, selectable per PR from the Reviewers bar or as a repo/org/enterprise default, and admins can cap the level. The changelog URL redirects from github.blog to blog.github.com.
- [ ] ReviewBench: 219 PRs from 187 public repositories, from the 5 October 2026 ReviewBench post by Michelle Zhou and Alejandro Carderera de Diego.
- [ ] All our numbers are labelled as ours: the 97% for four reviewers; the 24/10/4-point marginal gains; the blind-spot example (80 visible bugs at p=0.75, 20 blind, about 79 of 100 vs 94); the threshold-voting example (97%/82%/48%); and the ~42x median cost ratio. Please re-check the arithmetic.
- [ ] Inferences marked 'we infer': the deciding argument for mixing; the aggregator disproving the false alarm by reading the unchanged file; the aggregator as a new single point of misjudgement; recall being relative to other reviewers; Max's latency coming from the slowest of eight reviewers.
- [ ] The Sources entry for the Lead was relabelled from 'GitHub availability reports' to the authors and The GitHub Blog, 30 November 2026. The frontmatter comment still names the Lead's feed label as make lead wrote it.

**Fact-checker could not confirm:**
- [ ] TL;DR '12.4 minutes at the median' links #how-much-do-the-tiers-cost, but the figure (Fig 6 alt) sits under #how-long-does-each-tier-take. Same page, so it is supported, but the anchor is not the most specific one.
- [ ] Mean costs ($0.27/$1.50/$9.27), median and p90 times (3.8/3.9/12.4, 7.3/7.8/20.0 min), and critical addressed rates (59.9/70.0/76.3%) appear only in figure alt text, not body text. Fig 2 alt rounds median times to 4/4/12. All match.
- [ ] Online table row 'High-severity findings per review': the alt text says 'high-severity findings' while the rubric uses critical/moderate/low. Left as the figure labels it.
- [ ] Source text was read through a fetch agent capped at 125-character quotes. Every quoted phrase the draft uses was reported verbatim, but the Author should eyeball the live page once.
- [ ] github.blog URLs for the changelog and ReviewBench post 301 to blog.github.com (same path). Left as written.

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

- Fixed: Biases quote: page ends 'training.' with a period, not a comma; quote now standalone and verbatim. 'missed on every run' softened to Source's 'hard for a given model to flag however many times it reviews'.
- Fixed: Problem framing: 'at a cost and latency teams accept' -> 'while holding latency and cost in check' (Source wording).
- Fixed: 4.70 figure is in the Fig 1 alt text, not a caption; body states 4.9 explicitly. Wording corrected.
- Fixed: Step 2b: removed our phrase 'without anyone choosing a threshold' from a sentence attributed to GitHub; now matches Source (aggregator that checked src/api/products.py could drop the false positive, at the cost of a longer, more expensive review). Inference now marks only what is ours: one-reviewer real bug surviving.
- Fixed: 'GitHub keeps voting for tight cost and latency budgets' -> 'GitHub calls voting useful when cost and latency are tight' (Source wording).
- Fixed: Max advice quote: straight apostrophe -> curly (It’s), matching the page.
- Fixed: 'Max finds the most, which was the goal' now attributed to GitHub ('which was our goal' on page).
- Fixed: 'Balanced finds fewer issues than Lite, but more of them are worth fixing' was the Source sentence unquoted; reworded.
- Fixed: Addressed rates (critical, Fig 4 alt): now say an agent judged them addressed; 'Separate agents label severity' -> 'A separate agent labels severity, and an agent judges whether a comment was addressed'.
- Fixed: 'price band' -> 'price range'; 'Next is dynamic code review' -> GitHub 'is working toward' it (future work); sentence split to clear 31-word warning.
- Fixed: Linked previously unlinked claims: catalog worked example (#cohesive-reviews) and Adaptive public preview (docs page); 'also in preview' -> 'also in public preview'.
- Removed: 'and only Max's mixes providers': the post names no provider for any model (says only 'models from different providers').

</details>

### TreeWalker: how Shopify scores related rows with one tree walk

`content/explainers/ai-ml-systems/shopify-treewalker.md` · case-study · 2400 words · fact-checker: 64 claims checked, 9 fixed, 1 removed

**Fills Gap Day 2026-12-04** (ADR-0012): `published` is that day; `make release` keeps it.

**Drafter asks you to check:**
- [ ] The Shopify page was read only as close paraphrase plus short exact quotes (the fetcher would not return verbatim text): check every quoted phrase against the published page, especially "Shipment facts (like weight and carrier) stay fixed while the horizon and calendar features change.", "one bit records whether each row is active.", "the group divides into two occupied subsets" and the Monday/Tuesday hazard example.
- [ ] Tree C's leaf signs in the Step 5 table (+0.25 for horizons up to 9, -0.25 after) are our arithmetic from the post's stated totals (-0.5, +1, +0.5); the text says so. Check that Tree A gives +0.5 to horizons 7-12 on July 4 and Tree B gives -0.25/+0.25.
- [ ] The bitmask table (row 1 on the left) and the '36 times vs once' prefix count are our own illustration; the explanation of why sorting comes before sweeping is labelled 'we infer'.
- [ ] Repo facts from the README, where part of the fetch was summarised: MIT licence (sidebar), crate name treewalker-gbdt, the formats it loads (Treelite v4 .bin, Treelite JSON, LightGBM .txt; native XGBoost JSON converted through Treelite) and that the builder requires the varying-feature list. Also 'groups can have any number of rows'.
- [ ] arXiv abstract claims: Arm 5.5-6.0x at G=128, and f64 outputs matching treelite GTIL up to tree-ordering roundoff. The paper is v2, 20 October 2026, accepted at NeurIPS 2026, authors Karatay and Newman.
- [ ] 'Compiling the trees answers a different question' frames the post's contrast with lleaves and TL2cgen. The post does not say Shopify rejected compilation, and 'could stack' is labelled as our inference.
- [ ] The post's date (2 December 2026) and author order (Richard Newman, Durmus Karatay) came from the fetched page metadata.
- [ ] The 'naive version slower than plain LightGBM' and '128 what-if variants of each UCI credit record, 23 features' wording is paraphrased: confirm it.

**Fact-checker could not confirm:**
- [ ] Tree C's leaf signs (+0.25 for horizon ≤ 9, −0.25 after) are not stated in the post's prose; already labelled as our arithmetic from the stated totals, and they match the post's totals (−0.5, +1, +0.5)
- [ ] Tree A's +0.5 leaf for horizons 7–12 on July 4 is not stated outright; it is derived from the post's July 23 example (Aug 1–3 answer 'yes' to day of month ≤ 15 and reach +0.5) and fits the totals
- [ ] The post has interactive figures, but the fetcher could not see their leaf values
- [ ] The main README licence line ('MIT, see LICENSE') came from a summary; the GitHub sidebar and the neurips2026-final README both say MIT. The LICENSE file itself was not fetched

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

- Fixed: TL;DR: '33 of 712 Intel configurations and 78 on Arm' -> '33 Intel and 78 Arm configurations of a 712-configuration campaign' (post gives no per-machine denominator for the losses)
- Fixed: Options section: unlinked 'TL2cgen stays faster in 122 of the 712 Intel configurations' now linked to the Shopify post
- Fixed: 'The deciding idea comes from programming-language research' -> 'The deciding idea is partial evaluation' (post does not say programming-language research)
- Fixed: Trees A/B test: quoted "horizon at most 6" -> plain 'ask whether the horizon is at most six days' (post wording 'at most six days'); Tree C quote -> "horizon ≤ 9" as the post writes it
- Fixed: 'twelve rows fit in one [mask word]' labelled 'we infer' (post gives no word width)
- Fixed: Step 4: quoted "horizon at most 6" -> 'Tree A's horizon test'; "weight over 3 kg" -> "weight > 3 kg"; "day of month at most 15" -> "day of month ≤ 15" (post's own test labels)
- Fixed: Step 4: 're-entering a node they never reached' -> 're-entering the branch' (post: 'prevents earlier rows from re-entering the branch')
- Fixed: Evidence: Arm '5.5 to 6.0 times at 128 rows' -> 'the abstract's matching figure is 5.5 to 6.0 times' (abstract attaches G=128 to the Intel figure only)
- Fixed: Experiment archive: 'The protocol, code and measurements' -> 'The code, measurements and figure code' (what the neurips2026-final README says it holds)
- Removed: Step 2: 'Only the first is shared across the group.' about the paper's three-term work bound (not in the abstract, and the mask cost is also per group)

</details>

### Long Memory Search: how Meta trades a LastN cutoff for retrieval

`content/explainers/ai-ml-systems/meta-long-memory-search.md` · case-study · 2250 words · fact-checker: 62 claims checked, 17 fixed, 4 removed

**Fills Gap Day 2026-12-05** (ADR-0012): `published` is that day; `make release` keeps it.

**Drafter asks you to check:**
- [ ] The Lead was read through a fetch agent that returned paraphrase plus quotes of 125 characters or fewer, not the full text. Check every exact wording against the page, especially the quoted fragments "treats history scaling as a retrieval problem" and "5-10x better modeling ROI".
- [ ] 5-10x has two wordings in the post: "more efficient on compute than linear history scaling" (intro bullets) and "5-10x better modeling ROI" (Impact section, with system improvements). The draft reports both; confirm.
- [ ] 1.2% conversion rate lift: the draft says the post names no surface for it; confirm.
- [ ] "Each unit is held as an embedding" (Step 1) rests on the post's "historical embeddings" and "learned representations are quantized", and on the editor's angle; check that the post supports it.
- [ ] The hook's "The usual way to give an ads model a person's past is a LastN cutoff" rests on a paraphrase that the post calls LastN the default approach; check the wording.
- [ ] "Meta calls it simple, and good at filtering noise" (LastN) and the three challenges are paraphrased from the post; check them.
- [ ] The MMR paper (dl.acm.org DOI 10.1145/290941.291025) could not be read: ACM returned 403, and the authors' PDF is a scan with no text. Sources lists it by DOI only, with no title or authors. The MMR worked example uses a simplified score labelled as ours; Meta gives no formula.
- [ ] Sequence-learning post (2024): the O(N*N) self-attention cost is cited from its 'Sequence modeling with EBFs' section. Tying it to the Lead's 'quadratic' is marked 'we infer'.
- [ ] The diagram's dotted line from the index to training replay is our inference from 'share one pipeline'; the text says so.
- [ ] The costs section is mostly 'we infer' (per-person index storage, weekly units losing day-level detail, index late or missing); check that each is labelled.
- [ ] GEM is described as Meta's 'ads foundation model' from the GEM post's own line; the Lead names GEM as one consumer of the retrieved context.

**Fact-checker could not confirm:**
- [ ] MMR paper (dl.acm.org DOI 10.1145/290941.291025): ACM returns 403; title/authors unchecked, listed by DOI only
- [ ] MMR worked example numbers and score: ours, labelled; Meta gives no formula
- [ ] 'fewer bits per number' gloss of quantization: our explanation, no bit width in post
- [ ] 'four infrastructure levers': post lists four items and calls each 'a separate lever' but never says 'four'
- [ ] Andromeda 'retrieves candidate ads for ranking' rests on our own Andromeda Piece, not this post
- [ ] Exact characters of quotes (curly vs straight apostrophes, hyphens) read via fetch agent limited to 125-char quotes; Author should eyeball the two quoted fragments on the live page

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

- Fixed: Quote 'treats history scaling as a retrieval problem' -> verbatim 'treating history scaling as a retrieval problem'
- Fixed: Hook 'The usual way to give an ads model...' -> 'Meta's default approach to a person's history in ads recommendations' (source: 'default approach')
- Fixed: LastN 'simple, and good at filtering noise' -> 'simple and filters noise'
- Fixed: 'interests that change slowly' -> 'seasonal shopping habits and evolving interests'
- Fixed: Relevance challenge 'without diluting it' -> 'keep it from being diluted by everything else'
- Fixed: Cost challenge -> 'The cost of storing, serving and processing full histories grows ... with their length'
- Fixed: TL;DR 'RAG adapted to ads ranking' -> 'ads recommendations'
- Fixed: TL;DR '5 to 10 times better efficiency' -> 'the compute efficiency of linear history scaling'
- Fixed: RAG table: 'A model scores units' -> 'A retrieval model scores index entries'; 'sequence models' -> 'user sequence models'
- Fixed: 'many candidate ads per request' -> 'a large number of candidate ads for every request'
- Fixed: 'share one pipeline' -> 'share a common pipeline'
- Fixed: Impact quote '5-10x better modeling ROI' now linked; 'minimal end-to-end serving overhead'
- Fixed: Future work 'learned-latent levels' -> 'learned-representation levels'; 'seasonal patterns that recur year over year'
- Fixed: Conclusion 'only from larger models or longer raw sequences' (not in source) -> 'larger models and longer raw sequences are not the only options' for scaling recommendation quality
- Fixed: Linear history scaling definition labelled 'we infer' (post does not define it)
- Fixed: MMR/query tuning cost labelled 'we infer'
- Fixed: Sentence split to clear sentence-length warning
- Removed: 'Each unit is held as an embedding: a learned vector...' as fact (replaced by sourced quantization line plus 'we infer' that these are the index's vectors)
- Removed: TL;DR 'index Meta must build for every person' (per-person unsupported) -> 'an index built before every request'
- Removed: Costs 'Every person's history must be summarised, encoded, ... before their next request' -> sourced 'summarised, quantized and indexed before a request arrives'
- Removed: 'information-retrieval' description of the MMR paper (post does not say)

</details>

### Not drafted

- `jhr2jbv2` irreducible-control-flow-jit: No draft was written. The Source is not the problem: this run had to return before drafting. The file is untouched and every TODO(author) is still there. The Lead (Oskar Grönman, Inside Java, 3 Dec 2026, a summary of his KTH thesis) can carry a concept: 23 synthetic benchmarks, about 60% at least 5x faster with node splitting, the largest about 7900x. First-party Sources now gathered for a rerun, none used yet. (1) OpenJDK C2 source at commit ab0b7977851ff67637d187972070b32892379657. In loopnode.hpp, is_loop() requires !_irreducible, so an irreducible loop is never counted. In loopnode.cpp, beautify_loops and check_safepts skip irreducible loops, and a new irreducible loop after parsing makes C2 abandon the compile. In loopTransform.cpp, iteration_split_impl (unrolling, RCE, peeling) returns early for a head that is not a LoopNode; no comment names those as skipped, so this is "we infer". (2) Emanuel Peter's PR #11764 (JDK-8280126): OSR compiles "often have some irreducible loop in the graph", and the long-term goal is removal "either by node-splitting or the dispatcher approach". (3) PR #23363 (JDK-8348572). (4) GraalVM's BciBlockMapping.java: block duplication up to MaxDuplicationFactor 2.0, otherwise the compile is abandoned. (5) Janssen & Corporaal, TOPLAS 1997: 235% vs 3% growth per procedure. (6) Carter, Ferrante & Thomborson, POPL 2003: exponential blowup is unavoidable. (7) Hecht & Ullman, JACM 1974. (8) Emscripten's __label__ variable and Binaryen's Relooper.h. (9) WebAssembly design Rationale.md. Not found: the thesis on DiVA, or any OpenJDK PR that implements the thesis's node splitting. The live Explainer to link is /languages-runtimes/jvm-warmup-and-aot-compilation/.
- `bglpl356` dmarc-identifier-alignment: This is not a judgment that the Lead cannot carry a Concept. The draft was never written: I was told to return before my research finished, and "not-viable" is the only status that matches an untouched file. content/explainers/apis-networking/dmarc-identifier-alignment.md is unchanged, with every TODO(author) still in place. All four research fetches have now come back, and they support a draft. RFC 9989 (DMARC, Standards Track, May 2026) defines the strict and relaxed modes (§3.2.10, §4.4). adkim and aspf default to r, and SPF is checked only against MAIL FROM (§4.4.2). DMARC passes when any passing identifier aligns (§5.3.5), and the organizational domain comes from a DNS Tree Walk of at most eight queries (§4.10). RFC 9990 (May 2026) separates policy_evaluated, which holds aligned pass/fail (§3.1.1.9), from auth_results, which holds raw results (§3.1.1.11). RFC 8601 sets the trust boundary for the Authentication-Results header (§1.2). RFC 7960 explains how forwarding breaks SPF (§2.2) and how lists and footers break DKIM (§3.2.3). For the hook, Google's sender guidelines require From alignment from 1 February 2024 for senders of more than 5,000 messages a day. Run this pick again to draft it.

<details><summary>Leads the editor rejected</summary>

- `x4li3vce`: Status page gives no cause (root-cause analysis promised later); no lesson for a Brief.
- `qhyzeyrv`: BFCM retrospective of traffic and sales stats with no incident, cause or design change; not a Brief, too little mechanism for a Case Study.
- `obghlyxf`: Real fix with a mechanism (a stale conntrack entry skips the TPROXY redirect), but no live Explainer teaches it; the value is the upgrade, and no Bulletin is allowed today.
- `emjohgz4`: Unbounded io.ReadAll in istiod's JWKS resolver, an OOM crash loop; no live Explainer teaches bounded reads, and the value is the upgrade (a Bulletin, none allowed today).
- `bezpycs3`: websocket-driver ignores maxLength after close(); no live Explainer teaches the lesson, and the value is the upgrade (a Bulletin, none allowed today).
- `ahcyxzvu`: node-tar DoS advisory; the only value is the patch (a Bulletin, none allowed today).
- `liopomua`: Istio SAN-encoding advisory; the value is the upgrade (a Bulletin, none allowed today), and no live Explainer teaches it.
- `owv4vy5l`: Istio HTTP/2 method-case bypass; the value is the upgrade (a Bulletin, none allowed today).
- `yidqz6ih`: Istio ambient mTLS bypass; the value is the upgrade (a Bulletin, none allowed today).
- `6z3ylr54`: Requirement for expiring GitHub App tokens; the value is the action (a Bulletin, none allowed today).
- `mgjvqq6x`: DSA call for evidence with a deadline; the value is the action (a Bulletin, none allowed today).
- `7ymrcsd4`: IvorySQL 6.0 release announcement; no design lesson a live Explainer teaches.
- `tlhesrwe`: Extension point release; announcement.
- `w25lvj2t`: pgbadger point release; announcement.
- `vzdd3xym`: Call for proposals.
- `5yepixvi`: Call for proposals.
- `ou2jzgkn`: Video newscast roundup; no readable mechanism.
- `xf7a2eoa`: Vector API re-targeted as 13th incubator; no design change.
- `i7pjau6n`: Opinion fragments; no event or single idea.
- `h5ccyut3`: Not a Brief: no live Explainer teaches long-history retrieval; taken as a Case Study instead.
- `rlt6wsgl`: Duplicate of h5ccyut3 (same Meta post).
- `ya4qypeh`: Duplicate of l4dxebkm (same GitHub post).
- `fmytjyfg`: WAF detection write-up for a CVE; no live Explainer teaches the lesson, thin on architecture.
- `dnhg25oj`: Roadmap announcement (fully post-quantum by 2027); technical detail deferred to other posts.
- `p7kavmyf`: Product configuration docs for hybrid ML-KEM to origins; no internals or numbers.
- `cf4iiwcs`: DuckDB Scales announcement with no architecture described.
- `sqa6ebbo`: Cryptanalysis research (cube distinguishers on AEGIS-128L), not a software-architecture idea for any Vertical.
- `haxnqaea`: Model-training research, not a systems-architecture idea.
- `t3jmuiov`: Foundation progress roundup; release list.
- `dnm4axc5`: Day-0 model support announcement.

</details>


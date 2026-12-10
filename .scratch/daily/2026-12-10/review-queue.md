# Daily review queue, 2026-12-10

Drafted by `make daily` (ADR-0009). Every Piece is `draft: true` and unverified. First tick each draft's self-edit boxes while you read it, before you verify ([the checklist](../../../docs/editorial/self-edit-checklist.md)): they check the writing, not the facts, and the self-edit does not replace verification. Then verify every claim against its Source, then `make release` (ADR-0012): it sets `verified:`, removes `draft: true` and keeps each Publication Day. Ticked self-edit boxes never stand in for `verified:`. When you finish a draft, replace the `__` in its `Minutes spent: __` line with the whole minutes you spent on it, reading and checking included (Phase 0, ADR-0015; `make minutes` totals them). The Minutes spent line only logs your time: it never stands in for `verified:`.

## Run 20261210-163122

### GitHub's proxy outage: a pool that waits instead of failing fast

`content/briefs/github-availability-november-2026.md` · brief · 241 words · fact-checker: 25 claims checked, 2 fixed, 0 removed

**Publish within 72 hours of the Lead's date**, with or after its Explainer: metastable-failures

**Drafter asks you to check:**
- [ ] Lead date: the report is dated 9 December 2026 (author Jakub Oleksy), so it is inside the 3-day window for the 2026-12-10 publish time.
- [ ] Time: 25 November incident start 15:55 UTC. The report's header says it lasted 57 minutes and its impact summary says about 53, so the Brief gives no duration on purpose.
- [ ] Numbers: 3.92% of GitHub.com requests failed, peaking at 17.3%. Check that the Brief's wording 'failed 3.92% of GitHub.com requests, peaking at 17.3%' matches the report's GitHub.com figures, not the API figures (2.09% and 4.4%).
- [ ] Quote (the only one), check it word for word: "Instead of failing new requests fast, the proxy held each one to wait for a connection".
- [ ] Paraphrase: writes paused while the database started a new change log file; in-flight writes kept their connections; the proxy exhausted its shared pool. The report says 'The proxy maintains a shared pool of database connections'.
- [ ] Paraphrase: tracking held requests saturated the proxy's CPU and slowed connection releases; it stayed overloaded after writes resumed until GitHub failed the database over.
- [ ] Inference, labelled 'we infer': the 25 Nov incident is a metastable failure. The report never uses that term, and the Brief says so.
- [ ] Analysis, not labelled as an inference: the 9 Nov Actions incident is 'a similar loop from the client side'. The report states the retry mechanism (retries did not treat rate-limit responses as failures, kept retrying, and more requests were rejected) but does not compare the two incidents.
- [ ] 9 November: the Brief gives no start time. The report gives 18:12 UTC, and its duration figures disagree (47 vs about 52 minutes).
- [ ] Fixes: 'proxies now hold new requests for less time' paraphrases 'We shortened how long our database proxies hold new requests...'. 'Actions services will back off on rate-limit errors' paraphrases 'We are updating actions services to back off retries on this class of rate-limit errors'. The second is future tense in the report.
- [ ] Every inline link points to the one source_url. The only Explainer link is /distributed-systems/metastable-failures/, which matches explainers: [metastable-failures].
- [ ] Tags chosen: incidents, connection-pooling, retries, github. Check that 'connection-pooling' fits the site's tag set.

**Fact-checker could not confirm:**
- [ ] Paraphrased sentences confirmed via fetch-agent summary plus short verbatim fragments, not full-page verbatim text (fetch tool limited quoting); exact quote and the 'shortened'/'back off' fix sentences were confirmed verbatim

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

- Fixed: 9 Nov comparison 'GitHub Actions ran a similar loop from the client side' was an unlabelled inference (report never compares the incidents): now 'We infer that on 9 November, ...'
- Fixed: 'each wave of retries drew more rejections' overstated the report (continuous retrying, no waves): now 'the retries drew more rejections'

</details>

### Storefront Renderer in Rust: how Shopify rewrote it in 90 days

`content/explainers/languages-runtimes/shopify-storefront-renderer-rust.md` · case-study · 2550 words · fact-checker: 95 claims checked, 9 fixed, 3 removed

**Drafter asks you to check:**
- [ ] Angle vs Source: the editor's brief says 'byte-for-byte differential testing over 50M+ mirrored requests' and 'half the median latency'. The post keeps these apart. Correctness is defined as 'the same bytes as the Ruby renderer' (Verifier and specs); more than a billion live comparisons and 34,000+ specs come by Black Friday. Separately, 'more than 50 million mirrored requests showed us gaps' (failure behaviour such as blind retries and the wrong region). The body says the median 'fell by 48%' and the intro says 'half'. The draft keeps the two apart and reports 48%.
- [ ] Every Lead link is the bare URL https://shopify.engineering/rust. The fetch showed no heading anchors, so check whether the page has section ids worth adding.
- [ ] The page was read through WebFetch: the first pass was partly summarised, and a second pass returned the tail verbatim. Check every quote word for word: 'We had nearly run out of ways to make the Ruby renderer faster.'; 'correctness would mean rendering the same bytes as the Ruby renderer for the same request'; 'Code that asks for the shop before a stage has resolved it now fails to compile.'; 'The first read opens a batch and yields to the scheduler once.'; 'how much work it was asked to do, as a multiple of what it can do.'; the 'At an illustrative 10% ceiling and 99.9% confidence…' sentence; 'storefront pages now rendered in less than half the CPU and about half the memory'; 'will continue to expand'; 'a small group of Shopify engineers'.
- [ ] The Sources title uses the page's H1 ('90 days to Black Friday: Rewriting Shopify's Storefront Renderer in Rust'), not the skeleton's feed title ('Making the internet faster…'). Confirm the H1 and the 8 December 2026 date.
- [ ] The order of the boxes inside the Rust process in the diagram (admission, then typed stages, LiquidVM, IO client, breaker) is our inference, and the text says so. Per-shop admission needs the shop, so admission may in fact follow shop resolution.
- [ ] The title of the 2019 Shopify post ('How Shopify Reduced Storefront Response Times with a Rewrite') and the YJIT post ('Ruby YJIT is Production Ready') were inferred from their URLs and were not fetched. The Semian and liquid-c links come from the Lead.
- [ ] Our own numbers, labelled in the text: the pressure model (C = 100, CPU 0.5, 60/400/400 and 100/1,200/400). The breaker check: P(X≥6 | n=10, p=0.1) ≈ 0.015% and P(X≥5) ≈ 0.16%, worked by hand. A script check was refused, so the 131-of-1,000 figure is the Source's and was not re-checked. The '150 times' figure is 15% ÷ 0.1%.
- [ ] The Rust snippet is a sketch written for this piece. Check that the claim 'rustc refuses it with error E0308, mismatched types' reads right: the types Country and Html are left undefined on purpose.
- [ ] Two glosses go beyond the Source's words: Little's law stated in one line, and load shedding defined as 'dropping work early so admitted work still finishes'. One inference: a rule withdrawal 'needs no build, no deploy and no data migration to undo'. The Source says no deploy and shared carts and sessions.
- [ ] Internal links to live Explainers: /databases-storage/planetscale-neki-differential-testing/, /distributed-systems/metastable-failures/, /infrastructure-cloud/pressure-stall-information/ (used for the 'what it is not' contrast).

**Fact-checker could not confirm:**
- [ ] Source headings show no anchor ids, so links stay on the bare URL
- [ ] How the 'billion live comparisons' were made: the post doesn't say
- [ ] Order of parts inside the Rust process in the diagram, including whether per-shop admission comes before shop resolution (our inference, labelled)
- [ ] 131-in-1,000 breaker threshold is Shopify's figure, not recomputed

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

- Fixed: Sources title corrected to the post's H1: 'Making the internet faster: Shopify's 90-day Storefront Renderer rewrite in Rust'
- Fixed: YJIT Sources title corrected to 'Ruby 3.2's YJIT is Production-Ready'
- Fixed: YJIT reason reworded to the Source's: the crossing is C code YJIT cannot touch
- Fixed: 'Five layers' count removed; 'filters and tags' added to the list of what a page mixes
- Fixed: 60B/day reworded as what Rust was serving going into Black Friday weekend, not 'Black Friday week'
- Fixed: 'Shopify now calls Rust' changed to 'the Rust renderer' for the largest-buyer-facing-app claim
- Fixed: Rust snippet: added struct Country; struct Html; so the E0308 claim is true (previously E0412)
- Fixed: Links added to unlinked numbers: nearly half the CPU time, half the specs, 34,000 specs and a billion comparisons, 3x paint, 49x traffic, 350B requests
- Fixed: Diagram Verifier arrows marked 'we infer'
- Removed: 'It names no Rust toolchain, async runtime or Ruby version, so this piece pins none.' (size)
- Removed: 'We infer our snippet's collection.products loop is the same shape.' (size)
- Removed: 'For simplicity,' (size)

</details>

### Artifacts: how Cloudflare stores 40 million Git repos in SQLite

`content/explainers/databases-storage/cloudflare-artifacts-git-storage.md` · case-study · 2836 words · fact-checker: 78 claims checked, 11 fixed, 1 removed

**Fills Gap Day 2026-12-09** (ADR-0012): `published` is that day; `make release` keeps it.

**Drafter asks you to check:**
- [ ] The Lead was read through WebFetch only; the fetch agent could quote only fragments under 125 characters. Check every quoted fragment against the published page character for character, especially "the raw compressed Git objects right alongside structured SQL tables for commits," (the draft ends the quote at the comma and paraphrases the rest), "one succeeds and the other is cleanly rejected" and "behind a feature flag checked on every Git operation".
- [ ] Lead date and authors: the page's JSON-LD gave published 2026-12-10T14:02Z, which is after this Piece's provisional published time (2026-12-09 22:05 IST). The body has no byline; the footer has author cards for Dina Kozlov, Zebulon Piasecki and Dhruvil Moradiya. The Sources line therefore leaves out the date and the authors: add them if you confirm them.
- [ ] The Lead's heading anchors were not visible, so every Lead link uses the bare URL. Add section anchors (e.g. #every-artifacts-repo-is-a-durable-object) if the live page has them.
- [ ] The 'same core object and ref tables ... with only additive schema changes' sentence and 'yields to the event loop' come from the fetch agent's paraphrase. Check the Lead's exact wording.
- [ ] Mixed sourcing: the ~100 KB WASM figure is linked to the April 2026 post ('~100KB WASM binary'); the Lead also says 'about 100 KB'. The 128 MB limit is linked to the Lead (the April post says '~128MB').
- [ ] Row size: the April post says a '2MB max row size' with large objects chunked across rows; the Durable Objects limits page (modified 2026-11-13) now says 8 MB per string, BLOB or row. The draft presents both and says the new post is silent on chunking. Confirm the 8 MB figure.
- [ ] Durability: the output-gate and Storage Relay Service (5 followers, confirmed at 3) facts come from the 2024 SQLite-in-DO post. That Artifacts' push reply waits on that gate, and that objects are durable per batch, are labelled 'we infer'.
- [ ] The GitHub comparison now says Spokes 'is narrowing' its write lock to one reference (the GitHub post calls it a change in progress). Check the wording against the post.
- [ ] Our arithmetic: 500,000 repos/day ≈ 5.8 per second; 30 million reads/day ≈ 350 per second. Both are labelled as ours.
- [ ] Packfile layout table: offsets and sizes from gitformat-pack. The 'n bytes per entry' row compresses the spec's 'n-byte type and length (3-bit type, (n-1)*7+4-bit length)'. The trailer size is given as 'one hash' because the spec says SHA-1 or SHA-256 and gives no byte count.
- [ ] The free-tier '32 MB per repo' and 'including on the Workers free tier' come from the Lead's pricing table and GA statement.
- [ ] Word count 2,836 is wc -w over the whole file, including frontmatter, table, Mermaid and URLs. The prose is about 2,350 words.

**Fact-checker could not confirm:**
- [ ] Frontmatter published/reviewed 2026-12-09T22:05+05:30 predate the Lead (JSON-LD datePublished 2026-12-10T14:02Z); left for the Author / make daily
- [ ] Lead heading anchors not visible to fetch; Lead links remain bare URLs
- [ ] github.blog URL 301-redirects to blog.github.com (same article); URL kept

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

- Fixed: TL;DR 'small and short-lived' now linked to Lead ('smaller and shorter lived')
- Fixed: GitHub Spokes: 'narrowing its write lock to one Git reference across a quorum' -> 'narrowing the scope of its write quorum from the whole repository to individual references', anchor #no-repository-left-behind
- Fixed: D1: 'each database is one SQLite-backed Durable Object' -> 'built on SQLite-backed Durable Objects, exactly one per database when it is not replicated'
- Fixed: Pack checksum SHA-1/SHA-256 link anchor -> #_checksums_and_object_ids; 'The trailer is' -> 'The pack checksum is computed with'
- Fixed: 'so nothing is compressed twice' -> 'so they are not compressed again' (Lead: base objects avoid re-compressing)
- Fixed: 'A readFile call walks three lookups' -> 'Reading a file walks a chain of lookups'; 'three local SQLite lookups' -> 'a chain of local SQLite lookups'
- Fixed: Shallow fork motivation corrected to Lead's: new user starts from a starter template without its commit history (sentence split for length)
- Fixed: SRS link given #under-the-hood-storage-relay-service anchor
- Fixed: Sources: Lead authors (Dina Kozlov, Zebulon Piasecki, Dhruvil Moradiya) and date 10 December 2026 added
- Fixed: Sources: D1 post title 'How D1' capitalisation and date 10 April 2025
- Fixed: Sources: GitHub post date 21 October 2026
- Removed: 'and most then sit idle' (Lead never says most repos sit idle)

</details>

### Not drafted

- `3yepexl5` post-quantum-key-exchange-in-quic: Not drafted, and the angle needs reframing before a re-run. The file is untouched and every TODO(author) remains. The first-party sources do not support the angle as stated ("harder over QUIC than over TCP"). tldr.fail ("Does this bug apply to QUIC?") says: "The QUIC _protocol_ explicitly does not assume a single-packet ClientHello. While it is technically possible to have this bug, it's much less likely due to the nature of UDP." It adds that "QUIC is typically deployed with a TCP fallback/race, so intolerance would look like a TCP fallback and be 'fine'." RFC 9001 §4.3 already expects ClientHellos that span multiple Initials. RFC 9000 §8.1 counts padding toward the 3x budget, so two client Initials roughly double what the server may send. The 2022 CoNEXT study's 35% figure is about certificates, not key shares. What the sources do support: X25519MLKEM768 adds 1216 bytes to the ClientHello (RFC 10024), which then no longer fits in one 1200-byte Initial. Equipment that reads only the first packet can then fail. Browsers race QUIC against TCP and fall back to TCP, which hides the failure, so testing HTTP/3 on its own and watching your HTTP/3 share is the real practice. Suggested reframe: "Post-quantum handshakes over QUIC: why breakage hides behind TCP fallback". Sources ready for that: RFC 10024 §4.1/4.2, RFC 9001 §4.3, RFC 9000 §8.1, tldr.fail, Cloudflare pq-2024, Cloudflare Radar 2026-02-27, OpenSSL 3.5 notes, curl --http3-only, Nawrocki et al. CoNEXT 2022.

<details><summary>Leads the editor rejected</summary>

- `oe3qdk3e`: Same GitHub November availability report as o7huvo2u (different feed); one Lead becomes at most one Piece.
- `56qzok6d`: MongoDB driver timeoutMS reply leak: the advisory was first published Nov 3 (NVD), outside the 72h window counted from first post. Its lesson (a pooled connection is shared state) repeats the live Traefik ForwardAuth Brief, and its main value (upgrade or stop using timeoutMS) is a Bulletin, none allowed today.
- `ee43u2y4`: GitHub Actions status page states no cause, only that a root cause analysis will follow.
- `fshweqv5`: Slack status incident page; no stated cause.
- `377t7xvd`: Atlassian status page incident; no architectural cause.
- `ayomn6mc`: Atlassian status page incident; no architectural cause.
- `2u7xsjgg`: Atlassian status page incident; no architectural cause.
- `z6gqebt7`: 1.1.1.1 Belgium withdrawal is a legal/policy announcement (geolocation-based refusal from 2027-01-02); no architectural mechanism and no Explainer teaches it.
- `3wzhg6v6`: Product announcement (Cloudflare Cloud Workload Security).
- `wacminn7`: Slack PQ encryption notice: action-only (a Bulletin), none allowed today.
- `sl7mksht`: AWS parallel query Part 1: article body could not be fetched, so the mechanism could not be confirmed; reconsider on a later day.
- `peyz6esu`: AWS parallel query Part 2: article body could not be fetched, so it could not be confirmed.
- `6wrbqxrd`: AWS Kafka consumer loop vs Lambda: body could not be fetched, so the comparison dimensions could not be confirmed.
- `4iatvllj`: Netflix ad uplift post returned HTTP 403; could not confirm its mechanism.
- `qd2bimpg`: Inside Java Devoxx talk is video only, with no readable mechanism or numbers.
- `llyymk4e`: Meta AI glasses battery is a podcast page with only a short summary and no numbers.
- `qnfhdnbi`: APNIC podcast with no readable text; the root KSK rollover is already covered by dnssec-root-key-rollover.
- `fvah74ea`: Podcast (creative coding); no mechanism.
- `po6am7dm`: Same podcast as fvah74ea.
- `ifoiui34`: Bug bounty retrospective; no system mechanism and no Explainer lesson.
- `sr6p2baa`: Same bug bounty retrospective as ifoiui34.
- `inx6inud`: Marc Brooker essay: opinion, not one named system or event.
- `7xjx7n67`: Fastly marketing listicle.
- `ntwvwkqs`: Cloudflare Zaraz product feature announcement.
- `3bibzlex`: Open-sourced security-audit skill: tool announcement with no live Explainer lesson.
- `ygqxc2s2`: vLLM-Omni MixFusion: ai-ml-systems is already the thickest Vertical; deprioritised for thinner Verticals today.
- `wjgys3vr`: PlanetScale Postgres 19 post is an upgrade-timing opinion, not a genuine alternatives comparison.
- `jsrktgqt`: Dependabot needs Docker 23+: action-only (a Bulletin), none allowed today.
- `6z3ylr54`: Expiring user tokens required for new GitHub Apps: action-only (a Bulletin), none allowed today.
- `7qo3dr5q`: Security advisory whose only value is the patch (a Bulletin), none allowed today; the same applies to the other GHSA and CISA KEV Leads in the queue.
- `akf3huon`: CISA KEV entry: action-only (a Bulletin), none allowed today.
- `tl4zfp7e`: Chrome/ChromeOS channel update: action-only (a Bulletin), none allowed today.
- `fa5gxvor`: Node.js LTS point release; bug fixes only, no design change.
- `hseafeka`: Valkey point release; no design change (the other Valkey point releases are the same).
- `flotmant`: Kubernetes patch release; no design change (v1.37.4 and v1.35.12 are the same).
- `7gomezpn`: curl release list; no single design change for a Brief or Explainer.
- `zexs5e47`: Conference CfP (as are lcgo6pri, vzdd3xym, 5yepixvi).
- `5zdiser2`: Extension release announcement; no event with a lesson a live Explainer teaches.
- `ntvocan7`: Tool release announcement; no live Explainer teaches its lesson.
- `ontitce5`: Terraform Enterprise product release post (marketing); dated in the future.

</details>


# Daily review queue, 2026-12-12

Drafted by `make daily` (ADR-0009). Every Piece is `draft: true` and unverified. First tick each draft's self-edit boxes while you read it, before you verify ([the checklist](../../../docs/editorial/self-edit-checklist.md)): they check the writing, not the facts, and the self-edit does not replace verification. Then verify every claim against its Source, then `make release` (ADR-0012): it sets `verified:`, removes `draft: true` and keeps each Publication Day. Ticked self-edit boxes never stand in for `verified:`. When you finish a draft, replace the `__` in its `Minutes spent: __` line with the whole minutes you spent on it, reading and checking included (Phase 0, ADR-0015; `make minutes` totals them). The Minutes spent line only logs your time: it never stands in for `verified:`.

## Run 20261212-155125

### GitHub's database failover: recovery work as the overload

`content/briefs/github-database-proxy-reconnect-surge.md` · brief · 245 words · fact-checker: 18 claims checked, 3 fixed, 1 removed

**Publish within 72 hours of the Lead's date**, with or after its Explainer: metastable-failures

**Drafter asks you to check:**
- [ ] The impact window is 17:04 to 17:17 UTC on 10 December 2026. The Brief ties that window to the failed PR reviews and comments, not to the proxy backing up.
- [ ] "Nearly all" pull request review and comment submissions failed (Resolved post).
- [ ] A tooling update to database servers was redeployed several times. Each redeploy briefly slowed the OS disks of servers in one cloud region (the page does not name the region).
- [ ] The proxy manages connections for one database cluster. The page says this, and the Brief's first-use definition relies on it.
- [ ] Workers that hit the request timeout restarted and reconnected. A routine deployment rolling out at the same time added more connections.
- [ ] The proxy backed up three times within five minutes and recovered the first two times, not the third.
- [ ] The database cluster was failed over at 17:17 UTC.
- [ ] The follow-up item is paraphrased, not quoted: GitHub is reviewing how deployments and autoscaling add new database connections during recovery.
- [ ] Inference to check: that recovery traffic (reconnects plus deploy connections), not the disk slowdown alone, kept the proxy from recovering the third time. The Brief says the report does not rank the causes.
- [ ] The Brief leaves out the Copilot settings service cache loss, the 1.7% overall error rate and the per-product error rates to stay under the cap. Check that nothing essential is missing.
- [ ] Freshness: the first post was at 17:16 UTC on 10 December, and published is 15:55 UTC on 12 December (21:25:38 IST). Re-check the 72-hour window if make daily moves the date.
- [ ] The source text came through a fetch agent (exact phrases were confirmed under 125 characters). Read the status page directly for the facts above.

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

- Fixed: Proxy definition: 'manages GitHub database connections' -> 'manages connections for one GitHub database cluster' (source: 'the proxy that manages its database connections' on one database cluster)
- Fixed: 'nearly all pull request reviews and comments failed' -> 'nearly all attempts to submit pull request reviews and comments failed' (source wording); sentence split to clear 30-word warning
- Fixed: 'each one met a wave of new connections' (unsupported, unlinked) -> 'the proxy was also [taking far more new connections than usual](source)' (source: 'that proxy was handling many more new connections than usual'), reworded to avoid unquoted verbatim
- Removed: Unsupported claim that each disk slowdown met a wave of new connections (replaced with sourced statement)

</details>

### Hybrid post-quantum key exchange: two secrets, one session key

`content/explainers/apis-networking/hybrid-post-quantum-key-exchange.md` · concept · 2300 words · fact-checker: 62 claims checked, 14 fixed, 2 removed

**Drafter asks you to check:**
- [ ] Fly.io post shows no author and no publication date in the fetched text; Sources says 'Fly.io, December 2026'. Confirm the date and whether an author should be credited.
- [ ] Fly.io post never names the group (X25519MLKEM768), the Rust TLS library or either crypto backend; the draft says so and marks the X25519MLKEM768 identification as 'we infer' from the matching 32 → ~1,200 byte sizes.
- [ ] Fly.io gives no mechanism for its extra round trip; RFC 9954 #section-1.4 states the design goal of no extra round trips. The draft reports both and says the post does not explain it. Check that this contrast reads fairly.
- [ ] Go 1.24 anchor #cryptotlspkgcryptotls was inferred from the page's #cryptox509pkgcryptox509 pattern and not confirmed; the crypto/mlkem / FIPS 203 claim links the bare go1.24 page.
- [ ] PlanetScale anchors come from its table of contents: #our-view-of-the-threat (impersonation vs past traffic), #post-quantum (no public CA issues PQ certificates; Merkle Tree Certificates early 2027), #retiring-p-256 ('key exchange before certificates'). Confirm each claim sits under the section linked.
- [ ] RFC 10024 #section-3 quote ('to provide security as long as at least one…') is RFC 10024's own text attributing the definition to RFC 9954; the draft says RFC 10024 takes it from the hybrid framework. RFC 10024 #section-5 is cited for ML-KEM coming first because of FIPS approval.
- [ ] Chrome figures (Kyber ~1 KB per peer vs 32 bytes, ClientHello split into two packets, 4% median latency increase, middlebox bugs, enterprise opt-out policy) come from the 23 May 2024 post at its redirect target blog.google/chromium/advancing-our-amazing-bet-on-asymmetric/. They measured the Kyber draft, not final ML-KEM, and the draft says so. Confirm the post title 'Advancing Our Amazing Bet on Asymmetric Cryptography'.
- [ ] WireGuard PSK wording ('an optional pre-shared key that is mixed into the public key cryptography', 'for, say, post-quantum resistance', the all-zero 32-byte default) comes from wireguard.com/protocol/ (no anchor). The whitepaper PDF could not be read.
- [ ] Fly.io-reported claims cited only to Fly.io: NIST statement on 3 December ('accelerate what you already planned'); SIKE broken on a laptop in about an hour (2022); Anthropic's four lattice papers on 30 November; KyberSlash (2023); 'large states' with access to undersea cables as the likely first attackers; Macaroons needing no migration.
- [ ] 'We infer' sentences to review: retrying without the hybrid is safe for the request but gives up the protection; a hand-written CurvePreferences list freezes curves; a second backend doubles where a timing bug could live; PSK protection rests on the channel that delivered the key; the hybrid leaves present-day gaps where they were.
- [ ] Ledger column 'At a 100 ms RTT' is our number, labelled as such; '+100 ms' is one round trip at that RTT.

**Fact-checker could not confirm:**
- [ ] Go 1.24 #cryptotlspkgcryptotls anchor: the page source sets no explicit id; the page's own #cryptox509pkgcryptox509 link follows the same naming pattern
- [ ] RFC 10024 §5: the RFC ties putting ML-KEM first to FIPS rules rather than saying it outright; the draft's wording matches the substance
- [ ] 'Three reasons' grouping (SIKE, the Anthropic papers, KyberSlash) is the draft's framing; each fact is confirmed
- [ ] Page bytes and build: check-page.sh was not run because Bash is denied in this session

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

- Fixed: Fly.io does give a cause for its extra round trip (the opening message no longer fits in one packet); the draft said it gave none, so it now cites that cause
- Fixed: RFC 9954 §1.2: decryption comes from 'a quantum computer or some other cryptanalytic breakthrough', not 'a large quantum computer'
- Fixed: First attackers: hedged to Fly.io's 'most likely first attacker' wording, 'major interconnects' added, link added
- Fixed: 'You cannot un-record traffic.' quoted with the Source's capital Y
- Fixed: Chrome: 'reported' its packet-split cost in May 2024 rather than 'measured'; the 4% figure is for TLS handshakes in Chrome on desktop
- Fixed: Only Chrome's opt-out policy is called temporary; the claim that Go's tlsmlkem=0 is also a stopgap was cut
- Fixed: RFC 10024 §6 'encourages' side-channel-resistant implementations rather than asking for them
- Fixed: PlanetScale's early 2027 date for Merkle Tree Certificates: added 'with no firm date'
- Fixed: Cut 'Fly.io had not overridden the default', which the post never says
- Fixed: Closing line: both places went live four days after NIST's statement, and the Go tools got the hybrid through routine upgrades (the post never says 'two hops in four days, mostly through upgrades')
- Fixed: FIPS 203 claim now links go1.24#crypto-mlkem
- Fixed: Go 1.24 auto-negotiation claim moved to PlanetScale's #what-is-in-place section
- Fixed: Newer-OpenSSL point now links PlanetScale's #what-customers-need-to-do section
- Fixed: Added links to 7 claims that had none (re-keying on renewal, the Anthropic assessment, not planned for 2026, plans to use the pre-shared key, the Managed Postgres hop, one extra round trip in the TL;DR, most likely first attackers)
- Removed: 'Fly.io had not overridden the default' (the post never says this)
- Removed: 'Both are meant as stopgaps' as a claim about Go

</details>

### Lease-client: a proven lock core, and the fork bug beside it

`content/explainers/distributed-systems/lease-client-lock-verification.md` · case-study · 2400 words · fact-checker: 72 claims checked, 9 fixed, 6 removed

**Fills Gap Day 2026-12-09** (ADR-0012): `published` is that day; `make release` keeps it.

**Drafter asks you to check:**
- [ ] Source text came through a fetch agent: the site limited verbatim quotes to under 125 characters, and Bash/curl was denied. Check every quoted phrase against the live pages, in particular: 'only one was a real _safety_ bug', 'bore fruit on safety, but significantly less on liveness or timeousness', 'Nowhere in the spec did it promise `fork` safety, or consider `fork`.', 'a kind of composition debt', 'compose together in really horrid ways', 'the userspace PRNG in favor of using the system RNG', 'any two clients who believe they have a valid lease are the same client', 'a little too conservative about pushing for deep testing in these places', 'Integration with services. Integration with the OS. And in error handling code.'
- [ ] Title of the 30 Nov post: the fetch gave the h1 as 'Building Correct Systems Software', but the published lease-fenced-writes Piece cites it as 'A Correctness Approach for Modern Systems Software'. Confirm which is right; one of the two Pieces is wrong.
- [ ] README anchors were taken from the fetched markdown: #what-is-tested (black-hole, drop, leak and fault-test counts, Shuttle 20,000 schedules), #errors (with_fenced_timeout 5 s, 'a write that times out may still land later'), #what-is-proved (P9 formula t + lease + 2 * rpc, cas_outcome, P1-P5 proof status), #what-the-library-cannot-check-for-you (owner IDs, build after fork). Check each claim sits under the section it links.
- [ ] Issue #11 details: opened 5 Dec 2026; 13 of 13 runs; both at fence 1; both still Held 12 s later; 50 ms store write delay; fences 1 and 5 after the fix; not tested on a multi-thread runtime, DynamoDB or DSQL. The issue quotes rand 0.9.5 docs: 'ThreadRng is not automatically reseeded on fork.' The fix commit 48295b1 is shown as added in antithesishq/mb-lease-client; this is not mentioned in the Piece.
- [ ] The 'any two clients who believe they have a valid lease are the same client' line was reported as Part II's formal statement of the core safety property. Confirm it is in the 8 Dec post and not only in the spec.
- [ ] Inferences marked 'we infer' that go beyond the Sources: fenced writes do not catch the fork bug because both workers share owner and fence; the alternative the split avoids (proving the async driver and SDKs); a timed-out write misread as failed or as success; takeover needs every remote call bounded. Also the call order in the diagram (read, then step, then conditional write), which the text labels as our inference.
- [ ] 'Eight days' between the posts is our arithmetic from the URL dates (30 Nov and 8 Dec 2026). Part II says only 'since then' for the 37 issues.
- [ ] Defaults (lease 20 s, rpc_timeout 2 s, max_pause 2 s, 1,000 ppm, hold 17.96 s, fenced timeout 5 s) come from the README. 24 s for P9 is our arithmetic (20 + 2 x 2).
- [ ] Russell Cohen's 4 Dec cancellation report and the two bugs found (acquire returning a dead lease rather than None; a futurelock in DSQL support) come from the 'Bugs We Missed' note in the 30 Nov post.
- [ ] C2 is called 'AWS's C2' from the aboutamazon.com link in the post. The post says 'our own C2 which inspired the original work'.
- [ ] Yuan et al. (OSDI '14) is cited only as Brooker cites it. The paper itself was not read.
- [ ] Shuttle is described only in Brooker's words ('randomly test concurrency behaviour in the core'). The awslabs/shuttle repo is linked but was not read.

**Fact-checker could not confirm:**
- [ ] Yuan et al. paper not read; cited only as Brooker cites it
- [ ] awslabs/shuttle repo not read
- [ ] 'eight days' is our arithmetic from the post dates
- [ ] C2 called 'AWS's C2', based on 'our own C2' and Brooker's AWS bio
- [ ] lease-fenced-writes Piece cites the 30 Nov post with the wrong title; not fixed because it is outside this file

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

- Fixed: P2/P3/P4 rewritten in README wording; owner-ID sentence uses P4
- Fixed: 5 README anchors corrected (fenced timeout, may-still-land quote, max_pause, LockClient::new, P1/P5)
- Fixed: refinement proof links Aeneas-extracted model to Veil model
- Fixed: P9 adds one waiter, meaning of t, and README's within-rpc assumption
- Fixed: quotes fixed: 30 Nov full sentence, 'within its bound', no quotation marks on timeousness, folks, resource leak tests, some thread-safety bugs, simulation traces, he and Kiro
- Fixed: Shuttle 20,000 per test under each of two schedulers; 20/17 are error-handling tests
- Fixed: issue #11 steps: parent builds a client before fork, workers after; full issue title in Sources
- Fixed: links added for composition debt, other issue types, IDs and nonces, outside resource, dropped future
- Fixed: 'we infer' added to the input-on-trust claim
- Removed: lock-core 'never reads a clock, draws a random number or calls the network'
- Removed: 'Each backend first maps its own errors'
- Removed: fault list 'lost, delayed, reordered', 'stops renewing'
- Removed: 'scripted' DSQL server
- Removed: 'to make this likely' (50 ms delay)
- Removed: 'Every term in that sum assumes each remote call returns'

</details>

### Not drafted

- none

<details><summary>Leads the editor rejected</summary>

- `kce64bmh`: GitHub May 2026 security incident update: a real incident, but no live Explainer teaches its lesson (token scope, CI secrets exposure), and the post never says which control failed.
- `5qwnqqcq`: Duplicate of kce64bmh (same link); skipped for the same reasons.
- `b4tger5j`: PlanetScale Postgres major-version upgrades: mostly a product announcement, with no cutover, write-handling or downtime detail; the third Brief would exceed today's cap of 2 anyway.
- `ayyho6ta`: GitHub multi-service incident: the status page gives no cause (RCA pending).
- `yrhdqlt6`: Copilot incident: only a partial cause (settings load failure, root cause still under investigation); no live Explainer teaches it.
- `32wwh5sq`: npm provenance publish delays: the status page gives no cause.
- `ms3lgdpa`: Cloudflare PQ domain certificates: its main value is an action with a deadline (replace P-256 chains by 2027-02-23), which makes it a Bulletin, and none is allowed today; its idea is covered by the hybrid PQ Concept pick.
- `k3plwtyp`: PlanetScale retiring P-256: same idea as the hybrid PQ Concept pick; used as a supporting Source instead.
- `liyf2hae`: PlanetScale elliptic curve cryptography: a general primer, and its threat claims are vague and second-hand; it would also crowd apis-networking alongside the PQ pick.
- `nskaocst`: Netflix model-serving inference: the Source returned 403, so its mechanism could not be confirmed.
- `qd2bimpg`: Inside Java 'Big Runtimes': an abstract for a recorded talk; a thesis with no mechanism or numbers.
- `llyymk4e`: Meta battery life for AI glasses: podcast show notes with no transcript or numbers.
- `sl7mksht`: AWS parallel query Part 1: the article body could not be retrieved.
- `peyz6esu`: AWS parallel query Part 2: the article body could not be retrieved.
- `ygqxc2s2`: vLLM MixFusion mixed-resolution batching: solid mechanism, but ai-ml-systems is already the fullest Vertical, so it lost to thinner Verticals; the best spare for a later day.
- `wjgys3vr`: PlanetScale Postgres 19.0: mostly a policy announcement (waiting for 19.1); the method is only sketched.
- `6o7bdn4h`: IBM IAM access key governance: the Source returns 404.
- `4sfa4jg2`: Kueue + Karpenter CapacityBuffers: an alpha feature announcement close to the live kueue-job-admission Explainer, and the body was read only through a model summary.
- `qhyzeyrv`: Shopify BFCM war room: scale stats and culture, with no architecture or mechanism.
- `6wrbqxrd`: AWS MSK + Lambda consumer loop: the article body could not be retrieved.
- `i3gszzed`: PostgreSQL minor release schedule change: an announcement.
- `x7ngjinb`: PyTorch conference dates: an announcement.
- `ja4zhpdq`: Convex DNS rebinding advisory: its value is the patch, so it is a Bulletin, and none is allowed today.
- `gxbikcle`: sdns CD-bit cache poisoning advisory: its value is the patch, so it is a Bulletin, and none is allowed today.
- `z6gqebt7`: Cloudflare 1.1.1.1 Belgium withdrawal: a legal or regulatory event with no live Explainer that teaches its lesson.

</details>


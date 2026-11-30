# Daily review queue, 2026-11-30

Drafted by `make daily` (ADR-0009). Every Piece is `draft: true` and unverified. First tick each draft's self-edit boxes while you read it, before you verify ([the checklist](../../../docs/editorial/self-edit-checklist.md)): they check the writing, not the facts, and the self-edit does not replace verification. Then verify every claim against its Source, then `make release` (ADR-0012): it sets `verified:`, removes `draft: true` and keeps each Publication Day. Ticked self-edit boxes never stand in for `verified:`.

## Run 20261130-170333

### Fly.io image pulls: how full root disks blocked deploys in IAD

`content/explainers/infrastructure-cloud/fly-io-image-pulls.md` · case-study · 2500 words · fact-checker: 78 claims checked, 15 fixed, 0 removed

**Drafter asks you to check:**
- [ ] Sources were read through a fetch agent (short quotes plus paraphrase), not as raw pages. Check every quoted phrase against the Lead word for word: "a lot of image pulls"; "Demand hadn't spiked; this is just what normal looks like now."; "closer to 80% than 95%"; "a steady stream of first-time image pulls"; "our orchestrator for Fly Machines"; "a single blob on the host"; "The disk remedy is a restart, not a permanent fix"; "should hold"; "an early prototype" (the Lead's words are "We have an early prototype").
- [ ] Year: the entry shows only "October 30 ... (19:39UTC)" with no year; the Piece says "30 October" with no year. The intake feed dated the Lead 2026-11-27. Confirm the date and add the year if the page supports it.
- [ ] Title and hook say placement "closed about 110 of the roughly 290 hosts". The Lead says hosts closed for full disks went "from 46 to roughly 110, out of about 290" over about 12 hours, so 46 were already closed at the start. Confirm the framing reads fairly.
- [ ] The Lead says "our placement logic" applies the 90% rule, not flyd. The editor's angle said "flyd placement"; the Piece keeps the Lead's wording and says the entry does not name the component. Confirm.
- [ ] Step 3 reads the Lead's "without building each image into a single blob on the host" (said of the prototype) as describing today's pipeline, and contrasts it with the older post's containerd on an LVM2 thin pool. Check that reading holds.
- [ ] Step 1 relies on Carving The Scheduler Out Of Our Orchestrator: flyd as "the source of truth for all the VMs running on a particular worker", create "reserves space on a worker", flaps collecting capacity from all flyds in a region and "a quick best-fit ranking over the workers with space", and "going to get nothing". The post may be out of date; its author and date were not visible in the fetch, so Sources lists neither. The link from that last quote to the no_capacity error is labelled "we infer".
- [ ] Docker without Docker claims: "we host a Docker registry our users push to", custom repository server, containerd per server as a cache on an LVM2 thin pool, "subsequent deployments are lightning fast". Author and date not visible in the fetch; add them to Sources if you can confirm them.
- [ ] Fly.io blog links carry no #anchors: heading ids were not visible to the fetch. Add anchors if you want the most specific link (e.g. the "Building And Running VMs" and "Nümad" headings).
- [ ] Source title "Fly.io docs: Using the Fly Docker registry" is taken from the URL slug (docs.fly.io/blueprints/using-the-fly-docker-registry); the page's real H1 was not captured. The claim cited is "Each Fly.io app gets a dedicated registry path".
- [ ] TCP offloading: the Lead does not say which offload. The Piece links the kernel's TCP Segmentation Offload section and labels the connection "we infer". Confirm you are happy with that gloss.
- [ ] CPU overcommit: the gloss (2.5 lets placement promise more virtual CPU per physical CPU; the 14 reopened hosts had been closed by the CPU limit, not disk) is ours and labelled "we infer".
- [ ] Our arithmetic, all labelled as ours: about 275 MB average compressed image (7.5 TB / 27,000 and 11 TB / 40,000); 0.55% and 0.27% of disk per hour (2.4 GB over 440 GB and 895 GB); 396 GB, 418 GB, 22 GB gap, about nine hours; 352 GB at 80%; rejections down about twentyfold (20,000 to 1,000 per minute). Recheck each.
- [ ] Central inference to check: a closed host takes no new Machines, so it fills more slowly and may never reach the 95% cleanup. The Lead does not say this; the Piece says so.
- [ ] Nydus: the GitHub README on the default branch describes Nydus v3 ("an EROFS-native container image format and runtime"), while nydus.dev gives no version; "downloaded on-demand in chunk unit" and the OCI-to-Nydus conversion tool come from nydus.dev. The Lead says "directly from OCI layers"; the Piece notes the entry does not say whether the prototype converts.
- [ ] EROFS quote "a modern, efficient, and secure read-only kernel filesystem" is from docs.kernel.org/filesystems/erofs.html#overview (page header showed 7.4.0-rc5).
- [ ] Internal links to live Explainers: /distributed-systems/hdr-histograms-tail-latency/ (p99 definition), /databases-storage/snapshot-restore-hydration/ (first reads waiting on the network), /infrastructure-cloud/netflix-single-tenant-titus/ (lazy-pulling snapshotters). Confirm each genuinely teaches the step.
- [ ] Term choice: "host" for servers that run Machines (the Lead mixes "worker" and "host"), "registry workers" for the registry's eight, and "cleanup" for what the Lead calls both cleaning up and "reclaim". Confirm the Lead means the same thing by both.

**Fact-checker could not confirm:**
- [ ] Year of the incident: the entry shows only 'October 30 ... (19:39UTC)', no year anywhere on the page or the Infra Log index. The feed gives published 2026-11-27 (looks like a batch timestamp). Piece left as '30 October' with no year; Author to decide whether to add 2026.
- [ ] Sources were read through a fetch agent capped at 125-character excerpts, not as raw pages (direct curl was denied). Every quoted phrase in the Piece was confirmed exact in excerpt form, but the Author should eyeball the Lead once in a browser. Lead uses a curly apostrophe in "hadn't"; Piece uses straight.
- [ ] Author and date of 'Carving The Scheduler Out Of Our Orchestrator' and 'Docker without Docker': not shown in fetched pages (only illustrator credit Annie Ruygt); blog feed too large to search fully. Sources still lists neither.
- [ ] Fly.io blog heading anchors (#ids) not visible in fetch; links remain un-anchored. Headings exist: 'Nümad', 'Building And Running VMs'.
- [ ] 'The entry has no figure': converted text showed no image markup; cannot rule out an image dropped in conversion.
- [ ] 'Eight registry workers' as the regional total: Lead says only 'rolled offloading out to all eight workers'; read as the total, not stated as such.
- [ ] 'Pulling containers from registries was the costliest step in starting a Machine': Source says 'The Fly.io step in there that costs the most is pulling containers from registries', in a passage about scale-from-zero starting a Machine on a server. Reading holds but 'in there' is loose; post is old.
- [ ] Docker without Docker / scheduler-post facts (containerd on LVM2 thin pool, custom registry, flaps best-fit ranking) are from undated older posts and may no longer describe production; Piece says 'older post' for most but states the registry facts in present tense.
- [ ] cleanup vs reclaim: Lead uses both for removing images to free disk; never says they are the same operation. The 'cleanup the day before' may be a different (manual) operation; Piece already says the entry does not say what it was.
- [ ] TCP offloading = TSO gloss is ours (labelled 'we infer'); Lead does not name the offload.
- [ ] Hook framing '110 of roughly 290 closed': accurate as end state; 46 were already closed 12 hours earlier, stated in the problem section, not the hook or title. Reads fairly to me; Author's call.
- [ ] Description still says 'a 95% cleanup'; cleanup at 95% is inferred (now labelled in the body), not stated by the Lead.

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

<details><summary>What the fact-checker changed</summary>

- Fixed: TL;DR 1: 'A Fly Machine is a VM' was linked only to Docker without Docker, which never uses the term Machine; added link to the scheduler post (Machines API 'reserves, starts, and stops individual VMs') beside the image link.
- Fixed: TL;DR 2 and Step 4: Lead scopes the 95% statement to 'this group of hosts'; added 'on the affected hosts'.
- Fixed: TL;DR 3: pulls slowed to three to five minutes 'on some hosts' (Lead's qualifier was dropped).
- Fixed: Diagram paragraph: added labelled inference for two diagram edges the Lead does not state: no eligible host -> no_capacity (Lead reports both, never links them), and a cleanup running at 95% (Lead says only that nothing cleaned before 95%; its 'closer to 80% than 95%' plan implies it).
- Fixed: Problem section: 'slow starts came from the registry, failed creates from the hosts' was stated as fact; Lead names two problems without pairing them to symptoms. Now 'We infer'.
- Fixed: Options section: 'The entry names three ways forward' -> 'Three options appear in the entry' (first is an incident action, not a named way forward).
- Fixed: Options section: 'Fly.io plans to clean images up earlier' -> 'is looking at' (Lead: 'we're looking at reclaiming images earlier').
- Fixed: Step 3: 'a single blob on the host' is said of what the prototype avoids, not of today's pipeline; reworded and labelled 'we infer hosts build that blob today'.
- Fixed: Step 4: 'Cleanup starts at 418 GB' -> 'Cleanup starts, we infer, at 418 GB'.
- Fixed: Recovery: CPU overcommit raise was 'temporarily' in the Lead; added. Cost section now says the entry calls the raise temporary and does not say whether it was reversed.
- Fixed: Recovery: 'took three actions' -> 'took three actions to get capacity back' (Lead's framing; the registry fix is a fourth action). Added missing Source link on the 110-to-1 recovery paragraph.
- Fixed: Recovery: 'the threshold that had failed' / 'recovery took minutes once the cause was known' not in Lead; now 'did not wait for the 95% line' / 'hosts reopened within minutes of the restart'.
- Fixed: Cost section: quote "an early prototype" had no link; linked to the Lead.
- Fixed: Last section: 'a host stores the chunks its Machines read' labelled 'we infer'; Netflix sentence aligned to what our Titus Piece says (names lazy-pulling snapshotters among ways to cut launch time, not 'its fixes').
- Fixed: Sources: Fly docs title corrected to the page's real H1, 'Managing Docker Images with Fly.io's Private Registry'.

</details>

### Fly.io Machine IDs: how a wiped counter reissued IDs in use

`content/explainers/distributed-systems/fly-io-machine-ids.md` · case-study · 2786 words · fact-checker: 78 claims checked, 18 fixed, 5 removed

**Drafter asks you to check:**
- [ ] Every quote from the Lead was read through a fetch tool's converted text, not the raw page. Check each against https://fly.io/infra-log/duplicate-machine-ids/ word for word, including the typographic apostrophe in "isn’t" and the docs quote "you’re".
- [ ] The entry is dated "October 29" with no year on the page, while the intake feed dates the Lead 2026-11-27. The draft gives no year; confirm the year and whether Sources should carry it.
- [ ] Title and several sentences use "reissued"; the entry's confirmed wording is "recycled IDs". The fetch tool's paraphrase used "reissued" but I did not confirm it verbatim.
- [ ] Hook and Evidence say the 408 and the 8 minutes are separate facts. The entry does not say what flyd retried or how long a caller waited for the 408; confirm the draft does not link them more tightly than the entry does.
- [ ] Step 3 inference: Corrosion alone would not refuse a second claim on a Machine ID because it applies updates last-write-wins. The Corrosion post does not describe the Machine table or its keys; this is ours and the riskiest inference in the Piece.
- [ ] Step 2 inference: the collided Machines had been migrated off the two hosts before the reinstall and kept their IDs. The entry says only "a live Machine somewhere else" and "a different host"; the docs call the ID "A stable identifier for the Machine."
- [ ] Step 1 says the entry's "local state database" is unnamed and that an earlier post says flyd keeps a BoltDB database. "Making Machines Move" says flyd manages "a couple of databases", so the counter may not be in BoltDB; the draft does not claim it is, but check the wording.
- [ ] Hashids/Sqids: the entry says "hashid" and names no library. The draft cites sqids.org (hashids.org redirects there) for what a hashid is; confirm you accept that as a first-party Source for the term.
- [ ] The worked example (node ID 42, 10,000 IDs, nonces A and B) is ours and labelled so. It assumes the counter's first value is zero, from "started over from zero", and that node IDs are numbers, which the entry does not say.
- [ ] "What broke" reads the flyd post's line on a `pending` state as a design goal that a hanging create goes against. That post is about scheduling versus Nomad, not this failure; check the reading is fair.
- [ ] The public Machine states page was reported to list no `pending` state; the draft infers `pending` is internal to flyd. Confirm against https://docs.fly.io/machines/machine-states.
- [ ] Links carry no section anchors for the Fly.io blog posts or the Infra Log entry, because the fetch tool did not show heading ids. Add anchors if the pages offer them. The docs anchor #create-a-machine and the RFC 9110 anchor #name-408-request-timeout were not opened directly.
- [ ] The three alternatives in the options section (random IDs, a central allocator, asking Corrosion before minting) and the three costs are ours, labelled as ours; the entry names only the checklist and the guard.
- [ ] Sources list no authors or dates for the three Fly.io blog posts: the pages showed only an illustrator credit and no date in the fetched text.
- [ ] DFW is glossed as Fly.io's Dallas region from the regions docs page ("Dallas, Texas (US)"); confirm.

**Fact-checker could not confirm:**
- [ ] Year of the Lead: entry page shows only "October 29" (23:33UTC); the Infra Log index lists the entry without a date and offers no feed link. Draft and Sources keep "October 29" with no year. Intake feed dates the Lead 2026-11-27; Author to confirm the year.
- [ ] Raw HTML was not readable in this session (curl denied; pages read through the fetch tool's converted text, quotes limited to 125 characters). All 17 sentences of the Lead were matched piecewise, including the curly apostrophes in "isn’t" and "you’re", but the Author should eyeball the raw page once.
- [ ] Section anchors: none could be confirmed for the three Fly.io blog posts or the Infra Log entry (converted text shows no heading ids), so none were added. #create-a-machine is confirmed only as the docs page's own in-page link target; #name-408-request-timeout is confirmed in the RFC 9110 table of contents, but the section body was beyond the fetch truncation and was not read.
- [ ] "Entry has no figure": the converted text shows none; images could have been dropped by the conversion.
- [ ] Machine states page: text names no `pending`, but its two lifecycle diagrams are images and were not read.
- [ ] No author or date for the three Fly.io blog posts: fetched text shows only an illustrator credit (Annie Ruygt) and no date. Sources left without them.
- [ ] Step 3 inference (Corrosion alone would not refuse a second claim on an ID; ownership check is a separate step): the Corrosion post has no Machine table, Machine ID or ownership check. Kept, labelled "we infer"; riskiest inference in the Piece.
- [ ] Step 2 inference (collided Machines had been migrated off the two hosts and kept their IDs): entry does not say so and "Making Machines Move" never mentions Machine IDs. Kept, labelled "we infer".
- [ ] Sqids as the Source for "hashid": sqids.org confirms "formerly Hashids", "Generate short IDs from non-negative numbers" and the FAQ quote verbatim, but the entry names no library and Sqids says its IDs are not compatible with Hashids. hashids.org returns a 301 to sqids.org/?hashids. Author to accept or drop.
- [ ] The three alternatives (random IDs, central allocator, asking Corrosion first) and the three costs are ours and labelled so; no Source to check them against.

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

<details><summary>What the fact-checker changed</summary>

- Fixed: Scheduler-post quote: straight apostrophe "don't" corrected to the Source's curly "don’t" (verbatim).
- Fixed: Lead quote "to a live Machine somewhere else" widened to the entry's full phrase: "a live Machine somewhere else in the fleet".
- Fixed: Hook: "handing out Machine IDs that other Machines already held" -> "IDs they had issued before" (entry: only some recycled IDs still belonged to a live Machine).
- Fixed: Hook: "the guard that now makes flyd refuse to start" -> "the guard Fly.io built to make flyd refuse to start" (entry says only "We’ve built a guard in `flyd`", not that it is rolled out). Same softening in the closing section: "is meant to stop at flyd's first start".
- Fixed: TL;DR: "which hid the bug" -> "which helped hide the bug" (entry: "part of why this took a while to notice").
- Fixed: Options section: draft asserted a provisioning checklist existed and "had already failed". Entry says only a checklist "clearly isn’t enough"; reworded to "which we take to mean a written step" and "Fly.io rules it out".
- Fixed: Corrosion: gloss "the latest update to a row wins" (not in the post) replaced with the post's wording: updates to tables applied last-write-wins, ordered by logical timestamps.
- Fixed: Corrosion: "in it 'workers own their own state'" re-attributed to what the post says: Fly.io's orchestration model, not Corrosion itself.
- Fixed: What broke: "A create that hangs for minutes does neither" (tied the 408 to the 8 minutes, and read the scheduler post as being about this failure) replaced with a labelled reading: that post is about scheduling, "we read" a Machine left in pending as the outcome it set out to avoid.
- Fixed: Machine states: "a state inside flyd" -> "an internal state" (inference kept, unsupported flyd specific dropped); "has no pending in it" -> "does not name pending" (page text checked; its two diagrams are images).
- Fixed: Step 2: unlabelled claim "The node ID comes from outside it" turned into sourced fact ("forgot to assign them new node IDs") plus labelled inference that it is kept outside the state database.
- Fixed: Step 2: unlinked Lead quotes ("which wiped their state databases", "and their counters started over from zero") now link the entry; cost bullet quote "went through fine" now links the entry.
- Fixed: Step 2 worked example: "first create ... first Machine it ever made ... next 10,000 creates" -> "first mint ... first ID it ever issued ... next 10,000 mints" (the counter also issues volume IDs). Unlabelled "By its own records flyd did nothing wrong" replaced with the entry's words ("started reissuing IDs it had already handed out months earlier") plus a labelled inference.
- Fixed: Step 1 worked example: assumptions now labelled as ours (numeric node ID, counter steps by one from zero); section trimmed back under 250 words.
- Fixed: Step 3: "When the check could not confirm ownership, it blocked the Machine" -> "A Machine that failed the check did not boot" (entry wording).
- Fixed: Options: "the docs' example is 1857156b526dd8" -> "one example in the docs" (page has other examples, some 15 characters).
- Fixed: Closing checklist: "ownership check knew nothing about counters ... stopped every duplicate" -> what the entry supports: it compared each new ID with what Corrosion knew and stopped every duplicate of a live Machine.
- Fixed: Closing checklist: "would show the fault on the first day" -> "could show the fault sooner" (speculation stated as fact).
- Removed: Claim that the provisioning checklist "had already failed" (entry does not say a checklist was in use).
- Removed: Gloss "the latest update to a row wins" (not in the Corrosion post).
- Removed: Sentence "A create that hangs for minutes does neither" (entry does not say how long a caller waited for the 408).
- Removed: Assertion that the ownership check "knew nothing about counters" (entry does not describe what the check knows).
- Removed: Assertion that flyd "did nothing wrong by its own records" as stated fact (now a labelled inference).

</details>

### ExecuTorch-TensorRT: how PyTorch runs TensorRT without libtorch

`content/explainers/ai-ml-systems/executorch-tensorrt.md` · case-study · 2300 words · fact-checker: 110 claims checked, 11 fixed, 0 removed

**Fills Gap Day 2026-11-27** (ADR-0012): `published` is that day; `make release` keeps it.

**Drafter asks you to check:**
- [ ] Sources were read through a fetch tool that converts pages to markdown, not as published HTML (direct curl was denied). Check every quoted phrase against the live pages, especially the Lead quotes: "can easily take 100 ms", "That's more than 1 GB of libraries, and a process that loads it holds hundreds of MB that inference never uses.", "every new model is new work", "instead of failing the build", "so delays get shorter but don't go away", "with lower latency and a simpler workflow".
- [ ] Word count 2300 is an estimate (raw file is 3,328 words including frontmatter, URLs, diagram and tables); I could not run a prose-only count.
- [ ] The Lead shows no author byline and no publication date in the fetched text, only "Last updated: 2026-11-24". The Sources line says "PyTorch blog, last updated 24 November 2026". Confirm on the live page and add authors if shown.
- [ ] Shared-engine numbers differ between Sources: the Lead says the second load took 76 MiB instead of 805 MiB; the Torch-TensorRT guide says 806 MiB without sharing and 122 MiB with it. The draft uses the Lead's 76 vs 805 and links the Lead.
- [ ] Benchmark table merges the Lead's separate time and memory tables for the Orin Nano into one (each cell: ms, then MiB). Check all 20 cells against the Lead. The Lead's bold 'best in row' marks were lost in the fetch and are not reproduced.
- [ ] Chunk sizes (ACT 100, SmolVLA and pi0.5 50, GR00T 16), the run dates (November 12 and 13, 2026), "may need swap space", the OOM cells coming from pre-release builds, and the quote "They do not show that the robot is safe or that it does the task." come from the benchmark README at github.com/shoumikhin/lerobot (a personal fork the post links as its method page). Confirm you accept it as first-party, and check the wording. No anchor used on those links.
- [ ] Our own numbers, labelled as ours: 1,163 MiB (6,464 minus 5,301), about 9 ms and 13 ms per action (467/50 and 215/16), 5,538 MiB as about 5.4 GiB. Check the arithmetic and that the per-action division is a fair reading.
- [ ] "The post's second figure also draws the CUDA backend's compiled code inside the .pte": taken from the text labels of split.svg ("policy.pte", "TensorRT engine", "CUDA backend code", "TensorRT engine") as read by the fetch tool; I did not see the figure rendered. Check against the figure.
- [ ] Glosses that go beyond the Sources' words: libtorch as "PyTorch's C++ libraries"; AOTInductor as "PyTorch's ahead-of-time compiler"; a CUDA stream as "an ordered queue of GPU work"; SMs as "the units that run GPU work"; ExecuTorch as "PyTorch's runtime for edge devices" (Lead: "PyTorch's solution for running models on edge devices").
- [ ] Three inferences are marked "we infer": the design goal (keep TensorRT speed, stop failing on one op); what a partitioner is (docs do not define it); that the chain costs latency today (from "with lower latency" in What's next).
- [ ] Anchors: #export-a-model, #keep-inputs-and-outputs-on-the-gpu, #sending-unsupported-operators-to-the-cuda-backend, #performance-options, #activation-memory-who-owns-the-gpu-copies, #green-contexts and #motivation-when-to-use were reported by the fetch tool (some confirmed by in-page links, some inferred from headings). Click each. The quote "TensorRT takes what it can first, and the `CudaPartitioner` takes the rest" sits under the guide's subsection "Run the leftover operators on the CUDA backend", linked at its parent anchor #export-a-model.
- [ ] NVIDIA green contexts page was partly truncated in the fetch. The two quotes used ("a lightweight context associated, from its creation, with a set of specific GPU resources" and "concurrent execution of independent GPU work is not guaranteed") came from the verbatim part; verify both and the sentence "Work sent to one can use only the SMs it was given" (paraphrase of "can only use its provisioned SMs and work queues").
- [ ] "So the authors split pi0.5 and GR00T": the Lead says "we split"; "the authors" is my wording for an unsigned post. Title says "how PyTorch runs…": the delegate is shipped by the Torch-TensorRT project and the post says NVIDIA is working on the next step, so confirm "PyTorch" is the right actor.
- [ ] "On the high-end Jetson AGX Thor all five ways fit, and the compiled paths perform alike": from the Lead's Thor tables (all 20 cells have numbers) and its sentence "the compiled paths end up with similar performance". Thor figures are not reproduced in the draft.
- [ ] "The post is a release announcement and names no robot in production" is my reading of the Lead; confirm nothing on the live page names a deployment.

**Fact-checker could not confirm:**
- [ ] Sources were read through the fetch tool's markdown conversion (plus the two SVGs as raw source), not as published HTML; direct curl was denied in this session too. All six Lead quotes the drafter listed match word for word; the live page uses curly apostrophes where the draft has straight ones ("That's", "don't").
- [ ] https://docs.pytorch.org/docs/stable/export.html and https://docs.pytorch.org/docs/stable/torch.compiler_aot_inductor.html return a stub "Continue to ../2.15/..." and the 2.15 pages came back with an empty body to the fetch tool (likely JavaScript-rendered). Links kept; the Author should click both. The gloss "AOTInductor, PyTorch's ahead-of-time compiler" could not be checked against that page (the CUDA backend docs only say "the AOTInductor compiler").
- [ ] Anchor ids were not visible in the fetched text. Confirmed by in-page links: #export-a-model, #keep-inputs-and-outputs-on-the-gpu, #sending-unsupported-operators-to-the-cuda-backend, #performance-options, #green-contexts, #motivation-when-to-use. Inferred from the heading text only: #activation-memory-who-owns-the-gpu-copies and the new #cuda-graph-replay. Click each.
- [ ] The benchmark README is in a personal repo (github.com/shoumikhin/lerobot). I accepted it as first-party because the post links it as "Benchmark method and full tables" and the same account opened the ExecuTorch tracking issue the post links. The Author should confirm. Every claim taken from it matched: chunk sizes, November 12 and 13, 2026, "may need swap space", out-of-memory cells from pre-release builds, 50 frames, and the quote.
- [ ] Glosses with no Source sentence behind them, left in: a CUDA stream as "an ordered queue of GPU work"; SMs as "the units that run GPU work" (NVIDIA's page only expands the acronym); libtorch as "PyTorch's C++ libraries".
- [ ] Title actor "how PyTorch runs…": the post is on the PyTorch blog and says only "We call it ExecuTorch-TensorRT"; it never names who ships it. No byline and no publish date on the page, only "Last updated: 2026-11-24"; the Sources line already says that. Left as is.
- [ ] TensorRT Model Connect: its README confirms "Public Preview" and building engines from supported Hugging Face checkpoints, but "runs them from C++ without PyTorch" and the supported list are stated only by the Lead (the README says "native C++ task APIs" and points to a separate Supported Models page I did not read). The bullet sits under the sentence that links the Lead.
- [ ] The post's text and its figure differ on where the CUDA backend's compiled code lives: the text names only weights in the .ptd; the figure draws "CUDA backend code" inside policy.pte. None of the three docs pages says where the compiled code is stored. The draft's sentence attributes it to the figure, and the diagram now follows the figure.
- [ ] Page size is 51,439 bytes against the 51,500 limit: 61 bytes of room. Any further addition needs a matching cut.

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

<details><summary>What the fact-checker changed</summary>

- Fixed: truncate_double: draft said the guide's examples compile with truncate_double=True. The guide's examples do not use it; it says "Compile a float64 model with truncate_double=True" (under Export a Model). Reworded to "the guide says to compile a float64 model with truncate_double=True".
- Fixed: "So the saved program has three parts": no Source states a part count. Now "the saved program lists three delegates, in order", which is what the ExecuTorch docs print.
- Fixed: Green context sentence said work can use "only the SMs it was given". NVIDIA says "its provisioned SMs and work queues". Now "the SMs and work queues it was given".
- Fixed: "The planner can then no longer take the controller's SMs" is not in the post. Replaced with "Each policy's work then stays on its own SMs", which follows from the linked NVIDIA sentence.
- Fixed: "ExecuTorch is PyTorch's runtime for edge devices" went beyond the Sources (Lead: "PyTorch's solution for running models on edge devices"; executorch.ai: "PyTorch's On-Device AI Framework"). Now "PyTorch's framework for running models on edge devices".
- Fixed: "It is off by default" (use_cuda_graphs) was linked to pages that do not state the default. Confirmed in the Torch-TensorRT guide ("It is off by default.") and linked there (#cuda-graph-replay).
- Fixed: "does not beat ONNX-TensorRT" overstated: ExecuTorch-TensorRT uses less memory on ACT and SmolVLA (407 vs 415, 1146 vs 1178 MiB) and is 1 ms faster on SmolVLA. Softened in three places to "does not clearly beat" / "ties" / "not noticeably faster or smaller".
- Fixed: Benchmark row label: post's row is "GR00T 1.7 (3B, fine-tuned)"; added "fine-tuned".
- Fixed: Diagram: the post's second figure (split.svg, read as SVG source) puts "CUDA backend code" inside the policy.pte box. Added the edge AOTInductor -> policy.pte and the label "the program, its TensorRT engines and the CUDA backend's code".
- Fixed: Unlinked claims now linked to the Lead: the denoising-step paragraph (ten runs for pi0.5, four for GR00T) and "0.7 to 1.4 GB more".
- Fixed: Sentences copied word for word from a Source without quotation marks were reworded (same facts, same links): action chunk and stop-and-wait, shared memory, the ONNX / by-hand / Model Connect bullets, compile ahead of time, torch.export graph, engine per part, weight-file overwrite, runtime hands each part, inputs and outputs on the GPU, default copies, CUDA graph record and replay, NumPy arrays, built for one kind of GPU, chain built per process, denoising step, shared engines, shared scratch buffer, big model fills every SM, forward() waits, engine built for OS/GPU/TensorRT version, green-context limit bullets, CUDA 13.2 wheels.

</details>

### Not drafted

- none

<details><summary>Leads the editor rejected</summary>

- `4q6wfivi`: Brief window, fetched: GitHub Actions status page (29 Nov, 03:22-03:48 UTC) states no cause, only 'root cause analysis will be shared'; a status page with no cause is not a Brief.
- `qthpdedh`: Brief window, fetched: JDK 28 jlink --strip-debug now drops external debug files; a flag-behaviour fix (JDK-8387324), not a design change, and no live Explainer teaches it.
- `ntmpi62r`: Brief window, fetched: a ~170-word JavaOne session abstract pointing to a video; no event and no readable mechanism for a Brief or a Concept.
- `3w7m2u5t`: Brief window: conference announcement, not an event at a system.
- `xvhhe7uc`: Brief window: third-party tool release announcement; no design change and no live Explainer teaches it.
- `b6eqqt3g`: Brief window: YANG data model RFC for network slicing; no live Explainer teaches it and it is outside what the Reader follows.
- `yil5rwpr`: Brief window: YANG data model RFC for AMT; no live Explainer teaches it.
- `25ckh34z`: Fetched: GitHub status page names 'high database load' and a load-distribution change but no root cause (RCA pending); aged out for a Brief and too thin for an Explainer.
- `ybd66hrc`: Fetched: IETF 127 recap of ten DNS drafts; the deepest topic (MERKLE3 incremental ZONEMD) gets ~250 words with no leaf assignment, hash inputs or verification, and the post-quantum DNSSEC section declines to explain Merkle Tree Ladders; not enough how-it-works for a Concept or dimensions for a Comparison.
- `2uz33vjs`: Fetched: customer story with real timings (639.0 s to 45.6 s CI step) but mechanism on one side only; fidelity between DuckDB and BigQuery gets a single timezone note, too thin for a Comparison's dimensions, and Databases & Storage is already the thickest Vertical with seven Comparisons.
- `lregvcvd`: Fetched: informal experiment of Claude writing SQL over a synthetic DuckDB database of Star Trek dialogue; no named system or architectural idea.
- `7dxjfjvi`: Fetched: mix of product announcements (auth.md, MPP top-up, MCP server) and opinion; flows described at a high level with no single named idea, no internals, and state placement not described.
- `ygg444bk`: Fetched: product announcement for a dashboard toggle; endpoint and metadata format shown but no indexing, storage or ranking internals and no numbers.
- `orkyy5ha`: Fetched: meetup recap of six talks with slide numbers but no step-by-step mechanism for any one idea (pipeline-parallel prefill, locality domains); AI/ML Systems is already among the thickest Verticals and gets one pick today.
- `43ozefh5`: Fetched: ~300-word heads-up on a new jlink --security-properties flag; a tool option, not a named architectural idea with enough how-it-works for a Concept (Languages & Runtimes is the thinnest Vertical but no open Lead supports a Piece for it).
- `kbpfenij`: Fetched: Vault 2.2 product-positioning post; features listed as benefits, no trade-offs or alternatives, KMS data path only sketched.
- `vtkcrm6t`: Fetched: quarterly release list of four GA Terraform features with marketing language; no genuine choice between alternatives.
- `jxmllhov`: Fetched: ML evaluation research (social-reasoning benchmark), not a system or architecture idea for a backend engineer.
- `2cmd5fpc`: Fetched: pure model-architecture research (DeepCrossAttention residual connections); no serving or systems design.
- `qqh4pqip`: Kubernetes v1.38 preview is a release list, not one idea.
- `lpqgp6mf`: Nomad year-in-review is a marketing recap with no single system or choice.

</details>


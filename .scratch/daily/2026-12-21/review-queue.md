# Daily review queue, 2026-12-21

Drafted by `make daily` (ADR-0009) or `make write` (ADR-0021). Every Piece is `draft: true` and unverified. First tick each draft's self-edit boxes while you read it, before you verify ([the checklist](../../../docs/editorial/self-edit-checklist.md)): they check the writing, not the facts, and the self-edit does not replace verification. Then a Reviewer verifies every claim against its Source and writes their id (site.yaml's `reviewers`) in the draft's `Reviewer: __` line, and the Author releases the drafts each Reviewer verified with `make release REVIEWER=<that id>` (ADR-0012, ADR-0021; while site.yaml lists no Reviewer, the Author verifies and releases without `REVIEWER=`): it sets `verified:`, removes `draft: true` and keeps each Publication Day. Ticked self-edit boxes never stand in for `verified:`. When you finish a draft, replace the `__` in its `Minutes spent: __` line with the whole minutes you spent on it, reading and checking included (Phase 0, ADR-0015; `make minutes` totals them). The Minutes spent line only logs your time: it never stands in for `verified:`.

## Run 20261221-042910

### Redis security incident: how GitHub Actions exposed credentials

`content/explainers/infrastructure-cloud/redis-github-actions-credential-breach.md` · case-study · 2450 words · fact-checker: 52 claims checked, 15 fixed, 1 removed

**Asked for** (`make write`):
- Link: `https://redis.io/blog/security-incident-redis-development-systems-122026/`

**Aim** ([query-first](../../../docs/editorial/query-first-guide.md)): does the page answer these?

- Primary query: redis security incident github actions credentials december 2026
- Follow-up queries:
  - how did attackers get redis github tokens test results service
  - redis malicious github workflows job logs temporary branches credentials
  - redis packages.redis.io new signing key apt rpm
  - redis terraform provider 2.21.0 verified reproducible build
  - was redis cloud customer data affected 26 databases backups
  - how to verify a release is clean after ci compromise
- Gap: The top results are third-party coverage that disagree on scope (9 repos or 208, signing key targeted or replaced) and mix in claims Redis never made. None lays out Redis's own chain in UTC from the test-results service to the GitHub tokens to the workflows. None separates what the attacker reached (dev and CI credentials, the backup storage key, 8.4 MB from 26 entry-level databases) from what it did not (Redis Cloud production, client libraries, registries). And none explains how each release channel was proved clean.
- Artifact: A blast-radius map of Redis's development and release plane against production, redrawn in Mermaid from the report. It shows each hop in the attack with its UTC date (Dec 13 test-results service and access key, Dec 14 GitHub tokens and workflows, Dec 14 token revocation, Dec 15 Actions off in 208 repos). It marks each channel reached or not reached, with the check that proved it: approval gate held the 9 repos' workflows, Terraform 2.21.0 rebuilt from 13 archives, APT and RPM re-signed with keys in AWS KMS, Docker Hub reviewed, no registry publishes, Redis Cloud production untouched, 26 entry-level backups exposed.

**Drafter asks you to check:**
- [ ] Old signing key: the blog report says 'As a precaution we replaced the package signing keys', but Redis's APT install page (#signing-key-change) says the old key 'has been compromised and is revoked'. The Piece quotes both and does not resolve them. Confirm both wordings.
- [ ] Inference: Redis never links the stored credentials read on 13 Dec to the GitHub tokens used on 14 Dec (separate sentences). The Piece says 'we infer' and the diagram draws that edge dashed ('link not stated'). The editor's angle states the chain as fact; the Source does not.
- [ ] The report gives days, not times, for the attack (13, 14, by 15 Dec). The Piece says we infer they are UTC because the report's own updates are stamped UTC. Only the timestamps 15 Dec 04:55, 16 Dec 16:14, 16 Dec 18:00 and 17 Dec 23:26 UTC are given.
- [ ] The 'job logs or files committed to temporary branches' wording applies to the PUBLIC repositories' workflows, which never ran. The internal workflows 'exposed credentials in job output and, in some repositories, wrote them to files'. Check that the Piece keeps these apart.
- [ ] Quote 'These are safe to use, and you do not need to roll back, pin, or reinstall any version because of this incident': the antecedent of 'These' is unclear. The Piece renders it as 'Its reviewed releases'. Check against the 17 Dec 'What you need to do' text.
- [ ] Diagram node 'Systems that run Redis Cloud databases (not reached)' combines 'we found no attacker access to the systems that run customer databases' with the Redis Cloud bullet. The report does not label the 26 entry-level databases as Redis Cloud; the Piece avoids saying so.
- [ ] 'Docker Hub review window' end 15 Dec 04:55 UTC: the start of the window is not stated.
- [ ] Terraform: '52 comparisons' (13 files x signed checksum, Terraform Registry record, OpenTofu Registry record, rebuild) is our arithmetic, labelled ours. The report names no platforms for the 13 archives.
- [ ] The GitHub fork-approval docs are cited only as one documented gate of this kind. Redis does not name the setting that held the nine repositories' workflows, and the Piece says so.
- [ ] Key URLs taken from Redis's APT and RPM install pages: old https://packages.redis.io/gpg, new https://packages.redis.io/keys/deb and https://packages.redis.io/keys/rpm. Fingerprints deliberately omitted (gitleaks risk); the Piece points Readers to the pages to check them.
- [ ] The Source was read through a fetch agent; I could not read the HTML myself. The report's headings have no confirmed anchor ids, so its links use the plain URL; the install-page links use #signing-key-change, which the agent reported from those pages' tables of contents. Verify every quoted phrase against the live page.
- [ ] Follow-up queries: all six are answered from first-party material. 'How did attackers get redis github tokens' is answered by saying Redis does not say. Gaps left unanswered and named in the Piece: initial access, the name and operator of the test-results service, token scopes, which credentials leaked, whether the 9 are in the 208, backup encryption, tier name, release-pause end date.
- [ ] Word count is estimated (~2,450); the word-count command was blocked.

**Fact-checker could not confirm:**
- [ ] Sources read via web-fetch agent (no direct WebFetch; curl denied); quotes checked item by item, not against raw HTML
- [ ] Blog report heading anchor ids not visible; links use plain URL
- [ ] #signing-key-change anchor on APT/RPM pages read from page metadata TOC, not rendered HTML
- [ ] RPM page: https://packages.redis.io/keys/rpm appears in install steps, not inside the #signing-key-change section the link targets
- [ ] Unlinked general explanation of how GitHub workflows/tokens work ('In operator terms' paragraph) is background, not sourced
- [ ] Word count not measured (no word-count tool); page bytes within limit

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

- Fixed: TL;DR: 'moved package signing to separate APT and RPM keys held in AWS KMS' -> 'created separate APT and RPM signing keys, with signatures generated in AWS KMS' (report: 'We are improving our security posture further by generating signatures in AWS KMS')
- Fixed: H2 and body: 'now signs ... held in AWS KMS' / 'Redis now signs in AWS KMS' -> 'generated in AWS KMS' / 'Redis says it is generating signatures in AWS KMS'
- Fixed: Diagram Pkg node: 'new keys in AWS KMS' -> 'new separate keys'
- Fixed: TL;DR + diagram: 'Redis Cloud databases were not reached' -> Redis 'found no attacker access to the systems that run customer databases' (source wording; no Redis Cloud label)
- Fixed: 'Its reviewed releases "are safe to use..."' misattributed to Redis Software; 'These' = all Redis software releases across listed products
- Fixed: Modules table row: 'every file in module storage' -> 'every file written to module storage in the incident'
- Fixed: Cost list: backup storage key was disabled, not rotated
- Fixed: Support guidance scoped to Redis Cloud backups, wording 'include your subscription and database IDs in a support request'
- Fixed: Removed unsourced 'Redis's GitHub audit' attribution for the Terraform repo check
- Fixed: Quote 'As a precaution we replaced the package signing keys.' had period inside; source sentence continues
- Fixed: 'Keep APT signature verification on' credited to Redis as 'keep APT signature verification enabled'
- Fixed: Checklist step 'Gate workflows from outside contributors' -> 'Require approval before untrusted workflows run' (Redis does not name the setting)
- Fixed: Grammar: 208/nine sentence split
- Fixed: Sources title: AWS page H1 is 'Asymmetric keys in AWS KMS'
- Fixed: Sources title: GitHub page H1 is 'Approving workflow runs from forks'
- Removed: 'Redis's GitHub audit' (source does not say which audit confirmed the workflow was not pushed to the provider repository)

</details>

### Not drafted

- none

<details><summary>Leads the editor rejected</summary>


</details>

## Run 20261221-042839

### Netflix's AI agent sandbox: how it secures agents where they run

`content/explainers/infrastructure-cloud/netflix-ai-agent-sandbox.md` · case-study · 2400 words · fact-checker: 58 claims checked, 17 fixed, 0 removed

**Asked for** (`make write`):
- Link: `https://netflixtechblog.com/isolating-observing-and-controlling-ai-agents-c8f6e4c505e7`

**Aim** ([query-first](../../../docs/editorial/query-first-guide.md)): does the page answer these?

- Primary query: netflix ai agent sandbox how it works
- Follow-up queries:
  - how to sandbox ai coding agents with bubblewrap and seatbelt
  - ai agent proxy inject credentials so agent never holds them
  - central policy control plane for ai agents http method path graphql
  - why deny by default allowlist fails for ai agents approval fatigue
  - os-native sandbox vs vm for ai coding agents
  - harness-native sandbox claude code codex vs platform sandbox
- Gap: The top results cover pieces of this in isolation. Anthropic's sandbox-runtime, Docker and Zed describe the OS-level wrapper. Infisical, Permit.io and LangSmith describe credential-injecting proxies. NVIDIA and Arcjet argue for default-deny in the abstract. None shows how one company joins all of these across a fleet: sandbox, MITM proxy, identity attachment, collector, management server and control plane, with what each part holds and what the agent can still reach. None reports what failed in practice either: deny-by-default turning into an ever-growing allowlist, learn mode, approval prompts, escalation zones, and an opt-out that led to targeted sandbox settings. The only copy of the Netflix post in the results is on an aggregator.
- Artifact: A control-plane versus data-plane diagram in Mermaid, redrawn from the post. The data plane, on the host, runs from the agent process inside the bubblewrap or seatbelt sandbox, with its own network, filesystem and procfs, to the MITM proxy, which attaches identity and enforces L4/L7, TLS and DNS policy, and on to internal services. The control plane covers the management server, the central collector and the policy control plane with its YAML/JSON protobuf policies. Each part is labelled with what it holds (credentials, identity, policy) and the blast radius if the agent is compromised. Links go to the post's sections.

**Drafter asks you to check:**
- [ ] The Lead page and its Medium mirror returned HTTP 403 to fetches. The post was read through the netflixtechblog.com RSS feed's content:encoded (full text, pubDate 15 Dec 2026 18:05 GMT). Check every claim against the post as published.
- [ ] Quotes to check character for character: "effectively unbounded"; "When agents act on a developer’s behalf, they inherit that trust without the judgment the developer would bring." (curly apostrophe as in the feed); "It has a unique identity"; "Its activity is observable fleetwide"; "are enforceable fleetwide"; "in the runtimes where agents are already running"; "one control among several rather than the only one"; "meeting agents where they are"; "days or weeks".
- [ ] The section links could not use anchors: the feed HTML has no id attributes on headings, so every Lead link points to the post itself. Add section anchors from the live page if Medium exposes them.
- [ ] Paraphrases close to the Source to check: the three reasons for rejecting harness-native sandboxes; OpenShell's 'very similar architecture' and the timing reason; the mTLS certificate brokering example; 'migration stays possible, return not yet clearly justified'; zones (networkless, full_network, /usr/bin/git, `sandbox escalate` likened to sudo); 'mostly moved away from the mechanism at scale'; the platform enforcing 'quickly and everywhere', with only controls that prove useful rolled out.
- [ ] Inferences labelled 'we infer' to confirm the Source does not contradict: the proxy presents a per-agent mTLS client certificate; the sandbox trusts a CA the proxy controls; the management server runs on the same host; the proxy is the collector's main source; anything the sandbox profile exposes stays within a compromised agent's reach. The diagram's 'terminate' edge from the policy control plane to the management server is also ours: the post says the control plane can terminate an agent but does not give the path.
- [ ] The blast-radius labels in the diagram ('If compromised: ...') are our inference, and the diagram title says so. Confirm the 'Holds:' labels match the post: agent holds no valid credentials; proxy holds the identity; control plane holds per-agent policy; collector holds activity records.
- [ ] The TL;DR says 'learn mode, live approvals and escalation zones all failed'. The post says learn mode did not fix the allowlist problem and that Netflix 'mostly' moved away from zones. Check that 'failed' is fair for both.
- [ ] The ticket-filing GraphQL example in Step 3 is labelled as ours, not Netflix's.
- [ ] Supporting first-party facts: bubblewrap builds its sandbox from user namespaces without root (README #user-namespaces); Anthropic sandbox-runtime uses bubblewrap on Linux and sandbox-exec with generated Seatbelt profiles on macOS (#how-it-works). The Codex sandboxing link (learn.chatgpt.com) is the post's own link and was not read. github.com/NVIDIA/OpenShell now redirects to ai-openshell/openshell (now in the CNCF); the post's NVIDIA URL is kept.
- [ ] The post links seatbelt to theapplewiki.com, which is not first-party, so seatbelt is described only in Netflix's and Anthropic's words.
- [ ] published and reviewed changed on disk to 2026-12-18T10:00:33+05:30 while drafting, presumably a Gap Day from make daily. Left as found.
- [ ] related: [openshell, composio-credential-isolation] was added to the frontmatter, and the body links /infrastructure-cloud/openshell/.

**Fact-checker could not confirm:**
- [ ] Section anchors: live post page and Medium mirror return 403 and the feed HTML has no heading ids, so links still point at the post itself
- [ ] Post read via RSS content:encoded, not the live page
- [ ] Codex sandboxing page loads, but its content was not checked in depth
- [ ] GitHub redirect status for github.com/NVIDIA/OpenShell not verified directly; page served is ai-openshell/openshell
- [ ] published/reviewed 2026-12-18 left as found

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

- Fixed: TL;DR: proxy 'handles every connection' -> handles its L4/L7, TLS and DNS traffic (post never says all traffic goes through proxy)
- Fixed: TL;DR: 'learn mode, live approvals and escalation zones all failed' -> allowlists kept growing even with learn mode; Netflix has mostly moved away from zones
- Fixed: Diagram: 'every connection' edge -> 'network traffic'; title and intro now mark terminate path and proxy-to-collector edge as our inference
- Fixed: 'A dedicated platform would guarantee all three' now linked to the post
- Fixed: 'Netflix runs most agents' -> 'By default Netflix runs agents' (post gives no share)
- Fixed: 'None of those can be cross-compiled' -> post says only the macOS and iOS apps can't be
- Fixed: OpenShell: dropped 'NVIDIA's' (not in post); timing -> 'none of the projects Netflix knew of were mature'; 'key authentication method' -> 'critical authentication primitive'
- Fixed: 'prefers a cheaper product when it reaches impact faster' -> prefers a product every time it is cheaper than what Netflix could build
- Fixed: Claude Code wrapper 'start the sandbox first' -> 'include sandbox startup'; 'does not care what runs inside' -> 'workload-agnostic'
- Fixed: Labelled 'we infer': procfs gloss; proxy as agent's only route out
- Fixed: Collector: 'connected to / asked for / allowed' is the post's test of fleetwide observability, not the collector description; added 'for introspection'
- Fixed: Allowlists: 'workload owners' -> 'owners of agentic workloads'; approver not named in post; 'people chose approve' -> 'most people'; interruption wording per post
- Fixed: Zones: definition per post ('named sets of policy boundaries'); 'as ambiguous and broad'; confusion passed 'to the human'; quote 'from this mechanism'; 'failed' -> 'fell short'
- Fixed: 'owners write no policy at all' -> security no longer relies on owners to author and maintain policy
- Fixed: Evidence: 'two designs retired' -> deny-by-default abandoned, zones mostly dropped
- Fixed: Next steps: wording per post ('frictionless ... meaningfully reducing risk'); OpenShell migration sentence now linked ('remains a possibility')
- Fixed: Sources: Codex page title is 'Sandbox, ChatGPT Learn'; OpenShell listed as moved to ai-openshell/openshell (CNCF)

</details>

### Not drafted

- none

<details><summary>Leads the editor rejected</summary>


</details>

## Run 20261221-043743

### GitHub Copilot deprecates Kimi K3 and MAI-Code-1.1-Flash on Dec 18

`content/bulletins/github-copilot-kimi-k3-mai-code-deprecation.md` · bulletin · 240 words · fact-checker: 18 claims checked, 4 fixed, 1 removed

**Publish within 72 hours of the Lead's date**, by 2026-12-22 00:48 IST (`lead_published` plus 72 hours). A Bulletin is never moved to a Gap Day: past that time it is stale, so delete it (`git rm`) instead of releasing it.

Source: https://blog.github.com/changelog/2026-12-18-github-copilot-models-deprecated-on-december-18-2026/ · beat `cloud-and-developer-tools`

**Aim** ([query-first](../../../docs/editorial/query-first-guide.md)): does the page answer these?

- Primary query: github copilot models deprecated december 18 2026
- Follow-up queries:
  - kimi k3 deprecated github copilot replacement kimi k3.1 pro
  - mai-code-1.1-flash deprecated mai code 2 flash
  - enable mai code 2 flash copilot business enterprise model policy
  - github copilot deprecated model what happens to existing workflows
  - kimi k3 copilot deprecation date changed december 14 or 18
- Gap: Results scatter the facts across three GitHub notices (13 Nov, 17 Nov, and the 15 Dec date change) plus the 18 Dec changelog. Secondary sites still give a 14 December retirement for Kimi K3 with no successor. No result reconciles each model's final date, its successor and the admin step in one place.
- Artifact: One table, one row per model: deprecated model, notice date(s), final deprecation date (2026-12-18), suggested successor, the admin action (enable it in Copilot model policy, Business/Enterprise) and its Source link.

**Drafter asks you to check:**
- [ ] Final deprecation date 2026-12-18 for both Kimi K3 and MAI-Code-1.1-Flash, against the Source table.
- [ ] Suggested alternatives: Kimi K3 -> Kimi K3.1 Pro; MAI-Code-1.1-Flash -> MAI Code 2 Flash (exact spelling and hyphenation as in the Source).
- [ ] Copilot experiences listed: Copilot Chat, inline edits, ask and agent modes, code completions.
- [ ] Notice dates 13 and 17 November 2026, as the Source states them. The draft does not say which model each notice covered: the Source does not say it outright, though the 17 Nov URL slug names MAI-Code-1.1-Flash.
- [ ] '15 December notice' comes from the URL date of the notice the Source links as 'later moved to December 18'. The body links that GitHub notice inline. Check its date, and decide whether a second inline link is acceptable when a Bulletin cites one document.
- [ ] Follow-up query left out: 'kimi k3 copilot deprecation date changed december 14 or 18'. The Source says Kimi K3 moved to 18 December but never states the earlier date (14 December appears only in the 15 Dec notice's URL slug), so the draft does not mention 14 December.
- [ ] Follow-up query only partly answered: 'github copilot deprecated model what happens to existing workflows'. The Source says to update workflows and integrations to supported models, but it does not say what a pinned request gets after 18 Dec (an error or a fallback), so the draft makes no claim about it.
- [ ] Admin step: the Source says Business/Enterprise admins 'may need to' enable alternatives via Copilot model policies, and that an enabled model shows in the Copilot Chat model selector in VS Code and on github.com. The draft keeps 'may need to'.
- [ ] 'Nothing needs doing to remove the deprecated models' is from the Source. 'Users who never selected either model can ignore this' is marked 'we infer'.
- [ ] The Source gives no time or time zone for the deprecation, so the draft gives the date only.
- [ ] Beat: the skeleton's beat cloud-and-developer-tools was kept as given. The Tomas Eklund guide says a model platform's deprecation belongs to ai-platforms. Copilot is a developer tool, but decide whether to re-beat (that would change the author too).
- [ ] Free tags chosen: github-copilot, deprecations, ai-models.
- [ ] Why it matters is our own analysis: a pinned model is a dependency with an end date; the latest changelog sets the deadline; enable the policy before switching. Check that it does not overstate the Source's 'may need to'.

**Fact-checker could not confirm:**
- [ ] Beat: Tomas Eklund's style guide (bylines/tomas-eklund.md:83) says 'a model platform's deprecation or rate limit is Anjali Subramanian's'. This Bulletin deprecates models inside Copilot, a developer tool, so the beat could be either. I kept cloud-and-developer-tools and author tomas-eklund as given. The Author should decide whether to re-beat to ai-platforms, which would also change the author to anjali-subramanian.
- [ ] lead_published 2026-12-19T00:48:01+05:30: the Source page shows the date December 18, 2026 but no time, and the fetched copy showed no machine-readable timestamp. The date matches (18 Dec 19:18 UTC); the exact time could not be confirmed.
- [ ] The Source gives no time or time zone for the deprecation, so the Bulletin gives the date only. Confirmed the Source gives none.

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

- Fixed: What changed: removed the '15 December notice' date and its link to the 2026-12-15 changelog. The Source says only that Kimi K3's date 'was later moved to December 18'. The 15 December date came from another document's URL, and a Bulletin takes its dates from source_url. The sentence now reads 'Kimi K3's date was later moved to 18 December' and links source_url.
- Fixed: Who is affected: linked the admin model-policy sentence and the 'Nothing needs doing to remove the deprecated models' sentence to source_url. Both were true to the Source but had no link.
- Fixed: Why it matters: changed 'Enable the policy first' to 'Check the model policy first', because the Source says only that admins 'may need to' enable the alternatives.
- Fixed: description: changed 'admins enable the alternatives' to 'admins may need to enable alternatives', for the same reason. Also changed 'Switch' to 'Move' to keep the description at 149 characters, under the 150 cap.
- Removed: The '15 December' notice date. It is not in the Source: it appears only in the URL and page of the separate 2026-12-15 changelog.

</details>

### Not drafted

- `o5uesblx` reverse-replication-cutover: No draft was written, but the Source can carry the concept. content/explainers/databases-storage/reverse-replication-cutover.md is unchanged, with every TODO(author) still in place. The research is now complete, so a rerun can write the draft straight away. All facts below are first-party. Neki post: MoveTables copies the table and streams its WAL; __neki.differ_create takes a consistent snapshot on both databases; switch traffic with enable_reverse_replication briefly buffers writes and advances sequences at every switch; reverse traffic flips back without losing a write; complete cleans up the replication slots. Neki docs: Postgres 13 or later, wal_level = logical, and a primary key or NOT NULL unique index on every table. After a switch, nextval can skip ahead 'by up to 1,000 values'. Complete removes the slots and publications, after which 'you cannot switch back'. Vitess v24.0: SwitchTraffic waits up to --timeout, 30s by default; buffer window 10s, max failover 20s; a _reverse workflow is created by default; Cancel is not possible after the switch. PostgreSQL 19: 'Incremental sequence changes are not replicated', and REFRESH SEQUENCES needs a publisher on 19 or later. Slots keep WAL even when nothing is connected, and may fill the disk. max_slot_wal_keep_size defaults to -1, meaning unlimited, and wal_status runs reserved, extended, unreserved, lost.

<details><summary>Leads the editor rejected</summary>

- `onnrpmky`: Brief rejected on freshness. shopify-overexposed does teach the lesson (allow only global unicast). But TerriaJS's own advisory GHSA-r86g-382c-jjp2 was published 2026-11-11, and the repo was archived the same day; only the Advisory Database copy is new (18 Dec). Too old for a Bulletin, judged from the document's own date.
- `l32a5p2c`: Fails freshness: zserio's repository advisory dates from 2026-07-08 and NVD from 2026-12-02. Only the Advisory Database copy is dated 18 Dec. No live Explainer teaches it.
- `ued56ezp`: GitHub Apps OIDC workload federation (public preview) is a technical change, but no live Explainer teaches keyless/federated CI credentials (redis-github-actions-credential-breach is still a draft). So it is a Bulletin, and kf5zfi6a is fresher (19:18 vs 19:13 UTC).
- `bzfpcwau`: GitHub status page: push and LFS errors from 19:55 to 20:13 UTC, caused by a network change to curb abusive traffic, then rolled back. The cause is one sentence and no live Explainer teaches the lesson. It is a status update, not a root-cause report.
- `w55x64s2`: APNIC measurement research post, not an event at a named system and not a product change. No Brief/Bulletin.
- `3dkl2gou`: Netflix semantic-ID generative recommendation: the Source returned 403 on netflixtechblog and on Medium, so its mechanism could not be confirmed. Not an event (no Brief/Bulletin). Retry as an Explainer once readable.
- `npzwa5a7`: Netflix GenAI request observability: Source 403 on every route, so mechanism unverified. Considered as a distributed-systems Case Study.
- `mni7b6jg`: Government policy (EU search data-sharing mandate): out of scope.
- `4woeg3fo`: Diffio's CUDA-graph capture report on the PyTorch blog: one team's debugging story (16.445 s to 12.916 s), not a product change. No live Explainer, and too narrow for a Concept.
- `rrkrjnor`: AWS monitoring how-to for RDS for Db2: marketing/how-to with no event or design change.
- `466aew3m`: Research announcement (Gemini proof discovery), not a technical change or architecture.
- `lgthnrpw`: Kubernetes v1.38 defaultUser/user ownership fields (AtomicWriteVolumeUserFields, beta) is a narrow API change and no live Explainer teaches it. Bulletin-eligible but older than kf5zfi6a; too thin for an Explainer.
- `sx3u4ekg`: GitHub AI Scan PQC alerts: the Lead URL returns 404. It is a feature launch, and a Brief would need to be read in full against hybrid-post-quantum-key-exchange.
- `7e4govjg`: APNIC RoCE single-switch post: not an event, and the live small-gpu-cluster-inference-network already covers the idea.
- `pvw7a24a`: Partnership announcement (Xet-optimized images) with no live Explainer on chunk dedup. Not a Brief.
- `tm77hs5z`: Custom CodeQL queries how-to: no event, and no architecture for an Explainer.
- `uqu4hs2t`: vLLM Ascend async EPLB has strong mechanism, but expert-parallelism already teaches replicating hot experts/EPLB, and ai-ml-systems is the thickest Vertical.
- `t4spm5gy`: Go vs Rust is a genuine Comparison with good dimensions, but it is a vendor post with unverified third-party numbers on a crowded SERP. The databases-storage pick serves Vertical balance better.
- `lsnphtpx`: Cloudflare crawler-waste study has rich numbers (32% redundant, 304 rates), but it is measurement rather than one named architectural idea, and apis-networking is already thick.
- `23iwr47w`: AccessMRF (DuckDB-Wasm over Frozen DuckLake): mixed mechanism, no performance numbers, promotional framing. It overlaps ducklake-lakehouse-format.
- `lgra265x`: Aurora cluster groups preview: the page body did not render (navigation only), so its mechanism could not be confirmed.
- `kf5zfi6a-alt-zmy36t65`: zmy36t65 (separate Copilot Mobile policy) is a Bulletin-eligible admin-policy change, but older than kf5zfi6a and thin.

</details>


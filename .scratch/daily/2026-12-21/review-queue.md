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


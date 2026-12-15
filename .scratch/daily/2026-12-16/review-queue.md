# Daily review queue, 2026-12-16

Drafted by `make daily` (ADR-0009) or `make write` (ADR-0021). Every Piece is `draft: true` and unverified. First tick each draft's self-edit boxes while you read it, before you verify ([the checklist](../../../docs/editorial/self-edit-checklist.md)): they check the writing, not the facts, and the self-edit does not replace verification. Then a Reviewer verifies every claim against its Source and writes their id (site.yaml's `reviewers`) in the draft's `Reviewer: __` line, and the Author releases the drafts each Reviewer verified with `make release REVIEWER=<that id>` (ADR-0012, ADR-0021; while site.yaml lists no Reviewer, the Author verifies and releases without `REVIEWER=`): it sets `verified:`, removes `draft: true` and keeps each Publication Day. Ticked self-edit boxes never stand in for `verified:`. When you finish a draft, replace the `__` in its `Minutes spent: __` line with the whole minutes you spent on it, reading and checking included (Phase 0, ADR-0015; `make minutes` totals them). The Minutes spent line only logs your time: it never stands in for `verified:`.

## Run 20261215-184622

### ChatGPT Skydive usage limits: 2.7 to 25 hours a week on Mac

`content/bulletins/openai-skydive-chatgpt-mac-computer-use.md` · bulletin · 249 words · fact-checker: 26 claims checked, 5 fixed, 0 removed

**Asked for** (`make write`):
- Topic: `Everyday AI & Agents`

**Publish within 72 hours of the Lead's date**, by 2026-12-17 13:30 IST (`lead_published` plus 72 hours). A Bulletin is never moved to a Gap Day: past that time it is stale, so delete it (`git rm`) instead of releasing it.

Source: https://openai.com/index/meet-skydive/ · beat `ai-platforms`

**Aim** ([query-first](../../../docs/editorial/query-first-guide.md)): does the page answer these?

- Primary query: chatgpt skydive usage limits
- Follow-up queries:
  - how does openai skydive work live video feed
  - skydive default vs fastest speed pro 500
  - who can use chatgpt skydive eea uk business premium
  - skydive action review stop escape safety
  - does skydive store screen recordings
  - skydive windows release date
- Gap: Top results either mix Skydive up with unrelated products or give conflicting coverage on plans (some say Plus gets it later; OpenAI's page lists only Pro and Business Premium). OpenAI's Pro help pages give no hours. Nothing puts the per-plan weekly Skydive hours, the speed tier each plan gets, and the region and platform limits in one table from the first-party page.
- Artifact: Limits table with one row per plan (Pro 100, Pro 200, Pro 500 Default, Pro 500 Fastest, Business Premium). Columns: speed tier, Skydive hours per week if the whole allowance goes to it (5 / 10 / 25 / 2.7 / 5 h/week), and availability (macOS only; Pro excluded in EEA/UK/Switzerland; Business Premium global). Each value is linked to openai.com/index/meet-skydive/.

**Drafter asks you to check:**
- [ ] Date: the page shows only 'December 14, 2026', with no time or time zone; lead_published 2026-12-14T13:30:00+05:30 kept as given, and the body says '14 December 2026' only.
- [ ] Weekly hours per plan if the whole allowance goes to Skydive: Pro 100 = 5, Pro 200 = 10, Pro 500 Default = 25, Pro 500 Fastest = 2.7, Business Premium = 5 (the page's usage list).
- [ ] Tier per plan: the page says all users with access get Default and Pro 500 also gets Fastest; Default for Pro 100, Pro 200 and Business Premium is read from that.
- [ ] Speeds: 17x faster on Default and 26x on Fastest, compared with GPT-6.1 Terra on the Fast tier in existing computer use.
- [ ] Availability: rolling out in the ChatGPT desktop app for macOS to all Pro users outside the EEA, UK and Switzerland, and to all Business Premium users globally; Windows and Pro users in those regions get it 'soon' (the one quote), with no date.
- [ ] Usage draws on the existing ChatGPT and Codex limits 'when taking an action or while it's listening'; the linked Help Center article (help.openai.com/articles/20001745) was not read, so how listening time is counted is left out.
- [ ] Stop and review: on-screen stop button, Escape twice, or the start shortcut; pauses for review before actions such as sending a message or permanently deleting files.
- [ ] Data: the page says screen images, video and audio are never stored, and also that a transcript, a text summary of the screen and an action record may be kept if safety checks flag a concern; the draft reports both, so check the wording.
- [ ] We-infer line: Fastest uses Pro 500 hours about nine times faster than Default (25 / 2.7 = 9.3).
- [ ] Action: 'update your ChatGPT desktop app for Mac to the latest version'.
- [ ] Plus is not on the page and the draft does not mention it.
- [ ] No Explainer linked: content/explainers/apis-networking/skydive-network-topology-analyzer.md is a different product.

**Fact-checker could not confirm:**
- [ ] check-page.sh not run: Bash permission denied in this session; word count (~249) and build checks unverified
- [ ] Brief said 'no author' but bulletin guide/site.yaml map ai-platforms to anjali-subramanian (byline-area fails without it); author kept
- [ ] Source shows date only ('December 14, 2026'), no time or zone; lead_published time kept as given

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

- Fixed: description: 'spends shared ChatGPT and Codex limits' -> 'draws on existing ChatGPT and Codex limits' (Source: 'existing ChatGPT and Codex usage limits'; no shared pool stated)
- Fixed: What changed: 'spends shared ChatGPT and Codex usage limits' -> 'draws on existing ChatGPT and Codex limits'
- Fixed: Why it matters: 'Skydive and Codex share one allowance' -> 'Skydive spends Codex's limits too' (Source does not say one pool)
- Fixed: Who is affected: the retention sentence ('may keep a transcript, screen summary and action record') was unlinked; now links the Source
- Fixed: Trimmed two words to hold the 250-word cap after the edits (~249 by builder counting rules)

</details>

### Not drafted

- none

<details><summary>Leads the editor rejected</summary>


</details>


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


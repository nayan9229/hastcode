# 02: Phase 0 minutes log

**What to build:** For 14 days the Author logs how long verification takes, so the Bulletin limit rests on a measured pace (ADR-0015, Phase 0). Every draft in the review queue `make daily` writes carries a "Minutes spent: __" line the Author fills in. A read-only command reads every review queue and prints the minutes per day and the average over the last 14 days, and lists drafts whose line is still blank (never guessed). The runbook explains it in plain steps. Spec: `../spec.md` (stories 48–49, "Phase 0"); research `docs/research/tech-news-section.md` §3.3–§3.4.

**Blocked by:** None (can start immediately)

**Status:** ready-for-agent

- [ ] Daily review-queue seam test: each drafted Piece (Explainer and Brief) in a fixture run gets one "Minutes spent: __" line, beside its self-edit boxes
- [ ] Test: on fixture queues, the command prints minutes per day and the 14-day average; a blank line is reported by file, and a day with blanks says its total is incomplete
- [ ] The line never stands in for `verified:` and the queue says so
- [ ] Runbook §4 Step 2 says to fill the line, and a short Phase 0 section says how to read the total and when the 14 days end
- [ ] README lists the command and the seam
- [ ] `make test` passes

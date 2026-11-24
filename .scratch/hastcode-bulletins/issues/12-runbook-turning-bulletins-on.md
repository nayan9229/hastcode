# 12: Runbook: turning Bulletins on

**What to build:** The Author has one plain, copy-paste place to run Bulletins. The runbook gains a Bulletins section: what a Bulletin is in two lines; the two gates before going live (the lawyer's written answer on IT Rules Part III, covering Briefs and Bulletins; the end of the 14-day Phase 0 log) and where each answer is recorded; how to fill `owner_name` and turn `bulletins_enabled` on; how a Bulletin is drafted, verified and released (and why `make release` may refuse one); and the weekly check (minutes a day from the Phase 0 command, share of Bulletins indexed in Search Console, their Top stories and Discover impressions, ad income per section) with the trigger for asking for two a day (four good weeks after 90 days, research §3.8). ADR-0010 and ADR-0012 get a one-line pointer to ADR-0015. Spec: `../spec.md` (stories 50, 58–59).

**Blocked by:** 05 (Separate daily count and release), 06 (Section, feed and sitemaps), 10 (`make daily` drafts Bulletins), 11 (Owner on About; policy pages)

**Status:** ready-for-agent

- [ ] Runbook Bulletins section covers every item above in plain words, with exact commands
- [ ] The weekly check lists each number, where to read it, and the "good" threshold from research §3.8
- [ ] ADR-0010 and ADR-0012 point to ADR-0015
- [ ] README links the runbook section from the Bulletins documentation
- [ ] Every command named in the runbook exists (checked by running its help or dry-run form)

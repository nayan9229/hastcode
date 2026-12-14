# 13: Turn Bulletins on

**What to build:** The Author makes Bulletins live, once both gates in ADR-0015 are met. Only the Author can do this: it rests on a lawyer's answer, the Author's own verification log, and the Author's Release and Publish.

**Blocked by:** 02 (Phase 0 minutes log), 09 (Starting Bulletin Sources), 12 (Runbook: turning Bulletins on)

**Status:** ready-for-human

- [ ] Lawyer's written answer received on whether IT Rules 2021 Part III applies to Briefs and Bulletins; date and outcome recorded in a Comments note here. If it applies, the duties it lists (informing the Ministry, a Grievance Officer shown on the site, a self-regulating body, monthly compliance reports) are done or ticketed before going on
- [ ] Phase 0 complete: 14 days logged; the 14-day average minutes recorded here
- [ ] `owner_name` filled in `site.yaml`
- [ ] `bulletins_enabled` turned on; first Bulletin drafted by `make daily`, verified, released and Published; the date recorded here
- [ ] First weekly check done and recorded

## Comments

**2026-11-24, what the build needs from the Author.** Tickets 01 to 12 are resolved on `integration/bulletins` (checked at `66f6118`); Bulletins are built and switched off. The steps are in runbook §7, "Bulletins: turning them on and running them". Besides the two gates above:

1. **Fill `owner_name`** in `site.yaml` with the AdSense account holder's name (runbook §3, "Put the owner's name on the About page"). While it is blank every build warns `owner-name` and About has no "Who is behind HastCode" section; once `bulletins_enabled` is true, a Production build fails on it.
2. **Turn `bulletins_enabled` on** after both gates: change it to `true` and commit `site.yaml` alone (runbook §7, "Turn them on"). No test needs changing. `go run ./cmd/release -bulletin-allowance` should then print `1`.
3. **Run the first real `make intake` with `GITHUB_TOKEN` set.** No run has had the token yet: the 2026-11-24 live run (ticket 09) had none, so the GitHub Advisory Database, Node.js releases and Kubernetes releases were never read. Check that the Advisory Database lists reviewed high or critical Leads, then add the per-beat counts to ticket 09's Comments and tick its live-run box.
4. **Decide two Source questions from ticket 09's Comments.** (a) AWS Security Bulletins was left out because the AWS Site Terms grant only personal, non-commercial use and bar robots; the same terms govern AWS Architecture Blog, AWS Database Blog and AWS Health Dashboard, already in the Watchlist. Keep them or remove them; to add AWS Security Bulletins, the entry is ready to paste in ticket 09. (b) GitHub Changelog was kept on the reading that reading the RSS feed GitHub offers is subscribing, not scraping under GitHub's Acceptable Use Policies §7. Confirm that reading, or remove the entry and choose another cloud and developer tools Source from research §2.2.

**2026-12-14, the two gates are lifted (news-desk ticket 02).** ADR-0020 (`docs/adr/0020-bulletins-cover-technical-changes-and-publish-without-the-two-gates.md`) drops the lawyer's answer and Phase 0 as conditions for turning Bulletins on; the lawyer question stays in runbook §7 as advice. Turning Bulletins on is now tracked by `.scratch/hastcode-news-desk/issues/13-author-turns-bulletins-on.md`. This ticket's checklist is the Author's and is left as it is.

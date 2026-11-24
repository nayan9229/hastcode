# 05: Separate daily count and release

**What to build:** A Publication Day may hold at most two Explainers and Briefs plus at most one Bulletin (ADR-0015, amending ADR-0010). The `publish-pace` rule counts the two buckets separately (error in Production, warning in Preview, as now); a Bulletin never fills an Explainer slot. `make release` mirrors both caps and, when a day is over either, names the files. It refuses to move a Bulletin to another day (Bulletins, like Briefs, are never backfilled to a Gap Day, ADR-0012), and refuses Bulletins while `bulletins_enabled` is off. A new read-only query on the release command prints today's Bulletin allowance for `make daily`: 0 while the switch is off or when today already has a Bulletin, live or drafted; otherwise 1. Spec: `../spec.md` (stories 29–33; "Pace", "Release", "Daily allowance").

**Blocked by:** 03 (Tracer: one draft Bulletin, end to end)

**Status:** ready-for-agent

- [ ] Build-seam tests: two Explainers/Briefs plus one Bulletin on a day passes; a second Bulletin fails in Production and warns in Preview; three Explainers/Briefs still fail; a Bulletin does not count toward the two
- [ ] Release-seam tests: a day over either cap is refused with the files named; Redate of a Bulletin is refused; with the switch off, Bulletins are refused and other drafts still release
- [ ] Release-seam tests for the allowance query: switch off → 0; today has a live or drafted Bulletin → 0; otherwise → 1; it never writes anything
- [ ] Gap Day arithmetic ignores Bulletins (a day with one Bulletin is still a Gap Day for Explainers)
- [ ] README (release, pace) updated; `make test` passes

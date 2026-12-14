# 13: The Author turns Bulletins on

**What to build:** Nothing is built. The Author makes Bulletins live: sets the switch in the site configuration, releases the first verified Bulletin and publishes. Only the Author does this (ADR-0015, ADR-0020). It replaces the "turn Bulletins on" ticket of the Bulletins feature, whose checklist still names the two gates ADR-0020 lifted.

**Blocked by:** 02 (Bulletins cover technical changes), 08 (all five bylines credited), 12 (the site is being crawled)

**Status:** ready-for-human

- [ ] Ticket 12's weekly notes show "Discovered – currently not indexed" falling
- [ ] The owner's name is filled in: with the switch on, a blank name fails a Production build
- [ ] A Preview shows one draft Bulletin per beat with its byline, "(house byline)" and its Source, and each byline's page
- [ ] The runbook's "Turning Bulletins on" has been followed
- [ ] The lawyer question in the runbook has been sent, or the Author notes here that it has not (advised by ADR-0020, not required)
- [ ] The switch is on, the first Bulletin is verified, released and published, and the Bulletins section is on the live site
- [ ] No agent sets the switch, verifies, releases or publishes

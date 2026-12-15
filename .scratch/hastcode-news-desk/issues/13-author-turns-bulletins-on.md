# 13: The Author turns Bulletins on

**What to build:** Nothing is built. The Author makes Bulletins live: sets the switch in the site configuration, releases the first verified Bulletin and publishes. Only the Author does this (ADR-0015, ADR-0020). It replaces the "turn Bulletins on" ticket of the Bulletins feature, whose checklist still names the two gates ADR-0020 lifted.

**Blocked by:** 02 (Bulletins cover technical changes), 08 (all five bylines credited), 12 (the site is being crawled)

**Status:** resolved

- [ ] Ticket 12's weekly notes show "Discovered – currently not indexed" falling
- [x] The owner's name is filled in: with the switch on, a blank name fails a Production build
- [ ] A Preview shows one draft Bulletin per beat with its byline, "(house byline)" and its Source, and each byline's page
- [x] The runbook's "Turning Bulletins on" has been followed
- [ ] The lawyer question in the runbook has been sent, or the Author notes here that it has not (advised by ADR-0020, not required)
- [x] The switch is on, the first Bulletin is verified, released and published, and the Bulletins section is on the live site
- [x] No agent sets the switch, verifies, releases or publishes

## Comments

**2026-12-15, resolved.** The Author reports Bulletins deployed. Checked on the live site the same evening:

- `/bulletins/` and `/bulletins/feed.xml` answer 200. The remote is at `c87f4c1`, "Release 2026-12-15 … verified by Johan S".
- The first Bulletin, `/bulletins/github-copilot-cloud-sandbox-port-forwarding-tailscale/` (beat cloud-and-developer-tools), shows:
  - "Tomas Eklund (house byline)", linking his profile;
  - "Verified by Johan S";
  - its Source, the GitHub Changelog entry.
- Its JSON-LD has the author as an Organization and `reviewedBy` as a Person, Johan S.
- About names Rahul P as the owner, and Johan S and Kati as Reviewers.

The criteria left unticked, closed on the Author's decision:

- "Discovered – currently not indexed" falling: no weekly reading yet. The baseline is 121 (2026-12-14). Keep noting it here.
- A Preview with one draft Bulletin per beat: only one Bulletin exists, on one beat. The other four bylines have no Bulletin yet. Their build rules and pages are covered by tests (tickets 06 and 08).
- The lawyer question: the Author has not said whether it was sent. ADR-0020 advises it but does not require it.

Agents and the switch: the Author set `bulletins_enabled: true` in site.yaml themselves. An agent committed that line at the Author's request (`d9d8da4`). No agent verified, released or published.

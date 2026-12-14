# 01: The fifth Bulletin beat becomes "standards and protocols"

**What to build:** Everywhere a Bulletin's beat is named, checked or chosen, the fifth beat is "standards and protocols" and "standards and regulation" no longer exists (ADR-0020). A Bulletin skeleton, the chooser's choice, the Source Watchlist, the build's beat check, the template and the writing guide all agree. One mechanical change, landed together so nothing is left on the old name.

**Blocked by:** None (can start immediately)

**Status:** ready-for-agent

- [ ] Build seam: a Bulletin tagged with the new beat builds; one tagged with the old beat fails, and the error names the five valid beats
- [ ] Skeleton seam: a Lead from a Source on the renamed beat gets the new beat tag
- [ ] The beat list has one Go source of truth; each copy (the daily script's schema, the chooser's instructions) carries the new name and still points at it
- [ ] Watchlist Sources on the old beat are moved; a Source that only carried regulators' decisions or government policy is removed, and the ticket's comments list which
- [ ] Bulletin template, Bulletin writing guide, README and runbook use the new name; no file outside ADR-0015, ADR-0020 and closed tickets still says "standards and regulation"
- [ ] `make test` passes

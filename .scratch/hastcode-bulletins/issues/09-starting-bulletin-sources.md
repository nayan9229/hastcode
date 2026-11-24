# 09: Starting Bulletin Sources

**What to build:** Intake lists Bulletin Leads across all five beats from the starting Sources the Author approved (grilling Q13): CISA KEV, GitHub Advisory Database (reviewed), Chrome Releases, AWS Security Bulletins (security); GitHub Changelog (cloud and developer tools); the release feeds already in the Source Watchlist for Go, Node, Python, Kubernetes and the like, reused (OS, browsers and runtimes); one official AI-platform changelog chosen from research §2.2 (AI platforms); IETF Last Call and EU Digital Strategy (standards and regulation). Before each is added, its terms of use are read from its own page and recorded in its `terms` note, with the date; a Source whose terms forbid this use is left out and named in the ticket. Spec: `../spec.md` (stories 40–41, 46).

**Blocked by:** 07 (`make lead KIND=bulletin` and the Source Watchlist), 08 (Intake reads CISA KEV and GitHub Advisories)

**Status:** ready-for-agent

- [ ] Each starting Source is in the Source Watchlist as kind `bulletin` with its beat and a dated `terms` note quoting or citing its own terms page; reused runtime feeds gain a beat without changing how they feed Briefs
- [ ] The AI-platform changelog is named, with why it was chosen and its terms
- [ ] Any Source left out is listed in a Comments note with the reason
- [ ] One live, read-only `make intake` run lists at least one Bulletin Lead per beat that had new items; the counts are recorded in a Comments note (no Piece is drafted)
- [ ] The watchlist check passes; `make test` passes

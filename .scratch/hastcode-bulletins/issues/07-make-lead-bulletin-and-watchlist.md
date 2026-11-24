# 07: `make lead KIND=bulletin` and the Source Watchlist

**What to build:** The Author can turn a Lead into a Bulletin by hand. The Source Watchlist accepts a `bulletin` kind, a `beat` per Bulletin Source (one of the five) and a `terms` note (where its terms of use were read and what they allow). The watchlist check refuses discovery-only hosts (Hacker News, Lobsters, Techmeme, Reddit, Google News, AP, Reuters, PTI): they never become Sources (research §2.7–§2.8). `make lead KIND=bulletin ID=…` writes a Bulletin skeleton that builds in a Preview: the three sections with hints, the Lead's `source_url`, its beat tag, the Lead's date, and `published` in India time. Briefs and Explainers pick as before; a picked Lead becomes at most one Piece. Spec: `../spec.md` (stories 19, 38, 41, 45–46; "Intake", "Lead skeleton").

**Blocked by:** 01 (India-day dates), 03 (Tracer: one draft Bulletin, end to end)

**Status:** ready-for-agent

- [ ] Intake-seam tests: a watchlist with a `bulletin` Source and a known beat loads; an unknown beat, a missing `terms` on a Bulletin Source, or a discovery-only host is refused with a plain message
- [ ] Intake-seam test: `make lead KIND=bulletin` on a Lead writes a skeleton with the three sections, `source_url`, beat tag, Lead date and `+05:30` `published`, and that skeleton builds in a Preview (unfilled hints fail a Production build like other skeletons)
- [ ] A Lead already picked cannot be picked again as another kind
- [ ] README (Intake, `make lead`) and the Makefile usage line mention `KIND=bulletin`
- [ ] `make test` passes

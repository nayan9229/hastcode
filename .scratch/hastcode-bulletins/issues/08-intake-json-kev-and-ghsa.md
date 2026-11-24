# 08: Intake reads CISA KEV and GitHub Advisories (JSON)

**What to build:** Intake can follow the two best security Sources, which publish JSON, not RSS or Atom (research §2.4, §2.10). A Source may declare a JSON format; intake reads the CISA Known Exploited Vulnerabilities catalogue and the GitHub Advisory Database and lists their items as Leads. Fixed, code-level filters only, never AI classification (ADR-0007): KEV takes every entry; GitHub Advisories takes reviewed advisories of high or critical severity in ecosystems listed in config. An item with no date is never offered as a Bulletin Lead (the 72-hour rule needs a date). Requests are polite: conditional requests from stored validators, the site's User-Agent, one Source at a time, and the GitHub token where the API uses one. Spec: `../spec.md` (stories 42–44, 47; "Intake").

**Blocked by:** 07 (`make lead KIND=bulletin` and the Source Watchlist)

**Status:** ready-for-agent

- [ ] Intake-seam tests against in-process stand-ins of both APIs (fixtures shaped like their documented JSON): items become Leads with title, URL, date and Source; the GHSA filter keeps only reviewed high/critical advisories in configured ecosystems; KEV keeps all
- [ ] Test: an undated item is not offered as a Lead; it is reported once in the run summary
- [ ] Test: a second run with validators sends a conditional request and lists nothing new on 304
- [ ] Test: a malformed JSON response is reported for that Source and the run continues
- [ ] Each API's documented rate limits and terms are cited in README, with the date read
- [ ] `make test` passes; no live request in tests

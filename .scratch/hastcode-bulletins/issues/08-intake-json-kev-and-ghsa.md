# 08: Intake reads CISA KEV and GitHub Advisories (JSON)

**What to build:** Intake can follow the two best security Sources, which publish JSON, not RSS or Atom (research §2.4, §2.10). A Source may declare a JSON format; intake reads the CISA Known Exploited Vulnerabilities catalogue and the GitHub Advisory Database and lists their items as Leads. Fixed, code-level filters only, never AI classification (ADR-0007): KEV takes every entry; GitHub Advisories takes reviewed advisories of high or critical severity in ecosystems listed in config. An item with no date is never offered as a Bulletin Lead (the 72-hour rule needs a date). Requests are polite: conditional requests from stored validators, the site's User-Agent, one Source at a time, and the GitHub token where the API uses one. Spec: `../spec.md` (stories 42–44, 47; "Intake").

**Blocked by:** 07 (`make lead KIND=bulletin` and the Source Watchlist)

**Status:** resolved

- [x] Intake-seam tests against in-process stand-ins of both APIs (fixtures shaped like their documented JSON): items become Leads with title, URL, date and Source; the GHSA filter keeps only reviewed high/critical advisories in configured ecosystems; KEV keeps all
- [x] Test: an undated item is not offered as a Lead; it is reported once in the run summary
- [x] Test: a second run with validators sends a conditional request and lists nothing new on 304
- [x] Test: a malformed JSON response is reported for that Source and the run continues
- [x] Each API's documented rate limits and terms are cited in README, with the date read
- [x] `make test` passes; no live request in tests

## Comments

**2026-11-24, resolved.** Merged as `d0d0a2d` ("Merge 08: Intake reads CISA KEV and GitHub Advisories (JSON)"); the work is `fd9dd86`, `709ffac`, `869902d`, `2910e7b`, `aa49665`, `133a9ab` and `9386ac8`. Review fix: `c412e6c` (README's KEV paragraph records cve.org's Terms of Use, since KEV Leads link CVE records there). Checked at `66f6118`: the seven `json_test.go` tests pass against `httptest` stand-ins, with any other request failing the test (`offline`): KEV lists every entry; GitHub Advisories keeps only reviewed high or critical advisories in the listed ecosystems; an undated item is never a Bulletin Lead and is reported once; a second run sends conditional requests and lists nothing on 304; a malformed body fails only its Source and the run goes on. README's "The two APIs' rate limits and terms (read 2026-11-24)" cites both; `make test` passes. Left over: the GitHub Advisory Database has not been read live. It needs `GITHUB_TOKEN`, and the 2026-11-24 live run (ticket 09) had none. The Author's first `make intake` with the token exercises it (ticket 13).

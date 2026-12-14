# 07: Style guides for the other four beats

**What to build:** A style guide each for Tomas Eklund (cloud and developer tools), Kenji Hallberg (OS, browsers and runtimes), Anjali Subramanian (AI platforms) and Devon Gallagher (standards and protocols), in the shape of Nadia Okafor's from ticket 06. Each is the byline's persona for the drafter: how it reads a first-party document, what it asks, how its Bulletins open and what they carry. Writing only; nothing a Reader sees changes until ticket 08 credits the bylines.

**Blocked by:** 06 (the security tracer, whose guide is the model)

**Status:** resolved

- [x] Four guides, each with: area, lens, voice, how a piece opens, structure, signature moves, what it avoids, how it differs, research basis
- [x] Each carries its beat's lens, query templates and artifact from the spec's table
- [x] Each "research basis" names strong first-party writing in its area that the style was drawn from, with links, the way the nine existing guides do
- [x] Each "how it differs" sets the byline against its nearest neighbours: Kenji Hallberg against Lennart Ise, Anjali Subramanian against Priya Castellan, Tomas Eklund against Kofi Lindqvist, Devon Gallagher against Callum Rook
- [x] Each opens by saying the shared house voice guide and the Bulletin writing guide win where they disagree
- [x] A style is not a person: no biography, experience, employer, credentials or "I" in any guide
- [x] Anjali Subramanian's guide rules out launch-day, pricing and model-against-model pieces; Devon Gallagher's rules out court rulings and government policy (ADR-0020)
- [x] `make test` passes (the docs tests read the editorial folder)

## Comments

**2026-12-14, implementer (branch `feat/news-desk-07-style-guides`).** Four guides in `docs/editorial/bylines/`: `tomas-eklund.md`, `kenji-hallberg.md`, `anjali-subramanian.md`, `devon-gallagher.md`, in the shape of `nadia-okafor.md`.

Proof: `TestBulletinBylineStyleGuidesHaveTheSectionsQueriesArtifactAndTableBudget` in `scripts/daily/docs_test.go` replaces Nadia Okafor's test and runs one subtest per Bulletin byline (all five). Each checks:

- the opening paragraph links the house voice and the Bulletin guide, says "follow them and fix this guide" and "not a real individual (ADR-0021)";
- the ten sections, and the beat's lens as the first line of "Lens";
- the spec's query templates, the artifact's table header(s), and the 250-word table budget naming `bulletin-length`;
- "vs {neighbour}" in "How it differs";
- the ruled-out subjects in "What this byline avoids" (Anjali: launch-day, pricing, model-against-model; Devon: court rulings, government policy);
- at least four https links in "Research basis";
- no "I" outside quotation marks, inline code and the Lens (checked to fail on a planted "I").

Biography, experience, employer and credentials are not machine-checked: each guide says none appear, and none do.

Research basis, fetched 2026-12-14:

- Tomas: AWS Lambda quotas and runtimes, Cloudflare Workers limits, Kubernetes Deprecated API Migration Guide.
- Kenji: Go 1.22 release notes, the loopvar post and the release history; Python versions; Node.js releases; Mozilla MFSA 2026-136; Ubuntu release cycle.
- Anjali: Anthropic and OpenAI deprecation pages, Amazon Bedrock model lifecycle, Gemini API rate limits, vLLM deprecation policy.
- Devon: RFC 9110, 8996 and 8174; the TC39 process; CA/B Forum Ballot SC-081v3.

Commits: 131fe6c, 18a9d14, f4ba2bf, 1f31536, 14a94b6 (no-action wording aligned with ticket 02's Bulletin guide after the merge), 77cbe7f (test split for gocognit). `make lint`: 0 issues. `make test`: pass.

Left for ticket 08: each Area says the beat is credited to HastCode until `site.yaml` maps it; that sentence goes when the beats are mapped. No Author file or `site.yaml` change here.

---
status: accepted
date: 2026-12-07
---

# A House Byline per area, and the Author named as verifier on every Piece

More than 100 Pieces went live in six weeks under one House Byline, Mira Vance, with no real person named anywhere on the site (`owner_name` blank). Mira Vance is disclosed as a house name, but a Reader or a quality rater looking for who stands behind the claims found nobody. About and the Editorial Policy also said an "editorial team" verifies every Piece, when one person does. The Author asked for more bylines and for a real, verifiable name. We decided:

- **Eight more House Bylines, one per area:** Idris Calloway (Distributed Systems), Noor Halvorsen (Databases & Storage), Callum Rook (APIs & Networking), Kofi Lindqvist (Infrastructure & Cloud), Priya Castellan (AI/ML Systems), Lennart Ise (Languages & Runtimes), Selin Ardent (Briefs), Elio Brandt (Repo Profiles). Each was checked by web search against known real people (2026-12-07). Bulletins stay credited to the Publisher (ADR-0015).
- **Disclosed exactly like Mira Vance.** Each profile says it is a house byline, not a real individual, and links the Editorial Policy and About. No face photo, no job history or credentials, no personal links. JSON-LD names each as an Organization, never a Person. All share one voice guide, `docs/editorial/house-byline-voice.md`.
- **Mira Vance stays on the Pieces already published under it**, and its profile says so in one line; no redirect. From the day the new bylines go live, a Piece carries its area's byline: `make lead` writes it, and the build fails a Piece published on or after that day with another byline. Drafts not yet released switch too.
- **The Author is named on every verified Piece**: "Verified by <name> on <date>", shown only where `verified:` is set (97 of 107 live Pieces on 2026-12-07; the other ten get it at their next Review, never by default), and in JSON-LD as `reviewedBy`, a Person with the Author's public profile links. The same name fills `owner_name`, and the profile links sit beside it in `site.yaml`; only the Author supplies them, and while `owner_name` is blank no "Verified by" line or `reviewedBy` is shown, as with About's owner section.
- **No "Reviewed by" technical-editor block.** Nobody but the Author reviews Pieces; naming a reviewer would be false.
- **One person, said plainly.** About and the Editorial Policy stop saying "editorial team". About gets a "Who writes HastCode" section: the Author by name with links, as the one who verifies every claim, and all nine House Bylines with one sentence saying they are house names, not real individuals.

## Considered options

- **Eight named "editors" with profiles like real staff**: rejected. Invented people presented as real break Google's spam policies, the AdSense rules and our Editorial Policy.
- **No new bylines, one real verifier**: does the most for trust, and was recommended; the Author chose more bylines for variety, kept honest by the disclosure and the verifier.
- **Re-credit every live Piece to its area's byline**: rewrites 100+ Pieces' history and structured data at once.

## Consequences

- Trust rests on the verifier, not on the bylines: more house names add variety, not credibility.
- GLOSSARY.md: "Author" now means the real person who verifies and releases, as CLAUDE.md and the runbook already use it; the name a Piece is credited to is its House Byline.

---
status: accepted
date: 2026-12-16
amends: ADR-0015, ADR-0019, ADR-0021
---

# Verified by the HastCode Editorial desk, not a named person

ADR-0019 put "Verified by <owner_name>" on every verified Piece, with that person as the Piece's schema.org `reviewedBy`. ADR-0021 added named Reviewers, and ADR-0015 made `owner_name` a condition of Bulletins. On 2026-12-16 the Author decided not to publish personal information for the owner or the Reviewers. Names chosen for how they sound, and not belonging to whoever checked a Piece, were proposed and turned down. A "Verified by" line, and a `reviewedBy` Person, that names someone who did not do the check is a fabricated credential. Google and AdSense treat invented personas as deception (ADR-0015).

Decision: site.yaml gains `editorial_desk`. Set to "HastCode Editorial", it is who every verified Piece names:

- The page and the Markdown twin read "Verified by HastCode Editorial on <day>", linking the Editorial Policy.
- `reviewedBy` is an Organization of that name, whose `url` is the Editorial Policy, with no `sameAs`.
- The desk replaces the owner and any Reviewer on every Piece, including ones released earlier with `reviewer:`.
- A Piece's `reviewer:` id is no longer checked (`reviewer-unknown`).
- `owner_name` is no longer needed for Bulletins (`owner-name`).
- The Editorial Policy's Verification section says the name signs the Author's own check and is not another person.

`reviewers` stays empty, so a release needs no `REVIEWER=`. About names nobody under "Who writes HastCode" while `owner_name` is blank.

Consequences: no Piece names a person as its verifier, so the trust signal is weaker than a real, checkable name. In return nothing on the site claims a person who does not exist. The Reviewer machinery of ADR-0021 stays and comes back if `editorial_desk` is blanked and real Reviewers are listed. The open question under India's IT Rules that ADR-0020 accepted, whether a named contact must be shown, is unchanged. This is not legal advice.

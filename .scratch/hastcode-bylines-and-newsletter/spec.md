# Spec: a House Byline per area, the Author named as verifier, and a newsletter page

**Status:** ready-for-agent
**Decisions:** ADR-0019 (bylines and verifier), GLOSSARY.md (Author, House Byline, Owner), the `/grill-with-docs` session of 2026-12-06/07.

## Problem Statement

More than 100 Pieces went live in six weeks under one House Byline, Mira Vance, and no real person is named anywhere on the site. A Reader, a sceptical senior engineer or a quality rater looking for who stands behind the claims finds nobody, and About and the Editorial Policy say an "editorial team" verifies every Piece when one person, the Author, does. Every Piece carrying the same house name also makes the site read as one undifferentiated voice.

Separately, a Reader who arrives from Hacker News or a social post and likes what they read has only the signup form at the end of a Piece. There is no page to link to that says what the newsletter is.

## Solution

- Eight more disclosed House Bylines, one per area: Idris Calloway (Distributed Systems), Noor Halvorsen (Databases & Storage), Callum Rook (APIs & Networking), Kofi Lindqvist (Infrastructure & Cloud), Priya Castellan (AI/ML Systems), Lennart Ise (Languages & Runtimes), Selin Ardent (Briefs), Elio Brandt (Repo Profiles). Each profile says plainly that it is a house name, not a real individual, as Mira Vance's does.
- New Pieces carry their area's byline; Pieces already live keep Mira Vance.
- Every verified Piece says "Verified by <the Author's name> on <date>", and its structured data names the Author as a Person who reviewed it, with their public profile links. The name and links come from `site.yaml`, which only the Author fills in; while the name is blank nothing names a verifier.
- About gets a "Who writes HastCode" section, and About and the Editorial Policy stop saying "editorial team".
- A `/newsletter/` landing page carries the existing signup form, shows the latest roundup as a sample, promises no frequency, and has one line for sponsors pointing to Contact.

## User Stories

1. As a Reader, I want each Piece to show who verified it and when, so that I know a real person checked its claims.
2. As a Reader, I want the verifier's name to link to their public profiles, so that I can check who they are.
3. As a Reader, I want a house byline's profile to say it is a house name, so that I am never misled into thinking it is a person.
4. As a Reader, I want each area to have its own byline, so that the site does not read as one undifferentiated voice.
5. As a Reader, I want About to say plainly who writes and verifies HastCode, so that I understand the arrangement in one place.
6. As a Reader, I want About to list every house byline with a link to its profile, so that I can see they are all house names.
7. As a Reader, I want About and the Editorial Policy to describe one person accurately, so that the site does not overstate its staff.
8. As a Reader, I want Mira Vance's profile to say which Pieces it covers, so that I understand why older Pieces carry a different name.
9. As a Reader, I want a byline's profile to list the Pieces credited to it, so that I can read more in that area.
10. As a Reader, I want a Piece without a verified date to show no "Verified by" line, so that the site never claims a check that did not happen.
11. As a Reader arriving from Hacker News, I want a newsletter page I can find from the menu or a link, so that I can subscribe without finishing an article.
12. As a Reader, I want the newsletter page to show a recent issue, so that I know what I would get.
13. As a Reader, I want the newsletter page not to promise a frequency it cannot keep, so that I am not misled.
14. As a would-be sponsor, I want one line on the newsletter page telling me how to get in touch, so that I can ask about sponsoring.
15. As a search engine, I want each house byline marked as an Organization in structured data, so that no invented Person is asserted.
16. As a search engine, I want each verified Piece's structured data to name the Author as a reviewing Person with sameAs links, so that the content connects to a real, findable person.
17. As a search engine, I want the newsletter page in the sitemap and each byline's profile in the sitemap, so that I can find them.
18. As the Author, I want my name and profile links in `site.yaml` only, so that I alone decide what is published about me.
19. As the Author, I want nothing to name a verifier while `owner_name` is blank, so that turning this on is my decision.
20. As the Author, I want `make lead` to write the area's byline into each new skeleton, so that I never have to choose it by hand.
21. As the Author, I want `make daily`'s drafts to carry the right byline without my editing them, so that my morning stays verification only.
22. As the Author, I want the build to fail a Piece published on or after the switch-over day with the wrong byline, naming the file and the byline it should carry, so that no Piece drifts back to Mira Vance.
23. As the Author, I want Pieces published before the switch-over day to keep their byline, so that history and structured data of live Pieces do not change at once.
24. As the Author, I want drafts waiting on the switch-over day moved to their area's byline, so that they go live under the new arrangement.
25. As the Author, I want the switch-over day stated once, so that the build check and Mira Vance's profile line agree.
26. As the Author, I want a Repo Profile credited to the Repo Profiles byline whatever its Vertical, so that the rule is simple to remember.
27. As the Author, I want Bulletins to stay credited to HastCode itself, so that ADR-0015 holds.
28. As the Author, I want every house byline to share one voice guide, so that I keep one set of style rules.
29. As the Author, I want the runbook to say where my name and links go and what they switch on, so that I can turn the verifier line on without help.
30. As the Author, I want a byline profile to carry no face photo, credentials or personal links, and the build to refuse one that does, so that a house name can never be dressed up as a person.
31. As an Agent reading the site, I want the Markdown twin of a Piece to carry the same byline and verifier as its page, so that what I quote is attributed accurately.

## Implementation Decisions

- **Byline profiles are Author files**, one per new House Byline, each with kind `organization`, empty `same_as`, no photo, and a bio that names its area and carries the same "About this byline" disclosure as Mira Vance's, linking the Editorial Policy and About. The existing author-kind validation, author pages, placeholders and Organization JSON-LD apply unchanged.
- **A House Byline may not look like a person**: a new build rule fails an organization-kind Author file that has a photo or `same_as` entries. A person-kind Author file is allowed only for the Author (the verifier is not an Author file; see below), so no new person-kind Author file is expected.
- **Area → byline mapping** is configuration the builder and `make lead` share: Vertical slug → byline slug for the six Verticals, plus one byline for Briefs and one for Repo Profiles. A Repo Profile takes the Repo Profiles byline whatever its Vertical. Bulletins are not mapped.
- **Switch-over day** is one dated setting. A new validation rule (`byline-area`) fails an Explainer or Brief whose Publication Day is on or after it and whose `author` is not its area's byline, naming the file, the byline it carries and the byline it should carry. Pieces before the day are not checked. Mira Vance's profile line reads its date from the same setting.
- **`make lead`** writes the area's byline into the skeleton's `author` (from the Lead's chosen kind and Vertical) instead of the template's `mira-vance`. The kind templates keep a placeholder the skeleton writer replaces.
- **Drafts waiting on the switch-over day** are moved to their area's byline in the same change that turns the rule on (an edit of `author:` only; `draft:` and `verified:` are untouched).
- **Verifier**: `site.yaml` gains the Author's public profile links beside `owner_name` (absolute https URLs, strictly decoded, commented in the file). When `owner_name` is set, every Explainer and Brief with `verified:` shows "Verified by <owner_name> on <verified date>" near its dates, the name linking to About's owner section, and its JSON-LD gains `reviewedBy` as a Person with `name` and `sameAs` (the links). A Bulletin, credited to the Publisher, gets the same line and property when verified. With `owner_name` blank, no line and no `reviewedBy`. Without `verified:`, no line and no `reviewedBy`.
- **About**: the existing owner section becomes "Who writes HastCode": the Author by name with links as the one person who writes, verifies and edits, then every House Byline (Mira Vance and the eight) linked to its profile, with one sentence saying they are house names, not real individuals. While `owner_name` is blank the section shows only the byline list and disclosure (no claim about a named person). The "Editorial team and independence" wording and the Editorial Policy's "editorial team" phrasing change to describe one person.
- **Newsletter page** `/newsletter/`: a static page with the same signup form the Pieces end with (its `Source` is the newsletter page), the most recent roundup Brief as a linked sample, wording that promises no frequency, and "Interested in sponsoring? See Contact." It is indexable, in `sitemap.xml`, linked from the footer and the menu, and fits the HTML size gate.
- **A Repo Profile's byline is filled by hand** from the Repo Profile template's `author` placeholder (`bylines.repo_profiles`), because `make lead` does not pick Repo Profiles (they are chosen against `docs/editorial/repo-profile-selection.md`). Rule `byline-area` enforces it from the switch-over day, as for every other Explainer.
- **About says the Author "researches, verifies and edits"** every Piece, not "writes": ADR-0014 forbids claiming or implying a Piece was written without tools, so the honest verbs are the ones the Author does by hand.
- **Voice**: the house-byline voice guide is shared; it gains one line saying the guide applies to every House Byline and a byline differs only by area.
- **Glossary and ADR** are already updated (ADR-0019, GLOSSARY.md); the README's author and owner sections and the runbook's owner section are updated with the change.

## Testing Decisions

- Tests check what a Reader, a search engine or the Author sees: rendered HTML, JSON-LD, sitemap entries, build failures by rule name, and the skeleton `make lead` writes. Never internal structs.
- **Build seam** (`internal/buildtest`, as the owner, author-page, author-organization, newsletter and static-page tests do):
  - each new byline's profile page exists, says it is a house byline, has Organization JSON-LD and no Person;
  - an organization Author with a photo or `same_as` fails the new rule;
  - a Piece on or after the switch-over day with the wrong byline fails `byline-area` and names the expected byline; one before it passes;
  - "Verified by" and `reviewedBy` appear only with both `owner_name` and `verified:`, and `reviewedBy` carries the configured links;
  - About's "Who writes HastCode" lists all nine bylines with the disclosure, names the Author only when `owner_name` is set, and no page says "editorial team";
  - Mira Vance's profile carries the switch-over line;
  - `/newsletter/` renders the form posting to the subscribe endpoint, links the latest roundup, is in the sitemap and is linked from the footer.
- **Intake seam** (`internal/intake` pick tests): a Concept in each Vertical, a Brief and a Repo Profile each get the right `author` in the skeleton.
- The real-content build (`make build`) must pass after the drafts move.

## Out of Scope

- Re-crediting live Pieces from Mira Vance.
- A "Reviewed by" technical-editor block (nobody else reviews).
- `/sponsor/` (revisit at 1,000 subscribers), `/consulting/`, `/tools/` (ADR-0005).
- Per-byline voice guides, photos, illustrated avatars, social accounts.
- Filling in `owner_name` or the Author's links: only the Author does that.
- The Intake User-Agent's contact address.
- Sending the newsletter or changing Buttondown.

## Further Notes

- Trust rests on the verifier line; until the Author fills in `owner_name` and the links, the eight bylines add variety but no named person.
- Ten live Pieces have no `verified:` date; they gain the verifier line only when the Author re-verifies them at their next Review.

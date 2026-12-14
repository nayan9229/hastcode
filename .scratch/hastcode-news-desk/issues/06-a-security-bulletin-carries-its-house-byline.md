# 06: A security Bulletin carries its House Byline (tracer)

**What to build:** One beat end to end. A security Bulletin skeleton is written with Nadia Okafor as its author. The build fails a security Bulletin with any other author or none. The Bulletin page shows the name, linked to the byline's page, with "(house byline)" beside it; its structured data names the byline as an Organization author and HastCode as publisher. Nadia Okafor has a profile page with the standard disclosure, which lists its Bulletins, and a style guide the drafter reads. Bulletins on the other four beats stay credited to the Publisher until ticket 08, and build as before.

**Blocked by:** None (can start immediately)

**Status:** ready-for-agent

- [ ] The site configuration maps the security beat to the byline; a mapping to a missing or non-organization Author file fails the build, as the existing byline mapping does
- [ ] Skeleton seam: a security Bulletin skeleton carries the byline; a Bulletin on an unmapped beat carries none
- [ ] The build refuses any `author` on a Bulletin today: that rule is replaced, with its tests, by the byline rule extended to Bulletins. `vertical` and `kind` stay refused
- [ ] Build seam: wrong or missing byline on a security Bulletin fails, naming the rule, the file and the fix
- [ ] Build seam: the rendered Bulletin shows the linked name and "(house byline)"; the structured data's author is an Organization with the byline's page as its address; no Person appears for the byline
- [ ] Build seam: the byline's page lists its Bulletins (drafts only in a Preview), says it is a house byline and not a real individual, and says named Reviewers verify its Pieces; no photo, biography, employer or credentials (the house-byline rule still passes)
- [ ] The style guide follows the nine existing ones (area, lens, voice, how a piece opens, structure, signature moves, what it avoids, how it differs, research basis) and adds the beat's query templates and its artifact from the spec's table
- [ ] The style guide says the version table counts toward a Bulletin's 250 words (the build counts table cells), so the table is kept to the release lines that matter
- [ ] The drafter's instructions read a Bulletin's byline style guide when the skeleton has an author
- [ ] The Bulletin writing guide and template say a Bulletin takes its beat's byline where one is mapped; GLOSSARY "House Byline", "Publisher" and "Bulletin" are updated
- [ ] No AI note or drafting wording on the profile (the ai-note rule passes)
- [ ] `make test` passes

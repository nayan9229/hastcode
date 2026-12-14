# 03: A skeleton can start from a link that is not in the Intake queue

**What to build:** The Author gives `make lead` a link in place of a queue ID, with the kind and the same options as today, and gets the same draft skeleton a Lead from the queue gets: the template for the kind, the byline for the area, the link as the Source, dates in India time, `draft: true`. Today a skeleton can only start from a Lead that Intake found. This is useful by itself, and it is the piece `make write` (ticket 05) needs. The skeleton writer stays the only thing that writes skeletons.

**Blocked by:** None (can start immediately)

**Status:** ready-for-agent

- [ ] Skeleton seam: a link plus a kind writes a skeleton whose frontmatter matches one from a queued Lead of that kind (byline, dates, Source, `draft: true`, the placeholders the drafter fills)
- [ ] Skeleton seam: a Brief still needs the Explainers it links; a Bulletin still needs a beat and the date of its document, and a document more than 72 hours old is refused
- [ ] A link that is not an absolute http or https address is refused before anything is written
- [ ] A link that is already an open or picked Lead is refused with that Lead's ID, so one document never becomes two Pieces
- [ ] The link is recorded as picked, so a later Intake run does not list the same document as a new Lead
- [ ] No network call is made to write the skeleton; the link is text until a drafting run fetches it
- [ ] The link is untrusted input: it is never evaluated by a shell and never used as a file path; the slug comes from the kind's usual rule or an explicit argument
- [ ] README and runbook document the link form of the command; the runbook test passes
- [ ] `make test` passes

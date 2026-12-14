# 11: The Author names the Reviewers and adds them to the site

**What to build:** Nothing is built. The Author adds each Reviewer to the site configuration: the name as Readers should see it and their public profile links, with that person's agreement to be named. The Author also extends the edit hook so that agents cannot write the Reviewer field, as they cannot write `verified:`. From the next Release, Pieces name the Reviewer who verified them, and About and the Editorial Policy name the Reviewers.

**Blocked by:** 09 (the Reviewer record), 10 (Reviewers on the pages)

**Status:** ready-for-human

- [ ] Each Reviewer has agreed to be named on the site with their profile links
- [ ] Each Reviewer is in the site configuration; a Preview shows them on About, and the Editorial Policy reads true
- [ ] The edit hook refuses an agent's edit to the Reviewer field (ticket 09's comments give the field name)
- [ ] The Author decides, in the comments, whether the nine existing byline profiles keep "the one person behind HastCode"
- [ ] The first Release with a Reviewer shows "Verified by" that person on the Piece

## Comments

**2026-12-14.** The Author answered "yes to all" to the third grilling round and ADR-0021 is accepted: the five names, "(house byline)" on Bulletins only, the terms Reviewer and Author, named Reviewers, the Author runs every Release, the in-repo instructions, one Bulletin a day, indexing first, the no-action middle section. Still open: who the Reviewers are, and how many.

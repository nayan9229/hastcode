# 11: The Author names the Reviewers and adds them to the site

**What to build:** Nothing is built. The Author adds each Reviewer to the site configuration: the name as Readers should see it and their public profile links, with that person's agreement to be named. The Author also extends the edit hook so that agents cannot write the Reviewer field, as they cannot write `verified:`. From the next Release, Pieces name the Reviewer who verified them, and About and the Editorial Policy name the Reviewers.

**Blocked by:** 09 (the Reviewer record), 10 (Reviewers on the pages)

**Status:** resolved

- [x] Each Reviewer has agreed to be named on the site with their profile links
- [x] Each Reviewer is in the site configuration; a Preview shows them on About, and the Editorial Policy reads true
- [ ] The edit hook refuses an agent's edit to the Reviewer field (ticket 09's comments give the field name)
- [ ] The Author decides, in the comments, whether the nine existing byline profiles keep "the one person behind HastCode"
- [x] The first Release with a Reviewer shows "Verified by" that person on the Piece

## Comments

**2026-12-14.** The Author answered "yes to all" to the third grilling round and ADR-0021 is accepted: the five names, "(house byline)" on Bulletins only, the terms Reviewer and Author, named Reviewers, the Author runs every Release, the in-repo instructions, one Bulletin a day, indexing first, the no-action middle section. Still open: who the Reviewers are, and how many.

**2026-12-15, resolved on the Author's decision.**

- **Configured:** site.yaml lists two Reviewers, Johan S (`johan-s`) and Kati (`kati`), with no profile links. The owner is Rahul P (`b56be90`). That they agreed to be named is the Author's to stand behind.
- **Live:** About names Rahul P, Johan S and Kati. The Editorial Policy and the five Bulletin bylines' profiles say named Reviewers verify.
- **First release:** `c87f4c1` shows "Verified by Johan S" on the first Bulletin, with `reviewedBy` Johan S in its JSON-LD.

Not done:

- **The edit hook does not yet refuse an agent's `reviewer:` edit.** The pre-edit guard checks `verified:` only. Agents may not edit the hooks, so this stays the Author's. Repeat its `verified:` check (step 4 of the guard) for `^reviewer:`. Until then, CLAUDE.md and `.claude/rules/validation.md` tell agents never to write it. Release still drops any `reviewer:` line already on a draft and writes its own.
- **The nine older byline profiles:** no decision was recorded. They keep "the one person behind HastCode". Only the five Bulletin bylines' profiles switch to the Reviewer wording.

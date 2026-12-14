# 08: A Release records the Reviewer, and the Piece shows them

**What to build:** The site configuration lists the Reviewers: each a real person with a name and public profile links. `make release` takes the Reviewer who verified the Pieces it releases and writes that beside `verified:`. A Piece with a recorded Reviewer shows "Verified by <that person> on <date>" and names them as `reviewedBy`, a Person with their profile links, in its structured data. A Piece verified before this has no Reviewer recorded and keeps showing the Owner exactly as today. The build fails a Piece whose Reviewer is not in the configuration. The release commit names the Reviewer. The Author still runs every Release.

**Blocked by:** 01 (the Reviewers are named)

**Status:** ready-for-agent

- [ ] Release seam: a Release with a configured Reviewer writes it on every Piece it releases; the dry run prints it
- [ ] Release seam: an unknown Reviewer is refused before any file changes; once at least one Reviewer is configured, a Release without one is refused with the usage
- [ ] Release seam: with no Reviewers configured, a Release behaves exactly as today
- [ ] Build seam: the "Verified by" line and `reviewedBy` use the Piece's Reviewer; a Piece without one uses the Owner; with neither, nothing is shown, as today
- [ ] Build seam: an unknown Reviewer on a Piece fails the build; a Reviewer's profile link that is not a full https address fails, as the Owner's links do
- [ ] A Reviewer is never rendered as an Author page or a byline, and a House Byline can never be a Reviewer
- [ ] The release commit message names the Reviewer
- [ ] GLOSSARY "Owner" no longer says "credited on every Piece as the person who verified it" ("Reviewer" and "Author" were defined on 2026-12-14)
- [ ] The Author is asked, in the comments, to extend the edit hook that refuses `verified:` so it also refuses the Reviewer field: agents cannot edit hooks
- [ ] No agent runs `make release`; every check uses its dry run or the release command's tests
- [ ] Runbook and README describe releasing with a Reviewer, including two Reviewers on one day (one Release each, by file); the runbook test passes
- [ ] `make test` passes

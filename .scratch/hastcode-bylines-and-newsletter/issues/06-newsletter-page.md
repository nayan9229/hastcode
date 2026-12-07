# 06: `/newsletter/` page

**What to build:** A Reader arriving from Hacker News or a social post can subscribe without finishing an article. `/newsletter/` is a static page carrying the same signup form the Pieces end with, with its `Source` set to the newsletter page. It shows the most recent roundup Brief as a linked sample, uses wording that promises no frequency, and ends with one line for sponsors: "Interested in sponsoring? See Contact." The page is indexable, listed in `sitemap.xml`, linked from the footer and the menu, and fits the HTML size gate. Sending the newsletter and Buttondown settings are unchanged.

Spec: `.scratch/hastcode-bylines-and-newsletter/spec.md` (user stories 11, 12, 13, 14, 17; Implementation Decisions "Newsletter page"). `/sponsor/`, `/consulting/` and `/tools/` are out of scope.

**Blocked by:** None (can start immediately).

**Status:** ready-for-agent

- [ ] `/newsletter/` renders the signup form posting to the existing subscribe endpoint, with the newsletter page as its `Source` (Build seam)
- [ ] It links the most recent roundup Brief; with no roundup yet it still builds and omits the sample
- [ ] No wording promises a frequency (no "weekly", "daily" or "every")
- [ ] The sponsor line links Contact
- [ ] The page is indexable and in `sitemap.xml`
- [ ] The footer and the menu link it on every page
- [ ] The page passes the HTML size gate
- [ ] `make build` on real content passes; `make test` and `make lint` pass

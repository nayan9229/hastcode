# HastCode

Ad-monetised publication at hastcode.com: evergreen software-architecture explainers, fed by short commentary on tech events. English only. Written for mid-to-senior backend engineers.

## Language

### Content

**Explainer**:
An evergreen, long-form article that teaches one architectural idea or examines one real system. The spine of the site; Briefs exist to feed it. Comes in four kinds: Case Study, Concept, Comparison, Repo Profile.
_Avoid_: Post, blog, tutorial, deep dive

**Case Study**:
An Explainer that reconstructs how one real, named system is built, from that company's public material. Flagship kind.
_Avoid_: Teardown, breakdown

**Concept**:
An Explainer that defines and teaches one named architectural idea or pattern.
_Avoid_: Guide, primer, 101

**Comparison**:
An Explainer that sets two or more alternatives side by side to help the Reader choose.
_Avoid_: Versus, showdown, review

**Repo Profile**:
An Explainer that evaluates one open-source repository: what it is, how it is built, and whether the Reader should adopt it. Its fact sections render from a Fact Pack; its opinion sections are written.
_Avoid_: Deep dive, review, profile page, listing, RepoScope

**Fact Pack**:
The machine-fetched facts about a repository (description, stars, license, languages, releases, contributors, which files exist) that a Repo Profile's fact sections render from and its opinion sections are drafted against. Fetched, never hand-written.
_Avoid_: Metadata, data file, facts.json, scrape

**Refresh**:
A re-fetch of every Repo Profile's Fact Pack, run by the Author, that rewrites only the facts that changed upstream. Touches facts only, never prose; a Review is the prose counterpart.
_Avoid_: Sync, update, auto-update, crawl

**Brief**:
A short, dated commentary on something that just happened in tech, with the architectural "why it matters", linking into Explainers. Curated from public sources; never original reporting.
_Avoid_: News, article, update, digest

**Review**:
A scheduled re-read of a published Explainer by its Author, every 90 days, that either changes it (and moves its last-reviewed date) or confirms it is still right (and does not). A Refresh is not a Review: it changes facts, not prose.
_Avoid_: Refresh (that is the Fact Pack re-fetch), update, audit

**Bulletin**:
A short, dated report of one first-party document (a release, security advisory, changelog, deprecation notice, root-cause report or specification): what changed in a product, platform or specification, who is affected, and what to do when there is anything to do; the Reader need not act (ADR-0020). A Brief when a live Explainer teaches the event's lesson, otherwise a Bulletin when the Lead is a technical change in scope; one Lead never becomes both. Never funding, layoffs, earnings, acquisitions, court rulings, government policy, people stories, deals or gadgets. Never original reporting; linking an Explainer is optional. Credited to its beat's House Byline, with "(house byline)" beside the name: every beat has one, so a Bulletin is never credited to the Publisher.
_Avoid_: News, news item, story, alert, update

**Piece**:
Any published Explainer, Brief or Bulletin. Used when something applies to all of them.
_Avoid_: Post, article, content item, entry

**Tag**:
A free-form label on an Explainer, used only to find Related Explainers across Verticals. Never shown as a browsing structure.
_Avoid_: Topic, keyword, category

**Vertical**:
One of the site's top-level subject areas that every Explainer belongs to. At launch: Distributed Systems, Databases & Storage, APIs & Networking, Infrastructure & Cloud, AI/ML Systems, Languages & Runtimes. Planned: Security, Frontend Architecture.
_Avoid_: Category, topic, section, tag

### People

**Reader**:
The person the site is written for: a mid-to-senior backend engineer. Juniors are welcome but not the target.
_Avoid_: User, visitor, audience

**Author**:
The real person who releases every Piece and answers for it; today also the Owner, and a Reviewer for each Piece they verify themselves. Never the name a Piece is credited to: that is its House Byline.
_Avoid_: Writer, contributor, editor, byline

**Reviewer**:
A real, named person who verifies a draft, claim by claim, against its Sources before the Author releases it. Never a House Byline, and never credited as the writer.
_Avoid_: Editor, fact-checker, approver, moderator

**House Byline**:
A disclosed editorial voice a Piece is credited to, with its own name, author page and writing style, never presented as a real individual. Each covers one area: a Vertical, Briefs, Repo Profiles, Comparisons or a Bulletin beat. Mira Vance, the first, keeps the Pieces published under it and covers Comparisons.
_Avoid_: Persona, pen name, ghostwriter, fake author

**Publisher**:
HastCode itself, as the organisation accountable for the site, and the publisher in every Piece's structured data. Never the name a Piece is credited to: a Bulletin, like every Piece, takes its House Byline, its beat's.
_Avoid_: News desk, staff, newsroom

**Owner**:
The real person who owns the Publisher: the AdSense account holder, named on the About page under "Who is behind HastCode". Only the Author supplies the name. Never a byline. Named as the one who verified a Piece only where no Reviewer is recorded on it: the Pieces verified before the Reviewer record.
_Avoid_: Founder, proprietor, admin

### Agents

**Agent**:
Software that reads the site on a Reader's behalf: an LLM crawler, a coding agent, an answer engine. Never a Reader, who is a person.
_Avoid_: Bot (except for a named crawler in robots.txt), AI, LLM reader

**Agent Surface**:
The files published for Agents rather than Readers: llms.txt, sitemap.md and the Markdown twin of every live Piece.
_Avoid_: AI files, llms files, discovery layer

### Publishing

**Publication Day**:
The calendar day in a Piece's `published`, in its own offset: the day it counts against the daily caps (two Explainers, one Bulletin; Briefs are not capped, ADR-0023) and shows as its date. It may precede the day the Piece went live (a backfilled Gap Day, or a draft `make release` moved to an open day).
_Avoid_: Publish date (Publish is the tag), release day, live day

**Gap Day**:
A Publication Day since 2026-10-30 with fewer than two Explainers and Briefs, live or drafted for it, that a later daily run may fill with Explainers. A Bulletin on that day does not count: it fills no Explainer slot.
_Avoid_: Missed day, empty day, hole

**Target**:
One of the two hosts a build can be deployed to. The Production Target serves hastcode.com; the QA Target is for checking a release and never serves hastcode.com.
_Avoid_: Environment, stage, primary, standby

**Publish**:
Deploying one commit of the main branch to a Target by tagging it. The tag names the Target.
_Avoid_: Ship, push live, deploy (as a verb for the tag)

**Release**:
The Author's act of making verified drafts part of the next Publish: lifting `draft: true` and recording `verified` and the Reviewer who verified them (`make release`). A Release changes files; a Publish deploys a commit.
_Avoid_: Publish (the tag), approve, go live

**Preview**:
A build of a branch, drafts included, deployed to a temporary address for review before merging.
_Avoid_: Staging, QA (that is a Target)

**Image Store**:
Where a Piece's image variants live and are served from, separate from the pages.
_Avoid_: CDN, bucket, media library

### Sourcing

**Source**:
A first-party publisher HastCode may draw from: an engineering blog, a project's release feed, a postmortem page, a standards body.
_Avoid_: Feed, outlet, vendor

**Source Watchlist**:
The curated list of Sources, grouped by Vertical, that the Author has chosen to follow.
_Avoid_: Feed list, sources list, subscriptions

**Lead**:
One item a Source published that the Author may turn into a Piece. A Lead becomes a Piece or is dismissed; it is never published itself.
_Avoid_: Feed item, story, candidate, tip

**Intake**:
The run that checks the Source Watchlist and lists the new Leads for the Author.
_Avoid_: Ingestion, crawl, import, sync

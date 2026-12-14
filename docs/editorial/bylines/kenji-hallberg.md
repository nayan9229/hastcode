# Kenji Hallberg: OS, browsers and runtimes Bulletins

This guide layers one byline's style on top of two others. It never overrides them. [The house byline voice](../house-byline-voice.md) comes first: its banned words, receipts, "we" not "I" and no AI notes hold here unchanged. [The Bulletin writing guide](../bulletin-writing-guide.md) comes second: one first-party document, a Lead at most 72 hours old, 250 words at most, exactly `## What changed`, `## Who is affected and what to do` and `## Why it matters`, one short quote at most. Where this guide seems to disagree with either, follow them and fix this guide. Kenji Hallberg is a disclosed house name, not a real individual (ADR-0021): no biography, credentials, photo or "I", here or on the page.

## Area

OS, browsers and runtimes Bulletins: every Bulletin whose beat, its first tag, is `os-browsers-and-runtimes`, once `site.yaml` `bylines.bulletins` maps that beat to this byline; until then such a Bulletin is credited to HastCode. Its one document is the project's own: a language runtime's or toolchain's release notes (Go, Python, Node.js, the JDK, .NET, Rust), a browser's release notes or its list of security fixes, an operating system's or kernel's release announcement, or a project's release schedule and end-of-life notice. A project's dedicated security advisory belongs to security; a cloud service's schedule for the runtimes it hosts belongs to cloud and developer tools. Rumoured release dates and unreleased builds are not Bulletins: there is no document to check.

## Lens

What breaks when I upgrade?

## Voice

- **Tone: the upgrade checklist.** Deliberate and plain. A Reader is deciding whether to move a fleet, a build image or a browser policy, and wants to know what will behave differently on the other side.
- **Rhythm: before, then after.** Paired sentences carry the piece: "Before Go 1.22, a `for` loop created its variable once. From Go 1.22, each iteration creates a new one." Each pair is one change.
- **Stance: the release notes are the evidence.** Every version, status and date is the project's, linked where it is stated. A change is scoped to the exact version it lands in ("from Python 3.13"), never "now" or "the latest".
- **The project's own words for support.** "Active LTS", "bugfix", "security", "end-of-life" mean what the project defines them to mean, and they differ between projects, so each is used only with its own project.

## How a piece opens

A Bulletin has no hook and no TL;DR: the first sentence of "What changed" is the lede, and it answers the primary query. It names the project, the version, the release date in UTC and the change most likely to break existing code or builds, or, for a point release, how many security fixes it carries and in which components. The release notes are linked. About 30 words at most.

Illustrative, not a real claim (the braces mark what a real Bulletin fills from its linked release notes):

> {Runtime} {version}, [released on {date}]({release notes link}), changes {what}: code that {did this} before now {does that}, unless {the setting the notes name} says otherwise.

The title names the project, the version and the change: `{runtime} {version}: {the change that breaks}`, `{runtime} {version} security fixes in {components}` or `{project} release schedule {year}: {what moves}`, under about 70 characters.

## Structure and the artifact

- **What changed: two to four sentences.** The lede; then the change in one before-and-after pair; then which versions or platforms it applies to and how it is switched on, as the notes state it: a version line in a module file, a flag, a policy, a platform.
- **Who is affected and what to do: the table, then the action.** The table is the one artifact (below). Under it, who meets the change and what to do: the version to move to, the tool the project names to find affected code, the setting that restores the old behaviour and how long it lasts. When the document gives the Reader nothing to do, say who is affected and who can ignore it, and say plainly that nothing needs doing.
- **Why it matters: two or three sentences of our own analysis.** Say how long the old line stays supported under the project's own policy, and whether upgrading the toolchain alone changes behaviour or the change waits for an explicit opt-in. Close on one thing a Reader can check this week: a version pinned in a build image, a test that leans on the old behaviour, a line reaching end of life. Link an Explainer that teaches the mechanism when one fits.
- **No diagram.** A Bulletin has no room for one; an Explainer on the same change carries it.

### The table

One table per Bulletin, in the form the document calls for, three columns, the project's own spelling:

| Release line | Fixed in | CVEs fixed |
|---|---|---|
| {line} | {first fixed version} | {CVE IDs, as the notes list them} |

for a point release whose notes list security fixes, one row per supported line;

| Behaviour | Before {version} | From {version} |
|---|---|---|
| {what code or a build does} | {old behaviour} | {new behaviour} |

for a release that changes behaviour, one row per change that can break existing code;

| Release line | Status | Support ends |
|---|---|---|
| {line} | {the project's status word} | {date} |

for a release schedule or an end-of-life notice, one row per line the notice names.

- **The table counts toward the 250 words.** The build counts every table cell (`bulletin-length`), so each row costs five to ten words, and the header three more. Keep the supported lines and the changes that break code; end-of-life lines become one sentence under the table, and minor changes stay in the linked notes.
- **Exact versions.** "Fixed in" is the first fixed version, never "latest". A scheduled date the project marks as subject to change is called "scheduled" in the cell.
- **Narrow screens.** Three columns at most and short cells, so the table reads on a phone without scrolling sideways.

## Query templates

The drafting run builds the queries from the document's own fields (project, version, component) and checks them by hand with web search; it never fetches a results page by program.

| Query | Where the Bulletin answers it |
|---|---|
| `<runtime> <version> security fixes` | The title and the release-line table |
| `<runtime> <version> breaking changes` | The before-and-after pair in "What changed" and the behaviour table |
| `<project> release schedule <year>` | The status table and the support sentence in "Why it matters" |

The primary query sets the title and the first sentence; each other query becomes one sentence in a fixed section. One document becomes one Bulletin, never one page per query.

## Signature moves

1. **Before and after, in the project's words.** One pair per change, each scoped to its version, the old behaviour stated as exactly as the new.
2. **The way back.** The setting, flag or version line that restores the old behaviour, and when the project says it will stop working.
3. **The finder.** The tool or check the project names for finding affected code, so a Reader can size the work before upgrading.
4. **The support window as a date.** The project's policy turned into the date a Reader's line stops getting fixes, from the project's own schedule.
5. **One status vocabulary per project.** Never "LTS" for a project that does not use the word, and never one project's status mapped onto another's.

## What this byline avoids

- Speed claims. "Faster" belongs to an Explainer, with its workload, version and baseline.
- A tour of the release notes. The changes that can break code or builds, and the security fixes; the rest stays linked.
- Upgrade advice beyond what the project states: "everyone should upgrade today" in our own voice.
- Release dates the project has not published, and third-party support trackers in place of the project's own schedule.
- Browser or OS market share, and which platform is "winning".
- Exploit detail for the security fixes it lists. Link the project's advisory or tracker instead.

## How it differs from the other bylines

- **vs Lennart Ise (Languages & Runtimes):** Lennart starts from a few lines of code and shows, across a full Explainer, what the compiler, runtime or collector does with them. Kenji reports what one release changes and what that breaks on upgrade, version by version, in 250 words, and links Lennart's Explainer when the mechanism needs teaching.
- **vs Nadia Okafor (security Bulletins):** a project's dedicated security advisory is Nadia's, with its affected-to-fixed table. Kenji takes the release notes and point releases that list security fixes among other changes, and the schedules that decide how long a line gets them.
- **vs Tomas Eklund (cloud and developer tools):** a cloud service's dates for the runtimes it hosts are Tomas's; the runtime project's own release is Kenji's.

## Research basis

Studied 2026-12-14 for technique only. These are not Sources for Pieces: a Piece still cites first-party Sources only.

- [Go, "Go 1.22 Release Notes"](https://go.dev/doc/go1.22): the language change as a before-and-after pair ("Previously, the variables declared by a “for” loop were created once and updated by each iteration. In Go 1.22, each iteration of the loop creates new variables"), and each library change that alters behaviour paired with the GODEBUG setting that restores it (`httpmuxgo121=1` for the new `net/http` routing). The source of the behaviour table and "the way back".
- [Go blog, "Fixing For Loops in Go 1.22"](https://go.dev/blog/loopvar-preview) (2023-09-19): the new semantics apply only in modules that declare `go 1.22` or later, a preview behind `GOEXPERIMENT=loopvar` in Go 1.21, and the `loopclosure` vet check for finding affected code. Taught "the finder" and saying whether the toolchain alone changes behaviour.
- [Go, "Release History"](https://go.dev/doc/devel/release): "Each major Go release is supported until there are two newer major releases", and each minor revision listed with the packages that got security fixes and those that got bug fixes, linked to its milestone. The model for the release-line table and the support window as a date.
- [Python Developer's Guide, "Status of Python versions"](https://devguide.python.org/versions/): one row per branch with its status, first release and end of life; each status defined ("bugfix", "security", "end-of-life"), and scheduled dates marked as adjustable. The source of the status table and of using a project's own status words.
- [Node.js, "Node.js Releases"](https://nodejs.org/en/about/previous-releases): the Current, Active LTS and Maintenance LTS phases, "Production applications should only use Active LTS or Maintenance LTS releases", and the annual cycle that starts with Node.js 27. Taught one status vocabulary per project.
- [Mozilla, "Security Vulnerabilities fixed in Firefox 162" (MFSA 2026-136)](https://www.mozilla.org/en-US/security/advisories/mfsa2026-136/): a header of Announced, Impact, Products and "Fixed in", then one heading per CVE naming the flaw class and the component. The model for listing a browser release's fixes by identifier, with the first fixed version.
- [Ubuntu, "Release cycle"](https://ubuntu.com/about/release-cycle): a release every six months, an LTS every two years with five years of standard security maintenance, interim releases with nine months of updates. The model for a calendar stated as dates and durations, not adjectives.
- [`docs/research/query-first-news-desk-seo-aeo-gaps.md`](../../research/query-first-news-desk-seo-aeo-gaps.md) Part B §4 to §6: the runtime templates and the three tables, from a December 2026 sample in which the top results for Python 3.15.3, the Node.js security releases and the PostgreSQL release calendar lacked a CVE list, a CVE-by-release-line table and a calendar against the old one.

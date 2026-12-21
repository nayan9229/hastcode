# Author runbook: running HastCode day to day

Plain words, copy-paste commands. For the Author (you). The long technical
version is `README.md`; the rules behind it are in `docs/adr/`.

## 1. The whole thing in one paragraph

Robots watch a list of websites (`sources.yaml`) and collect new articles
and incidents as **Leads**. A Claude session turns the best Leads into
**drafts**. You check every claim in a draft against its Source, mark it
**verified**, and **publish**. At most **two pieces a day** go live. Nothing
goes live without your check. That is the entire system.

## 2. The five kinds of piece

| Kind | What it is | Length | Lives in | Special rule |
|---|---|---|---|---|
| Brief | Short note on something that just happened, with "why it matters" | 250 words max | `content/briefs/` | Lead must be at most 3 days old when published. Must link a live Explainer. |
| Case Study | How a named company built or fixed one thing | ~2,400 words | `content/explainers/<vertical>/` | |
| Concept | One idea explained | ~2,400 words | `content/explainers/<vertical>/` | |
| Comparison | Two or more ways to do one thing, compared | ~2,400 words | `content/explainers/<vertical>/` | |
| Repo Profile | A GitHub project, with a fetched Fact Pack | | `content/explainers/<vertical>/` | Facts come from `make fetch`, never typed by hand. |

Case Study, Concept, Comparison and Repo Profile together are called
**Explainers**. A Brief is not an Explainer. A sixth kind, the
**Bulletin**, is built but switched off: section 7.

The six **Verticals** (sections) are: `distributed-systems`,
`databases-storage`, `apis-networking`, `infrastructure-cloud`,
`ai-ml-systems`, `languages-runtimes`.

## 3. One-time setup

You need these installed and working once:

- Go and Node 22+. Then run `npm ci` in the repo.
- Claude Code command line (`claude`), logged in. `make daily` uses it.
- A `.env` file in the repo root with `GITHUB_TOKEN=...` (GitHub
  personal token, read-only is enough). `make intake`, `make fetch` and
  `make refresh` read it. `scripts/setup-deploy.sh` can write it for you.
- `gh` (GitHub command line), logged in. Only used to watch deploys.

Quick health check: `make check` must end with `ok` lines and no `FAIL`.

Put the owner's name on the About page (once). Open `site.yaml`, find
`owner_name: ""` and type the AdSense account holder's name between the
quotes, exactly as Readers should see it, for example
`owner_name: "First Last"`. Commit and push it like any other change;
it reaches the live site with your next Publish. The About page's "Who writes HastCode" section then
names you as the one person who researches, verifies and edits every
piece, with your `owner_same_as` links, above the list of house bylines.
Until you fill it in, every build prints an `owner-name` warning and the
section lists the bylines but names nobody; nothing is blocked. Before you
turn Bulletins on it must be filled in: with Bulletins on, `make build`
stops on a blank name.

The same name also signs every Piece you verified before Reviewers
(section 4, "Releasing with a Reviewer"). With `owner_name` filled in,
each Piece that has a `verified:` date and no `reviewer:` shows
"Verified by First Last on <that date>" under its dates, linking the
About section, and tells search engines you are the person who checked
it. A Piece released with a Reviewer names that Reviewer instead. Pieces
with no `verified:` date show no such line. To let search engines match that
name to you, list your public profile pages under it in `site.yaml`,
one full `https://` address per line, replacing `owner_same_as: []`:

```yaml
owner_same_as:
  - https://github.com/your-name
  - https://www.linkedin.com/in/your-name/
```

Leave it as `owner_same_as: []` if you would rather not link any. An
address that does not start with `https://` stops `make build` with
`owner-links`. Commit and push it with the name.

Getting found by search engines (one time, by hand, about 40 minutes):
follow "Runbook: get indexed, in order" in
`docs/research/indexing-submission-channels.md`. In short: let
PerplexityBot through in Cloudflare, turn on Always Use HTTPS, submit both
sitemaps in Google Search Console, import the site into Bing Webmaster
Tools. IndexNow already pings on every publish; don't send it by hand.

Optional: also tell Google's WebSub hub when a feed changes. It is off
until you turn it on. First, check once that the hub still answers (this
sends it one notice about `/feed.xml`; nothing else):

```sh
curl -sS -o /dev/null -w '%{http_code}\n' -d hub.mode=publish -d hub.url=https://hastcode.com/feed.xml https://pubsubhubbub.appspot.com/
```

It should print `204`. Write that and today's date into README "WebSub
hub ping" (the "Live check" line). If it prints anything else, stop here
and leave the ping off. On `204`, turn it on:

```sh
gh variable set WEBSUB_ENABLED --body true
```

After a `scripts/publish.sh cf`, check what the hub answered (`answered
204` is good; "no feed changed" means nothing to send):

```sh
gh run view "$(gh run list --workflow publish.yml --limit 20 --json databaseId,displayTitle --jq '[.[] | select(.displayTitle | test("^Publish PUBCF-[0-9]+-[0-9]+$"))][0].databaseId')" --log | grep -E 'changed feed: |answered|no artefact: no feed'
```

Weekly check (5 minutes, read-only, changes nothing). Run it on your
laptop; nothing in GitHub runs it:

```sh
make crawl-check
```

It prints one `PASS` or `FAIL` line per check and a summary at the end.
All `PASS`: nothing to do. Each `FAIL` line says what is wrong. The steps
below are in "Runbook: get indexed, in order" in
`docs/research/indexing-submission-channels.md`:

- "Cloudflare is blocking PerplexityBot" (or another crawler): step 1,
  set that crawler to Allow in AI Crawl Control.
- "answers 200 instead of redirecting": step 2, turn on Always Use HTTPS.
- "robots.txt stops ... crawling /": if the line it names is in
  Cloudflare's managed block (the top of the file), step 1 item 5;
  otherwise ask Claude, it is in our build.
- "has lost our ... allow group" or "has no Sitemap: line": something in
  front of the site rewrote robots.txt; ask Claude to look.
- "https://www.hastcode.com/ answers ...": the www-to-hastcode.com
  redirect rule in Cloudflare is gone; put it back.
- "could not reach": your internet or the site is down; run it again.

It sends crawler names from your own IP address, so it shows what
Cloudflare does with each name, not what the real crawler sees. Then look
at Search Console **Pages** and **Performance**, and Bing **IndexNow
Insights**.

### Safety checks for Claude and for your commits (once per clone)

Install the Git hooks once:

```sh
make hooks-install
```

What these hooks do, and what changes for you (ADR-0017):

- **When you commit**, code files are format-checked, linted and scanned
  for passwords and keys. A commit that only changes content is
  scanned for keys and nothing else, so `make daily` and `make release`
  are as fast as before.
- **When you push**, the tests run, but only if the push holds code
  (Go, templ or scripts). The morning `git push origin main` of released
  Pieces does not wait for the tests.
- **On GitHub**, the "Harness" check runs on every pull request and every
  push to `main`. A red check names the file and line.
- **Claude can no longer** do these things; it will tell you so and stop:
  - read `.env`;
  - change `.claude/settings.json`, `.claude/hooks/`, the workflows
    or the linter configs;
  - remove `draft: true` or set `verified:`;
  - commit on `main`, push `main` or tags, or force-push;
  - run `make release` or `scripts/publish.sh`;
  - install packages.

  When it needs one of these, make the change yourself.
- **The four checks** you can run by hand:

  ```sh
  make lint      # code problems new since origin/main
  make vuln      # known security bugs in the code we call
  make secrets   # keys or passwords in commits
  make test      # everything
  ```

## 4. A normal morning

### Step 1: draft today's pieces

```sh
make daily
```

What it does, in order (it prints `1/5` to `5/5`):

0. Moves any held Explainer draft (one `make release` could not fit on
   its day) to an open day: a past day in the last 3 days with room,
   else today. It prints `Moved held Explainer ...` for each. One with
   nowhere to go prints `... waits` and stays as it is.
1. Fetches every Source and lists new Leads in `.intake/queue.md`.
2. A Claude session chooses. Today gets two pieces at most: one Brief
   and one Explainer. If there is no Brief, both go to Explainers; if
   there is no Explainer, both go to Briefs. Extra Explainers fill missed
   days (below); any other pick is listed with a `✗` and `over today's
   two slots`, and is not drafted. No Explainers while 4 or more
   Explainer drafts are waiting (section 6). While Bulletins are switched
   on, it may also choose 1 Bulletin (see "When does `make daily` draft a
   Bulletin?" below). Each pick comes with its aim: the search it should
   answer (step 2 below); a pick without one is listed with a `✗` and
   `no aim`.
3. Starts a skeleton file for each pick.
4. One Claude session writes each draft into its aim, a second one
   fact-checks it.
5. Commits the drafts with your check list at
   `.scratch/daily/<today>/review-queue.md`.

It never publishes, never pushes, never marks anything verified. It
refuses to start if you have uncommitted changes, so commit or stash
first. It prints its Claude cost at the end.

Drafts are dated in India time: `published:` ends in `+05:30`. So a run
just after midnight (say 00:24 on 24 November) dates its drafts 24
November, and `<today>` in the check list's folder is that India day too.
Older pieces keep the UTC times (ending in `Z`) they were published
with; nothing live changes date.

Want to see the picks without writing anything? `make daily DRY=1`.
It still fetches the Sources and asks Claude to choose, then prints what
it would pick, each pick with its aim, and stops.

**When does `make daily` draft a Bulletin?** Only while Bulletins are
switched on (`bulletins_enabled: true` in `site.yaml`), at most one a day,
and never for a past day (a Gap Day). The first line `make daily` prints
says how many it may draft today:

```text
Explainer drafts waiting: 2 (Today 2026-11-26: 2 slots open; Explainers: up to 2 today plus 0 for Gap Days; Briefs: up to 2 today; Bulletins: 0)
```

`2 slots open` is what today still has room for: one Brief and one
Explainer, or two of one kind when the other has none.

`Bulletins: 0` means none today: Bulletins are switched off (they are,
until you turn them on, section 7), or today already has a Bulletin draft
or a live one. Then a Bulletin the Claude session picks anyway is listed
with a `✗` and is not drafted. `Bulletins: up to 1` means it may draft
one. The rule (ADR-0020): a Brief when a live Explainer teaches the
event's lesson, otherwise a Bulletin when the Lead is a technical change
(a release, deprecation, advisory, root-cause report or RFC), even one
the reader has nothing to do about. One Lead never becomes two pieces. It
never picks funding, layoffs, earnings, acquisitions, court rulings,
government policy, people stories, deals or gadgets.

### Step 2: verify

Open `.scratch/daily/<today>/review-queue.md`. For each draft it lists:

- the file,
- its **Aim**: the primary query the page should answer, four to six
  follow-up queries, the gap in today's search results and the artifact,
  the table or diagram that fills it (the [query-first guide](editorial/query-first-guide.md)).
  Check that the title and the first lines answer the primary query and
  that each follow-up query gets its answer. The aim stays in the queue,
  never in the published page,
- a tick list "Drafter asks you to check",
- a list "Fact-checker could not confirm" (check these hardest),
- a tick list "Self-edit before you verify": the
  [self-edit checklist](editorial/self-edit-checklist.md) for that draft
  (a Brief or a Bulletin gets only the lines that fit it),
- a line `Minutes spent: __` for your time (Phase 0, below),
- a line `Reviewer: __`: the Reviewer who takes the draft writes their id
  from `site.yaml`'s `reviewers` there, so you release it under the right
  name ("Releasing with a Reviewer", below). While no Reviewer is listed,
  leave it blank.

A Bulletin (file under `content/bulletins/`) also shows its Source (the
one document it reports), its beat, and a deadline like "Publish within 72
hours of the Lead's date, by 2026-11-26 14:30 IST". Verify and release it
before that time. If you miss it, delete the draft (`git rm`): a Bulletin
is never moved to another day.

First, read the draft once and tick the self-edit boxes as you go. They
check the writing (is the point clear, do the headings tell the story,
are the sentences short), not the facts. Fix the writing in the draft
yourself where a line fails. Ticking them is not verifying, and it never
stands in for `verified:`.

Then open the draft and its Source side by side and check every line of
the other two lists against the Source. Fix wording in the draft yourself
if needed. If a claim is wrong and cannot be fixed, delete the draft file
(`git rm`).

When you finish a draft, write how many minutes it took you in its
`Minutes spent: __` line. Replace `__` with a plain whole number, for
example `Minutes spent: 35`. Count everything: reading, the self-edit
boxes and checking the claims. Start a timer when you open the draft and
stop it after the last claim. This line is only your time log. It never
stands in for `verified:`; `make release` still sets that.

Then save your fixes and your minutes in one commit (`make release`
refuses to start while files have changes):

```sh
git commit -am "Checked drafts: fixes and minutes spent"
```

To see a draft as a web page: `make dev`, then open
http://localhost:3000. Drafts show in this local preview.

### Step 3: release

Once every draft in the check list is verified:

```sh
make release                 # every draft; or FILES="content/briefs/a.md content/explainers/v/b.md"
git push origin main
scripts/publish.sh cf        # go live on hastcode.com
```

`make release` does, for each draft: removes `draft: true`, sets
`verified:` to today, sets `reviewed:` to now on Explainers, keeps
`published:` as the draft has it, runs the production build, and commits
with a "Release <day>: ..." message. "Today" and "now" are in the
draft's own time: India time for a draft ending in `+05:30`, so
releasing at 00:30 in India gives `verified:` the new India day. Only
you run it; an agent never does.
`make release DRY=1` shows what it would do.

#### Releasing with a Reviewer

A Reviewer is a real person who verifies drafts, claim by claim, before
you release them (ADR-0021); you are one too, for a draft you verify
yourself. List each one in `site.yaml` under `reviewers:`, with their
agreement to be named: a short id, their name as Readers should see it,
and their public profile pages, one full `https://` address per line:

```yaml
reviewers:
  - id: first-last
    name: First Last
    same_as:
      - https://github.com/first-last
```

While the list is empty, releasing works exactly as above. Once anyone is
on it, every release names the Reviewer who verified the drafts it
releases, by id:

```sh
make release REVIEWER=first-last DRY=1   # the plan, with the Reviewer's name on every line
make release REVIEWER=first-last
```

It writes `reviewer: first-last` under `verified:` on each Piece, and the
commit reads "Release <day>: <titles>, verified by First Last". The Piece
then shows "Verified by First Last on <day>", linking their first
profile, and tells search engines that person checked it. Pieces released
before keep showing the owner. Without `REVIEWER=`, or with an id not in
the list, it stops before changing anything and lists the ids. Never
type `reviewer:` by hand: the build fails a Piece whose Reviewer is not
in `site.yaml` (`reviewer-unknown`).

Two Reviewers on one day: one release each, naming its own files.

```sh
make release REVIEWER=first-last FILES="content/briefs/a.md"
make release REVIEWER=other-person FILES="content/explainers/v/b.md"
```

With `editorial_desk` set in `site.yaml` (ADR-0022, today "HastCode
Editorial"), no person is named: every verified Piece, old and new, shows
"Verified by HastCode Editorial on <day>", linking the Editorial Policy.
Keep `reviewers: []` and release with plain `make release`; `owner_name`
may stay blank, Bulletins included.

A day holds two Explainers, plus one Bulletin, which never takes an
Explainer's place. Briefs have no daily cap: every Brief goes live on its
own day (ADR-0023). `make release` releases every draft. When a draft's
day is already full, it first moves the draft to the open day nearest
today, keeping its clock time, and prints a line for each move:

```text
moved	explainers/v/b.md	2026-12-21	2026-12-20
```

- **An Explainer** can move to any open day back to 2026-10-30.
- **A Bulletin** moves only inside its Lead's 72 hours, never before its
  Lead's time, so it stays valid.

The release commit lists every move. `make release DRY=1` shows the
moves and the release first, and changes nothing.

A draft with no open day is the only kind left as a draft. It prints a
line saying so:

```text
release: explainers/v/b.md is held: 2026-11-26 has no slot left for it ..., and no day back to 2026-10-30 has one either: delete it (git rm) or release it in place of another with FILES=
```

Either delete it:

```sh
git rm content/explainers/<v>/<file>.md
git commit -m "Delete a held Explainer draft"
```

or release it instead of another piece on that day, naming the pieces you
want:

```sh
make release FILES="content/explainers/<v>/<the one you want>.md"
```

If nothing fits at all, it changes nothing and says why. With `FILES=` it
moves and holds nothing: it refuses if a day would go over, naming the day
and the files. It also refuses a Bulletin whose Lead is more than 72
hours old by the time you release (section 7, "Why `make release` may
refuse a Bulletin").

While Bulletins are switched off (`bulletins_enabled: false` in
`site.yaml`), `make release` never releases a Bulletin. It leaves every
Bulletin draft as a draft, says so, and releases the rest. If you name a
Bulletin in `FILES=`, it refuses; take it out of `FILES=`.

`scripts/publish.sh vl` first sends the same commit to the QA copy
(https://qa.hastcode.com/) if you want to look before going live.

Watch the deploy: `gh run list --workflow=publish.yml --limit 2`. When it
says `success`, the page is at `https://hastcode.com/briefs/<slug>/` or
`https://hastcode.com/<vertical>/<slug>/`.

### If `make build` fails

| Error says | Meaning | Fix |
|---|---|---|
| `unverified` | A non-draft piece has no `verified:` line, or the date is before `published`, or in the future | Add or fix `verified:` |
| `publish-pace` | More than 2 Explainers, or more than 1 Bulletin, share one `published` day (Briefs are not counted) | Put `draft: true` back on the extras and run `make release`, which moves them to open days. For Bulletins, keep one and put `draft: true` back on the rest |
| `html-size` | Page too big (limit about 51 KB) | Cut words or a diagram |
| `broken-link` | A link in the piece is dead | Fix or remove it |
| `brief-length` | Brief over 250 words | Cut words |
| `brief-explainer-link` | Brief does not link a live Explainer | Link one in "Why it matters" and in `explainers:` |
| `bulletin-length`, `bulletin-sections`, `bulletin-source`, `bulletin-lead-age`, `bulletin-beat`, `bulletin-keys`, `bulletin-explainer-link` | A Bulletin breaks its shape: over 250 words, not the three sections in order, not one `source_url`, a Lead over 3 days old, no beat tag first, a `vertical`/`kind` line, or `explainers:` not matching its Explainer links | Do what the message says; each points at `docs/editorial/bulletin-writing-guide.md` |
| `ai-note` | A piece or page says AI made it ("drafted with AI", "written with the help of AI", "this piece is AI-generated") | Delete that line or those words. No AI note is ever published. Writing about AI as a topic is fine |
| `review-overdue` | An Explainer's `reviewed:` date is old | Re-read it, update `reviewed:` |
| `owner-name` | `owner_name` in `site.yaml` is blank while Bulletins are on (with Bulletins off it is only a warning) | Type the AdSense account holder's name into `owner_name` (section 3) |
| `owner-links` | An `owner_same_as` line in `site.yaml` is not a full `https://` address | Write it as `https://...`, or delete the line (section 3) |

**Only want the errors?** Every build also prints hundreds of writing
warnings (below), and the errors come first, so they scroll off the top.
To see just the errors and the last line:

```sh
make build 2>&1 | grep -E '^(error|build failed)'
```

### Writing warnings (they never block anything)

The build points at three writing habits. They are warnings: they never
fail `make build`, never stop `make release`, and never block a Publish.
Fix them when you edit; nothing already live has to change.

| Warning says | Meaning | Fix |
|---|---|---|
| `sentence-length` | A sentence over 40 words. The message names the section, the first six words and the count | Split the sentence. A deliberate list may stay long. If it quotes a Source, split our own words around the quote; never change the quote |
| `banned-word` | A hype or filler word from the banned list in voice rule 5 (`docs/editorial/house-byline-voice.md`) | Cut the word. Words inside quotation marks never warn. A product's name is not hype (Dropbox's "Magic Pocket"): leave that warning |
| `question-heading` | A `##` heading that ends in "?" | Restate it as the answer ("Why do terms only go up?" → "Terms only go up"). FAQ questions in a Repo Profile are fine |

Code, tables, quotes in `>` boxes and link addresses are never checked.

### Missed a day? `make daily` fills it

If you skip a morning, the next `make daily` looks back up to 3 days
(counted from today in India) for days with fewer than two Explainers and
Briefs (a **Gap Day**; a Bulletin on that day does not count) and drafts
Explainers for them, oldest day first, two per
day, up to 6 drafts in one run with today's (today's Bulletin, if any, is
extra: it never takes an Explainer's place). Such a
draft already carries that past day in `published:`; the check list says
"Fills Gap Day 2026-11-13". `make release` keeps that day. Gap Days never
get Briefs or Bulletins: they go stale, so they are never moved to a past
day. (ADR-0012, ADR-0015)

### Phase 0: log your minutes for 14 days

For 14 days you log how long your checking takes (ADR-0015). It no
longer holds Bulletins back (ADR-0020, section 7); it shows whether you
have time for one more piece a day. Each morning, fill every draft's `Minutes spent: __` line and commit
it (Step 2). Then, any time, see your totals. It only reads; it changes
nothing:

```sh
make minutes
```

It prints something like this:

```text
2026-11-25  70 minutes (2 drafts)
2026-11-26  45 minutes so far, incomplete: 1 of 2 drafts not filled in

Not filled in (fill each in with whole minutes; nothing is guessed):
- .scratch/daily/2026-11-26/review-queue.md: content/briefs/acme-queue-outage.md: blank

Average over the 4 days so far: 57.5 minutes a day with drafts (115 minutes over 2 days with drafts, 2026-11-25 to 2026-11-28); incomplete, so at least this: 2026-11-26 not all filled in
Phase 0: day 4 of 14, started 2026-11-25 (the first review queue with a Minutes spent line); the 14 days end on 2026-12-08.
```

How to read it:

- **One line per day**: the minutes you logged that day. "incomplete"
  means a line that day is still `__`, or is not a plain number. Each one
  is listed under "Not filled in" with its file. Fill it in, commit, and
  run `make minutes` again. It never guesses a number for you.
- **The average**: every minute logged in the last 14 days, divided by
  the days that had drafts, so it is what one morning of checking costs
  you. A day with no drafts is left out; the total in brackets counts
  every minute. Before 14 days have passed it says "Average over the N
  days so far". "incomplete" means the real average is higher.
- **When the 14 days end**: Phase 0 starts on the first day whose check
  list has a `Minutes spent` line. It ends 13 days later, on the date the
  "Phase 0:" line prints. From that day on it says "the 14 days ended on
  <date>", and the average line starts "14-day average".

Check lists from before Phase 0 have no `Minutes spent` line, so
`make minutes` leaves them out. When the 14 days have ended and nothing
is "incomplete", write the 14-day average into ticket 13
(`.scratch/hastcode-bulletins/issues/13-turn-bulletins-on.md`).

## 5. Why did `make daily` make only Briefs today?

Because **four Explainer drafts were already waiting**. The rule: while
4 or more Explainer drafts sit unpublished, `make daily` drafts 0 new
Explainers (Briefs still, because they expire in 72 hours). This stops
the backlog growing. Clear it by releasing two Explainers a day.

**And why no Bulletin?** Look at the first line it printed. `Bulletins: 0`
means Bulletins are switched off (until you turn them on), or today
already has one, drafted or live. `Bulletins: up to 1` with no Bulletin
picked means no fresh Lead was a technical change in scope; the check list's
"Leads the editor rejected" says why for each one it looked at.

## 6. How to get the other kinds

**Option A, let `make daily` draft Explainers anyway:**

```sh
make daily EXPLAINERS=2            # force up to 2 Explainers today
make daily BRIEFS=0 EXPLAINERS=2   # Explainers only, no Briefs
make daily BACKLOG=8               # raise the waiting limit from 4 to 8
```

**Option B, pick a specific Lead yourself:**

```sh
make intake                 # refresh the Lead list, no AI, cheap
open .intake/queue.md       # find the Lead's 8-letter ID
make lead ID=abcd1234 KIND=case-study VERTICAL=databases-storage
```

`KIND` is `brief`, `case-study`, `concept`, `comparison` or `bulletin`. A Brief also
needs `EXPLAINER=<slug>` naming the live Explainer it links. A Bulletin
needs a Lead at most 3 days old with a date, and a beat: add
`BEAT=security` (or `cloud-and-developer-tools`, `os-browsers-and-runtimes`,
`ai-platforms`, `standards-and-protocols`) when its Source names none.
It lands in `content/bulletins/` and stays `draft: true` while Bulletins
are switched off. If `make intake` prints `undated <Source>: "…" not
listed`, that item had no date, so it can never be a Bulletin; nothing to
do (it is printed once). This writes a
skeleton file with empty headings. Then open Claude Code in the repo and
say: "Draft `content/explainers/<vertical>/<slug>.md` following
`docs/editorial/<kind>-writing-guide.md` and `docs/editorial/house-byline-voice.md`,
self-edit it with `docs/editorial/self-edit-checklist.md`,
then fact-check every claim against its Source. Keep `draft: true`."
Then go through the same checklist yourself while you read the draft,
before you check its claims.
Check the page size with
`scripts/daily/check-page.sh content/explainers/<vertical>/<slug>.md /tmp/check`.

Hide a Lead you never want: `make lead-dismiss ID=abcd1234`. Leads
vanish by themselves after 7 days.

**Option B with a link that is not in the queue:** give `LINK=` in
place of `ID=`, with `KIND=` and the same options. You get the same
skeleton a queued Lead of that kind gets, with the link as its Source.

```sh
make lead LINK='https://example.com/blog/the-post' KIND=concept VERTICAL=distributed-systems TITLE='How the cache warms itself'
make lead LINK='https://example.com/advisories/ex-1' KIND=bulletin BEAT=security PUBLISHED=2026-12-14T09:30:00Z SLUG=example-runtime-fix
```

Keep the link in single quotes: an address with `&` or `?` would
otherwise be read by your shell. Nothing is fetched; the link stays text
until a drafting session reads it. `TITLE=` sets the title and the file
name; with `SLUG=` alone the file is named by it and the title stays a
`TODO(author)` for the draft. A Bulletin also needs `PUBLISHED=`, the
document's own date, at most 3 days old. A link that is not an `http` or
`https` address is refused, and so is one that is already a Lead in the
queue or picked: the error names that Lead's ID, so pick it with `ID=`.
The link is recorded as picked, so `make intake` never lists the same
document as a new Lead.

**Option B, all the way to a draft: `make write`.** Give a link, a
keyword or a topic (any one, or several) and get one draft, drafted and
fact-checked exactly as `make daily` does it, plus its review packet.

```sh
make write LINK='https://go.dev/doc/devel/release#go1.27.3' DRY=1   # see the plan first, writes nothing
make write LINK='https://go.dev/doc/devel/release#go1.27.3'         # the document itself is the Source
make write KEYWORD='go request smuggling fix'                       # finds the first-party Source
make write TOPIC='how retry budgets stop retry storms' KIND=concept VERTICAL=distributed-systems
make write KEYWORD='acme cache outage' EXPLAINER=metastable-failures SLUG=acme-cache-outage
```

One Claude session reads the request and chooses what `make daily`'s
chooser would: the first-party Source, the kind, the beat or Vertical,
the slug and the aim (the queries the page answers). With no link it
searches for the company's or project's own document; when there is
none it stops, says why, and writes nothing. Override any choice with
`KIND=`, `VERTICAL=`, `BEAT=`, `EXPLAINER=` (a Brief's live Explainers)
or `SLUG=`; a value outside its list, a used slug or a link that is not
an `http` or `https` address is refused before any session starts.
`DRY=1` prints the plan (Source, kind, beat or Vertical, slug, aim and
today's open slots) and writes nothing. Without it the skeleton comes
from the link (as with `LINK=` above), the daily drafter and
fact-checker write it, and the draft and its review packet (an entry in
`.scratch/daily/<date>/review-queue.md`, with what you asked for) are
committed on your branch. It starts only with no uncommitted changes to
tracked files. The draft keeps `draft: true` and is dated today: it
counts against today's slots, and `make release` holds it like any other
draft when the day is full. Keep the values in single quotes.

**Option C, write from scratch, no Lead:** copy the template
`docs/editorial/<kind>-template.md` into the right folder, keep
`draft: true`, follow the writing guide, then self-edit with
`docs/editorial/self-edit-checklist.md` before you check the claims.

**Repo Profiles** are different: `make fetch REPO=owner/name
MD=content/explainers/<vertical>/<slug>.md` fetches the Fact Pack from
GitHub. `make refresh` re-fetches all of them; it exits with `Error 3`
when anything changed, which is normal: review the diff, commit, push.
If you ran the quickstart, add one line right after its command block
saying when, on what machine, and whether it worked as written, e.g. "We
ran the quickstart on 2026-11-17 on macOS 26, at v0.5.0: it worked as
written" (leave the commands as they are, and skip the line if you did
not run them).

## 7. Bulletins: turning them on and running them

A **Bulletin** is a short report (250 words at most) of one first-party
document, such as a release, a security advisory, a deprecation notice
or an RFC: what changed in a product, platform or specification, who is
affected, and what to do when there is anything to do. It is credited to
its beat's house byline, one of five (`site.yaml` `bylines.bulletins`,
ADR-0021): Nadia Okafor (security), Tomas Eklund (cloud and developer
tools), Kenji Hallberg (OS, browsers and runtimes), Anjali Subramanian
(AI platforms) and Devon Gallagher (standards and protocols); `make lead`
writes it and the build fails any other. At most one goes live a day, on
top of the two Explainers (ADR-0015, ADR-0020).

Everything for Bulletins is built and switched off. Until you turn them
on, `make daily` drafts none, `make release` releases none, and the live
site has no Bulletins section. Nothing else has to happen first: ADR-0020
dropped the two conditions ADR-0015 set (a lawyer's answer and Phase 0's
14 days). The two notes below are advice.

### Advice: ask a lawyer about India's IT Rules

India's IT Rules 2021, Part III, set duties for publishers of "news and
current affairs content". Whether they reach HastCode is a legal
question. This runbook does not answer it, and neither can Claude: ask
a lawyer, and get the answer in writing. Ask:

1. Does Part III of the IT Rules 2021 apply to HastCode's Briefs (live
   now) and to its Bulletins (as described above)?
2. If it does, what must HastCode do, and by when: before the first
   Bulletin goes live, and for the Briefs already live?

Send section 4.7 of `docs/research/tech-news-section.md` with the
question as background. It quotes the rules and court orders we read,
and it says it is not legal advice.

You need not wait for the answer to turn Bulletins on: you publish with
the question open and accept that risk (ADR-0020). Keeping Bulletins
technical (never funding, layoffs, earnings, acquisitions, court rulings,
government policy or people stories) lowers the chance that Part III
applies; it does not settle it.

When the answer comes, record it in ticket 13
(`.scratch/hastcode-bulletins/issues/13-turn-bulletins-on.md`): at the
bottom, under `## Comments`, write the date of the answer and, in one or
two lines, what it says. Keep the letter itself with your own papers. If
it says Part III applies, do each duty it lists, or give each one its own
ticket.

### Advice: look at your checking time

Your `Minutes spent` lines (section 4, "Phase 0: log your minutes for 14
days") no longer hold Bulletins back (ADR-0020), but they still show
whether one more short piece a day fits your mornings. See them
(read-only):

```sh
make minutes
```

A Bulletin costs about what a Brief does (its `Minutes spent` lines in
the check lists): one Source and 250 words at most. If your average plus
one more Brief does not fit the time you have each morning, you may
leave Bulletins off for now.

### Turn them on

1. Fill in `owner_name`, if you have not yet (section 3, "Put the
   owner's name on the About page"). With Bulletins on, `make build`
   stops while it is blank.
2. Open `site.yaml` and change `bulletins_enabled: false` to
   `bulletins_enabled: true`. Save, and commit it:

   ```sh
   git commit -m "Turn Bulletins on (ticket 13)" site.yaml
   ```

3. Check that `make daily` may now draft one (read-only). The last line
   should be `1`:

   ```sh
   make -s generate && go run ./cmd/release -bulletin-allowance
   ```

   `0` with `bulletins_enabled is false` under it: step 2 did not save.
   `0` with `already has one`: today has a Bulletin already; that is fine.
4. Push: `git push origin main`.
5. For the weekly check, add three URL channels in AdSense (Reports, the
   Settings icon, URL channels, Add channel; one address per line):
   "Bulletins" with `hastcode.com/bulletins`, "Briefs" with
   `hastcode.com/briefs`, and "Explainers" with the six Verticals
   (`hastcode.com/distributed-systems` and the other five, section 2).

Nothing changes on the live site yet. The Bulletins section, its menu
link and its feed appear with the first Bulletin you release and
Publish. Write that Publish date in ticket 13: the 90 days below count
from it.

### A Bulletin day

A Bulletin goes through the normal morning (section 4). Only this
differs:

- **Drafted.** `make daily` drafts at most one, only for today, and only
  for a technical change no live Explainer teaches as a Brief (section 4,
  Step 1). To start one from a Lead yourself:
  `make lead ID=<id> KIND=bulletin` (section 6, Option B). The rules are
  in `docs/editorial/bulletin-writing-guide.md`.
- **Verified.** Like a Brief, against its one Source (section 4,
  Step 2). The check list gives its deadline: 72 hours after the Lead's
  date. Missed it? `make release` refuses it as expired: delete the draft
  (`git rm`); a Bulletin is never moved to another day.
- **Released.** `make release` takes it with the other drafts (section
  4, Step 3). See first what it would do:

  ```sh
  make release DRY=1
  ```

### Why `make release` may refuse a Bulletin

- **Bulletins are switched off.** It leaves every Bulletin as a draft and
  says so, and refuses one named in `FILES=` (section 4, Step 3).
- **The day already has a Bulletin**, live or another draft. A plain
  `make release` releases the earlier one and holds the other (it says
  `is held` and names it); with `FILES=` it refuses, saying `would hold 2
  Bulletins, over the cap of 1 a day`. Keep one and delete the other
  (`git rm`).
- **The Bulletin has expired.** More than 72 hours have passed since its
  Lead's date (`lead_published`), counted to the moment you run `make
  release` in India time, not to the draft's `published`. It says `has
  expired` and names the file. A Bulletin is never moved to another day,
  so delete it and release the rest:

  ```sh
  git rm content/bulletins/<file>.md
  git commit -m "Delete an expired Bulletin draft"
  make release
  ```

  A Bulletin with no `lead_published` line is refused the same way: put
  the Lead's date back (the check list's Source shows it) or delete it.
- **The build after it fails** with a `bulletin-...` or `owner-name`
  error: see "If `make build` fails" in section 4.

### The weekly check

Once Bulletins are live, once a week. Keep the numbers
in `.scratch/hastcode-bulletins/weekly-checks.md`, one row a week, and
commit it. The first week, start the file with this (put your own daily
time budget in), and tick ticket 13's last box:

```text
Daily time budget: __ minutes

| Week ending | Minutes a day | Bulletins indexed | Top stories, News, Discover | Ad income: Bulletins / Briefs / Explainers | Rest of the site | Corrections | Good week? |
|---|---|---|---|---|---|---|---|
```

| Number | Where to read it | Good when (research §3.8) |
|---|---|---|
| Minutes a day | `make minutes`, the `14-day average` line (minutes a day with drafts) | Inside your daily time budget, nothing "incomplete", and this week no Gap Day and no expired Bulletin draft (the two commands below) |
| Bulletins indexed | Search Console, Indexing, Pages: open "Crawled – currently not indexed" and "Discovered – currently not indexed" and look for `/bulletins/` addresses. Count the Bulletins over 14 days old on https://hastcode.com/bulletins/ | At least 90% of the Bulletins over 14 days old are indexed, and Bulletins are no more often "Crawled – currently not indexed" than Explainers. Google says not to expect every page indexed, so compare the kinds |
| Top stories, News and Discover impressions | Search Console, Performance: "Search results" with Search type News, then the "Google News" report, then "Discover". In each, a Page filter "URLs containing `/bulletins/`", the last 7 days compared with the 7 before. If Search Console does not show one of these reports yet, write 0 | Above zero and higher than the week before |
| Ad income per section | AdSense, Reports, the Settings icon, URL channels, "View report" beside each channel, last 7 days. Write earnings and page RPM for each | There is no income target. Good when AdSense's Policy center shows no "low-value" or "replicated content" issue |
| The rest of the site | Search Console, Performance, "Search results" with a Page filter "URLs not containing `/bulletins/`", compared with the week before; and Security & Manual Actions, Manual actions | Clicks and impressions not falling since Bulletins began, and Manual actions shows no issue |
| Corrections | Your fixes to live Bulletins: `git log --since='7 days ago' --oneline -- content/bulletins/` lists every commit that touched one | At most 1 correction that changes a fact per 20 Bulletins |

The two commands for the first row (both read-only):

```sh
make -s generate && go run ./cmd/release -gaps -lookback 7
git log --since='7 days ago' --diff-filter=D --name-only --format= -- content/bulletins/
```

The first prints one line per Gap Day in the last 7 days; nothing means
none. The second lists the Bulletin drafts deleted this week; each one
you deleted because its 72 hours ran out is an expired draft.

A week is good when every row meets its "Good when". Write "yes" or
"no" in the last column. A manual action, an expired Bulletin draft or a falling share
indexed is worse than a bad week: research §3.8 says to step back at
once, to Bulletins inside the two a day. That change is yours to make,
by a new ADR.

### When to ask for two a day

When Bulletins have been live for 90 days (from the first Publish date
in ticket 13) and your last four rows in a row say "yes", you may ask for
two Bulletins a day. It is not a setting: the cap of one is ADR-0015's,
so it takes a new ADR. Open Claude Code and say: "Draft an ADR for two
Bulletins a day from `.scratch/hastcode-bulletins/weekly-checks.md`
(ADR-0015, research §3.8)." More than two a day needs new evidence as
well (research §3.8).

## 8. Rules to remember

- Two Explainers a day, counted by `published` day, plus at most one
  Bulletin once Bulletins are on; Briefs are not capped (ADR-0023). The
  build and `make release` enforce both; `make release` moves the extras
  to open days and holds only those with none. `make daily` still drafts
  one Brief and one Explainer a day. The day is read in the piece's own time:
  a draft ending in `+05:30` counts for its India day. Drafts are dated
  in India time.
- `verified` is yours alone (`make release` writes it when you run it).
  Same day as `published` or later, never before, never in the future.
- `reviewer` is your Release's too (`REVIEWER=`, section 4): it names the
  real person who verified the piece, and only someone in `site.yaml`'s
  `reviewers:`. Never a house byline.
- A Brief must be published within 72 hours of its Lead's date. A Brief
  draft older than that cannot be published; delete it or turn the topic
  into an Explainer later.
- Every claim links its Source. Quotes short and credited. Diagrams
  redrawn in Mermaid, never copied.
- No AI note. Nothing a reader sees says a piece was drafted with AI
  (ADR-0014). The build stops on it (`ai-note`). Writing about AI as a
  topic is fine.
- Nothing from GitHub Actions ever fetches or drafts. It only tests,
  builds previews and deploys a tag.

## 9. Folders you will touch

| Path | What is in it |
|---|---|
| `content/briefs/`, `content/bulletins/`, `content/explainers/<vertical>/` | The pieces |
| `.scratch/daily/<date>/review-queue.md` | Your check list for that day's drafts, with a `Minutes spent` line per draft |
| `.scratch/hastcode-bulletins/weekly-checks.md` | Your weekly Bulletins numbers, once they are live (section 7) |
| `.intake/queue.md` | Current Leads with IDs (local, not committed) |
| `.intake/daily/<run>/` | Logs and cost of each `make daily` run |
| `.intake/write/<run>/` | Logs and cost of each `make write` run |
| `docs/editorial/` | Templates and writing guides per kind, and the self-edit checklist |
| `sources.yaml` | The watched websites; add one with a reason in the commit. The Bulletin ones are at the end, each with a `terms` note saying what its website allows |

## 10. Words

- **Lead**: a new article or incident found by Intake, not yet a piece.
- **Piece**: one page on the site, any kind.
- **Explainer**: Case Study, Concept, Comparison or Repo Profile.
- **Bulletin**: a short report of one first-party document, credited to its beat's House Byline (one of five, section 7); switched off until you turn it on (section 7).
- **Vertical**: one of the six sections.
- **Source**: the first-party page a claim comes from.
- **Fact Pack**: the fetched JSON beside a Repo Profile.
- **Draft**: `draft: true` in the file; shows locally and in previews, never in production.
- **Verified**: `verified: YYYY-MM-DD`; your record that every claim was checked.
- **Reviewer**: a real, named person who verified a draft; `reviewer:` records who, beside `verified:`.
- **Phase 0**: the first 14 days you log your checking minutes (`make minutes`); a record, no longer a condition for Bulletins (ADR-0020).
- **Publish**: a git tag made by `scripts/publish.sh`; `cf` is production, `vl` is QA.

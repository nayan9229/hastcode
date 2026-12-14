#!/usr/bin/env python3
"""Write the Author's check list for one make daily run (ADR-0009).

usage: report.py <run dir> <yyyy-mm-dd>
Reads picked.json and each <slug>.draft.json / <slug>.check.json (claude -p
JSON output) from the run dir, and leads.json for a Bulletin's Source and
72-hour deadline; writes .scratch/daily/<date>/review-queue.md, each
draft's entry with the aim it was drafted to (ADR-0021)
(appending when several runs share a day) and prints the run summary.
A make write run (scripts/write.sh) is one such entry, its review packet,
with the Author's input from input.json beside it.
"""
import datetime, json, os, pathlib, re, sys
from aim import listed

run, day = pathlib.Path(sys.argv[1]), sys.argv[2]

# The self-edit checklist (docs/editorial/self-edit-checklist.md): one
# unticked box per "- [ ]" line under its "## The checklist" groups.
CHECKLIST = pathlib.Path(__file__).resolve().parents[2] / "docs/editorial/self-edit-checklist.md"
CHECKLIST_LINK = "../../../docs/editorial/self-edit-checklist.md"  # from .scratch/daily/<date>/
NOTE = re.compile(r"\s*\*\(([^*]*)\)\*\s*$")

def checklist():
    """[(group, line, [notes])] from the checklist doc ([] when it is missing)."""
    items, group, inside = [], None, False
    body = CHECKLIST.read_text() if CHECKLIST.exists() else ""
    for raw in body.splitlines():
        if raw.startswith("## "):
            inside = raw == "## The checklist"
        elif inside and raw.startswith("### "):
            group = raw[4:].strip()
        elif inside and group and raw.startswith("- [ ] "):
            line_text, notes = raw[6:].rstrip(), []
            while (m := NOTE.search(line_text)):
                notes.insert(0, m.group(1))
                line_text = line_text[:m.start()]
            items.append((group, line_text, notes))
    return items

KIND_NAMES = {"brief": "Brief", "bulletin": "Bulletin", "case-study": "Case Study", "concept": "Concept",
              "comparison": "Comparison", "repo-profile": "Repo Profile"}
# The short kinds: no hook, nut graf, TL;DR, diagram or worked example.
SHORT = ("brief", "bulletin")

def self_edit(kind):
    """The Author's unticked self-edit boxes for one drafted Piece: a Brief
    and a Bulletin drop the "(not in a Brief)" lines, every kind but a Brief
    the "(Brief only)" ones and every kind but a Bulletin the "(Bulletin
    only)" ones, and a "(<Kind>: …)" note is shown only on that kind's
    entry."""
    name, boxes = KIND_NAMES.get(kind, kind), []
    for group, text, notes in CHECKLIST_ITEMS:
        if ("not in a Brief" in notes and kind in SHORT) or ("Brief only" in notes and kind != "brief") \
                or ("Bulletin only" in notes and kind != "bulletin"):
            continue
        own = [n.split(": ", 1)[1] for n in notes if n.startswith(name + ": ")]
        boxes.append(f"- [ ] {group}: {text}" + "".join(f" ({n})" for n in own))
    if not boxes:  # never drop the step: one box pointing at the doc
        boxes = ["- [ ] Self-edit the draft with `docs/editorial/self-edit-checklist.md` (not found when this list was written)"]
    return [f"**Self-edit before you verify** ([checklist]({CHECKLIST_LINK})), ticked by you while you read the draft:"] + boxes + [""]

CHECKLIST_ITEMS = checklist()
# One per drafted Piece; scripts/daily/minutes.py reads it back.
MINUTES = "Minutes spent: __"
# One per drafted Piece (ADR-0021): the Reviewer who takes the draft writes
# their id from site.yaml's reviewers here, so the Author releases it under
# the right name. Nothing reads it back: the release takes REVIEWER=.
REVIEWER = "Reviewer: __"
picked = json.load(open(run / "picked.json"))
select = json.load(open(run / "select.json"))

def load(name):
    try:
        d = json.load(open(run / name))
        return d.get("structured_output") or {}, d.get("total_cost_usd") or 0
    except Exception:
        return {}, 0

# The run's open Leads (candidates.py): a Bulletin's Source and Lead date.
try:
    LEADS = {l["id"]: l for l in json.load(open(run / "leads.json"))}
except Exception:
    LEADS = {}
INDIA = datetime.timezone(datetime.timedelta(hours=5, minutes=30), "IST")
# A copy of content.MaxLeadAge (internal/content/pace.go), the Go source of
# truth make release refuses an expired Bulletin by: change them together.
MAX_LEAD_AGE_HOURS = 72

def bulletin(p):
    """A Bulletin's deadline, Source and beat (ADR-0015): it is Published
    within 72 hours of its Lead's date, the document's own, or not at all."""
    lead = LEADS.get(p["id"], {})
    when = "72 hours after its `lead_published`"
    if lead.get("date"):
        date = datetime.datetime.fromisoformat(lead["date"].replace("Z", "+00:00"))
        when = "by " + (date + datetime.timedelta(hours=MAX_LEAD_AGE_HOURS)).astimezone(INDIA).strftime("%Y-%m-%d %H:%M IST")
    return [f"**Publish within 72 hours of the Lead's date**, {when} (`lead_published` plus 72 hours). "
            "A Bulletin is never moved to a Gap Day: past that time it is stale, so delete it (`git rm`) instead of releasing it.", "",
            f"Source: {lead.get('link') or 'its `source_url`'} · beat `{p.get('beat') or lead.get('beat') or '?'}`", ""]

GUIDE_LINK = "../../../docs/editorial/query-first-guide.md"  # from .scratch/daily/<date>/

def aim(p):
    """The aim the chooser gave the pick (ADR-0021), for the Reviewer to
    judge the page against; nothing for a pick from before query-first
    drafting. It lives here and in the run dir, never in the Piece."""
    a = p.get("aim")
    if not a:
        return []
    return [f"**Aim** ([query-first]({GUIDE_LINK})): does the page answer these?", ""] + listed(a, "- ") + [""]

def code(text):
    """text as Markdown inline code, whatever backticks it holds."""
    return f"`` {text} ``" if "`" in text else f"`{text}`"

# The Author's input to make write (resolve.py input); none for make daily.
# A malformed one fails here, by its path, rather than lose the input.
ASKED = {}
if (run / "input.json").exists():
    try:
        ASKED = json.loads((run / "input.json").read_text())
    except json.JSONDecodeError as e:
        sys.exit(f"report.py: {run / 'input.json'}: {e}")

def asked():
    """What the Author asked make write for, as given: the request and
    every override."""
    if not ASKED:
        return []
    names = (("link", "Link"), ("keyword", "Keyword"), ("topic", "Topic"), ("kind", "Kind"),
             ("vertical", "Vertical"), ("beat", "Beat"), ("explainers", "Explainers"), ("slug", "Slug"))
    return ["**Asked for** (`make write`):"] + [
        f"- {name}: {code(', '.join(ASKED[k]) if isinstance(ASKED[k], list) else ASKED[k])}"
        for k, name in names if ASKED.get(k)] + [""]

cost = select.get("total_cost_usd") or 0
lines, drafted, dropped = [], 0, []
for p in picked:
    d, c1 = load(f"{p['slug']}.draft.json")
    c, c2 = load(f"{p['slug']}.check.json")
    cost += c1 + c2
    if not os.path.exists(p["path"]):
        dropped.append(f"- `{p['id']}` {p['slug']}: {d.get('reason') or 'not drafted'}")
        continue
    if d.get("status") != "drafted":
        dropped.append(f"- `{p['id']}` {p['slug']}: drafting failed, skeleton kept at `{p['path']}`")
        continue
    drafted += 1
    lines += [f"### {d.get('title')}", "",
              f"`{p['path']}` · {p['kind']} · {d.get('words', '?')} words · fact-checker: "
              + (f"{c.get('claims_checked')} claims checked, {len(c.get('fixed', []))} fixed, {len(c.get('removed', []))} removed" if c else "did not run"), ""]
    lines += asked()
    if p["kind"] == "brief":
        lines += ["**Publish within 72 hours of the Lead's date**, with or after its Explainer: " + ", ".join(p.get("explainers") or []), ""]
    if p["kind"] == "bulletin":
        lines += bulletin(p)
    if p.get("fills"):
        lines += [f"**Fills Gap Day {p['fills']}** (ADR-0012): `published` is that day; `make release` keeps it.", ""]
    lines += aim(p)
    if d.get("author_checks"):
        lines += ["**Drafter asks you to check:**"] + [f"- [ ] {x}" for x in d["author_checks"]] + [""]
    if c.get("unconfirmed"):
        lines += ["**Fact-checker could not confirm:**"] + [f"- [ ] {x}" for x in c["unconfirmed"]] + [""]
    lines += self_edit(p["kind"])
    lines += [MINUTES, REVIEWER, ""]  # Phase 0 (ADR-0015): make minutes totals the minutes
    if c.get("fixed") or c.get("removed"):
        lines += ["<details><summary>What the fact-checker changed</summary>", ""] \
            + [f"- Fixed: {x}" for x in c.get("fixed", [])] + [f"- Removed: {x}" for x in c.get("removed", [])] + ["", "</details>", ""]

skipped = select.get("structured_output", {}).get("skipped", [])
out = pathlib.Path(".scratch/daily") / day
out.mkdir(parents=True, exist_ok=True)
q = out / "review-queue.md"
head = [] if q.exists() else [f"# Daily review queue, {day}", "",
        "Drafted by `make daily` (ADR-0009) or `make write` (ADR-0021). Every Piece is `draft: true` and unverified. "
        f"First tick each draft's self-edit boxes while you read it, before you verify ([the checklist]({CHECKLIST_LINK})): "
        "they check the writing, not the facts, and the self-edit does not replace verification. "
        "Then a Reviewer verifies every claim against its Source and writes their id (site.yaml's `reviewers`) in the draft's `Reviewer: __` line, "
        "and the Author releases the drafts each Reviewer verified with `make release REVIEWER=<that id>` (ADR-0012, ADR-0021; "
        "while site.yaml lists no Reviewer, the Author verifies and releases without `REVIEWER=`): "
        "it sets `verified:`, removes `draft: true` and keeps each Publication Day. "
        "Ticked self-edit boxes never stand in for `verified:`. "
        "When you finish a draft, replace the `__` in its `Minutes spent: __` line with the whole minutes you spent on it, "
        "reading and checking included (Phase 0, ADR-0015; `make minutes` totals them). "
        "The Minutes spent line only logs your time: it never stands in for `verified:`.", ""]
tail = ["### Not drafted", ""] + (dropped or ["- none"]) + ["", "<details><summary>Leads the editor rejected</summary>", ""] \
    + [f"- `{s['id']}`: {s['reason']}" for s in skipped] + ["", "</details>", ""]
with open(q, "a") as f:
    f.write("\n".join(head + [f"## Run {run.name}", ""] + lines + tail) + "\n")
print(f"  {drafted} drafted, {len(dropped)} not drafted, {len(skipped)} Leads rejected; check list {q}")
print(f"  Claude usage this run: ${cost:.2f}")

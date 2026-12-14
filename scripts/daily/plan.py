#!/usr/bin/env python3
"""Turn the choosing session's picks into make daily's plan (ADR-0009,
ADR-0012, ADR-0015, ADR-0016).

usage: plan.py <run dir> <Bulletins allowed> <Gap Day slots> <today's Explainers>

Reads <run>/select.json (the picks), <run>/explainers.json (candidates.py),
<run>/gaps.txt ("day slots" lines from cmd/release -gaps) and
<run>/today.txt (one "day open briefs explainers" line from cmd/release
-today: today's open Explainer-and-Brief slots and how many of them are
still the Brief's and the Explainer's own). Refuses, by name, a pick
without its whole aim (ADR-0021: docs/editorial/query-first-guide.md), a Brief that
does not link only live Explainers and every Bulletin past today's
allowance (cmd/release -bulletin-allowance: 0 while bulletins_enabled is
false or today already has a Bulletin), whatever the chooser picked.
Today's slots go by the split (ADR-0016): the first Brief and the first
Explainer take their own slots, then a slot one kind cannot fill goes to
the other, Briefs first, never more than <today's Explainers> Explainers.
The Explainers today has no slot for fill Gap Days oldest first, up to
the slots allowed; a Brief or a Bulletin is never moved to a Gap Day. Every
other pick is refused by name ("over today's two slots") before any make
lead, so its Lead stays fresh. Writes <run>/pick.sh (one line per pick:
id, slug, then make lead's arguments, shell-quoted) and <run>/fills.txt
("<id> <day>" lines), and prints the plan, each pick with its aim.
Writes nothing else.
"""
import json, pathlib, shlex, sys

run = pathlib.Path(sys.argv[1])
bulletins, gap_slots, today = (int(a) for a in sys.argv[2:5])
EXPLAINERS = ("case-study", "concept", "comparison")

select = json.load(open(run / "select.json"))["structured_output"]
live = {x["slug"] for x in json.load(open(run / "explainers.json")) if x["type"] == "explainer" and x["live"]}
gaps_file = run / "gaps.txt"
gaps = [l.split() for l in gaps_file.read_text().splitlines() if l.strip()] if gaps_file.exists() else []
_, open_slots, brief_slot, explainer_slot = (run / "today.txt").read_text().split()
open_slots, brief_slot, explainer_slot = int(open_slots), int(brief_slot), int(explainer_slot)

def aimed(p):
    """The pick carries its whole aim (query-first, ADR-0021): a primary
    query, four to six follow-up queries, the gap and the artifact."""
    aim = p.get("aim") or {}
    follow_ups = aim.get("follow_up_queries") or []
    return all(isinstance(aim.get(k), str) and aim[k].strip() for k in ("primary_query", "gap", "artifact")) \
        and 4 <= len(follow_ups) <= 6 and all(isinstance(q, str) and q.strip() for q in follow_ups)

valid, refused = [], []
for p in select["picks"]:
    if not aimed(p):
        refused.append((p, "no aim: a primary query, four to six follow-up queries, the gap and the artifact (docs/editorial/query-first-guide.md)"))
    elif p["kind"] == "brief" and not (p.get("explainers") and set(p["explainers"]) <= live):
        refused.append((p, f"a Brief must link live Explainers, got {p.get('explainers')}"))
    elif p["kind"] == "bulletin" and sum(q["kind"] == "bulletin" for q in valid) >= bulletins:
        refused.append((p, f"over today's Bulletin allowance ({bulletins}); not picked"))
    else:
        valid.append(p)

# Today's slots by the split (ADR-0016), the order make release takes
# drafts in: each kind's own slot, then what is left, Briefs first.
briefs = [p for p in valid if p["kind"] == "brief"]
explainers = [p for p in valid if p["kind"] in EXPLAINERS]
n_briefs = min(len(briefs), brief_slot)
n_explainers = min(len(explainers), explainer_slot, today)
left = open_slots - n_briefs - n_explainers
more = min(left, len(briefs) - n_briefs)
n_briefs, left = n_briefs + more, left - more
n_explainers += max(0, min(left, len(explainers) - n_explainers, today - n_explainers))

# Gap Days (ADR-0012, ADR-0015): Explainers only, after today's own.
fills = {}
extra = explainers[n_explainers:n_explainers + gap_slots]
for day, slots in gaps:
    for _ in range(int(slots)):
        if extra:
            fills[extra.pop(0)["id"]] = day

kept = {p["id"] for p in briefs[:n_briefs] + explainers[:n_explainers]} | set(fills)
picks = []
for p in valid:
    if p["kind"] == "bulletin" or p["id"] in kept:
        picks.append(p)
    else:
        refused.append((p, "over today's two slots (ADR-0010, ADR-0016); not picked"))

def make_lead(p):
    args = [f"ID={p['id']}", f"KIND={p['kind']}"]
    if p["kind"] == "brief":
        args.append("EXPLAINER=" + ",".join(p["explainers"]))
    elif p["kind"] == "bulletin":
        if p.get("beat"):  # else make lead takes the Source's beat
            args.append(f"BEAT={p['beat']}")
    elif p.get("vertical"):
        args.append(f"VERTICAL={p['vertical']}")
    return args

with open(run / "pick.sh", "w") as f:
    for p in picks:
        f.write(" ".join(shlex.quote(a) for a in [p["id"], p["slug"]] + make_lead(p)) + "\n")
with open(run / "fills.txt", "w") as f:
    f.writelines(f"{id_} {day}\n" for id_, day in fills.items())

for p in picks:
    fill = f"; fills Gap Day {fills[p['id']]}" if p["id"] in fills else ""
    print(f"  {p['kind']:11} {p['id']}  {p['slug']}  (make lead {' '.join(make_lead(p))}{fill})")
    aim = p["aim"]
    print(f"      Primary query: {aim['primary_query']}")
    print(f"      Follow-up queries: {'; '.join(aim['follow_up_queries'])}")
    print(f"      Gap: {aim['gap']}")
    print(f"      Artifact: {aim['artifact']}")
for p, why in refused:
    print(f"  ✗ {p['kind']:10} {p['id']}  {p.get('slug', '')}: {why}")
print(f"  {len(picks)} picked, {len(refused)} refused, {len(select.get('skipped', []))} rejected with reasons (select.json)")

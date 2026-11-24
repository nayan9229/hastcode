#!/usr/bin/env python3
"""Turn the choosing session's picks into make daily's plan (ADR-0009,
ADR-0012, ADR-0015).

usage: plan.py <run dir> <Bulletins allowed> <Gap Day slots> <today's Explainers>

Reads <run>/select.json (the picks), <run>/explainers.json (candidates.py)
and <run>/gaps.txt ("day slots" lines from cmd/release -gaps). Refuses, by
name, a Brief that does not link only live Explainers and every Bulletin
past today's allowance (cmd/release -bulletin-allowance: 0 while
bulletins_enabled is false or today already has a Bulletin), whatever the
chooser picked. Gap Days go to Explainer picks only: today's Explainers
first, then the next ones fill Gap Days oldest first, up to the slots
allowed; a Brief or a Bulletin is never moved to a Gap Day. Writes
<run>/pick.sh (one line per pick: id, slug, then make lead's arguments,
shell-quoted) and <run>/fills.txt ("<id> <day>" lines), and prints the
plan. Writes nothing else.
"""
import json, pathlib, shlex, sys

run = pathlib.Path(sys.argv[1])
bulletins, gap_slots, today = (int(a) for a in sys.argv[2:5])
EXPLAINERS = ("case-study", "concept", "comparison")

select = json.load(open(run / "select.json"))["structured_output"]
live = {x["slug"] for x in json.load(open(run / "explainers.json")) if x["type"] == "explainer" and x["live"]}
gaps_file = run / "gaps.txt"
gaps = [l.split() for l in gaps_file.read_text().splitlines() if l.strip()] if gaps_file.exists() else []

picks, refused = [], []
for p in select["picks"]:
    if p["kind"] == "brief" and not (p.get("explainers") and set(p["explainers"]) <= live):
        refused.append((p, f"a Brief must link live Explainers, got {p.get('explainers')}"))
    elif p["kind"] == "bulletin" and sum(q["kind"] == "bulletin" for q in picks) >= bulletins:
        refused.append((p, f"over today's Bulletin allowance ({bulletins}); not picked"))
    else:
        picks.append(p)

# Gap Days (ADR-0012, ADR-0015): Explainers only, after today's own.
fills = {}
extra = [p for p in picks if p["kind"] in EXPLAINERS][today:today + gap_slots]
for day, slots in gaps:
    for _ in range(int(slots)):
        if extra:
            fills[extra.pop(0)["id"]] = day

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
for p, why in refused:
    print(f"  ✗ {p['kind']:10} {p['id']}  {p.get('slug', '')}: {why}")
print(f"  {len(picks)} picked, {len(refused)} refused, {len(select.get('skipped', []))} rejected with reasons (select.json)")

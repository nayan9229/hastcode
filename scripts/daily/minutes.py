#!/usr/bin/env python3
"""Phase 0 (ADR-0015): total the Author's logged verification minutes.

usage: minutes.py [--today yyyy-mm-dd] [--queues dir]
Reads every <dir>/<yyyy-mm-dd>/review-queue.md (default .scratch/daily,
written by report.py) and prints the minutes per day and, over the last 14
days, the average a day with drafts beside the total (a day without
drafts costs no minutes, so it is left out of the average). A "Minutes spent:" line left blank, or not a whole number
of minutes, is listed by file and its day marked incomplete: nothing is
guessed. Read-only. --today defaults to today in India (+05:30).
"""
import argparse, datetime as dt, pathlib, re

LINE = re.compile(r"^Minutes spent:(.*)$")
VALUE = re.compile(r"^(\d+)$")
PATH = re.compile(r"^`([^`]+)`")
IST = dt.timezone(dt.timedelta(hours=5, minutes=30))
WINDOW = 14  # days: Phase 0's length and the average's window

def entries(queue):
    """[(draft path, whole minutes or None, the text as written)], one per
    Minutes spent line; the path is the first `…` line under its ### title."""
    out, draft = [], None
    for raw in queue.read_text().splitlines():
        if raw.startswith("### "):
            draft = None
        elif draft is None and (m := PATH.match(raw)):
            draft = m.group(1)
        elif (m := LINE.match(raw)):
            text = m.group(1).strip()
            v = VALUE.match(text)
            out.append((draft, int(v.group(1)) if v else None, text))
    return out

def total(e):
    return sum(v for _, v, _ in e if v is not None)

def missing(e):
    return [x for x in e if x[1] is None]

def num(x):
    return f"{round(x, 1):g}"

def plural(n, word):
    return f"{n} {word}" + ("" if n == 1 else "s")

ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
ap.add_argument("--today", type=dt.date.fromisoformat, default=dt.datetime.now(IST).date(),
                help="the last day of the 14-day window (default: today in India)")
ap.add_argument("--queues", type=pathlib.Path, default=pathlib.Path(".scratch/daily"),
                help="the folder of <yyyy-mm-dd>/review-queue.md (default: .scratch/daily)")
args = ap.parse_args()

days = {}  # day -> (queue file, entries)
for q in sorted(args.queues.glob("*/review-queue.md")):
    try:
        day = dt.date.fromisoformat(q.parent.name)
    except ValueError:
        continue
    if (e := entries(q)):
        days[day] = (q, e)

for day, (_, e) in sorted(days.items()):
    gaps = missing(e)
    print(f"{day}  {total(e)} minutes" + (
        f" so far, incomplete: {len(gaps)} of {plural(len(e), 'draft')} not filled in" if gaps
        else f" ({plural(len(e), 'draft')})"))

blanks = [(q, x) for _, (q, e) in sorted(days.items()) for x in missing(e)]
if blanks:
    print("\nNot filled in (fill each in with whole minutes; nothing is guessed):")
    for q, (draft, _, text) in blanks:
        print(f"- {q}: {draft or 'a draft'}: " + (f'"{text}" is not a whole number of minutes' if text.strip("_ ") else "blank"))

if not days:
    print("No review queue has a Minutes spent line yet: Phase 0 starts with the first make daily run that writes one.")
else:
    # Phase 0 starts on the first queue with the line; the average covers the
    # last 14 days, or the days since that start while there are fewer, and
    # divides by the days in it that had drafts.
    start = min(days)
    lo = max(start, args.today - dt.timedelta(days=WINDOW - 1))
    span = (args.today - lo).days + 1
    inside = {d: e for d, (_, e) in days.items() if lo <= d <= args.today}
    logged = sum(total(e) for e in inside.values())
    short = [str(d) for d, e in sorted(inside.items()) if missing(e)]
    label = f"{WINDOW}-day average" if span == WINDOW else f"Average over the {plural(span, 'day')} so far"
    if span > 0 and not inside:
        print(f"\n{label}: no drafts from {lo} to {args.today}")
    elif span > 0:
        print(f"\n{label}: {num(logged / len(inside))} minutes a day with drafts "
              f"({logged} minutes over {plural(len(inside), 'day')} with drafts, {lo} to {args.today})"
              + (f"; incomplete, so at least this: {', '.join(short)} not all filled in" if short else ""))
    end = start + dt.timedelta(days=WINDOW - 1)
    if args.today < end:
        print(f"Phase 0: day {(args.today - start).days + 1} of {WINDOW}, started {start} "
              f"(the first review queue with a Minutes spent line); the {WINDOW} days end on {end}.")
    else:
        print(f"Phase 0: started {start}; the {WINDOW} days ended on {end}.")

#!/usr/bin/env python3
"""A pick's aim (query-first, ADR-0021, docs/editorial/query-first-guide.md):
the primary query, four to six follow-up queries, the gap in today's
results and the one artifact that fills it. plan.py, resolve.py and
report.py import it; daily.sh runs it for the drafter's prompt.

usage: aim.py <picked.json> <n>    print pick n's aim as the drafter reads it
"""
import json, sys


def aimed(aim):
    """aim is whole: every field set, four to six follow-up queries."""
    aim = aim or {}
    follow_ups = aim.get("follow_up_queries") or []
    return all(isinstance(aim.get(k), str) and aim[k].strip() for k in ("primary_query", "gap", "artifact")) \
        and 4 <= len(follow_ups) <= 6 and all(isinstance(q, str) and q.strip() for q in follow_ups)


def summary(aim):
    """The aim in four lines, the follow-up queries on one: a plan's."""
    return [f"Primary query: {aim['primary_query']}", f"Follow-up queries: {'; '.join(aim['follow_up_queries'])}",
            f"Gap: {aim['gap']}", f"Artifact: {aim['artifact']}"]


def listed(aim, marker=""):
    """The aim as a list, one follow-up query a line under its heading,
    each line after marker ("- " for a Markdown list). A field missing
    from a pick written before query-first drafting reads "?"."""
    nested = " " * len(marker) + "- "
    return [f"{marker}Primary query: {aim.get('primary_query', '?')}", f"{marker}Follow-up queries:"] \
        + [nested + q for q in aim.get("follow_up_queries") or []] \
        + [f"{marker}Gap: {aim.get('gap', '?')}", f"{marker}Artifact: {aim.get('artifact', '?')}"]


if __name__ == "__main__":
    picks = json.load(open(sys.argv[1]))
    print("\n".join(listed(picks[int(sys.argv[2])]["aim"])))

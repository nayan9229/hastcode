#!/usr/bin/env python3
"""make write's checks and plan (ADR-0021): the Author's input in, one
pick of make daily's chooser out.

usage: resolve.py schema <chooser schema>
       resolve.py check  <chooser schema>
       resolve.py input  <chooser schema> <run dir>
       resolve.py plan   <chooser schema> <run dir>

schema prints the resolving session's structured result: one pick of the
chooser's (SELECT_SCHEMA in scripts/daily/session.sh), without its Lead
ID, plus the Source's address and date, or no-source / not-viable and why.

check reads the Author's values from the environment (LINK, KEYWORD,
TOPIC, KIND, VERTICAL, BEAT, EXPLAINER, SLUG), never from a command line,
and refuses, exiting 2, a link that is not an absolute http or https
address, text with a control character, and any override outside its
closed set: the chooser's kinds and beats, site.yaml's Verticals, a slug's
shape. input does the same, then refuses Explainers that are not live and
a slug any Piece uses (<run>/explainers.json, candidates.py), and writes
<run>/input.json.

plan reads <run>/select.json (the resolving session) and <run>/input.json,
puts the Author's overrides over the session's choices, refuses what make
daily's plan refuses (a pick without its whole aim, a Brief that does not
link only live Explainers) and anything the skeleton writer would, and
writes <run>/picked.json (the pick, for scripts/daily.sh __piece and
report.py), <run>/leads.json (its Source, for report.py) and
<run>/skeleton.env (the skeleton writer's values, shell-quoted), then
prints the plan. No Source exits 1 with the reason.
"""
import datetime, json, os, pathlib, re, shlex, sys
from urllib.parse import urlsplit

SLUG = re.compile(r"^[a-z0-9]+(-[a-z0-9]+)*$")
EXPLAINER_KINDS = ("case-study", "concept", "comparison")
# Copies of cmd/intake's link rules (maxLinkLength and linkPattern in
# internal/intake/pick_link.go, urlPattern in covered.go): change them together.
MAX_LINK = 2048
LINK = re.compile(r"^https?://[^\s<>\"'`()\[\]]+$")
MAX_TEXT = 200


def fail(msg, code=2):
    print(f"make write: {msg}", file=sys.stderr)
    sys.exit(code)


def pick_schema(chooser):
    return json.loads(chooser)["properties"]["picks"]["items"]


def enum(chooser, field):
    return pick_schema(chooser)["properties"][field]["enum"]


def verticals():
    """The Vertical slugs in site.yaml's top-level verticals: list."""
    text = pathlib.Path("site.yaml").read_text()
    block = re.search(r"^verticals:\n((?:[ #].*\n|\n)*)", text, re.M)
    return set(re.findall(r"^  - slug: *([a-z0-9-]+)", block[1] if block else "", re.M))


def link_ok(link):
    """An absolute http or https address with a host and no user part:
    what cmd/intake accepts (checkLink, urlPattern), so a link it would
    refuse never costs a session."""
    if not link or len(link) > MAX_LINK or not LINK.match(link) or any(c < " " or c == "\x7f" for c in link):
        return False
    try:
        u = urlsplit(link)
        return u.scheme in ("http", "https") and bool(u.hostname) and u.username is None
    except ValueError:
        return False


def text_ok(name, value):
    if any(ord(c) < 32 or ord(c) == 127 for c in value):
        fail(f"{name}= has a control character; give it on one line")
    if len(value) > MAX_TEXT:
        fail(f"{name}= is over {MAX_TEXT} characters; give a keyword or a short topic")


def check(chooser):
    """The Author's input, checked; nothing is written."""
    v = {k: os.environ.get(k.upper(), "") for k in ("link", "keyword", "topic", "kind", "vertical", "beat", "explainer", "slug")}
    if not (v["link"] or v["keyword"] or v["topic"]):
        fail("give LINK=, KEYWORD= or TOPIC= (usage: make write LINK=<url> | KEYWORD='…' | TOPIC='…')")
    if v["link"] and not link_ok(v["link"]):
        fail("LINK= must be an absolute http or https address (https://…), with a host and no spaces")
    text_ok("KEYWORD", v["keyword"])
    text_ok("TOPIC", v["topic"])
    if v["kind"] and v["kind"] not in enum(chooser, "kind"):
        fail(f"KIND= is one of {', '.join(enum(chooser, 'kind'))}")
    if v["beat"] and v["beat"] not in enum(chooser, "beat"):
        fail(f"BEAT= is one of {', '.join(enum(chooser, 'beat'))}")
    if v["vertical"] and v["vertical"] not in verticals():
        fail(f"VERTICAL= is one of site.yaml's Verticals: {', '.join(sorted(verticals()))}")
    if v["slug"] and not SLUG.match(v["slug"]):
        fail("SLUG= is lower-case words joined by hyphens")
    explainers = [s.strip() for s in v["explainer"].split(",") if s.strip()]
    if any(not SLUG.match(s) for s in explainers):
        fail("EXPLAINER= is Explainer slugs joined by commas")
    # An override names its kind: a beat a Bulletin, a Vertical an
    # Explainer, Explainers a Brief.
    implied = {k for k, given in (("bulletin", v["beat"]), ("explainer", v["vertical"]), ("brief", explainers)) if given}
    kind = v["kind"]
    family = "explainer" if kind in EXPLAINER_KINDS else kind
    if len(implied) > 1 or (kind and implied and implied != {family}):
        fail("BEAT= goes with a Bulletin, VERTICAL= with a Case Study, Concept or Comparison, EXPLAINER= with a Brief")
    if not kind and implied in ({"bulletin"}, {"brief"}):
        kind = implied.pop()
    v.update(kind=kind, explainers=explainers)
    del v["explainer"]
    return v


def pieces(run):
    return json.load(open(run / "explainers.json"))


def check_pieces(run, slug, explainers):
    """Refuses Explainers that are not live and a slug any Piece uses."""
    all_ = pieces(run)
    live = {p["slug"] for p in all_ if p["type"] == "explainer" and p["live"]}
    if explainers and not set(explainers) <= live:
        fail(f"a Brief links live Explainers only; not live: {', '.join(sorted(set(explainers) - live))}")
    if slug in {p["slug"] for p in all_}:
        fail(f"slug {slug} is already used by a Piece; give another with SLUG=")


def take_input(chooser, run):
    v = check(chooser)
    check_pieces(run, v["slug"], v["explainers"])
    json.dump({k: x for k, x in v.items() if x}, open(run / "input.json", "w"), indent=1)
    told = [f"{k}: {', '.join(v[k]) if isinstance(v[k], list) else v[k]}"
            for k in ("kind", "vertical", "beat", "explainers", "slug") if v[k]]
    print("; ".join(told) if told else "None given.")


def aimed(aim):
    """The whole aim (ADR-0021), as scripts/daily/plan.py requires it."""
    aim = aim or {}
    follow_ups = aim.get("follow_up_queries") or []
    return all(isinstance(aim.get(k), str) and aim[k].strip() for k in ("primary_query", "gap", "artifact")) \
        and 4 <= len(follow_ups) <= 6 and all(isinstance(q, str) and q.strip() for q in follow_ups)


def rfc3339(s):
    try:
        return datetime.datetime.fromisoformat(s.replace("Z", "+00:00")).tzinfo is not None
    except (ValueError, AttributeError):
        return False


def resolve(chooser, run):
    """The session's pick with the Author's overrides over it, checked."""
    asked = json.load(open(run / "input.json"))
    out = json.load(open(run / "select.json")).get("structured_output") or {}
    status = out.get("status")
    if status == "no-source":
        fail(f"no first-party Source found, nothing written: {out.get('reason') or 'no reason given'}", 1)
    if status != "resolved" or not isinstance(out.get("pick"), dict):
        fail(f"the request cannot carry a Piece, nothing written: {out.get('reason') or status}", 1)
    p = dict(out["pick"])
    for field in ("kind", "vertical", "beat", "explainers", "slug"):
        if asked.get(field):
            p[field] = asked[field]
    if asked.get("link"):
        p["source_url"] = asked["link"]
    kind = p.get("kind")
    problems = []
    if not link_ok(p.get("source_url", "")):
        problems.append(f"Source {p.get('source_url')!r} is not an absolute http or https address")
    if kind not in enum(chooser, "kind"):
        problems.append(f"kind {kind!r} is not one of {', '.join(enum(chooser, 'kind'))}")
    if kind == "bulletin" and (p.get("beat") not in enum(chooser, "beat") or not rfc3339(p.get("published") or "")):
        problems.append("a Bulletin needs one of the five beats and its document's date (RFC 3339)")
    if kind in EXPLAINER_KINDS and p.get("vertical") not in verticals():
        problems.append(f"Vertical {p.get('vertical')!r} is not one of site.yaml's")
    if kind == "brief" and not p.get("explainers"):
        problems.append("a Brief must link live Explainers")
    if not SLUG.match(p.get("slug") or ""):
        problems.append(f"slug {p.get('slug')!r} is not lower-case words joined by hyphens")
    if not aimed(p.get("aim")):
        problems.append("no aim: a primary query, four to six follow-up queries, the gap and the artifact (docs/editorial/query-first-guide.md)")
    if problems:
        fail("refused, nothing written: " + "; ".join(problems), 1)
    check_pieces(run, p["slug"], (p.get("explainers") or []) if kind == "brief" else [])
    return asked, p


def plan(chooser, run):
    asked, p = resolve(chooser, run)
    kind = p["kind"]
    # The Lead ID is the skeleton writer's; report.py needs one to name it.
    p.update(id="make-write", explainers=p.get("explainers") if kind == "brief" else [])
    json.dump([p], open(run / "picked.json", "w"), indent=1)
    json.dump([{"id": p["id"], "link": p["source_url"], "date": p.get("published"), "beat": p.get("beat")}],
              open(run / "leads.json", "w"), indent=1)
    values = {"source_url": p["source_url"], "kind": kind, "slug": p["slug"],
              "vertical": p.get("vertical", "") if kind in EXPLAINER_KINDS else "",
              "beat": p.get("beat", "") if kind == "bulletin" else "",
              "explainers": ",".join(p["explainers"]), "published": p.get("published", "") if kind == "bulletin" else ""}
    (run / "skeleton.env").write_text("".join(f"{k}={shlex.quote(v)}\n" for k, v in values.items()))
    aim = p["aim"]
    lines = ["Asked for: " + "; ".join(f"{k} {json.dumps(asked[k])}" for k in ("link", "keyword", "topic") if asked.get(k)),
             f"Source: {p['source_url']}" + (f" (published {p['published']})" if values["published"] else ""),
             f"Kind: {kind}"]
    if kind == "bulletin":
        lines.append(f"Beat: {p['beat']}")
    elif kind == "brief":
        lines.append(f"Explainers: {values['explainers']}")
    else:
        lines.append(f"Vertical: {p['vertical']}")
    lines += [f"Slug: {p['slug']}", f"Angle: {p.get('angle', '')}", f"Primary query: {aim['primary_query']}",
              f"Follow-up queries: {'; '.join(aim['follow_up_queries'])}", f"Gap: {aim['gap']}", f"Artifact: {aim['artifact']}"]
    print("\n".join("  " + line for line in lines))


def schema(chooser):
    pick = json.loads(json.dumps(pick_schema(chooser)))
    del pick["properties"]["id"]
    pick["required"] = [f for f in pick["required"] if f != "id"] + ["source_url"]
    pick["properties"].update(source_url={"type": "string"}, published={"type": "string"})
    print(json.dumps({"type": "object", "properties": {
        "status": {"type": "string", "enum": ["resolved", "no-source", "not-viable"]},
        "reason": {"type": "string"}, "pick": pick}, "required": ["status", "reason"]}))


if __name__ == "__main__":
    mode, chooser = sys.argv[1], sys.argv[2]
    if mode == "schema":
        schema(chooser)
    elif mode == "check":
        check(chooser)
    elif mode == "input":
        take_input(chooser, pathlib.Path(sys.argv[3]))
    elif mode == "plan":
        plan(chooser, pathlib.Path(sys.argv[3]))
    else:
        fail(f"unknown mode {mode}")

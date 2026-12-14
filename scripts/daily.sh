#!/usr/bin/env bash
# make daily (ADR-0009): pick and draft today's Pieces; the Author verifies.
#
#   make daily                    # Intake, choose, pick, draft, fact-check, commit
#   make daily DRY=1              # Intake and choose only: print the plan, write no Piece
#   make daily EXPLAINERS=2 BRIEFS=2 PARALLEL=4 BACKLOG=4 LOOKBACK=3 TOTAL=6
#   (EXPLAINERS=N caps today's Explainers, within today's slots, and skips Gap Days)
#
# 0. Held Explainers (ADR-0016): an Explainer draft make release would hold
#    for its day's cap is moved first, oldest first, to a Gap Day in the
#    look-back, else to today while today's Explainer slot is free
#    (cmd/release -place); one with no open day waits. The moves go into the
#    run's commit. DRY=1 only says what it would move.
# 1. make intake refreshes the queue.
# 2. A headless Claude Code session (claude -p) chooses: every fresh Lead that
#    can carry a Brief with a live Explainer teaching its lesson (BRIEFS, default
#    2, or all), up to today's Bulletin allowance of other technical changes
#    (cmd/release -bulletin-allowance: 0 while site.yaml's
#    bulletins_enabled is false or today already has a Bulletin, else 1;
#    ADR-0015, ADR-0020), and up to EXPLAINERS Leads that can carry a Case Study,
#    Concept or Comparison (default 2, or 0 while BACKLOG (4) Explainer drafts
#    wait, plus what Gap Days can take). It is told the Bulletin-or-Brief
#    rule and explains every rejection, and gives every pick its aim
#    (ADR-0021, docs/editorial/query-first-guide.md): the drafter compiles
#    into it and the check list lists it. scripts/daily/plan.py then refuses
#    a pick without its aim, any Bulletin past the allowance and any Brief without live Explainers,
#    whatever was chosen, and gives today's open slots (cmd/release -today)
#    by the split (ADR-0016): one to a Brief, one to an Explainer, a slot one
#    kind cannot fill to the other. It refuses by name, before any make
#    lead, every other pick except the Explainers Gap Days take.
# 3. Each pick goes through make lead, one at a time (the intake state is not
#    safe for parallel writers), and is renamed to the chosen slug unless a
#    Piece of any kind already uses it.
# 4. PARALLEL (default 4) pipelines: one session drafts each Piece by its
#    kind's writing guide, a second fact-checks it against its Sources. A
#    draft the Source cannot carry is removed (its Lead stays picked).
# 5. The drafts and the Author's check list
#    (.scratch/daily/<date>/review-queue.md) are committed on the current
#    branch. Nothing is pushed or tagged; every draft keeps draft: true and
#    no verified: (CLAUDE.md, ADR-0007). The Author verifies, then
#    `make release`, `git push`, `scripts/publish.sh cf`.
# Gap Days (ADR-0012): a Publication Day in the last LOOKBACK (3) days with
# fewer than two Explainers and Briefs, live or drafted, gets Explainers
# (never Briefs or Bulletins), oldest day first, two per day, within TOTAL
# (6) drafts a run (TOTAL keeps today's open slots, at most two, for today
# first; today's Bulletin is outside it, ADR-0015, so it never takes a Gap
# Day's Explainer); such a draft's published is moved to that day at the
# pick's clock time (cmd/release -redate) and the check list says which day
# it fills.
# Every draft is dated in India time (+05:30): a run just after midnight in
# India lands on the India day, and <date> above is that day too.
# make release keeps the day.
# Run logs and each session's JSON are kept under .intake/daily/<run>/.
set -euo pipefail
cd "$(dirname "$0")/.."

CLAUDE="${CLAUDE:-claude}"
# cmd/release (held Explainers, today's slots, Gap Days, the Bulletin
# allowance, re-dating); RELEASE= names
# a built binary instead (the dry-run test does).
release() { if [ -n "${RELEASE:-}" ]; then "$RELEASE" "$@"; else go run ./cmd/release "$@"; fi; }
WORKER_TOOLS="Read Edit Write Glob Grep WebFetch WebSearch Bash(scripts/daily/check-page.sh:*)"
SELECT_TOOLS="Read Glob Grep WebFetch WebSearch"
SIZE_LIMIT='SIZE LIMIT: the check prints "page bytes"; keep it at most 51,500. Production pages carry about 1.4 KB more (ads, analytics) against a hard limit of 53,248. Two Mermaid diagrams plus 2,800 words usually overflows: prefer one diagram and about 2,400 words.'

render() { # render <template> KEY=value...: substitute {{KEY}}
  python3 - "$@" <<'PY'
import sys, pathlib
text = pathlib.Path(sys.argv[1]).read_text()
for kv in sys.argv[2:]:
    k, v = kv.split("=", 1)
    text = text.replace("{{" + k + "}}", v)
print(text)
PY
}

claude_json() { # claude_json <out.json> <schema> <tools> <prompt>
  "$CLAUDE" -p "$4" --output-format json --json-schema "$2" \
    --permission-mode dontAsk --allowedTools "$3" >"$1" 2>"$1.err" || true
  python3 -c 'import json,sys
try: d=json.load(open(sys.argv[1]))
except Exception: sys.exit(1)
sys.exit(0 if isinstance(d.get("structured_output"),dict) else 1)' "$1"
}

DRAFT_SCHEMA='{"type":"object","properties":{"status":{"type":"string","enum":["drafted","not-viable"]},"title":{"type":"string"},"reason":{"type":"string"},"words":{"type":"number"},"page_bytes":{"type":"number"},"author_checks":{"type":"array","items":{"type":"string"}},"build":{"type":"string"}},"required":["status","title","reason","build"]}'
CHECK_SCHEMA='{"type":"object","properties":{"claims_checked":{"type":"number"},"fixed":{"type":"array","items":{"type":"string"}},"removed":{"type":"array","items":{"type":"string"}},"unconfirmed":{"type":"array","items":{"type":"string"}},"page_bytes":{"type":"number"},"build":{"type":"string"}},"required":["claims_checked","fixed","removed","unconfirmed","build"]}'
# The beat enum is a copy of content.BulletinBeats (internal/content/bulletin.go),
# the Go source of truth the build checks a Bulletin's beat tag against:
# change them together.
SELECT_SCHEMA='{"type":"object","properties":{"picks":{"type":"array","items":{"type":"object","properties":{"id":{"type":"string"},"kind":{"type":"string","enum":["brief","bulletin","case-study","concept","comparison"]},"vertical":{"type":"string"},"beat":{"type":"string","enum":["security","cloud-and-developer-tools","os-browsers-and-runtimes","ai-platforms","standards-and-protocols"]},"slug":{"type":"string"},"explainers":{"type":"array","items":{"type":"string"}},"angle":{"type":"string"},"aim":{"type":"object","properties":{"primary_query":{"type":"string"},"follow_up_queries":{"type":"array","items":{"type":"string"},"minItems":4,"maxItems":6},"gap":{"type":"string"},"artifact":{"type":"string"}},"required":["primary_query","follow_up_queries","gap","artifact"]}},"required":["id","kind","slug","angle","aim"]}},"skipped":{"type":"array","items":{"type":"object","properties":{"id":{"type":"string"},"reason":{"type":"string"}},"required":["id","reason"]}}},"required":["picks","skipped"]}'

# __piece <run dir> <n>: draft then fact-check pick n (called in parallel).
if [ "${1:-}" = "__piece" ]; then
  run="$2" n="$3"
  eval "$(python3 -c 'import json,sys,shlex
p=json.load(open(sys.argv[1]))[int(sys.argv[2])]
for k in ("path","kind","slug","angle"): print(f"{k}={shlex.quote(p[k])}")
print("explainers="+shlex.quote(",".join(p.get("explainers") or [])))
a=p["aim"]
print("aim="+shlex.quote("\n".join(["Primary query: "+a["primary_query"], "Follow-up queries:"]
  + ["- "+q for q in a["follow_up_queries"]] + ["Gap: "+a["gap"], "Artifact: "+a["artifact"]])))' "$run/picked.json" "$n")"
  # shellcheck disable=SC2154 # kind and explainers are set by the eval above
  case "$kind" in
    brief) examples="content/briefs/github-dependabot-fan-out.md and content/briefs/boat-bedrock-fitness-coach.md"
           limits="BRIEF LIMITS: 250 words at most; sections exactly What happened and Why it matters; link every Explainer in explainers: ($explainers) in Why it matters, and no other Explainer." ;;
    # No Bulletin is published yet: the Briefs show the length and tone,
    # the Bulletin template the structure (ADR-0015). The 72 hours below
    # copy content.MaxLeadAge (internal/content/pace.go): change them together.
    bulletin) examples="content/briefs/github-dependabot-fan-out.md and content/briefs/boat-bedrock-fitness-coach.md (Briefs: match their length and tone; take the structure from docs/editorial/bulletin-template.md)"
           limits="BULLETIN LIMITS: 250 words at most, headings included; exactly three sections, in order: What changed, Who is affected and what to do, Why it matters, with nothing before What changed; one source_url, one absolute http(s) URL: the Lead's first-party document, kept as given; the beat tag stays first in tags, then one to three lower-case tags, none of them another beat; keep published and lead_published as given (the document is at most 72 hours old when published); no author, vertical, kind or reviewed; link an Explainer only by its path (/<vertical>/<slug>/) and list its slug in explainers:; Why it matters is our own analysis, never the document restated." ;;
    case-study) examples="content/explainers/infrastructure-cloud/netflix-single-tenant-titus.md and content/explainers/ai-ml-systems/meta-thin-orchestrator.md"; limits="$SIZE_LIMIT" ;;
    concept) examples="content/explainers/distributed-systems/metastable-failures.md and content/explainers/databases-storage/apache-iceberg-table-format.md"; limits="$SIZE_LIMIT" ;;
    comparison) examples="content/explainers/apis-networking/http-connection-reuse.md and content/explainers/databases-storage/cascade-vs-application-vs-soft-deletes.md"; limits="$SIZE_LIMIT" ;;
  esac
  out="$run/build-$n"
  # The aim goes to the drafter only: the fact-checker checks claims
  # against Sources, as before (ADR-0021).
  # shellcheck disable=SC2154 # path, angle and aim are set by the eval above
  if ! claude_json "$run/$slug.draft.json" "$DRAFT_SCHEMA" "$WORKER_TOOLS" \
      "$(render scripts/daily/draft.md KIND="$kind" PATH="$path" ANGLE="$angle" AIM="$aim" EXAMPLES="$examples" LIMITS="$limits" OUT="$out")"; then
    echo "  ✗ $slug: the drafting session failed (log: $run/$slug.draft.json.err); skeleton kept"; exit 0
  fi
  status=$(python3 -c 'import json,sys;print(json.load(open(sys.argv[1]))["structured_output"]["status"])' "$run/$slug.draft.json")
  if [ "$status" != drafted ]; then
    rm -f "$path"; echo "  – $slug: not viable, skeleton removed"; exit 0
  fi
  notes=$(python3 -c 'import json,sys;print(json.dumps(json.load(open(sys.argv[1]))["structured_output"].get("author_checks",[])))' "$run/$slug.draft.json")
  claude_json "$run/$slug.check.json" "$CHECK_SCHEMA" "$WORKER_TOOLS" \
    "$(render scripts/daily/check.md KIND="$kind" PATH="$path" LIMITS="$limits" OUT="$out-check" NOTES="$notes")" \
    || echo "  ! $slug: the fact-check session failed; draft kept unchecked"
  echo "  ✓ $slug"
  exit 0
fi

# The Publish cap is two Pieces a day (ADR-0010, enforced by the build), so
# drafting keeps pace with it: today's open slots go one to a Brief and one
# to an Explainer, a slot one kind cannot fill to the other (ADR-0016;
# cmd/release -today), and Explainers only while fewer than BACKLOG (4)
# Explainer drafts wait.
BRIEFS="${BRIEFS:-2}"; PARALLEL="${PARALLEL:-4}"; DRY="${DRY:-}"; LOOKBACK="${LOOKBACK:-3}"; TOTAL="${TOTAL:-6}"
command -v "$CLAUDE" >/dev/null || { echo "make daily needs Claude Code (claude) on PATH" >&2; exit 2; }
if [ -z "$DRY" ] && ! { git diff --quiet && git diff --cached --quiet; }; then
  echo "make daily commits its drafts: commit or stash your tracked changes first" >&2; exit 2
fi
# Held Explainers (ADR-0016): an Explainer draft make release would hold
# for its day's cap is moved, oldest first, to a Gap Day in the look-back,
# else to today while today's Explainer slot is free (cmd/release -place,
# the same selection make release makes), before Gap Days and today's
# slots are counted. The moved files go into the daily commit. DRY=1
# only prints what it would move.
moved=""
if [ -n "$DRY" ]; then placed=$(release -content content -place -lookback "$LOOKBACK" -dry)
else
  placed=$(release -content content -place -lookback "$LOOKBACK")
  moved=$(printf '%s\n' "$placed" | awk -F'\t' '$1=="moved"{print "content/" $2}')
  # Moved drafts are committed with the day's drafts; say so if the run
  # stops before that commit.
  trap '[ -z "$moved" ] || [ -n "${committed:-}" ] || echo "make daily stopped before its commit: the moved Explainer drafts are not committed: commit them, or git checkout -- them: $(echo $moved)" >&2' EXIT
fi
[ -z "$placed" ] || printf '%s\n' "$placed" | awk -F'\t' '
  $1=="moved"   {print "Moved held Explainer content/" $2 " from " $3 " to " $4}
  $1=="move"    {print "Would move held Explainer content/" $2 " from " $3 " to " $4 " (DRY=1: not moved)"}
  $1=="waiting" {print "Held Explainer content/" $2 " (" $3 ") waits: no open day in the last '"$LOOKBACK"' days or today"}'
backlog=$( { grep -l '^draft: true' content/explainers/*/*.md 2>/dev/null || true; } | wc -l | tr -d ' ')
# Today's slots in India, "day open briefs explainers": open is what the
# cap (content.MaxExplainersAndBriefsPerDay) leaves after every Explainer
# and Brief, live or draft, already dated today; briefs and explainers
# are how many of those are still that kind's own slot.
today=$(release -content content -today)
read -r today_day today_open _ <<<"$today" # plan.py reads the kinds' slots from today.txt
[[ "$today_open" =~ ^[0-9]+$ ]] || { echo "make daily: cmd/release -today printed \"$today\"" >&2; exit 1; }
# Gap Days (ADR-0012), oldest first, as "day slots" lines; none while the
# backlog rule holds or EXPLAINERS is forced. today_explainers is the most
# Explainers today may take (all of today's open slots when no Brief is
# picked); TOTAL keeps today's open slots for today, and Gap Days get the
# rest.
gaps=""
if [ -z "${EXPLAINERS:-}" ]; then
  if [ "$backlog" -ge "${BACKLOG:-4}" ]; then today_explainers=0; else
    today_explainers=$today_open
    gaps=$(release -content content -gaps -lookback "$LOOKBACK")
  fi
else
  today_explainers=$EXPLAINERS; [ "$today_explainers" -gt "$today_open" ] && today_explainers=$today_open
fi
briefs_today=$today_open
[ "$BRIEFS" = all ] || [ "$BRIEFS" -ge "$briefs_today" ] || briefs_today=$BRIEFS
# Today's Bulletin allowance (ADR-0015, spec "Daily allowance"): 0 while
# site.yaml's bulletins_enabled is false or today (in India) already has a
# Bulletin, live or drafted, else 1. When it is 0, cmd/release says why on
# stderr. A Bulletin draft is outside TOTAL, the six-drafts-a-run budget
# (ADR-0012, ADR-0015), so it never displaces an Explainer draft; it never
# fills a Gap Day either.
bulletins=$(release -content content -site site.yaml -bulletin-allowance)
[[ "$bulletins" =~ ^[0-9]+$ ]] || { echo "make daily: cmd/release -bulletin-allowance printed \"$bulletins\", not a number" >&2; exit 1; }
gapslots=$(printf '%s\n' "$gaps" | awk 'NF{s+=$2} END{print s+0}')
room=$(( TOTAL - today_open )); [ "$room" -lt 0 ] && room=0
[ "$gapslots" -gt "$room" ] && gapslots=$room
EXPLAINERS=$(( today_explainers + gapslots ))
[ "$bulletins" -gt 0 ] && bulletins_said="up to $bulletins" || bulletins_said=0
[ "$today_open" = 1 ] && slots_said="1 slot" || slots_said="$today_open slots"
echo "Explainer drafts waiting: $backlog (Today $today_day: $slots_said open; Explainers: up to $today_explainers today plus $gapslots for Gap Days; Briefs: up to $briefs_today today; Bulletins: $bulletins_said)"
[ -z "$gaps" ] || printf '%s\n' "$gaps" | awk -v fill="$gapslots" '{n=($2<fill)?$2:fill; fill-=n; print "  Gap Day " $1 ": " $2 " slot(s) open, " n " filled this run"}'
# day is today in India, the day make lead dates the drafts on (+05:30).
now="$(date -u +%Y-%m-%dT%H:%M:%SZ)" day="$(TZ=Asia/Kolkata date +%Y-%m-%d)"
run=".intake/daily/$(date -u +%Y%m%d-%H%M%S)"
mkdir -p "$run"

echo "1/5 Intake"
make -s intake 2>&1 | grep -v '(✓)' | tail -3
python3 scripts/daily/candidates.py .intake/state.json .intake/queue.md content "$now" "$run"

echo "2/5 Choosing (Briefs: $BRIEFS, Explainers: up to $EXPLAINERS, Bulletins: $bulletins_said)"
[ "$BRIEFS" = all ] && briefs_rule="pick every Lead that qualifies" || briefs_rule="pick at most $BRIEFS"
if [ "$bulletins" -gt 0 ]; then bulletins_rule="pick at most $bulletins, the freshest Lead that qualifies"
else bulletins_rule="pick none today (today's Bulletin allowance is 0: Bulletins are switched off, or today already has one)"; fi
claude_json "$run/select.json" "$SELECT_SCHEMA" "$SELECT_TOOLS" \
  "$(render scripts/daily/select.md RUN="$run" BRIEFS="$briefs_rule" EXPLAINERS="$EXPLAINERS" BULLETINS="$bulletins_rule")" \
  || { echo "the choosing session failed: $run/select.json.err" >&2; exit 1; }
# The plan (scripts/daily/plan.py): refuses a Brief without live Explainers
# and every Bulletin past the allowance; Gap Days (ADR-0012) go to Explainer
# picks after today's own, oldest day first, never to a Brief or a
# Bulletin. pick.sh holds make lead's arguments per pick, fills.txt
# "<id> <day>" lines; a pick absent there keeps the pick time.
printf '%s\n' "$gaps" >"$run/gaps.txt"
printf '%s\n' "$today" >"$run/today.txt"
python3 scripts/daily/plan.py "$run" "$bulletins" "$gapslots" "$today_explainers"
[ -n "$DRY" ] && { echo "DRY=1: nothing picked or written. Choices: $run/select.json"; exit 0; }

echo "3/5 Picking"
# taken <slug>: a Piece of any kind already uses the slug.
taken() { local f; for f in content/explainers/*/"$1".md content/briefs/"$1".md content/bulletins/"$1".md; do [ -e "$f" ] && return 0; done; return 1; }
: >"$run/picked.jsonl"
while read -r line; do
  eval "set -- $line"; id="$1" slug="$2"; shift 2
  if ! written=$(make -s lead "$@" 2>&1 | sed -n 's/^wrote //p' | tail -1) || [ -z "$written" ]; then
    echo "  ✗ $id: make lead refused (run make lead $* to see why)"; continue
  fi
  target="$(dirname "$written")/$slug.md"
  if [[ "$slug" =~ ^[a-z0-9]+(-[a-z0-9]+)*$ ]] && [ "$written" != "$target" ] && ! taken "$slug"; then
    mv "$written" "$target"; written="$target"
  fi
  python3 - "$run" "$id" "$written" <<'PY'
import json, pathlib, sys
run, id_, path = sys.argv[1:4]
p = next(x for x in json.load(open(run + "/select.json"))["structured_output"]["picks"] if x["id"] == id_)
p.update(path=path, slug=pathlib.Path(path).stem)
open(run + "/picked.jsonl", "a").write(json.dumps(p) + "\n")
PY
  if fill=$(awk -v id="$id" '$1==id{print $2}' "$run/fills.txt") && [ -n "$fill" ]; then
    # Re-date the skeleton to the Gap Day at the pick's clock time (the
    # one frontmatter editor, cmd/release) and record the day on the pick
    # for the check list.
    release -content content -redate "$fill" -files "$written"
    python3 - "$run" "$id" "$fill" <<'PY'
import json, sys
run, id_, day = sys.argv[1:4]
lines = [json.loads(l) for l in open(run + "/picked.jsonl")]
for l in lines:
    if l["id"] == id_: l["fills"] = day
open(run + "/picked.jsonl", "w").write("".join(json.dumps(l) + "\n" for l in lines))
PY
    echo "  $written (fills Gap Day $fill)"
  else
    echo "  $written"
  fi
done <"$run/pick.sh"
python3 -c 'import json,sys;r=sys.argv[1];json.dump([json.loads(l) for l in open(r+"/picked.jsonl")],open(r+"/picked.json","w"),indent=1)' "$run"
count=$(python3 -c 'import json,sys;print(len(json.load(open(sys.argv[1]))))' "$run/picked.json")
if [ "$count" -eq 0 ]; then
  echo "nothing picked today"
  if [ -n "$moved" ]; then
    printf '%s\n' "$moved" | xargs git add --
    git commit -q -m "Daily $day: held Explainer drafts moved to open days (draft: true, unverified)" -m "Moved by make daily (ADR-0016): $(echo $moved)."
    committed=1
    echo "Committed $(printf '%s\n' "$moved" | wc -l | tr -d ' ') moved Explainer drafts on $(git branch --show-current)."
  fi
  exit 0
fi

echo "4/5 Drafting and fact-checking $count Pieces, $PARALLEL at a time"
seq 0 $((count - 1)) | xargs -P "$PARALLEL" -I{} "$0" __piece "$run" {}

echo "5/5 Check list and commit"
python3 scripts/daily/report.py "$run" "$day"
files=$(python3 -c 'import json,sys,os;print("\n".join(p["path"] for p in json.load(open(sys.argv[1])) if os.path.exists(p["path"])))' "$run/picked.json")
if [ -n "$files$moved" ]; then
  movednote=""; [ -z "$moved" ] || movednote="Held Explainer drafts moved to open days (ADR-0016): $(echo $moved)."
  printf '%s\n' $files $moved | xargs git add -- ".scratch/daily/$day"
  git commit -q -m "Daily $day: drafts from make daily (draft: true, unverified)" -m "Check list: .scratch/daily/$day/review-queue.md (ADR-0009). $movednote"
  committed=1
  said="$(printf '%s\n' $files | grep -c . || true) drafts"
  [ -z "$moved" ] || said="$said and $(printf '%s\n' $moved | wc -l | tr -d ' ') moved Explainer drafts"
  echo "Committed $said on $(git branch --show-current). Verify, then make release, git push origin main, scripts/publish.sh cf."
fi

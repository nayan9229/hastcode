#!/usr/bin/env bash
# make write (ADR-0021): one Piece from a link, a keyword or a topic; the
# Author verifies.
#
#   make write LINK='https://…'                     # the document is the Source
#   make write KEYWORD='go request smuggling fix'   # find its first-party Source
#   make write TOPIC='how retry budgets stop retry storms'
#   make write … KIND=… VERTICAL=… BEAT=… EXPLAINER=slug[,slug] SLUG=…   # overrides
#   make write … DRY=1                              # resolve and print the plan only
#
# 1. The Author's values are untrusted text. They come from the
#    environment, never from a command line or a make recipe's text, and
#    are checked before anything starts (scripts/daily/resolve.py check):
#    one of LINK, KEYWORD and TOPIC at least; a link that is an absolute
#    http or https address; every override inside its closed set. No shell
#    evaluates them.
# 2. One resolving session (scripts/daily/resolve.md, read-only tools)
#    turns them into one pick of make daily's chooser (SELECT_SCHEMA): the
#    first-party Source, kind, beat or Vertical, slug and aim. With no link
#    it finds a first-party Source, and the run stops, writing nothing,
#    when there is none. The plan (resolve.py plan) puts the overrides over
#    the session's choices and refuses what make daily's plan and the
#    skeleton writer refuse, a slug any Piece uses included.
# 3. The one skeleton writer (cmd/intake -link, as make lead LINK=) writes
#    the skeleton, dated now in India: the draft counts against that day's
#    caps like any other, and make release holds it when the day is full.
# 4. make daily's own per-pick step (scripts/daily.sh __piece) drafts and
#    fact-checks it, with the daily instructions.
# 5. The draft and its review packet (a section of
#    .scratch/daily/<date>/review-queue.md, with the Author's input) are
#    committed on the current branch. The draft keeps draft: true and no
#    verified:; nothing is pushed or tagged.
# DRY=1 stops after the plan: no skeleton, no session but the resolving
# one, no commit. Run logs are kept under .intake/write/<run>/.
set -euo pipefail
cd "$(dirname "$0")/.."
. scripts/daily/session.sh
# cmd/intake; INTAKE= names a built binary instead (the tests do).
intake() { if [ -n "${INTAKE:-}" ]; then "$INTAKE" "$@"; else go run ./cmd/intake "$@"; fi; }

DRY="${DRY:-}"
python3 scripts/daily/resolve.py check "$SELECT_SCHEMA"
# A link that is already an open or picked Lead is refused now, before the
# paid session, not by the skeleton writer after it (spec story 31).
if [ -n "${LINK:-}" ]; then intake -config site.yaml -state .intake -check-link "$LINK"; fi
command -v "$CLAUDE" >/dev/null || { echo "make write needs Claude Code (claude) on PATH" >&2; exit 2; }
if [ -z "$DRY" ] && ! { git diff --quiet && git diff --cached --quiet; }; then
  echo "make write commits its draft: commit or stash your tracked changes first" >&2; exit 2
fi
now="$(date -u +%Y-%m-%dT%H:%M:%SZ)" day="$(TZ=Asia/Kolkata date +%Y-%m-%d)"
run=".intake/write/$(date -u +%Y%m%d-%H%M%S)"
mkdir -p "$run"
# Every Piece, for the slug and a Brief's live Explainers (no Leads: the
# request is the one document).
printf '{"leads": {}}\n' >"$run/state.json"; : >"$run/queue.md"
python3 scripts/daily/candidates.py "$run/state.json" "$run/queue.md" content "$now" "$run" >/dev/null
overrides=$(python3 scripts/daily/resolve.py input "$SELECT_SCHEMA" "$run")
request=$(python3 -c 'import json,sys
d=json.load(open(sys.argv[1]))
print(json.dumps({k: d[k] for k in ("link","keyword","topic") if k in d}, indent=1))' "$run/input.json")

echo "1/4 Resolving"
claude_json "$run/select.json" "$(python3 scripts/daily/resolve.py schema "$SELECT_SCHEMA")" "$SELECT_TOOLS" \
  "$(render scripts/daily/resolve.md RUN="$run" OVERRIDES="$overrides" REQUEST="$request")" \
  || { echo "the resolving session failed: $run/select.json.err" >&2; exit 1; }
python3 scripts/daily/resolve.py plan "$SELECT_SCHEMA" "$run"
# The skeleton writer's values, shell-quoted by resolve.py plan.
# shellcheck disable=SC1091 # written by resolve.py plan, at run time
. "$run/skeleton.env"
# shellcheck disable=SC2154 # kind and the rest are set by skeleton.env
if [ "$kind" = bulletin ]; then
  echo "  Caps: today's Bulletin allowance is $(release -content content -site site.yaml -bulletin-allowance 2>/dev/null); make release holds a Bulletin over it (ADR-0015)"
else
  read -r today_day today_open _ <<<"$(release -content content -today)"
  echo "  Caps: today $today_day has $today_open Explainer and Brief slot(s) open; make release holds a draft over the cap (ADR-0016)"
fi
[ -n "$DRY" ] && { echo "DRY=1: nothing written. The resolving session: $run/select.json"; exit 0; }

echo "2/4 Skeleton"
# shellcheck disable=SC2154 # set by skeleton.env
if ! written=$(intake -watchlist sources.yaml -config site.yaml -content content -state .intake \
    -link "$source_url" -slug "$slug" -kind "$kind" -vertical "$vertical" -explainer "$explainers" \
    -beat "$beat" -published "$published" | sed -n 's/^wrote //p' | tail -1) || [ -z "$written" ]; then
  echo "make write: the skeleton writer refused (above); nothing written" >&2; exit 1
fi
python3 -c 'import json,sys
r=sys.argv[1]; p=json.load(open(r+"/picked.json")); p[0]["path"]=sys.argv[2]
json.dump(p,open(r+"/picked.json","w"),indent=1)' "$run" "$written"
echo "  $written"

echo "3/4 Drafting and fact-checking"
scripts/daily.sh __piece "$run" 0

echo "4/4 Review packet and commit"
python3 scripts/daily/report.py "$run" "$day"
if [ ! -e "$written" ]; then
  echo "make write: no draft (the review packet says why); nothing committed" >&2; exit 1
fi
git add -- "$written" ".scratch/daily/$day/review-queue.md"
git commit -q -m "Write $day: $slug from make write (draft: true, unverified)" \
  -m "Review packet: .scratch/daily/$day/review-queue.md, run $(basename "$run") (ADR-0021)."
echo "Committed $written and its review packet on $(git branch --show-current). Verify, then make release, git push origin main, scripts/publish.sh cf."

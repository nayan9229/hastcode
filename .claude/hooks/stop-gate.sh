#!/usr/bin/env bash
# Stop: before Claude ends a turn, check the code it changed (ADR-0017).
#
# Changed means: since HEAD on main/master (only this session's uncommitted
# work: make daily's drafting sessions and the Author's unpushed commits are
# not re-checked), or since the merge base with origin/main on any other
# branch (the whole branch, commits included).
#
# No .go, .templ, .sh or .py file changed (a content-only session): exit 0
# at once. Otherwise:
#   go build ./... ; go vet and go test -timeout 10m on the changed packages;
#   make lint and make lint-scripts on the same base (new issues only).
# A failure blocks the stop once (exit 2: Claude keeps working and reads the
# report). If the checks still fail when Claude tries to stop again
# (stop_hook_active), the turn ends and the user sees the failure; it is
# never silent, and CI fails the same way.
set -uo pipefail

input=$(cat)
active=$(jq -r '.stop_hook_active // false' <<<"$input")
cwd=$(jq -r '.cwd // empty' <<<"$input")
cd "${cwd:-${CLAUDE_PROJECT_DIR:-.}}" || exit 0
root=$(git rev-parse --show-toplevel 2>/dev/null) || exit 0
cd "$root" || exit 0

branch=$(git branch --show-current)
if [[ "$branch" =~ ^(main|master)$ ]] || ! base=$(git merge-base origin/main HEAD 2>/dev/null); then
  base=HEAD
fi

changed=$( { git diff --name-only --diff-filter=d "$base" --; git ls-files --others --exclude-standard; } | sort -u)
code=$(grep -E '\.(go|templ)$' <<<"$changed" | grep -v '_templ\.go$' || true)
scripts=$(grep -E '\.(sh|py)$' <<<"$changed" || true)
[ -n "$code$scripts" ] || exit 0

export CGO_ENABLED=0 GOFLAGS=-tags=nodynamic
failures=""
run() { # run <label> <command…>: keep the tail of the output of a failure
  local label="$1" out
  shift
  if ! out=$("$@" 2>&1); then
    failures+="
### $label
$(tail -n 40 <<<"$out")
"
  fi
}

if [ -n "$code" ]; then
  if grep -q '\.templ$' <<<"$code"; then run "templ generate" go tool templ generate; fi
  pkgs=$(while IFS= read -r f; do d=$(dirname "$f"); [ -d "$d" ] && echo "./$d"; done <<<"$code" | sort -u)
  run "go build ./..." go build ./...
  # shellcheck disable=SC2086 # one argument per package
  run "go vet (changed packages)" go vet $pkgs
  # shellcheck disable=SC2086 # one argument per package
  run "go test (changed packages)" go test -timeout 10m $pkgs
  run "make lint (new issues since ${base:0:12})" make --no-print-directory lint LINT_BASE="$base"
fi
if [ -n "$scripts" ]; then
  run "make lint-scripts (changed scripts)" make --no-print-directory lint-scripts LINT_BASE="$base"
fi

[ -n "$failures" ] || exit 0

if [ "$active" = true ]; then
  msg="Stop gate (.claude/hooks/stop-gate.sh) still failing after a retry; ending the turn. Fix before committing:$failures"
  jq -n --arg m "$msg" '{systemMessage: $m}'
  exit 0
fi
echo "Stop gate (.claude/hooks/stop-gate.sh): the changed code does not pass. Fix these, then finish:$failures" >&2
exit 2

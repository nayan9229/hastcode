#!/usr/bin/env bash
# diff-budget.sh [base]: the blast radius of a change, as a Markdown table.
#
# Counts lines added plus deleted since base (default: the merge base with
# origin/main), committed and uncommitted, untracked files included. Content
# (content/, .scratch/), tests (*_test.go, testdata/) and lock files are
# listed but do not count against the budget. Exits 1 when the counted
# lines exceed DIFF_BUDGET (default 400). CI runs it on every pull request
# (ci-harness.yml); the label diff-budget-override turns the failure off.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"

base="${1:-$(git merge-base origin/main HEAD)}"
budget="${DIFF_BUDGET:-400}"

numstat() {
  git diff --numstat "$base" --
  # Untracked files: every line is an addition.
  git ls-files --others --exclude-standard -z |
    while IFS= read -r -d '' f; do
      printf '%s\t0\t%s\n' "$(wc -l <"$f" | tr -d ' ')" "$f"
    done
}

# awk, not bash arrays: macOS ships bash 3.2.
numstat | awk -F'\t' -v base="${base:0:12}" -v budget="$budget" '
  function exempt(p) {
    return p ~ /^(content|\.scratch)\// || p ~ /_test\.go$/ || p ~ /\/testdata\// || p == "go.sum" || p == "package-lock.json"
  }
  $3 != "" {
    added = ($1 == "-") ? 1 : $1   # a binary file counts as one line
    deleted = ($2 == "-") ? 0 : $2
    lines = added + deleted
    files++
    area = $3; sub(/\/.*/, "", area); if (area == $3) area = "(root)"
    if (exempt($3)) { exempted += lines; area = area " (not counted)" } else counted += lines
    by_area[area] += lines
  }
  END {
    printf "### Diff budget since %s\n\n| Area | Lines changed |\n|---|---|\n", base
    n = 0; for (a in by_area) keys[++n] = a
    for (i = 2; i <= n; i++) { k = keys[i]; for (j = i - 1; j > 0 && keys[j] > k; j--) keys[j + 1] = keys[j]; keys[j + 1] = k }
    for (i = 1; i <= n; i++) printf "| %s | %d |\n", keys[i], by_area[keys[i]]
    printf "\nFiles: %d. Counted: %d of a budget of %d. Not counted (content, tests, lock files): %d.\n", files, counted, budget, exempted
    if (counted > budget) {
      print "\nOver budget: split the change, or explain in the pull request why it cannot be smaller and add the label diff-budget-override."
      exit 1
    }
  }'

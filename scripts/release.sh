#!/usr/bin/env bash
# make release (ADR-0012): the Author's release step, after verifying every
# draft in the review queue.
#
#   make release                       # release every draft, moving held ones first
#   make release FILES="content/briefs/a.md content/explainers/v/b.md"
#   make release DRY=1                 # print the plan, change nothing
#   make release REVIEWER=pat-example  # the Reviewer who verified them
#
# REVIEWER is an id from site.yaml's reviewers (ADR-0021): the release
# writes it as reviewer: beside verified: on every Piece it releases and the
# commit names that person. While site.yaml lists no Reviewers it is left
# out, as before; once one is listed, a release without it, or with an id
# not listed, is refused before anything changes. Two Reviewers on one day
# are two releases, each with its own FILES.
#
# Per Piece: removes draft: true, sets verified to today (in the Piece's own
# offset: the India day for a +05:30 draft, the UTC day for an older Z
# one), sets reviewed to now in that offset on an Explainer, keeps published as the
# draft carries it (a backfilled Gap Day stays that day). With no FILES it
# first moves each draft its Publication Day has no slot for (ADR-0023):
# an Explainer to the open day nearest today, back to 2026-10-30; a
# Bulletin to the open day nearest today inside its Lead's 72 hours. Each
# keeps its clock time and offset, and each move is a "moved" line and a
# line of the commit body. Then it releases what fits the caps (two
# Explainers and one Bulletin a day; Briefs are not capped) and leaves the
# rest as drafts, listed on stderr with what to do (delete it or release
# it in place of another with FILES=); it fails when nothing fits. With
# FILES nothing moves, and it refuses before touching anything when a
# Publication Day would exceed two Explainers, or one Bulletin (ADR-0015),
# naming the files. It also refuses a Bulletin
# that has expired: its lead_published more than 72 hours before now
# (ADR-0015), whatever its published says. While site.yaml's
# bulletins_enabled is false it releases no Bulletin: they stay drafts (and
# one named in FILES is refused). Then runs the production build (the
# gates) and commits. Nothing is pushed or tagged: next is git push origin
# main, then scripts/publish.sh cf.
# An agent never runs this (CLAUDE.md): verified: is the Author's record.
set -euo pipefail
cd "$(dirname "$0")/.."
FILES="${FILES:-}" DRY="${DRY:-}" REVIEWER="${REVIEWER:-}"

if [ -n "$DRY" ]; then
  go run ./cmd/release -content content -site site.yaml -files "$FILES" -reviewer "$REVIEWER" -dry
  exit 0
fi
if ! { git diff --quiet && git diff --cached --quiet; }; then
  echo "make release commits its release: commit or stash your tracked changes first" >&2; exit 2
fi
out=$(go run ./cmd/release -content content -site site.yaml -files "$FILES" -reviewer "$REVIEWER")
printf '%s\n' "$out"
paths=$(printf '%s\n' "$out" | awk -F'\t' '$1=="released" || $1=="moved"{print "content/" $2}' | sort -u)
moves=$(printf '%s\n' "$out" | awk -F'\t' '$1=="moved"{print "Moved " $2 " from " $3 " to " $4 " (ADR-0023)."}')
titles=$(printf '%s\n' "$out" | awk -F'\t' '$1=="released"{t=(t==""?"":t", ")$5} END{print t}')
# The Reviewer's name, the sixth field; none before a Reviewer is listed.
verifier=$(printf '%s\n' "$out" | awk -F'\t' '$1=="released" && $6!=""{v=$6} END{print v}')
[ -n "$paths" ] || { echo "nothing released" >&2; exit 1; }

echo "Production build (the gates):"
if ! make -s build; then
  echo "build failed: the drafts above are released in the working tree; fix the error and run make build, or git checkout -- content to undo" >&2
  exit 1
fi
day=$(TZ=Asia/Kolkata date +%Y-%m-%d) # today in India, as drafts are dated
printf '%s\n' "$paths" | xargs git add --
body="Released by make release (ADR-0012); Publication Days kept as drafted."
if [ -n "$moves" ]; then
  body="Released by make release (ADR-0012); Publication Days kept as drafted, except:
$moves"
fi
git commit -q -m "Release $day: $titles, verified by ${verifier:-the Author}" -m "$body"
echo "Committed on $(git branch --show-current). Next: git push origin main && scripts/publish.sh cf"

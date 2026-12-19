#!/usr/bin/env bash
# Deterministic signal readers for the trend-radar skill. Every reader prints
# one JSON object on stdout with a "status" field: ok, no-results,
# rate-limited, auth-failed or error. A failed source is reported, never
# read as a quiet one.
#
# Sources are the sanctioned ones only (docs/editorial/repo-profile-selection.md,
# docs/research/github-trending-geography-and-data-access.md):
#   - Hacker News through its Algolia search API (a pointer, never a Source);
#   - GitHub through the REST API under the user's own gh login.
# Nothing here fetches a search results page or scrapes github.com HTML.
#
# usage:
#   radar.sh hn-top [DAYS=30] [MIN_POINTS=100]
#   radar.sh hn-lift TERM [DAYS=30]
#   radar.sh gh-breakout [DAYS=30] [MIN_STARS=300] [LANGUAGE]
set -euo pipefail

HN=https://hn.algolia.com/api/v1

now=$(date +%s)

# hn_get ENDPOINT CURL_ARGS... : one Algolia call; prints the body or a
# status object and returns non-zero.
hn_get() {
  local endpoint=$1 code body
  shift
  body=$(curl -sS -G --max-time 20 -w '\n%{http_code}' "$HN/$endpoint" "$@") || {
    jq -n '{status: "error", source: "hn"}'
    return 1
  }
  code=${body##*$'\n'}
  body=${body%$'\n'*}
  case "$code" in
    200) printf '%s' "$body" ;;
    429) jq -n '{status: "rate-limited", source: "hn"}'; return 1 ;;
    *) jq -n --arg code "$code" '{status: "error", source: "hn", http: $code}'; return 1 ;;
  esac
}

# Title matches are exact words: Algolia's default typo tolerance and prefix
# matching count "Valley" for "Valkey" and "SpaceX" for "ASPA".
EXACT=(--data-urlencode restrictSearchableAttributes=title
  --data-urlencode typoTolerance=false --data-urlencode queryType=prefixNone)

# hn_count QUERY FROM TO : stories whose title matches QUERY, created in [FROM, TO).
hn_count() {
  hn_get search --data-urlencode "query=$1" --data-urlencode tags=story "${EXACT[@]}" \
    --data-urlencode "numericFilters=created_at_i>=$2,created_at_i<$3" \
    --data-urlencode hitsPerPage=0 | jq -e '.nbHits'
}

# A multi-word term is matched as an exact phrase.
phrase() {
  case "$1" in
    \"*\") printf '%s' "$1" ;;
    *\ *) printf '"%s"' "$1" ;;
    *) printf '%s' "$1" ;;
  esac
}

cmd_hn_top() {
  local days=${1:-30} min_points=${2:-100} body
  body=$(hn_get search --data-urlencode tags=story \
    --data-urlencode "numericFilters=created_at_i>=$((now - days * 86400)),points>=$min_points" \
    --data-urlencode hitsPerPage=200) || { printf '%s\n' "$body"; return 0; }
  jq --argjson days "$days" '
    if (.hits | length) == 0 then {status: "no-results", source: "hn", days: $days}
    else {status: "ok", source: "hn", days: $days, stories: [.hits[] | {
      title, points, comments: .num_comments,
      date: (.created_at | .[0:10]),
      url: (.url // ("https://news.ycombinator.com/item?id=" + .objectID)),
      hn: ("https://news.ycombinator.com/item?id=" + .objectID)}]}
    end' <<<"$body"
}

cmd_hn_lift() {
  local term=${1:?usage: radar.sh hn-lift TERM [DAYS]} days=${2:-30} q
  local from to prior_from base_from recent prior base body
  q=$(phrase "$term")
  to=$now
  from=$((now - days * 86400))
  prior_from=$((now - 4 * days * 86400))
  base_from=$((now - 365 * 86400))
  recent=$(hn_count "$q" "$from" "$to") || { jq -n '{status: "error", source: "hn"}'; return 0; }
  prior=$(hn_count "$q" "$prior_from" "$from") || { jq -n '{status: "error", source: "hn"}'; return 0; }
  base=$(hn_count "$q" "$base_from" "$prior_from") || base=0
  body=$(hn_get search --data-urlencode "query=$q" --data-urlencode tags=story "${EXACT[@]}" \
    --data-urlencode "numericFilters=created_at_i>=$from" \
    --data-urlencode hitsPerPage=100) || { printf '%s\n' "$body"; return 0; }
  # lift: stories in the window against the prior three windows' mean, +1
  # smoothed so a term with no history cannot divide by zero. domains:
  # distinct hosts linked in the window, so one prolific site cannot fake a
  # wave (an Ask or Show HN without a link counts as news.ycombinator.com).
  jq --arg term "$term" --argjson days "$days" --argjson recent "$recent" \
    --argjson prior "$prior" --argjson base "$base" '
    [.hits[] | {title, points, date: (.created_at | .[0:10]),
      url: (.url // ("https://news.ycombinator.com/item?id=" + .objectID)),
      hn: ("https://news.ycombinator.com/item?id=" + .objectID)}] as $hits
    | ($hits | map(.url | sub("^https?://(www\\.)?"; "") | split("/")[0]) | unique) as $hosts
    | {status: (if $recent == 0 then "no-results" else "ok" end), source: "hn",
       term: $term, days: $days, recent: $recent, prior_3_windows: $prior,
       earlier_in_year: $base,
       lift: (($recent / (($prior / 3) + 1)) * 100 | round / 100),
       new: (($prior + $base) <= 2),
       domains: ($hosts | length), points: ($hits | map(.points) | add // 0),
       first_in_window: ($hits | map(.date) | min),
       top: ($hits | sort_by(-.points) | .[0:5])}' <<<"$body"
}

cmd_gh_breakout() {
  local days=${1:-30} min_stars=${2:-300} lang=${3:-} since q body
  since=$(jq -rn --argjson d "$days" 'now - $d * 86400 | strftime("%Y-%m-%d")')
  q="created:>$since stars:>=$min_stars${lang:+ language:$lang}"
  if ! body=$(gh api -X GET search/repositories -f q="$q" -f sort=stars -f order=desc -f per_page=50 2>&1); then
    case "$body" in
      *401*|*"gh auth login"*) jq -n '{status: "auth-failed", source: "github"}' ;;
      *403*|*429*|*"rate limit"*) jq -n '{status: "rate-limited", source: "github"}' ;;
      *) jq -n '{status: "error", source: "github"}' ;;
    esac
    return 0
  fi
  # stars_per_day: total stars over age in days (at least one day), the
  # breakout speed; the floors in repo-profile-selection.md still apply.
  jq --arg q "$q" '
    if .total_count == 0 then {status: "no-results", source: "github", query: $q}
    else {status: "ok", source: "github", query: $q, repos: [.items[] | {
      repo: .full_name, url: .html_url, stars: .stargazers_count,
      created: (.created_at | .[0:10]),
      age_days: (((now - (.created_at | fromdateiso8601)) / 86400) | floor | if . < 1 then 1 else . end),
      language, license: (.license.spdx_id // "none"), topics,
      description: ((.description // "") | .[0:160])}
      | .stars_per_day = ((.stars / .age_days) | floor)]}
    end' <<<"$body"
}

case "${1:-}" in
  hn-top) shift; cmd_hn_top "$@" ;;
  hn-lift) shift; cmd_hn_lift "$@" ;;
  gh-breakout) shift; cmd_gh_breakout "$@" ;;
  *) sed -n '/^# usage:/,/^set /p' "$0" | sed '$d; s/^# \{0,1\}//' >&2; exit 2 ;;
esac

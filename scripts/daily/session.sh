# Sourced by scripts/daily.sh (make daily) and scripts/write.sh (make
# write) from the repo root: the Claude sessions they share, the chooser's
# schema (one pick of it is what make write resolves the Author's input
# into) and cmd/release.
# shellcheck shell=bash
CLAUDE="${CLAUDE:-claude}"
# cmd/release (held Explainers, today's slots, Gap Days, the Bulletin
# allowance, re-dating); RELEASE= names
# a built binary instead (the dry-run test does).
release() { if [ -n "${RELEASE:-}" ]; then "$RELEASE" "$@"; else go run ./cmd/release "$@"; fi; }
# shellcheck disable=SC2034 # read by the scripts that source this file
SELECT_TOOLS="Read Glob Grep WebFetch WebSearch"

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

# The beat enum is a copy of content.BulletinBeats (internal/content/bulletin.go),
# the Go source of truth the build checks a Bulletin's beat tag against:
# change them together.
# shellcheck disable=SC2034 # read by the scripts that source this file
SELECT_SCHEMA='{"type":"object","properties":{"picks":{"type":"array","items":{"type":"object","properties":{"id":{"type":"string"},"kind":{"type":"string","enum":["brief","bulletin","case-study","concept","comparison"]},"vertical":{"type":"string"},"beat":{"type":"string","enum":["security","cloud-and-developer-tools","os-browsers-and-runtimes","ai-platforms","standards-and-protocols"]},"slug":{"type":"string"},"explainers":{"type":"array","items":{"type":"string"}},"angle":{"type":"string"},"aim":{"type":"object","properties":{"primary_query":{"type":"string"},"follow_up_queries":{"type":"array","items":{"type":"string"},"minItems":4,"maxItems":6},"gap":{"type":"string"},"artifact":{"type":"string"}},"required":["primary_query","follow_up_queries","gap","artifact"]}},"required":["id","kind","slug","angle","aim"]}},"skipped":{"type":"array","items":{"type":"object","properties":{"id":{"type":"string"},"reason":{"type":"string"}},"required":["id","reason"]}}},"required":["picks","skipped"]}'

#!/usr/bin/env bash
# validate-env.sh: .env.example parity. Prints variable NAMES only; never a
# value. Fails (exit 1) when:
#   - Go code declares an environment variable (an Env* constant or an
#     os.Getenv/LookupEnv literal) that .env.example does not list;
#   - .env.example lists a name nothing in the repository mentions (stale);
#   - the local .env, if any, holds a name .env.example does not list.
# Names that are not configuration (PATH, PORT, HOME…) are ignored.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"

ignored='^(PATH|PORT|HOME|TMPDIR|CI|GITHUB_ACTIONS|GITHUB_OUTPUT|GITHUB_STEP_SUMMARY)$'
names() { grep -oE '^[A-Z][A-Z0-9_]*=' "$1" | tr -d '=' | sort -u; }

example=$(names .env.example)
status=0

code=$(git grep -hoE '(Env[A-Za-z]*[[:space:]]*=[[:space:]]*"[A-Z][A-Z0-9_]+"|(Getenv|LookupEnv)\("[A-Z][A-Z0-9_]+"\))' -- '*.go' |
  grep -oE '"[A-Z][A-Z0-9_]+"' | tr -d '"' | grep -vE "$ignored" | sort -u)
missing=$(comm -23 <(echo "$code") <(echo "$example"))
if [ -n "$missing" ]; then
  echo "Read by Go code but missing from .env.example:"; echo "$missing" | sed 's/^/  /'; status=1
fi

for name in $example; do
  if ! git grep -qw -- "$name" -- ':!.env.example'; then
    echo "Listed in .env.example but used nowhere: $name"; status=1
  fi
done

if [ -f .env ]; then
  extra=$(comm -23 <(names .env) <(echo "$example"))
  if [ -n "$extra" ]; then
    echo "In your local .env but not in .env.example (add the name, never the value):"; echo "$extra" | sed 's/^/  /'; status=1
  fi
fi

[ "$status" -ne 0 ] || echo ".env.example parity: OK ($(echo "$example" | wc -l | tr -d ' ') names)"
exit "$status"

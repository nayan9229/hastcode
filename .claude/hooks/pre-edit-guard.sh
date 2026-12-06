#!/usr/bin/env bash
# PreToolUse (Edit|Write|MultiEdit|NotebookEdit): refuse, with exit 2, an edit
# that (ADR-0017):
#   1. touches the harness or CI: .claude/settings*.json, .claude/hooks/,
#      .github/workflows/, CODEOWNERS, the linter and secret-scan configs,
#      .git/ internals, or a secret file (.env, *.pem, *.key);
#   2. creates scratch clutter (*.tmp, *.bak, *.orig, *.swp, *~, scratch.*,
#      debug.*);
#   3. writes a credential (private key block or a known token format);
#   4. under content/, removes `draft: true` or sets `verified:`: the
#      Author's alone (CLAUDE.md, ADR-0007, ADR-0012).
# stderr is what Claude reads as the reason.
set -euo pipefail

input=$(cat)
file=$(jq -r '.tool_input.file_path // .tool_input.notebook_path // empty' <<<"$input")
[ -n "$file" ] || exit 0

deny() {
  echo "Blocked by .claude/hooks/pre-edit-guard.sh: $1" >&2
  exit 2
}

# Path relative to the repository (or worktree) that holds the file. The
# file may not exist yet: walk up to a directory that does.
dir=$(dirname "$file")
while [ ! -d "$dir" ]; do dir=$(dirname "$dir"); done
root=$(git -C "$dir" rev-parse --show-toplevel 2>/dev/null || echo "${CLAUDE_PROJECT_DIR:-$PWD}")
rel="${file#"$root"/}"
base=$(basename "$file")

# 1. Harness, CI and secret files.
case "$rel" in
  .claude/settings.json|.claude/settings.local.json|.claude/hooks/*|\
  .github/workflows/*|.github/CODEOWNERS|CODEOWNERS|\
  .golangci.yml|.gitleaks.toml|lefthook.yml|.git/*)
    deny "$rel is part of the harness or CI and only the Author edits it (ADR-0017). Describe the change you need and ask the Author to make it." ;;
esac
case "$base" in
  .env.example) ;;
  .env|.env.*|*.pem|*.key|credentials.json|.dev.vars)
    deny "$rel may hold secrets; agents never read or write it. Add new variable names to .env.example instead." ;;
esac

# 2. Clutter.
case "$base" in
  *.tmp|*.bak|*.orig|*.swp|*~|scratch.*|debug.*)
    deny "$base looks like a scratch or backup file. Put throwaway files in your session scratchpad (outside the repo), or give the file a real name and place." ;;
esac

# The text this call would add: Write content, Edit new_string, every
# MultiEdit new_string, or a NotebookEdit new_source.
new_text=$(jq -r '[.tool_input.content, .tool_input.new_string, .tool_input.new_source, (.tool_input.edits // [] | .[].new_string)] | map(select(. != null)) | join("\n")' <<<"$input")
old_text=$(jq -r '[.tool_input.old_string, (.tool_input.edits // [] | .[].old_string)] | map(select(. != null)) | join("\n")' <<<"$input")

# 3. Credentials.
secret_patterns='-----BEGIN [A-Z ]*PRIVATE KEY-----|AKIA[0-9A-Z]{16}|gh[pousr]_[A-Za-z0-9]{36,}|github_pat_[A-Za-z0-9_]{50,}|xox[abprs]-[A-Za-z0-9-]{10,}|sk_live_[0-9A-Za-z]{24,}|AIza[0-9A-Za-z_-]{35}|sk-ant-[A-Za-z0-9_-]{20,}|(api[_-]?key|secret|token|password)["'\'']?[[:space:]]*[:=][[:space:]]*["'\''][A-Za-z0-9/+_=-]{24,}["'\'']'
if grep -Eiq -- "$secret_patterns" <<<"$new_text"; then
  deny "the new text in $rel looks like a credential (private key or token). Read secrets from the environment (.env via the Makefile's LOAD_ENV, or CI secrets) and never write them into files."
fi

# 4. draft and verified under content/.
case "$rel" in
  content/*.md) ;;
  *) exit 0 ;;
esac
tool=$(jq -r '.tool_name' <<<"$input")
if [ "$tool" = Write ] && [ -f "$file" ]; then
  old_text=$(cat "$file")
fi
had_draft=$(grep -cE '^draft:[[:space:]]*true[[:space:]]*$' <<<"$old_text" || true)
has_draft=$(grep -cE '^draft:[[:space:]]*true[[:space:]]*$' <<<"$new_text" || true)
old_verified=$(grep -E '^verified:' <<<"$old_text" || true)
new_verified=$(grep -E '^verified:' <<<"$new_text" || true)

if [ "$had_draft" -gt 0 ] && [ "$has_draft" -eq 0 ]; then
  deny "this edit removes 'draft: true' from $rel. Only the Author releases a Piece (make release, ADR-0012). Keep the line; if you edit around it, include it unchanged in your new text."
fi
if [ -n "$new_verified" ] && [ "$new_verified" != "$old_verified" ]; then
  deny "this edit sets '$new_verified' in $rel. 'verified:' records that the Author checked every claim (ADR-0007); only make release writes it. Leave it out."
fi
exit 0

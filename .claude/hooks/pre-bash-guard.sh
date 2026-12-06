#!/usr/bin/env bash
# PreToolUse (Bash): refuse, with exit 2, a command that (ADR-0017):
#   - deletes recursively and forcibly (rm -rf), resets or cleans the tree,
#     or skips the Git hooks (--no-verify);
#   - force-pushes, pushes main/master or tags, commits on main/master, or
#     creates a tag;
#   - runs the Author's commands: make release, scripts/release.sh,
#     scripts/publish.sh (CLAUDE.md "Releasing");
#   - pipes a download into a shell;
#   - names a secret file (.env, *.pem, *.key, credentials.json);
#   - installs a package (npm install, go get, pip install, brew install…);
#   - writes to the harness or CI files from the shell.
# stderr is what Claude reads as the reason.
set -euo pipefail

input=$(cat)
cmd=$(jq -r '.tool_input.command // empty' <<<"$input")
[ -n "$cmd" ] || exit 0
cwd=$(jq -r '.cwd // empty' <<<"$input")

deny() {
  echo "Blocked by .claude/hooks/pre-bash-guard.sh: $1" >&2
  exit 2
}
has() { grep -Eq -- "$1" <<<"$cmd"; }
# segments: the command split at ; & | ( ) and backticks, one per line.
segments() { tr ';&|()`' '\n\n\n\n\n\n' <<<"$cmd"; }

# Start of a command: line start or after ; & | ( or a subshell/backtick.
s='(^|[;&|(`]|\$\()[[:space:]]*'

# Destructive file and tree operations.
# rm with both a recursive and a force flag, in any spelling or order.
while IFS= read -r seg; do
  [[ "$seg" =~ ^[[:space:]]*(sudo[[:space:]]+)?rm[[:space:]] ]] || continue
  flags=$(grep -oE '(^|[[:space:]])(-[a-zA-Z]+|--recursive|--force)' <<<"$seg" |
    sed -e 's/--recursive/-r/' -e 's/--force/-f/' | tr -d ' \n-' || true)
  if [[ "$flags" == *[rR]* && "$flags" == *f* ]]; then
    deny "rm -rf is not allowed. Delete specific files by name, or ask the Author to remove the directory."
  fi
done < <(segments)
if has "git[[:space:]]+([^;&|]*[[:space:]])?reset[[:space:]]+([^;&|]*[[:space:]])?--hard" ||
   has "git[[:space:]]+([^;&|]*[[:space:]])?clean[[:space:]]+([^;&|]*[[:space:]])?-[a-zA-Z]*f"; then
  deny "git reset --hard and git clean -f discard work for good. Use git stash, or ask the Author."
fi
if has "--no-verify|core\.hooksPath|lefthook[[:space:]]+uninstall"; then
  deny "the Git hooks (lefthook.yml) may not be skipped or removed. Fix what they report instead."
fi

# Git: pushes, commits and tags.
branch=$(git -C "${cwd:-.}" branch --show-current 2>/dev/null || true)
if has "git[[:space:]]+([^;&|]*[[:space:]])?push([[:space:]]|$)"; then
  if has "push[^;&|]*([[:space:]]-f([[:space:]]|$)|--force|[[:space:]]\+[^[:space:]]+)"; then
    deny "force-pushing is never allowed."
  fi
  if has "push[^;&|]*(--tags|--follow-tags|refs/tags/|[[:space:]]PUB(CF|VL)-)"; then
    deny "pushing tags publishes (ADR-0004); only the Author does that with scripts/publish.sh."
  fi
  # Main is named (origin main, feature:main), or we are on main and the
  # push names no other branch (bare git push, origin HEAD).
  explicit_ref="push([[:space:]]+-[^[:space:]]+)*[[:space:]]+[^-[:space:]][^[:space:]]*[[:space:]]+[^-[:space:]]"
  if has "push[^;&|]*[[:space:]:](main|master)([[:space:]:]|$)" ||
     { [[ "$branch" =~ ^(main|master)$ ]] &&
       { ! has "$explicit_ref" || has "push[^;&|]*[[:space:]](HEAD|@)([[:space:]:]|$)"; }; }; then
    deny "pushing main is the Author's step (git push origin main, docs/author-runbook.md). Push a feature branch instead."
  fi
fi
if has "git[[:space:]]+([^;&|]*[[:space:]])?commit([[:space:]]|$)" && [[ "$branch" =~ ^(main|master)$ ]]; then
  deny "agents never commit on $branch. Create a branch first: git switch -c <type>/<short-name>."
fi
if has "git[[:space:]]+([^;&|]*[[:space:]])?tag[[:space:]]+[^-[:space:]]" ||
   has "git[[:space:]]+([^;&|]*[[:space:]])?tag[[:space:]]+(-a|-s|-f|-m|--annotate|--sign|--force)"; then
  deny "tags publish (ADR-0004); only the Author creates them, with scripts/publish.sh."
fi

# The Author's release and publish commands.
if has "${s}make[[:space:]]+([^;&|]*[[:space:]])?release([[:space:]]|$)" ||
   has "(^|[[:space:]/;&|])scripts/(release|publish)\.sh"; then
  deny "make release and scripts/publish.sh are the Author's commands (CLAUDE.md \"Releasing\", ADR-0012). Stop and hand over to the Author."
fi

# Remote code into a shell.
if has "(curl|wget)[^|;&]*\|[[:space:]]*(sudo[[:space:]]+)?(ba|z|da)?sh([[:space:]]|$)"; then
  deny "piping a download into a shell is not allowed. Download, read, and pin the tool instead (the Makefile pins tools with go run pkg@version)."
fi

# Secret files.
# .env.example (names only, no values) is fine: drop it before matching.
if grep -Eq -- "(^|[[:space:]'\"=/<>(])\.env(\.[A-Za-z0-9_]+)?([[:space:]'\";|&)]|$)" <<<"${cmd//.env.example/}"; then
  deny "commands may not name .env files: they hold secrets. Make targets load .env themselves (LOAD_ENV); use those, or check variable names in .env.example."
fi
# A file name (a name character right before the extension), so jq's
# .key or \(.key) do not match.
if has "(^|[[:space:]'\"=<>/])[A-Za-z0-9_.~/-]*[A-Za-z0-9_-]\.(pem|key)([[:space:]'\";|&)]|$)|credentials\.json|\.dev\.vars|id_(rsa|ed25519)"; then
  deny "commands may not name key or credential files."
fi

# Package installs (npm ci and go run pkg@version stay allowed).
if has "${s}(npm|pnpm|yarn|bun)[[:space:]]+(install|i|add)([[:space:]]|$)" ||
   has "${s}go[[:space:]]+(get|install)([[:space:]]|$)" ||
   has "${s}(pip3?|python3?[[:space:]]+-m[[:space:]]+pip|uv[[:space:]]+pip|pipx)[[:space:]]+install([[:space:]]|$)|${s}uv[[:space:]]+add([[:space:]]|$)" ||
   has "${s}(brew|cargo|gem|apt|apt-get)[[:space:]]+install([[:space:]]|$)"; then
  deny "installing packages needs the Author's approval. Say which package and why; pinned tools run through the Makefile (go run pkg@version)."
fi

# Writing harness or CI files from the shell: a redirect into one, or a
# command segment that names one and changes files (mv, cp, tee, sed -i,
# git checkout…, or a script interpreter). Reading them (cat, grep, jq,
# actionlint, bash -n) stays allowed.
locked='\.claude/settings(\.local)?\.json|\.claude/hooks/|\.github/workflows/|CODEOWNERS|\.golangci\.yml|\.gitleaks\.toml|lefthook\.yml'
if has ">>?[[:space:]]*[\"']?[^[:space:];&|]*($locked)"; then
  deny "harness and CI files are the Author's to change (ADR-0017). Describe the change and ask."
fi
# An interpreter can write anywhere: refuse it whenever a locked file is named.
if has "$locked" && has "${s}(python3?|node|ruby|perl|osascript)[[:space:]]"; then
  deny "harness and CI files are the Author's to change (ADR-0017). Describe the change and ask."
fi
writers='^[[:space:]]*(sudo[[:space:]]+)?(mv|cp|rm|ln|chmod|chown|truncate|touch|tee|install|dd|sed[[:space:]]+(.*[[:space:]])?-i|git[[:space:]]+(checkout|restore|rm|mv))([[:space:]]|$)'
while IFS= read -r seg; do
  if grep -Eq -- "$locked" <<<"$seg" && grep -Eq -- "$writers" <<<"$seg"; then
    deny "harness and CI files are the Author's to change (ADR-0017). Describe the change and ask."
  fi
done < <(segments)
exit 0

#!/usr/bin/env bash
# Fail when a tracked file still carries an internal business artifact.
#
# The patterns are base64-encoded so the public repository does not repeat the
# names it is trying to keep out. Decode them at runtime, extend the list when a
# new artifact is found, and keep the script out of history rewrites (a rewrite
# that replaces these strings would also rewrite this file).
set -euo pipefail

cd "$(dirname "$0")/.."

patterns_b64=(
  'Z29nc1wubWFpenVvXC5jb20='
  'bWFpenVv'
  'b3JnLWFyY2gtY2VudGVy'
  'Q01TX01FU1NBR0VfR0FURVdBWQ=='
  '5a6d5rSB'
  'cHJvY3Rlcg=='
  'cCZn'
  'bW9uc3RlclwoI1wpNjY2'
  'ZG9ja2VyLWRldi1qd3Q='
)

decode_pattern() {
  if printf '%s' "$1" | base64 -d >/dev/null 2>&1; then
    printf '%s' "$1" | base64 -d
  else
    printf '%s' "$1" | base64 -D
  fi
}

patterns=()
for encoded in "${patterns_b64[@]}"; do
  patterns+=("$(decode_pattern "$encoded")")
done

# git grep only searches tracked files. The script excludes itself because it
# has to name the patterns it looks for.
match_files() {
  git grep -InE "$1" -- . ':(exclude)scripts/check-sanitization.sh' 2>/dev/null || true
}

status=0
for pattern in "${patterns[@]}"; do
  hits="$(match_files "$pattern")"
  if [ -n "$hits" ]; then
    echo "sanitization: found a forbidden artifact in tracked files:" >&2
    echo "$hits" >&2
    status=1
  fi
done

if [ "$status" -ne 0 ]; then
  echo >&2
  echo "Remove or replace these artifacts before publishing the repository." >&2
fi

exit "$status"

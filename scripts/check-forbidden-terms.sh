#!/usr/bin/env bash
# Fail if any staged file contains a term listed in .git/info/forbidden-terms.
# One extended regular expression per line; blank lines and lines starting
# with # are ignored. The file is local to each clone and never committed.
set -euo pipefail

terms_file="$(git rev-parse --git-path info/forbidden-terms)"
if [ ! -f "$terms_file" ]; then
  echo "forbidden-terms: no $terms_file, skipping" >&2
  exit 0
fi

pattern="$(grep -vE '^\s*(#|$)' "$terms_file" | paste -sd'|' -)"
if [ -z "$pattern" ]; then
  exit 0
fi

status=0
for file in "$@"; do
  if grep -nIiE -- "$pattern" "$file" >/dev/null 2>&1; then
    echo "forbidden-terms: $file matches a listed term:" >&2
    grep -nIiE -- "$pattern" "$file" | cut -d: -f1 | sed 's/^/  line /' >&2
    status=1
  fi
done
exit "$status"

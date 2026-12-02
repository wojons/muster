#!/usr/bin/env bash
# check-env-docs.sh — fail when a shipped MUSTER_* variable is missing from the
# configuration guide.
#
# "Shipped" means the name appears in a non-test .go file tracked by git: that is
# the set a released binary can read. The guide is the single source of truth for
# the meaning of those names (including its "Test-only variables" section, which
# documents names that only _test.go files read).
#
# Usage:
#   scripts/check-env-docs.sh [DOC]
# DOC defaults to docs/guides/configuration.md. Point it at another file only to
# prove the check can fail (see the RED proof in DOC-11-R2's commit message).
set -euo pipefail
export LC_ALL=C   # comm requires both inputs sorted under the same collation

repo_root=$(git -C "$(dirname "$0")/.." rev-parse --show-toplevel)
doc=${1:-$repo_root/docs/guides/configuration.md}
[ -f "$doc" ] || { echo "check-env-docs: doc not found: $doc" >&2; exit 2; }

shipped=$(mktemp)
documented=$(mktemp)
trap 'rm -f "$shipped" "$documented"' EXIT

git -C "$repo_root" ls-files -z '*.go' \
  | grep -zv '_test\.go$' \
  | ( cd "$repo_root" && xargs -0 -r grep -ohE 'MUSTER_[A-Z0-9_]+' -- ) \
  | sort -u > "$shipped"

grep -ohE 'MUSTER_[A-Z0-9_]+' "$doc" | sort -u > "$documented"

missing=$(comm -23 "$shipped" "$documented" || true)
if [ -n "$missing" ]; then
  echo "check-env-docs: FAIL — shipped variable(s) missing from $doc:"
  printf '  %s\n' $missing
  exit 1
fi

echo "check-env-docs: ok — all $(wc -l < "$shipped" | tr -d ' ') shipped MUSTER_* variables are documented in ${doc#"$repo_root"/}"

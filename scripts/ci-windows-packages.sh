#!/usr/bin/env bash
# Partition the complete native go list into disjoint Windows test shards.
set -euo pipefail
case "${1:-}" in
  cli|apply|remaining) shard="$1" ;;
  *) printf 'usage: %s {cli|apply|remaining}\n' "$0" >&2; exit 2 ;;
esac
if [[ "$#" != 1 ]]; then
  printf 'a single shard is required\n' >&2
  exit 2
fi

module="$(go list -m)"
module="${module%$'\r'}"
all="$(go list ./...)"
selected=()
found_cli=false
found_apply=false
while IFS= read -r pkg; do
  pkg="${pkg%$'\r'}"
  case "$pkg" in
    "$module/cmd/polis") owner=cli; found_cli=true ;;
    "$module/internal/packageapply") owner=apply; found_apply=true ;;
    "$module"|"$module/"*) owner=remaining ;;
    *) printf 'unexpected import path in go list: %q\n' "$pkg" >&2; exit 1 ;;
  esac
  if [[ "$owner" == "$shard" ]]; then
    selected+=("$pkg")
  fi
done <<< "$all"

# A renamed or missing heavy package must not silently weaken the matrix.
if [[ "$found_cli" != true || "$found_apply" != true || "${#selected[@]}" == 0 ]]; then
  printf 'windows shard %s: incomplete package discovery\n' "$shard" >&2
  exit 1
fi
printf '%s\n' "${selected[@]}"

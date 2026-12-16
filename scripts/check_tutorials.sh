#!/usr/bin/env bash
# Mirror the multi-file inputs used by examples/complete-tutorial/test_all.sh.
set -euo pipefail
host=${1:-./kylix}
root=$(cd "$(dirname "$0")/.." && pwd)
count=0
for src in "$root"/examples/complete-tutorial/*/example*.klx; do
  inputs=("$src")
  case "${src##*/}" in
    example33_*) inputs=("${src%/*}/math_helper.klx" "$src") ;;
    example59_*|example63_*) inputs=("$root/stdlib/template_engine.klx" "$src") ;;
    example61_*) inputs=("$root/stdlib/regex_engine.klx" "$src") ;;
    example62_*) inputs=("$root/stdlib/stringutil.klx" "$src") ;;
  esac
  "$host" check "${inputs[@]}"
  count=$((count + 1))
done
echo "$count tutorial programs checked"

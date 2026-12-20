#!/usr/bin/env bash
# Linux amd64 CI checks allocation budgets, not noisy elapsed times.
set -euo pipefail
cd "$(dirname "$0")/.."
go test ./lexer ./stdlib -run '^$' -bench 'BootstrapLexer|JsonReadFile|FixedPatterns' -benchmem -benchtime 200ms -count 1 |
awk '
BEGIN {
  alloc["BenchmarkFixedPatterns/Email"]=2
  alloc["BenchmarkFixedPatterns/Validator"]=5
  bytes["BenchmarkJsonReadFile"]=210000
  bytes["BenchmarkBootstrapLexer"]=52000
}
{ print }
/^Benchmark/ {
  name=$1
  sub(/-[0-9]+$/, "", name)
  for (i=3; i<=NF; i++) {
    if ($i=="allocs/op" && name in alloc) {
      if ($(i-1)>alloc[name]) bad=1
      delete alloc[name]
    }
    if ($i=="B/op" && name in bytes) {
      if ($(i-1)>bytes[name]) bad=1
      delete bytes[name]
    }
  }
}
END {
  if (bad || length(alloc) || length(bytes)) {
    print "Missing benchmark or allocation budget exceeded" > "/dev/stderr"
    exit 1
  }
}'

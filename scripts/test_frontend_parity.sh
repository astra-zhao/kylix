#!/usr/bin/env bash
# Run after the self-reproduction check, with the host and gen2 compilers.
set -euo pipefail
host=${1:-./kylix}
self=${2:-./gen2}
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
src="$tmp/input.klx"

cat > "$src" <<'KLX'
program P;
var n: Integer;
begin
  (*one*)(*two*)// line
  if 1.5 > 1.0 then n := 40 else n := 41;
  repeat
    n := n + 1;
  until n = 42;
  WriteLn('→' + IntToStr((*three*)(n)));
end.
KLX
"$host" build -o "$tmp/main.go" "$src"
test "$(go run "$tmp/main.go")" = "→42"
"$host" build --backend=llvm -o "$tmp/native" "$src"
test "$("$tmp/native")" = "→42"
"$self" --emit-llvm "$src" > "$tmp/bootstrap.ll"
clang "$tmp/bootstrap.ll" -o "$tmp/bootstrap" -lm
# A lost repeat body would otherwise hang the job.
test "$(perl -e 'alarm 10; exec @ARGV' "$tmp/bootstrap")" = "→42"

expect_status() {
  local expected=$1 rc=0
  shift
  "$self" "$@" > "$tmp/self.log" 2>&1 || rc=$?
  if [ "$rc" -ne "$expected" ]; then
    echo "bootstrap returned $rc, expected $expected for $*" >&2
    exit 1
  fi
}
expect_status 2 --emit-llvm
expect_status 2 "$src"
expect_status 1 --emit-llvm "$tmp/missing.klx"

reject() {
  printf '%s\n  %s' "$1" "$2" > "$src"
  local expected="$3 (line 2, column 3)"
  if "$host" check "$src" > "$tmp/host.log" 2>&1; then
    echo "host accepted $2" >&2
    exit 1
  fi
  grep -F "$expected" "$tmp/host.log"
  expect_status 1 --emit-llvm "$src"
  grep -F "$expected" "$tmp/self.log"
  if grep -q '^; Kylix LLVM IR' "$tmp/self.log"; then
    echo "bootstrap emitted IR for $2" >&2
    exit 1
  fi
}
reject begin "'abc" 'unterminated string'
reject begin '"abc' 'unterminated string'
reject begin '$"abc' 'unterminated interpolated string'
reject 'begin end.' '(*abc' 'unterminated block comment'
reject 'program P;' 'begin WriteLn(1);' 'expected end for begin'

# Run real binaries: go run would replace the program's exit status.
echo 'program P; begin Halt(7); end.' > "$src"
"$host" build -o "$tmp/main.go" "$src"
go build -o "$tmp/goprog" "$tmp/main.go"
"$host" build --backend=llvm -o "$tmp/native" "$src"
"$self" --emit-llvm "$src" > "$tmp/bootstrap.ll"
clang "$tmp/bootstrap.ll" -o "$tmp/bootstrap" -lm
for program in goprog native bootstrap; do
  rc=0
  "$tmp/$program" || rc=$?
  if [ "$rc" -ne 7 ]; then
    echo "$program: Halt(7) returned $rc" >&2
    exit 1
  fi
done

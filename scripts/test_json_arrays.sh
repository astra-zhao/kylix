#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
cli=${KYLIX:-$PWD/kylix}
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cat > "$tmp/arrays.klx" <<'KLX'
program JsonArrays;
uses jsonutil;
begin
  var obj := JsonDecodeMap('{"items":["Kylix",42,true,2.5,null]}');
  var items := JsonGetArray(obj, 'items');
  WriteLn(JsonArrayLen(items));
  WriteLn(JsonArrayGetString(items, 0));
  WriteLn(JsonArrayGetString(items, 1));
  WriteLn(JsonArrayGetString(items, 2));
  WriteLn(JsonArrayGetString(items, 3));
  WriteLn('[' + JsonArrayGetString(items, 4) + ']');
  WriteLn('[' + JsonArrayGetString(items, -1) + ']');
  WriteLn('[' + JsonArrayGetString(items, 5) + ']');
  WriteLn(JsonArrayLen(JsonGetArray(obj, 'missing')));
  WriteLn(JsonArrayGetString(JsonGetArray(obj, 'items'), 0));
end.
KLX
printf '%s\n' 5 Kylix 42 true 2.5 '[]' '[]' '[]' 0 Kylix > "$tmp/expected"
"$cli" check "$tmp/arrays.klx"
"$cli" build -o "$tmp/arrays.go" "$tmp/arrays.klx"
go run "$tmp/arrays.go" > "$tmp/go.out"
"$cli" build --backend=llvm -o "$tmp/arrays" "$tmp/arrays.klx"
"$tmp/arrays" > "$tmp/llvm.out"
diff -u "$tmp/expected" "$tmp/go.out"
diff -u "$tmp/expected" "$tmp/llvm.out"

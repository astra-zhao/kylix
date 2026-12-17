#!/usr/bin/env bash
# Verify a generated project outside the checkout. The compiler is on PATH
# or given as an absolute path by CI.
set -euo pipefail
kylix=${KYLIX:-kylix}
if [ "${1:-}" = android-run ] && [ -z "${ANDROID_SERIAL:-}" ]; then
  echo "ANDROID_SERIAL: select the Android target" >&2
  exit 2
fi
if [ "${1:-}" = ios-run ] && [ -z "${IOS_UDID:-}" ]; then
  echo "IOS_UDID: select a booted simulator" >&2
  exit 2
fi
tmp=$(mktemp -d)
remote=
cleanup() {
  if [ -n "$remote" ]; then
    adb -s "$ANDROID_SERIAL" shell "rm -rf '$remote'" || true
  fi
  rm -rf "$tmp"
}
trap cleanup EXIT
cd "$tmp"
"$kylix" mobile new Calc
"$kylix" mobile check --project Calc
cd Calc
cat > caller.c <<'C'
#include "core.h"
#include <stdio.h>
int main(void) {
    int64_t sum = core_add(20, 22);
    printf("core_add(20, 22) = %lld\n", (long long)sum);
    return sum == 42 ? 0 : 1;
}
C
case "${1:-host}" in
  host)
    if "$kylix" mobile check --project "" > log 2>&1; then exit 1; fi
    grep -F 'project directory cannot be empty' log
    if "$kylix" mobile check --backend=go > log 2>&1; then exit 1; fi
    grep -F 'vocab flags are not supported' log
    "$kylix" mobile build host
    cc caller.c -Lbuild/host -lCalc "-Wl,-rpath,$PWD/build/host" -o caller
    ./caller
    # A failed export check must preserve the previous library.
    sed 's/core_add/core_missing/' mobile.json > bad.json
    mv bad.json mobile.json
    if "$kylix" mobile build host > log 2>&1; then exit 1; fi
    grep -F 'missing exported function core_missing' log
    ./caller
    ;;
  android|android-run)
    "$kylix" mobile build android amd64
    "$kylix" mobile build android arm64
    # Link by absolute path, as a CMake consumer might. Only the portable
    # library name should appear in the executable's dynamic dependencies.
    ndk=${ANDROID_NDK_HOME:-${ANDROID_NDK_ROOT:-}}
    if [ -z "$ndk" ]; then
      ndk=$("$kylix" mobile doctor | sed -n 's/^.*NDK found: //p')
    fi
    case "$(uname -s)" in
      Darwin) host=darwin-x86_64 ;;
      Linux) host=linux-x86_64 ;;
      *) echo "Unsupported NDK test host" >&2; exit 2 ;;
    esac
    bin="$ndk/toolchains/llvm/prebuilt/$host/bin"
    for abi in x86_64 arm64-v8a; do
      arch=$abi
      if [ "$abi" = arm64-v8a ]; then arch=aarch64; fi
      "$bin/clang" --target="$arch-linux-android30" caller.c \
        "$PWD/build/android/$abi/libCalc.so" -o "caller-$abi"
      "$bin/llvm-readelf" -d "caller-$abi" | grep -F 'Shared library: [libCalc.so]'
    done
    if [ "$1" = android-run ]; then
      abi=$(adb -s "$ANDROID_SERIAL" shell getprop ro.product.cpu.abi | tr -d '\r')
      case "$abi" in
        arm64-v8a|x86_64) ;;
        *) echo "Unsupported Android ABI: $abi" >&2; exit 1 ;;
      esac
      dir=$(adb -s "$ANDROID_SERIAL" shell mktemp -d /data/local/tmp/kylix.XXXXXXXX | tr -d '\r')
      [[ "$dir" =~ ^/data/local/tmp/kylix\.[A-Za-z0-9]{8}$ ]] || exit 1
      remote=$dir
      adb -s "$ANDROID_SERIAL" push "caller-$abi" "build/android/$abi/libCalc.so" "$remote/"
      adb -s "$ANDROID_SERIAL" shell "cd '$remote' && chmod 700 caller-$abi && LD_LIBRARY_PATH=. ./caller-$abi" |
        tr -d '\r' | grep -Fx 'core_add(20, 22) = 42'
    fi
    ;;
  ios|ios-run)
    "$kylix" mobile build ios simulator
    "$kylix" mobile build ios device
    test -s build/ios/simulator/libCalc.a
    test -s build/ios/device/libCalc.a
    if [ "$1" = ios-run ]; then
      for kind in simulator device; do
        sdk=iphoneos
        target=arm64-apple-ios16.0
        if [ "$kind" = simulator ]; then
          sdk=iphonesimulator
          target=$target-simulator
        fi
        xcrun --sdk "$sdk" clang --target="$target" -isysroot "$(xcrun --sdk "$sdk" --show-sdk-path)" \
          caller.c "build/ios/$kind/libCalc.a" -o "caller-$kind"
      done
      xcrun simctl spawn "$IOS_UDID" "$PWD/caller-simulator" | grep -Fx 'core_add(20, 22) = 42'
    fi
    ;;
  *) exit 2 ;;
esac

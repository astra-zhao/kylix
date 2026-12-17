#!/usr/bin/env bash
# Run against the two local demo services on a dedicated emulator.
set -euo pipefail
cd "$(dirname "$0")/.."
export KYLIX=${KYLIX:-"$PWD/kylix"}
case "${ANDROID_SERIAL:-}" in
  emulator-[0-9]*) ;;
  *) echo "Set ANDROID_SERIAL to a dedicated Android emulator (adb devices)" >&2; exit 2 ;;
esac
adb_target() { adb -s "$ANDROID_SERIAL" "$@"; }
test "$(adb_target shell getprop sys.boot_completed | tr -d '\r')" = 1 || {
  echo "Emulator is not ready: $ANDROID_SERIAL" >&2
  exit 1
}
for url in http://127.0.0.1:8090/login http://127.0.0.1:8091/api/words; do
  curl --noproxy '*' -fsS --max-time 5 "$url" >/dev/null || {
    echo "Start both local demo services before testing ($url)" >&2
    exit 1
  }
done

# Both ABIs are packaged by the Gradle projects, even on an arm64 emulator.
for name in admin vocab; do
  dir=apps/android
  if [ "$name" = vocab ]; then dir=apps/vocab/android; fi
  for abi in arm64 amd64; do
    bash "$dir/build_core.sh" "$abi"
  done
  gradle -p "$dir" assembleDebug assembleDebugAndroidTest
  apk="$dir/app/build/outputs/apk"
  adb_target install -r "$apk/debug/app-debug.apk"
  adb_target install -r "$apk/androidTest/debug/app-debug-androidTest.apk"
  # am instrument can exit successfully even when JUnit reports a failure.
  result=$(adb_target shell am instrument -w "dev.kylix.$name.test/androidx.test.runner.AndroidJUnitRunner" | tr -d '\r')
  printf '%s\n' "$result"
  grep -Ex 'OK \([1-9][0-9]* tests?\)' <<<"$result" >/dev/null
done

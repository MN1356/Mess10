#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
NDK_IMAGE="${BBNDK_IMAGE:-docker.io/accupara/bbndk:latest}"

if [ "${1:-}" = "--backend" ] || [ ! -f "$ROOT/build/messenger-daemon-qnx-arm" ]; then
  "$ROOT/scripts/build-backend.sh"
fi
if [ ! -f "$ROOT/build/opus-qnx/lib/libopus.a" ]; then
  "$ROOT/scripts/build-opus.sh"
fi

mkdir -p "$ROOT/build/app-ui"
if [ ! -f "$ROOT/build/app-buildid.txt" ]; then
  echo "1" > "$ROOT/build/app-buildid.txt"
fi

# Static QML pitfall checks (Qt 4.8 rejects readonly property, Component.onCompleted, duplicate functions)
if grep -rn "readonly property" "$ROOT/assets/"*.qml; then
  echo "ERROR: 'readonly property' is not supported on BB10 Qt 4.8" >&2
  exit 1
fi
if grep -rn "Component\.onCompleted\|Component\.onDestruction" "$ROOT/assets/"*.qml; then
  echo "ERROR: 'Component.onCompleted' is not supported in Cascades QML; use onCreationCompleted" >&2
  exit 1
fi
for qml in "$ROOT/assets/"*.qml; do
  dups=$(sed -n 's/^[[:space:]]*function[[:space:]]\+\([A-Za-z0-9_]\+\)[[:space:]]*(.*/\1/p' "$qml" | sort | uniq -d)
  if [ -n "$dups" ]; then
    echo "ERROR: Duplicate function(s) in $qml: $dups" >&2
    exit 1
  fi
done

podman run --rm --userns=keep-id -v "$ROOT:/src" -w /src "$NDK_IMAGE" bash -c '
  set -eu
  lupdate assets/*.qml -ts /tmp/qml-check.ts 2>&1 | tee /tmp/lupdate.log
  if grep -q "error:" /tmp/lupdate.log; then
    echo "ERROR: lupdate QML parse failed" >&2
    exit 1
  fi
  (cd build/app-ui && qmake -spec blackberry-armv7le-qcc CONFIG+=device ../../messenger10.pro && make -j"$(nproc)")
  blackberry-nativepackager -package build/messenger10.bar -buildIdFile build/app-buildid.txt bar-descriptor.xml -configuration Device-Release
  rm -f assets/.assets.index
'

unzip -p "$ROOT/build/messenger10.bar" META-INF/MANIFEST.MF | grep -E '^Package-(Id|Version)'
ls -lh "$ROOT/build/messenger10.bar"

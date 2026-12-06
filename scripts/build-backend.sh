#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
GO_BIN="$ROOT/.tools/go-qnx/go/bin/go"
if [ ! -x "$GO_BIN" ]; then
  echo "Missing go-qnx toolchain at $GO_BIN" >&2
  exit 1
fi

export GOCACHE="$ROOT/.tools/gocache"
export GOPATH="$ROOT/.tools/gopath"
export CGO_ENABLED=0

mkdir -p "$ROOT/build"

(
  cd "$ROOT/backend"
  "$GO_BIN" test -v ./...
  GOOS=qnx GOARCH=arm GOARM=7 "$GO_BIN" build -ldflags="-s -w" -o "$ROOT/build/messenger-daemon-qnx-arm" ./cmd/messenger-daemon
  GOOS=linux GOARCH=amd64 "$GO_BIN" build -ldflags="-s -w" -o "$ROOT/build/messenger-daemon-linux" ./cmd/messenger-daemon
)

ls -lh "$ROOT/build/messenger-daemon-qnx-arm" "$ROOT/build/messenger-daemon-linux"
file "$ROOT/build/messenger-daemon-qnx-arm"

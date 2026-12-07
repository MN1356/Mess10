#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
URL="https://raw.githubusercontent.com/googlefonts/noto-emoji/e20cbc2bbec1926686be9f9bee7d1d2cfa1fea0e/2D/fonts"
SRC="$ROOT/build/emoji"
DIR="$ROOT/assets/fonts"
PNGS="$ROOT/assets/emoji"
mkdir -p "$SRC" "$DIR" "$PNGS"

fetch() {
  local name="$1"
  local expected="$2"
  local base="${3:-$URL}"
  if [ -f "$SRC/$name" ] && [ "$(sha256sum "$SRC/$name" | cut -d' ' -f1)" = "$expected" ]; then
    return 0
  fi
  curl -fsSL -o "$SRC/$name.part" "$base/$name"
  local got
  got="$(sha256sum "$SRC/$name.part" | cut -d' ' -f1)"
  if [ "$got" != "$expected" ]; then
    rm -f "$SRC/$name.part"
    echo "$name: sha256 mismatch (got $got, expected $expected)" >&2
    exit 1
  fi
  mv "$SRC/$name.part" "$SRC/$name"
}

fetch NotoColorEmoji.ttf 15671215ab769fdc7162a045d56fd7d7e477c51b04e6b3c761d914d8fdd6cc44
fetch LICENSE 6a73f9541c2de74158c0e7cf6b0a58ef774f5a780bf191f2d7ec9cc53efe2bf2
cp "$SRC/LICENSE" "$DIR/NotoColorEmoji-LICENSE.txt"

OUT="$DIR/MessengerEmoji.ttf"
if python3 -c "import fontTools, PIL" 2>/dev/null; then
  python3 -I "$ROOT/scripts/build-emoji-assets.py" "$SRC/NotoColorEmoji.ttf" "$OUT" "$PNGS"
  exit 0
fi

VENV="/tmp/emoji-venv"
if python3 -m venv "$VENV" 2>/dev/null && "$VENV/bin/pip" install --quiet fonttools pillow; then
  "$VENV/bin/python" -I "$ROOT/scripts/build-emoji-assets.py" "$SRC/NotoColorEmoji.ttf" "$OUT" "$PNGS"
  exit 0
fi

podman run --rm --userns=keep-id -v "$ROOT:/src" -w /src python:3.12-slim bash -c \
  "pip install --no-cache-dir --quiet --root-user-action=ignore fonttools pillow && python -I /src/scripts/build-emoji-assets.py /src/build/emoji/NotoColorEmoji.ttf /src/assets/fonts/MessengerEmoji.ttf /src/assets/emoji"

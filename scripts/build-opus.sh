#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
NDK_IMAGE="docker.io/accupara/bbndk:latest"
PREFIX="$ROOT/build/opus-qnx"
TARBALL="$ROOT/.tools/opus-1.5.2.tar.gz"
SRC_DIR="$ROOT/build/opus-src"

if [ -f "$PREFIX/lib/libopus.a" ] && [ -f "$PREFIX/include/opus/opus.h" ]; then
  echo "libopus already built at $PREFIX"
  exit 0
fi

mkdir -p "$ROOT/.tools" "$ROOT/build"
if [ ! -f "$TARBALL" ]; then
  if ! curl -fL --retry 2 "https://downloads.xiph.org/releases/opus/opus-1.5.2.tar.gz" -o "$TARBALL"; then
    curl -fL --retry 2 "https://github.com/xiph/opus/releases/download/v1.5.2/opus-1.5.2.tar.gz" -o "$TARBALL"
  fi
fi

rm -rf "$SRC_DIR"
mkdir -p "$SRC_DIR"
tar -xzf "$TARBALL" -C "$SRC_DIR" --strip-components=1

podman run --rm --userns=keep-id -v "$ROOT:/src" -w /src/build/opus-src "$NDK_IMAGE" bash -c '
  set -eu
  CC="qcc -Vgcc_ntoarmv7le" AR=ntoarmv7-ar RANLIB=ntoarmv7-ranlib \
    ./configure \
      --host=arm-unknown-nto-qnx6.6.0eabi \
      --prefix=/src/build/opus-qnx \
      --enable-static --disable-shared \
      --enable-fixed-point --disable-asm --disable-intrinsics \
      --disable-doc --disable-extra-programs --disable-rtcd --disable-hardening
  make -j"$(nproc)"
  make install
'

ls -la "$PREFIX/lib/libopus.a" "$PREFIX/include/opus/opus.h"

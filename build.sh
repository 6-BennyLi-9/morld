#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")"

GO="${GO:-go}"
OUT_DIR="${OUT_DIR:-bin}"
PKG="${PKG:-.}"
BIN_NAME="${BIN_NAME:-morld}"

CGO_ENABLED="${CGO_ENABLED:-0}"

DEFAULT_ARCH="${GOARCH:-}"
WINDOWS_ARCH="${WINDOWS_ARCH:-${DEFAULT_ARCH:-amd64}}"
LINUX_ARCH="${LINUX_ARCH:-${DEFAULT_ARCH:-amd64}}"
DARWIN_ARCH="${DARWIN_ARCH:-${DEFAULT_ARCH:-arm64}}"

if ! command -v "$GO" >/dev/null 2>&1; then
    echo "err: 'go' not found" >&2
    exit 1
fi

build() {
    local goos="$1" arch="$2" dir="$3" name="$4"
    mkdir -p "$dir"
    printf '==> %s/%s -> %s\n' "$goos" "$arch" "$dir/$name"
    CGO_ENABLED="$CGO_ENABLED" GOOS="$goos" GOARCH="$arch" \
        "$GO" build -trimpath -o "$dir/$name" "$PKG"
}

build windows "$WINDOWS_ARCH" "$OUT_DIR/windows" "$BIN_NAME.exe"
build linux   "$LINUX_ARCH"   "$OUT_DIR/linux"   "$BIN_NAME"
build darwin  "$DARWIN_ARCH"  "$OUT_DIR/macos"   "$BIN_NAME"

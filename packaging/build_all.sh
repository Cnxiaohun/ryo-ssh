#!/bin/bash
set -eu

PKG_DIR="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
ROOT_DIR="$(CDPATH= cd -- "$PKG_DIR/.." && pwd)"
DIST_DIR="$ROOT_DIR/dist"
VER="${VERSION:-1.0.19}"

export VERSION="$VER"

echo "==> Building Ryo SSH v${VER} release artifacts..."
mkdir -p "$DIST_DIR"
rm -f "$DIST_DIR"/ryo-ssh-*

bash "$PKG_DIR/fpk/build_fpk.sh"
bash "$PKG_DIR/windows/build_windows.sh"
bash "$PKG_DIR/linux/build_linux.sh"
bash "$PKG_DIR/macos/build_macos.sh"

echo "==> All artifacts in ${DIST_DIR}:"
ls -lh "$DIST_DIR"/ryo-ssh-*

#!/bin/bash
set -eu

ROOT_DIR="$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)"
DIST_DIR="$ROOT_DIR/dist"
GO_BIN="${GO_BIN:-/tmp/go-sdk/go/bin/go}"
VER="${VERSION:-1.0.20}"

mkdir -p "$DIST_DIR"
STAGE_DIR="$(mktemp -d)"
trap 'rm -rf "$STAGE_DIR"' EXIT

build_linux_tar() {
    local GOARCH="$1"
    local GOARM_VAL="$2"
    local OUT_ARCH="$3"
    local PKG_DIR="$STAGE_DIR/ryo-ssh-linux-${OUT_ARCH}-${VER}"
    local TAR_OUT="$DIST_DIR/ryo-ssh-linux-${OUT_ARCH}-${VER}.tar.gz"

    mkdir -p "$PKG_DIR"
    echo "==> Cross-compiling Linux ${OUT_ARCH} binary (CGO_ENABLED=0)..."
    (
        cd "$ROOT_DIR"
        if [ -n "$GOARM_VAL" ]; then
            CGO_ENABLED=0 GOOS=linux GOARCH="$GOARCH" GOARM="$GOARM_VAL" GOPATH="${GOPATH:-/tmp/gopath}" GOCACHE="${GOCACHE:-/tmp/gocache}" \
                "$GO_BIN" build -trimpath -ldflags="-s -w -X main.appVersion=${VER}" -o "$PKG_DIR/ryo-ssh" ./cmd/ryo-ssh
        else
            CGO_ENABLED=0 GOOS=linux GOARCH="$GOARCH" GOPATH="${GOPATH:-/tmp/gopath}" GOCACHE="${GOCACHE:-/tmp/gocache}" \
                "$GO_BIN" build -trimpath -ldflags="-s -w -X main.appVersion=${VER}" -o "$PKG_DIR/ryo-ssh" ./cmd/ryo-ssh
        fi
    )
    chmod +x "$PKG_DIR/ryo-ssh"
    cp "$ROOT_DIR/LICENSE" "$ROOT_DIR/README.md" "$PKG_DIR/"
    tar -czf "$TAR_OUT" -C "$STAGE_DIR" "ryo-ssh-linux-${OUT_ARCH}-${VER}"
    ls -lh "$TAR_OUT"
}

build_linux_tar "amd64" "" "amd64"
build_linux_tar "arm64" "" "arm64"
build_linux_tar "arm" "7" "armv7"
build_linux_tar "loong64" "" "loong64"
build_linux_tar "riscv64" "" "riscv64"

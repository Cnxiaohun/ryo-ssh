#!/bin/bash
set -eu

ROOT_DIR="$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)"
APP_SRC="$ROOT_DIR/packaging/fpk/ryo-ssh"
DIST_DIR="$ROOT_DIR/dist"
GO_BIN="${GO_BIN:-/tmp/go-sdk/go/bin/go}"
SRC_ICON="$ROOT_DIR/packaging/source_icon.png"
VER="${VERSION:-1.0.20}"
FNOS_STORE="${FNOS_STORE:-0}"

mkdir -p "$APP_SRC/app/bin" "$APP_SRC/app/ui/images" "$DIST_DIR"

echo "==> Generating icons..."
if [ -f "$SRC_ICON" ] && command -v ffmpeg >/dev/null 2>&1; then
    ffmpeg -y -loglevel error -i "$SRC_ICON" -vf "scale=64:64:flags=lanczos" -pix_fmt rgba "$APP_SRC/ICON.PNG"
    ffmpeg -y -loglevel error -i "$SRC_ICON" -vf "scale=256:256:flags=lanczos" -pix_fmt rgba "$APP_SRC/ICON_256.PNG"
    cp "$APP_SRC/ICON.PNG" "$APP_SRC/app/ui/images/icon_64.png"
    ffmpeg -y -loglevel error -i "$SRC_ICON" -vf "scale=128:128:flags=lanczos" -pix_fmt rgba "$APP_SRC/app/ui/images/icon_128.png"
    cp "$APP_SRC/ICON_256.PNG" "$APP_SRC/app/ui/images/icon_256.png"
    cp "$APP_SRC/ICON.PNG" "$ROOT_DIR/internal/web/static/logo.png"
else
    python3 "$ROOT_DIR/packaging/fpk/gen_icons.py"
fi

echo "==> Packaging .fpk via fnpack (amd64 & arm64)..."
cd "$DIST_DIR"
rm -f fn-ssh.fpk fn-ssh-*.fpk ryo-ssh.fpk ryo-ssh-*.fpk

STAGE_DIR="$(mktemp -d)"
trap 'rm -rf "$STAGE_DIR"' EXIT

build_fpk_arch() {
    local GOARCH="$1"
    local FNOS_PLATFORM="$2"
    local OUT_ARCH="$3"
    local STAGE_APP="$STAGE_DIR/ryo-ssh-${OUT_ARCH}"

    rm -rf "$STAGE_APP"
    cp -a "$APP_SRC" "$STAGE_APP"
    sed -i "s/^platform[[:space:]]*=.*/platform                   = ${FNOS_PLATFORM}/" "$STAGE_APP/manifest"
    sed -i "s/^version[[:space:]]*=.*/version                    = ${VER}/" "$STAGE_APP/manifest"

    echo "==> Building Go binary (linux/${GOARCH}, CGO_ENABLED=0, fnos_store=${FNOS_STORE})..."
    local BUILD_TAGS=""
    if [ "$FNOS_STORE" = "1" ]; then
        BUILD_TAGS="-tags fnos_store"
    fi
    (cd "$ROOT_DIR" && CGO_ENABLED=0 GOOS=linux GOARCH="$GOARCH" GOPATH="${GOPATH:-/tmp/gopath}" GOCACHE="${GOCACHE:-/tmp/gocache}" \
        "$GO_BIN" build $BUILD_TAGS -trimpath -ldflags="-s -w -X main.appVersion=${VER}" -o "$STAGE_APP/app/bin/ryo-ssh" ./cmd/ryo-ssh)
    chmod +x "$STAGE_APP/app/bin/ryo-ssh"
    chmod +x "$STAGE_APP/cmd/"*

    # Keep amd64 binary in source tree for local checks
    if [ "$GOARCH" = "amd64" ]; then
        cp "$STAGE_APP/app/bin/ryo-ssh" "$APP_SRC/app/bin/ryo-ssh"
    fi

    rm -f "$DIST_DIR/ryo-ssh.fpk"
    if [ -n "${FNOS_KEY:-}" ] && [ -n "${FNOS_CERT:-}" ]; then
        fnpack build -d "$STAGE_APP" --key "$FNOS_KEY" --cert "$FNOS_CERT"
    elif ! fnpack cert status 2>&1 | grep -Eq "not configured|missing"; then
        fnpack build -d "$STAGE_APP"
    else
        echo "WARNING: fnpack developer cert not configured; building unsigned local debug .fpk"
        fnpack build --nosign -d "$STAGE_APP"
    fi
    if [ -f "$DIST_DIR/ryo-ssh.fpk" ]; then
        mv "$DIST_DIR/ryo-ssh.fpk" "$DIST_DIR/ryo-ssh-fnos-${OUT_ARCH}-${VER}.fpk"
    fi
}

build_fpk_arch "amd64" "x86" "amd64"
build_fpk_arch "arm64" "arm" "arm64"
ls -lh "$DIST_DIR"/ryo-ssh-fnos-*.fpk

#!/bin/bash
set -eu

ROOT_DIR="$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)"
APP_SRC="$ROOT_DIR/fpk/ryo-ssh"
DIST_DIR="$ROOT_DIR/dist"
GO_BIN="${GO_BIN:-/tmp/go-sdk/go/bin/go}"
SRC_ICON="$ROOT_DIR/fpk/source_icon.png"
VER="${VERSION:-1.0.17}"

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
    python3 "$ROOT_DIR/fpk/gen_icons.py"
fi

echo "==> Building Go binary (linux/amd64, CGO_ENABLED=0)..."
cd "$ROOT_DIR"
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOPATH="${GOPATH:-/tmp/gopath}" GOCACHE="${GOCACHE:-/tmp/gocache}" \
    "$GO_BIN" build -trimpath -ldflags="-s -w -X main.appVersion=${VER}" -o "$APP_SRC/app/bin/ryo-ssh" ./cmd/ryo-ssh

chmod +x "$APP_SRC/app/bin/ryo-ssh"
chmod +x "$APP_SRC/cmd/"*

echo "==> Packaging .fpk via fnpack..."
cd "$DIST_DIR"
rm -f fn-ssh.fpk fn-ssh-*.fpk ryo-ssh.fpk ryo-ssh-*.fpk
fnpack build -d "$APP_SRC"
if [ -f "$DIST_DIR/ryo-ssh.fpk" ]; then
    mv "$DIST_DIR/ryo-ssh.fpk" "$DIST_DIR/ryo-ssh-fnos-amd64-${VER}.fpk"
fi
ls -lh "$DIST_DIR"

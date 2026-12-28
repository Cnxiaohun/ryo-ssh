#!/bin/bash
set -eu

ROOT_DIR="$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)"
DIST_DIR="$ROOT_DIR/dist"
GO_BIN="${GO_BIN:-/tmp/go-sdk/go/bin/go}"
VER="${VERSION:-1.0.16}"

mkdir -p "$DIST_DIR"

echo "==> Generating Windows .ico & appicon.png..."
python3 "$ROOT_DIR/desktop/gen_win_ico.py"

if [ -x /tmp/go-winres ]; then
    echo "==> Embedding Windows icon & manifest resource..."
    cp "$ROOT_DIR/desktop/winres.json" "$ROOT_DIR/cmd/ryo-ssh-desktop/winres.json"
    (cd "$ROOT_DIR/cmd/ryo-ssh-desktop" && /tmp/go-winres make --arch amd64 --in winres.json --out rsrc)
    rm -f "$ROOT_DIR/cmd/ryo-ssh-desktop/winres.json"
fi

echo "==> Cross-compiling Windows amd64 desktop binary (Wails v2, CGO_ENABLED=0)..."
cd "$ROOT_DIR"
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 GOPATH="${GOPATH:-/tmp/gopath}" GOCACHE="${GOCACHE:-/tmp/gocache}" \
    "$GO_BIN" build -tags desktop,production -trimpath -ldflags="-H windowsgui -s -w -X main.appVersion=${VER}" -o "$DIST_DIR/ryo-ssh-windows-amd64-${VER}.exe" ./cmd/ryo-ssh-desktop

ls -lh "$DIST_DIR/ryo-ssh-windows-amd64-${VER}.exe"

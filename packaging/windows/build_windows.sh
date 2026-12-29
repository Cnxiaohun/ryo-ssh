#!/bin/bash
set -eu

ROOT_DIR="$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)"
DIST_DIR="$ROOT_DIR/dist"
GO_BIN="${GO_BIN:-/tmp/go-sdk/go/bin/go}"
VER="${VERSION:-1.0.19}"

mkdir -p "$DIST_DIR"

echo "==> Generating Windows .ico & appicon.png..."
python3 "$ROOT_DIR/packaging/windows/gen_win_ico.py"

if [ -x /tmp/go-winres ]; then
    echo "==> Embedding Windows icon & manifest resources (amd64, arm64)..."
    cp "$ROOT_DIR/packaging/windows/winres.json" "$ROOT_DIR/cmd/ryo-ssh-desktop/winres.json"
    (cd "$ROOT_DIR/cmd/ryo-ssh-desktop" && /tmp/go-winres make --arch amd64,arm64 --in winres.json --out rsrc)
    rm -f "$ROOT_DIR/cmd/ryo-ssh-desktop/winres.json"
fi

cd "$ROOT_DIR"
for ARCH in amd64 arm64; do
    OUT="$DIST_DIR/ryo-ssh-windows-${ARCH}-${VER}.exe"
    echo "==> Cross-compiling Windows ${ARCH} desktop binary (Wails v2, CGO_ENABLED=0)..."
    CGO_ENABLED=0 GOOS=windows GOARCH="$ARCH" GOPATH="${GOPATH:-/tmp/gopath}" GOCACHE="${GOCACHE:-/tmp/gocache}" \
        "$GO_BIN" build -tags desktop,production -trimpath -ldflags="-H windowsgui -s -w -X main.appVersion=${VER}" -o "$OUT" ./cmd/ryo-ssh-desktop
    ls -lh "$OUT"
done

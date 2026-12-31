#!/bin/bash
set -eu

ROOT_DIR="$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)"
DIST_DIR="$ROOT_DIR/dist"
GO_BIN="${GO_BIN:-/tmp/go-sdk/go/bin/go}"
VER="${VERSION:-1.0.20}"

mkdir -p "$DIST_DIR"
STAGE_DIR="$(mktemp -d)"
trap 'rm -rf "$STAGE_DIR"' EXIT

build_macos_tar() {
    local GOARCH="$1"
    local OUT_ARCH="$2"
    local PKG_DIR="$STAGE_DIR/ryo-ssh-darwin-${OUT_ARCH}-${VER}"
    local TAR_OUT="$DIST_DIR/ryo-ssh-darwin-${OUT_ARCH}-${VER}.tar.gz"

    mkdir -p "$PKG_DIR"
    echo "==> Cross-compiling macOS ${OUT_ARCH} binary (CGO_ENABLED=0)..."
    (
        cd "$ROOT_DIR"
        CGO_ENABLED=0 GOOS=darwin GOARCH="$GOARCH" GOPATH="${GOPATH:-/tmp/gopath}" GOCACHE="${GOCACHE:-/tmp/gocache}" \
            "$GO_BIN" build -trimpath -ldflags="-s -w -X main.appVersion=${VER}" -o "$PKG_DIR/ryo-ssh" ./cmd/ryo-ssh
    )
    chmod +x "$PKG_DIR/ryo-ssh"
    cat > "$PKG_DIR/Ryo SSH.command" <<'EOF'
#!/bin/bash
cd "$(dirname "$0")"
exec ./ryo-ssh --open
EOF
    chmod +x "$PKG_DIR/Ryo SSH.command"
    cp "$ROOT_DIR/LICENSE" "$ROOT_DIR/README.md" "$PKG_DIR/"
    tar -czf "$TAR_OUT" -C "$STAGE_DIR" "ryo-ssh-darwin-${OUT_ARCH}-${VER}"
    ls -lh "$TAR_OUT"
}

build_macos_tar "amd64" "amd64"
build_macos_tar "arm64" "arm64"

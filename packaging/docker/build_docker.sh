#!/bin/bash
set -eu

ROOT_DIR="$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)"
DIST_DIR="$ROOT_DIR/dist"
VER="${VERSION:-1.0.18}"
IMAGE="${IMAGE:-ryo-ssh}"
PLATFORMS="${PLATFORMS:-linux/amd64,linux/arm64,linux/arm/v7}"

mkdir -p "$DIST_DIR"
cd "$ROOT_DIR"

if [ "${MULTIARCH:-0}" = "1" ]; then
    echo "==> Building multi-arch Docker image (${IMAGE}:${VER}) for ${PLATFORMS}..."
    docker buildx build \
        --platform "$PLATFORMS" \
        --build-arg "VERSION=${VER}" \
        -t "${IMAGE}:${VER}" \
        -t "${IMAGE}:latest" \
        ${PUSH:+--push} \
        .
else
    ARCH="$(uname -m)"
    case "$ARCH" in
        x86_64) OUT_ARCH="amd64" ;;
        aarch64|arm64) OUT_ARCH="arm64" ;;
        armv7l) OUT_ARCH="armv7" ;;
        *) OUT_ARCH="$ARCH" ;;
    esac
    echo "==> Building Docker image (${IMAGE}:${VER})..."
    docker build --build-arg "VERSION=${VER}" -t "${IMAGE}:${VER}" -t "${IMAGE}:latest" .
    OUT_TAR="$DIST_DIR/ryo-ssh-docker-${OUT_ARCH}-${VER}.tar.gz"
    echo "==> Exporting image archive to ${OUT_TAR}..."
    docker save "${IMAGE}:${VER}" "${IMAGE}:latest" | gzip > "$OUT_TAR"
    ls -lh "$OUT_TAR"
fi

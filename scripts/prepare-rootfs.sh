#!/usr/bin/env bash
set -euo pipefail

ROOTFS_DIR="${1:-rootfs}"

rm -rf "$ROOTFS_DIR"
mkdir -p "$ROOTFS_DIR"

cid="$(docker create alpine:latest)"
trap 'docker rm -f "$cid" >/dev/null 2>&1 || true' EXIT

docker export "$cid" | tar -C "$ROOTFS_DIR" -xf -

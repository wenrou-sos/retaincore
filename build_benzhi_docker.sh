#!/usr/bin/env bash
set -euo pipefail
IMAGE_NAME="${1:-retaincore-benzhi}"
PLATFORM="${2:-linux/amd64}"
docker build --platform "$PLATFORM" -t "$IMAGE_NAME" -f benzhi.Dockerfile .

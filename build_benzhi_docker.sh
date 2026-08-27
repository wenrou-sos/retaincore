#!/usr/bin/env bash
set -e

IMAGE_NAME="${1:-retaincore-benzhi}"
PLATFORM="${2:-linux/amd64}"
docker build --platform "$PLATFORM" -f benzhi.Dockerfile -t "$IMAGE_NAME" .

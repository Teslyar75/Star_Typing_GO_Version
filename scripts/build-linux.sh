#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export CGO_ENABLED=0
mkdir -p dist
go build -trimpath -ldflags "-s -w" -o dist/startyping-desktop ./cmd/startyping-desktop
echo "Собрано: dist/startyping-desktop"

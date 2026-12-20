#!/usr/bin/env bash
set -euo pipefail

# Build, test, vet, and package Desktop-Flightboard.

OS="${1:-linux}"
ARCH="${2:-amd64}"

echo "==> go vet"
go vet ./...

echo "==> go test"
go test ./...

echo "==> go build"
CGO_ENABLED=0 GOOS="${OS}" GOARCH="${ARCH}" go build -o "desktop-flightboard-${OS}-${ARCH}" ./cmd/desktop-flightboard

echo "Done."
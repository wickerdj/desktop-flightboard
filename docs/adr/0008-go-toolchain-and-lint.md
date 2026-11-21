# ADR 0008 — Go 1.27, go vet only

## Status
Accepted

## Context
Need a baseline toolchain and lint policy.

## Decision
- Minimum Go version: 1.27.
- Linting: `go vet` only (no golangci-lint for v1).

## Consequences
- `go.mod` declares `go 1.27`.
- CI gate: `go vet ./...` + `go test ./...`.
# Learning Guide — Desktop-Flightboard (Go)

> This document will be completed as the implementation lands. It explains the Go patterns used, why, and how to build/deploy.

## 1. Design patterns used
- (TBD) e.g., interface-based providers (`FlightProvider`), dependency injection, context propagation, worker/poller, cache with TTL, functional options, graceful shutdown.

## 2. Why these patterns
- (TBD) rationale per pattern, trade-offs considered.

## 3. Build process
- Prerequisites: Go 1.27, Fyne tooling (`go install fyne.io/fyne/v2/cmd/fyne@latest`).
- Commands: `go build ./...`, `go test ./...`, `go vet ./...`, `gofmt -w .`.
- Fyne packaging: `fyne package -os <os>`; cross-build via `fyne-cross`.
- (TBD) CI steps, asset bundling, version embedding.

## 4. Deployment
- (TBD) per-OS installers, code signing, auto-update, distribution channels.

## 5. Glossary of Go idioms encountered
- (TBD) goroutines, channels, context, interfaces, error wrapping, etc.
```
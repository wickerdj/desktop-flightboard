# Learning Guide — Desktop-Flightboard (Go)

## 1. Design patterns used

- **Interface-based provider** (`providers.FlightProvider`): abstracts flight data sources so OpenSky and future providers are interchangeable. Enables mocking in tests.
- **Dependency injection via constructors**: `NewClient`, `NewTokenManager`, `NewBoard` receive dependencies explicitly; no globals.
- **Repository/cache pattern** (`cache.Store`): in-memory TTL store keyed by ICAO24; decouples fetch from UI.
- **Poller (scheduler)**: runs a function on a fixed interval with context cancellation and graceful shutdown.
- **Token manager**: caches OAuth2 tokens, refreshes 30s before expiry; single shared instance.
- **Functional options not used; simple constructors** with sensible defaults.
- **Concurrency discipline**: network I/O in goroutines, UI updates on main thread, mutex-protected shared state.

## 2. Why these patterns
- Testability: mock providers and httptest servers keep tests fast and deterministic.
- Extensibility: adding a provider means implementing one interface.
- Resource safety: context timeouts and graceful shutdown avoid leaks.

## 3. Build process
- Prerequisites: Go 1.27, Fyne system deps (see docs/FYNE-SETUP.md), Fyne CLI.
- Commands: `go build ./...`, `go test ./...`, `go vet ./...`, `gofmt -w .`.
- Fyne packaging: `fyne package -os <os>`; cross-build via `fyne-cross`.
- TDD: failing test first, then code, then refactor; run `go test ./...` after each change.

## 4. Deployment
- Build per-OS binaries with `fyne package`.
- Distribute installers; code signing per platform (TBD).
- Config/secrets via env vars; settings via JSON + UI.

## 5. Glossary of Go idioms encountered
- Goroutines, channels, `context.Context`, interfaces, error wrapping, `sync.Mutex`, `httptest`, table-driven tests.
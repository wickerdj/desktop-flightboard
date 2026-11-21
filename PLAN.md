# Plan — Desktop-Flightboard

## Guiding principle
Strict TDD: every change starts with a failing test, then minimal code to pass, then refactor. Unit tests run after each change (`go test ./...`).

## Phases

### Phase 0 — Scaffolding
- [ ] `go mod init` with module path and Go 1.27
- [ ] Create directory layout per architecture.md
- [ ] Add `.gitignore`, basic README
- [ ] Verify `go build ./...` and `go vet ./...` pass on empty scaffold

### Phase 1 — Domain & providers
- [ ] Define `domain.Flight` and related types
- [ ] Define `providers.FlightProvider` interface
- [ ] Unit tests for domain mapping (failing first)

### Phase 2 — OpenSky client
- [ ] OAuth2 token manager (anonymous + auth modes)
- [ ] HTTP client with context + timeout
- [ ] State vector DTO + mapper to domain
- [ ] Unit tests with mock HTTP (failing first)

### Phase 3 — Cache & poller
- [ ] In-memory TTL cache
- [ ] Poller with configurable interval, graceful shutdown, backoff on 429
- [ ] Unit tests (failing first)

### Phase 4 — Config & settings
- [ ] JSON config load/save + env secrets
- [ ] Validation
- [ ] Unit tests (failing first)

### Phase 5 — UI (Fyne)
- [ ] App bootstrap, window, table view with columns
- [ ] Row click → detail view (resolve ADR 0009)
- [ ] Settings UI
- [ ] Status bar + cached-data-on-error indicator
- [ ] Manual refresh button (configurable visibility)

### Phase 6 — Integration & packaging
- [ ] End-to-end manual smoke test
- [ ] `fyne package` builds per OS
- [ ] Update LEARNING.md (design patterns, build, deploy)
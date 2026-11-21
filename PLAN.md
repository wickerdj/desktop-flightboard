# Plan — Desktop-Flightboard

## Guiding principle
Strict TDD: every change starts with a failing test, then minimal code to pass, then refactor. Unit tests run after each change (`go test ./...`).

## Phases

### Phase 0 — Scaffolding
- [x] `go mod init` with module path and Go 1.27
- [x] Create directory layout per architecture.md
- [x] Add `.gitignore`, basic README
- [ ] Verify `go build ./...` and `go vet ./...` pass on empty scaffold (blocked: missing Fyne system deps in this env)

### Phase 1 — Domain & providers
- [x] Define `domain.Flight` and related types
- [x] Define `providers.FlightProvider` interface
- [x] Unit tests for domain mapping (failing first)

### Phase 2 — OpenSky client
- [x] OAuth2 token manager (anonymous + auth modes)
- [x] HTTP client with context + timeout
- [x] State vector DTO + mapper to domain
- [x] Unit tests with mock HTTP (failing first)

### Phase 3 — Cache & poller
- [x] In-memory TTL cache
- [x] Poller with configurable interval, graceful shutdown, backoff on 429
- [x] Unit tests (failing first)

### Phase 4 — Config & settings
- [x] JSON config load/save + env secrets
- [x] Validation
- [x] Unit tests (failing first)

### Phase 5 — UI (Fyne)
- [x] App bootstrap, window, table view with columns (partial)
- [x] Row click → detail view (dialog)
- [x] Settings UI (dialog)
- [x] Status bar
- [x] Manual refresh button (configurable visibility)

### Phase 6 — Integration & packaging
- [x] Wire main.go (config, provider, cache, poller, UI)
- [ ] End-to-end manual smoke test
- [ ] `fyne package` builds per OS
- [x] Update LEARNING.md (design patterns, build, deploy)

### Phase 7 — Logging
- [ ] Create log file (rotating, user-configurable path)
- [ ] Standard log levels (debug, info, warn, error)
- [ ] Configurable log level (UI + JSON settings)
- [ ] Wire logger into app, providers, poller

### Phase 8 — Fyne threading model
- [ ] Wrap all UI mutations in fyne.Do/fyne.DoAndWait
- [ ] Migrate poller/UI updates to fyne.Do
- [ ] Verify no threading warnings at runtime
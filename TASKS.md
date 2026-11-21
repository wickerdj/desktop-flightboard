# Tasks — Desktop-Flightboard

Checklist style. Each task: write failing test → implement → refactor → run `go test ./...`.

## Phase 0 — Scaffolding
- [x] Initialize `go.mod` (Go 1.27, module path chosen)
- [x] Create `cmd/desktop-flightboard/main.go`
- [x] Create `internal/{app,ui,domain,providers,opensky,cache,poller,config}` packages
- [x] Add `.gitignore`
- [ ] Confirm `go build ./...` and `go vet ./...` pass (blocked: missing Fyne system deps in this env)

## Phase 1 — Domain & providers
- [x] Test: `domain.Flight` zero-value safety
- [x] Implement `domain.Flight`, `Position`, `AircraftCategory`
- [x] Test: `providers.FlightProvider` interface compile check
- [x] Implement interface + registry

## Phase 2 — OpenSky client
- [x] Test: token manager refreshes 30s before expiry
- [x] Implement token manager (anon + auth)
- [x] Test: state vector mapping (nullable fields)
- [x] Implement DTO + mapper
- [x] Test: bounding box from center+radius
- [x] Implement region conversion
- [x] Test: HTTP client context timeout
- [x] Implement client with retry/backoff
- [x] Test: short state vector (no extended fields) does not panic
- [x] Fix: guard mapState against out-of-range indices

## Phase 3 — Cache & poller
- [x] Test: cache put/get/list with TTL
- [x] Implement cache
- [x] Test: poller ticks and cancels on shutdown
- [x] Implement poller
- [ ] Test: 429 backoff uses retry-after header
- [ ] Implement backoff

## Phase 4 — Config & settings
- [x] Test: JSON config load/save round-trip
- [x] Implement config store
- [x] Test: env secret detection (auth vs anon)
- [x] Implement config resolution
- [x] Test: validation (radius > 0, interval ≥ 10s)
- [x] Implement validation

## Phase 5 — UI (Fyne)
- [x] Test: board creation
- [x] Implement table view (callsign, altitude, speed, heading, category)
- [x] Implement detail view (dialog)
- [x] Implement settings UI (dialog)
- [x] Implement status bar
- [x] Implement refresh button with config visibility

## Phase 6 — Integration & packaging
- [x] Wire main.go (config, provider, cache, poller, UI)
- [ ] Manual smoke test (anonymous mode)
- [x] `fyne package` for linux (desktop-flightboard.tar.xz)
- [x] Complete LEARNING.md

## Phase 7 — Logging
- [ ] Test: logger writes to file at configured level
- [ ] Implement log file creation (path from config)
- [ ] Implement standard levels (debug/info/warn/error)
- [ ] Config: log level + log file path fields
- [ ] Validation for log level
- [ ] UI: log level selector in settings
- [ ] Wire logger into app, providers, poller

## Phase 8 — Fyne threading model
- [ ] Audit UI mutation call sites
- [ ] Wrap poller-driven UI updates in fyne.Do
- [ ] Wrap status/board updates in fyne.DoAndWait where needed
- [ ] Verify no threading warnings at runtime
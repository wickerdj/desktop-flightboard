# Tasks — Desktop-Flightboard

Checklist style. Each task: write failing test → implement → refactor → run `go test ./...`.

## Phase 0 — Scaffolding
- [ ] Initialize `go.mod` (Go 1.27, module path chosen)
- [ ] Create `cmd/desktop-flightboard/main.go`
- [ ] Create `internal/{app,ui,domain,providers,opensky,cache,poller,config}` packages
- [ ] Add `.gitignore`
- [ ] Confirm `go build ./...` and `go vet ./...` pass

## Phase 1 — Domain & providers
- [ ] Test: `domain.Flight` zero-value safety
- [ ] Implement `domain.Flight`, `Position`, `AircraftCategory`
- [ ] Test: `providers.FlightProvider` interface compile check
- [ ] Implement interface + registry

## Phase 2 — OpenSky client
- [ ] Test: token manager refreshes 30s before expiry
- [ ] Implement token manager (anon + auth)
- [ ] Test: state vector mapping (nullable fields)
- [ ] Implement DTO + mapper
- [ ] Test: bounding box from center+radius
- [ ] Implement region conversion
- [ ] Test: HTTP client context timeout
- [ ] Implement client with retry/backoff

## Phase 3 — Cache & poller
- [ ] Test: cache put/get/list with TTL
- [ ] Implement cache
- [ ] Test: poller ticks and cancels on shutdown
- [ ] Implement poller
- [ ] Test: 429 backoff uses retry-after header
- [ ] Implement backoff

## Phase 4 — Config & settings
- [ ] Test: JSON config load/save round-trip
- [ ] Implement config store
- [ ] Test: env secret detection (auth vs anon)
- [ ] Implement config resolution
- [ ] Test: validation (radius > 0, interval ≥ 10s)
- [ ] Implement validation

## Phase 5 — UI (Fyne)
- [ ] Test: board row mapping from Flight
- [ ] Implement table view (callsign, altitude, speed, heading, category)
- [ ] Implement detail view (resolve ADR 0009)
- [ ] Implement settings UI
- [ ] Implement status bar + cached-data indicator
- [ ] Implement refresh button with config visibility

## Phase 6 — Integration & packaging
- [ ] Manual smoke test (anonymous mode)
- [ ] `fyne package` for linux/windows/darwin
- [ ] Complete LEARNING.md
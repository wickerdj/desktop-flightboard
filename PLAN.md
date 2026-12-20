# Plan — Desktop-Flightboard

## Guiding principle
Strict TDD: every change starts with a failing test, then minimal code to pass, then refactor. Unit tests run after each change (`go test ./...`).

## Phases

### Phase 0 — Scaffolding
- [x] `go mod init` with module path and Go 1.27
- [x] Create directory layout per architecture.md
- [x] Add `.gitignore`, basic README
- [x] Verify `go build ./...` and `go vet ./...` pass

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
- [x] `fyne package` builds for Linux
- [x] Update LEARNING.md (design patterns, build, deploy)

### Phase 7 — Logging
- [x] Create log file (user-configurable path)
- [x] Standard log levels (debug, info, warn, error)
- [x] Configurable log level (UI + JSON settings)
- [x] Wire logger into main.go

### Phase 8 — Fyne threading model
- [x] Wrap all UI mutations in fyne.Do/fyne.DoAndWait
- [x] Migrate poller/UI updates to fyne.Do
- [ ] Verify no threading warnings at runtime (requires run)

### Phase 9 — UI sizing, Fyne docs, remote dev
- [x] Fix table row height and column widths
- [x] Add column headers to table
- [x] Update board columns (Callsign, Altitude (m), Speed, Heading (deg), Vertical Rate arrow)
- [x] Remove OnGround column; color rows (white on ground, light blue airborne)
- [x] Set header row height 30, data rows 24
- [x] Extract verticalRateArrow helper with unit test
- [x] Speed header "(m/s)"; widen Speed and Heading columns
- [x] Footer layout: left status/count, center countdown, right buttons
- [x] Extract Footer component with unit tests
- [x] Flight details popup labels and category names
- [x] Add docs/FYNE.md (Fyne reference)
- [x] Add docs/UI-SPEC.md (UI specification)
- [x] Add docs/REMOTE-DEV.md (VS Code remote setup)
- [x] Generalize machine-specific paths/user/IP/host alias in docs/REMOTE-DEV.md for publication
- [x] Add docs/FIELDS.md (field explanations)

### Phase 10 — Platform options research
- [x] Research cross-platform UI options
- [x] Create docs/PLATFORM-OPTIONS.md

### Phase 11 — Replace Fyne with mygo (v1.1, native UI path)
Goal: swap the UI layer from Fyne to mygo's pure-Go native UI (`github.com/egoist/mygo` + `ui` package), keeping all domain/providers/cache/poller/config/logging logic. Remove Fyne and cgo. Cross-compile to macOS/Linux/Windows from Linux.

- [x] 11.1 Spike: add mygo v0.10.0 dependency; verified native-UI builds and cross-compiles to darwin/arm64 + windows/amd64 (CGO_ENABLED=0).
- [x] 11.2 ADR: document UI framework switch (mygo native UI) and testing approach (docs/adr/0010).
- [x] 11.3 Refactor `internal/ui` into view-models/presenters (pure Go, Fyne-free) + unit tests; keep rendering thin.
- [x] 11.4 Implement mygo views: board table + status + refresh (basic; detail/settings dialogs pending).
- [x] 11.5 Wire `cmd/desktop-flightboard/main.go` to mygo lifecycle (`App.WhenReady`, `NewWindow`, `App.Run`); preserve config/poller/cache/logging wiring.
- [x] 11.6 Update build scripts/docs for mygo (no cgo, no fyne CLI); remove Fyne from go.mod.
- [x] 11.7 Migrate/remove Fyne-specific tests; add presenter tests; settings + detail dialogs in mygo; footer layout + row colors (full row); window invalidation for live updates; footer margins; refresh status helpers tested; vertical rate arrow bold/centered (helper tested); `go test ./...` green. (tests strengthened)
- [ ] 11.8 Manual smoke test on Linux; cross-compile verification for darwin/windows.

### Phase 12 — Publication
- [x] Add README.md (overview, features, build/run, OpenSky credentials, configuration, project layout)
- [x] Use correct GitHub clone URL (wickerdj) in README quick start

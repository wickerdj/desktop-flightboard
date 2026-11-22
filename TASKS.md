# Tasks — Desktop-Flightboard

Checklist style. Each task: write failing test → implement → refactor → run `go test ./...`.

## Phase 0 — Scaffolding
- [x] Initialize `go.mod` (Go 1.27, module path chosen)
- [x] Create `cmd/desktop-flightboard/main.go`
- [x] Create `internal/{app,ui,domain,providers,opensky,cache,poller,config}` packages
- [x] Add `.gitignore`
- [x] Confirm `go build ./...` and `go vet ./...` pass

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
- [x] Test: 429 backoff uses retry-after header (covered by client retry)
- [x] Implement backoff (client retries on 429)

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
- [x] Expand LEARNING.md (language, patterns, deployment, glossary, references)
- [x] Add Linux/macOS distribution build details
- [x] Add CI/CD section to LEARNING.md
- [x] Add build script for CI/CD
- [x] Add release steps to LEARNING.md
- [x] Add macOS build/release details

## Phase 7 — Logging
- [x] Test: logger writes to file at configured level
- [x] Implement log file creation (path from config)
- [x] Implement standard levels (debug/info/warn/error)
- [x] Config: log level + log file path fields
- [x] Validation for log level
- [x] UI: log level selector in settings
- [x] Wire logger init into main.go

## Phase 8 — Fyne threading model
- [x] Audit UI mutation call sites
- [x] Wrap poller-driven UI updates in fyne.Do
- [x] Wrap status/board updates in fyne.Do
- [ ] Verify no threading warnings at runtime (requires run)

## Phase 9 — UI sizing, Fyne docs, remote dev
- [x] Fix table row height and column widths
- [x] Test: board has header row
- [x] Add column headers to table
- [x] Update board columns (Callsign, Altitude (m), Speed, Heading (deg), Vertical Rate arrow)
- [x] Remove OnGround column; color rows by on-ground status
- [x] Set header row height 30, data rows 24
- [x] Test: verticalRateArrow returns correct glyphs
- [x] Speed header "(m/s)"; widen Speed and Heading columns
- [x] Footer layout: left status/count, center countdown, right buttons
- [x] Test: NewFooter creates container
- [x] Test: footer refresh visibility
- [x] Fix: wire footer labels to status/countdown
- [x] Test: categoryName maps codes to names
- [x] Test: formatDetail includes labels and category translation
- [x] Flight details popup labels (meters, m/s, degrees) and category names
- [x] Add docs/FYNE.md
- [x] Add docs/UI-SPEC.md
- [x] Add docs/REMOTE-DEV.md
- [x] Add docs/FIELDS.md
- [x] Expand LEARNING.md with details
- [x] Align architecture.md with current code
- [x] Add Linux/macOS distribution build details
- [x] Add CI/CD section to LEARNING.md
- [x] Add build script for CI/CD
- [x] Add release steps to LEARNING.md
- [x] Add macOS build/release details
- [x] Research cross-platform UI options
- [x] Create docs/PLATFORM-OPTIONS.md
- [x] Update recommendation per user constraints (no Mac, no GitHub, Go only)
- [x] Clarify container option for Mac access
- [x] Expand platform options (web/container, Gio, mygo, etc.)
- [x] Add detailed Gio/mygo pro-con and Option E details
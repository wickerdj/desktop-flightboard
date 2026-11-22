# Learning Guide — Desktop-Flightboard (Go)

## 1. Go language basics used in this project

- **Packages**: each directory is a package; `package main` is the entrypoint.
- **Modules**: `go.mod` declares module path and Go version; dependencies managed via `go get`/`go mod tidy`.
- **Structs & methods**: `type Flight struct {...}` with methods `(f Flight) ...` or pointer receivers.
- **Interfaces**: `FlightProvider` defines behavior; any type implementing methods satisfies it (duck typing).
- **Pointers**: `*float64` for nullable numeric fields; `&v` to take address.
- **Error handling**: functions return `(value, error)`; callers check `if err != nil`.
- **Context**: `context.Context` carries cancellation/deadlines across layers.
- **Goroutines**: `go func() {...}()` for concurrent work (poller, countdown).
- **Channels**: used for signaling; `select` for multiplexing.
- **sync.Mutex**: protects shared state (token cache, nextRefresh).
- **defer**: schedules cleanup (file close, mutex unlock).
- **Struct tags**: `json:"center_lat"` for serialization.
- **Closures**: functions capturing variables (refreshFn).
- **Zero values**: structs have safe zero values; tests check this.

## 2. Design patterns used

### Interface-based provider
`providers.FlightProvider` abstracts data sources. OpenSky implements it; future providers can too. Enables mocking in tests.

### Dependency injection
Constructors (`NewClient`, `NewTokenManager`, `NewBoard`) receive dependencies explicitly. No globals. Improves testability.

### Repository / cache
`cache.Store` is an in-memory TTL cache keyed by ICAO24. Decouples fetching from UI and reduces API calls.

### Poller (scheduler)
Runs a function on a fixed interval with context cancellation and graceful shutdown.

### Token manager
Caches OAuth2 tokens, refreshes 30s before expiry; single shared instance; supports anonymous mode.

### Threading model (Fyne)
All UI mutations wrapped in `fyne.Do`. Background goroutines never touch widgets directly.

### Graceful shutdown
Context cancellation + `poller.Stop()` waits for goroutine exit.

## 3. Build process
- Prerequisites: Go 1.27, Fyne system deps (docs/FYNE-SETUP.md), Fyne CLI.
- Commands: `go build ./...`, `go test ./...`, `go vet ./...`, `gofmt -w .`.
- Fyne packaging: `fyne package -os <os>`; cross-build via `fyne-cross`.
- TDD: failing test first, then code, then refactor.

## 4. Deployment
- Build per-OS binaries with `fyne package`.
- Distribute installers; code signing per platform (TBD).
- Config/secrets via env vars; settings via JSON + UI.

## 5. Glossary
- **Goroutine**: lightweight thread managed by Go runtime.
- **Channel**: typed pipe for goroutine communication.
- **Context**: carries deadlines/cancellation across API boundaries.
- **Interface**: set of methods; satisfied implicitly (duck typing).
- **Pointer**: address of a value; `&` takes address, `*` dereferences.
- **Zero value**: default value of a type (0, "", nil, false).
- **Defer**: runs a function when the surrounding function returns.
- **Mutex**: mutual exclusion lock for shared state.
- **TTL**: time-to-live; cache entries expire after duration.
- **OAuth2 client credentials**: machine-to-machine auth flow used by OpenSky.
- **State vector**: OpenSky's per-aircraft tracking record.
- **ICAO24**: unique 24-bit aircraft transponder address.
- **Fyne**: pure-Go GUI toolkit; no web runtime.
- **fyne.Do**: schedules a function on the UI thread.
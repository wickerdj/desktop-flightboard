# Architecture — Desktop-Flightboard

## Goal
Desktop app ("flightboard") showing live flight information from multiple providers, starting with OpenSky Network. Pure Go + Fyne UI.

## High-level shape
```
cmd/desktop-flightboard/main.go   # entrypoint
internal/
  app/      # Fyne app bootstrap, window, view routing
  ui/       # Fyne views: board table, detail panel, status bar
  domain/   # Flight, Aircraft, Position, Airport (provider-agnostic)
  providers/# FlightProvider interface + registry (multi-source)
  opensky/  # OpenSky client, OAuth2 token manager, DTOs, mapper
  cache/    # in-memory TTL cache of latest states
  poller/   # scheduled refresh, backoff, credit-aware
  config/   # env-based config (OPENSKY_CLIENT_ID/SECRET, intervals)
```

## Key interfaces
- `providers.FlightProvider`: `Name() string`, `States(ctx, bbox) ([]domain.Flight, error)`, `Flights(ctx, begin, end) (...)`.
- `cache.Store`: `Put/Get/List` with TTL; keyed by ICAO24.
- Token manager (opensky) mirrors Python TokenManager pattern: refresh 30s before 30-min expiry; single shared instance.

## Data flow
1. `poller` ticks (default 10s anonymous / 5s auth resolution) → calls active providers.
2. Provider maps raw DTOs → `domain.Flight`, writes to `cache`.
3. UI subscribes via channel/Fyne binding; re-rend on main thread (`fyne.Do` / `app.QueueEvent`).
4. Errors surface in status bar; backoff on 429 using `X-Rate-Limit-Retry-After-Seconds`.

## Concurrency rules
- Network I/O in goroutines only; never block UI thread.
- UI mutations only on Fyne main thread.
- One token manager instance shared across all requests.
- Context with timeout per request; cancel on shutdown.

## Credit/cost awareness (OpenSky)
- Prefer bounding-box queries (≤25 sq° = 1 credit) over global (4 credits).
- Respect 400 (anon) / 4000 (auth) credits/day per bucket.
- Anonymous: ignore `time`, 10s resolution. Authenticated: up to 1h history, 5s resolution.

## Config
- Secrets (env only, never committed): `OPENSKY_CLIENT_ID`, `OPENSKY_CLIENT_SECRET`.
- Settings (UI + JSON file): center lat/lon, radius (mi), poll interval, refresh-button visibility, board columns (v1 fixed).

## Resolved decisions (see docs/adr/)
- Map view: table-only for v1 (Fyne has no built-in map widget).
- Persistence: in-memory cache for v1; settings persisted to JSON + UI.
- Additional providers: interface ready; implement after OpenSky stable.
- Region: radius-based (default 10 mi around St. Louis/KSTL), configurable location (airport code or lat/lon) + configurable radius.
- Board columns (v1): callsign, altitude, speed, heading, aircraft category.
- Auth: anonymous default; optional authenticated via env vars.
- Polling: 10 min default, configurable, auto-start on launch; manual refresh button (visibility configurable).
- Errors: keep cached data + status indicator; back off on 429.
- Settings: UI + JSON file; secrets env-only.
- Detail view: on row click (popup vs. new screen TBD — ADR 0009).
- Toolchain: Go 1.27; lint via `go vet` only.
- Testing: unit tests + TDD; run after each change; integration deferred to v2.

## C4 diagrams (Mermaid)

### System context
```mermaid
C4Context
    title System Context - Desktop-Flightboard
    Person(user, "User", "Views live flight board")
    System(flightboard, "Desktop-Flightboard", "Desktop app showing live flights")
    System_Ext(opensky, "OpenSky Network", "ADS-B flight data API")
    System_Ext(future, "Other flight APIs", "Future providers")
    Rel(user, flightboard, "Uses")
    Rel(flightboard, opensky, "Fetches state vectors")
    Rel(flightboard, future, "Fetches (planned)")
```

### Container
```mermaid
C4Container
    title Container - Desktop-Flightboard
    Person(user, "User")
    Container(app, "Desktop App", "Go + Fyne", "UI, polling, caching")
    ContainerDb(cache, "In-memory cache", "Go map+TTL", "Latest state vectors")
    System_Ext(opensky, "OpenSky Network", "REST API")
    Rel(user, app, "Uses")
    Rel(app, cache, "Reads/writes")
    Rel(app, opensky, "HTTPS REST")
```

### Component
```mermaid
C4Component
    title Component - Desktop-Flightboard
    Container_Boundary(app, "Desktop App") {
        Component(ui, "UI", "Fyne", "Board, detail, settings, status")
        Component(poller, "Poller", "Go", "Scheduled refresh")
        Component(prov, "FlightProvider", "Go interface", "OpenSky + future")
        Component(cache, "Cache", "Go", "TTL store")
        Component(cfg, "Config", "Go", "Settings + env secrets")
    }
    Rel(ui, cache, "Reads")
    Rel(poller, prov, "Calls")
    Rel(poller, cache, "Writes")
    Rel(ui, cfg, "Reads")
    Rel(prov, cfg, "Reads secrets")
```

## Build/package
- `go build ./...`, `go test ./...`, `go vet ./...`
- `fyne package -os <os>` for distributables; cross-build via `fyne-cross`.
```
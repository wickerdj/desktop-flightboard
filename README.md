# Desktop Flightboard

A cross-platform desktop app that shows live flights near you, built in pure Go.

Desktop Flightboard polls the [OpenSky Network](https://opensky-network.org)
ADS-B API for aircraft within a configurable radius of a configurable center
point (default: 10 miles around St. Louis, MO) and displays them in a native
table window. Adjust the area or poll interval in settings, or refresh
manually at any time.

> Flight data can be incomplete or delayed. Do not use this app for
> navigation or any safety-critical purpose. Not affiliated with the
> OpenSky Network.

## Features

- Live flight board: callsign, altitude (m), speed (m/s), heading, and a
  vertical-rate arrow for every aircraft in range; airborne rows are
  highlighted
- Flight detail formatting (ICAO24, origin country, category, on-ground
  status, and the table fields) implemented in the UI presenters
- Settings dialog persisted to `config.json`: center latitude/longitude,
  radius (miles), poll interval, refresh-button visibility, log level/file
- Status footer with last-update state, refresh countdown, and manual refresh
- Resilient polling: cached flights stay on screen when a refresh fails,
  with backoff on OpenSky `429` rate-limit responses
- Anonymous by default; optional authenticated mode with higher OpenSky
  API allowances (see [Credentials](#opensky-credentials-optional))
- Pure Go native UI via [mygo](https://github.com/egoist/mygo) — no cgo, so a
  single `CGO_ENABLED=0` build cross-compiles to Linux, macOS, and Windows
  from any host

## Requirements

- Go 1.27 or newer (see `go.mod`)
- Network access to `opensky-network.org`
- A GUI display to run the app

## Quick start

```bash
git clone https://github.com/wickerdj/desktop-flightboard.git
cd desktop-flightboard
go run ./cmd/desktop-flightboard
```

That runs anonymously — no account or credentials needed. To build a binary:

```bash
go build -o desktop-flightboard ./cmd/desktop-flightboard
./desktop-flightboard
```

## OpenSky credentials (optional)

OpenSky offers two tiers of API access:

| Mode | How | Allowance |
| --- | --- | --- |
| Anonymous (default) | nothing to configure | 400 credits/day per IP, 10s data resolution |
| Authenticated | `OPENSKY_CLIENT_ID` + `OPENSKY_CLIENT_SECRET` env vars | 4,000 credits/day, 5s resolution, history queries |

To use authenticated mode, register for a free account at
[opensky-network.org](https://opensky-network.org), then:

```bash
export OPENSKY_CLIENT_ID="your-client-id"
export OPENSKY_CLIENT_SECRET="your-client-secret"
go run ./cmd/desktop-flightboard
```

Tokens are obtained via OAuth2 client-credentials flow and refreshed
automatically before expiry. Credentials are read from the environment only —
never put them in files or commit them (`.env` files are git-ignored).

See the [OpenSky API documentation](https://openskynetwork.github.io/opensky-api/)
for endpoints, credit costs, and terms. OpenSky data is for
non-commercial use; see [Data source & disclaimer](#data-source--disclaimer).

## Configuration

Settings can be changed in the app's settings dialog and are saved to
`config.json` in the directory the app is launched from. If the file does not
exist, these defaults are used:

| Setting | Default | Meaning |
| --- | --- | --- |
| `center_lat` / `center_lon` | 38.6270 / -90.1994 | Center of the search area (St. Louis, MO) |
| `radius_miles` | 10 | Search radius around the center (> 0) |
| `poll_interval_ns` | 600000000000 (10 min) | Automatic refresh interval (≥ 10s) |
| `refresh_button_visible` | `true` | Show the manual refresh button |
| `log_level` | `info` | `debug`, `info`, `warn`, or `error` |
| `log_file_path` | `desktop-flightboard.log` | Where logs are written |

## Build & test

```bash
go build ./...                  # build all packages
go test ./...                   # run all tests
go vet ./...                    # lint (vet only, per ADR 0008)
gofmt -w .                      # format
```

Single package / single test:

```bash
go test ./internal/ui/...
go test ./internal/ui/ -run TestName -v
```

Cross-compile a release-style binary for another OS/architecture:

```bash
./scripts/build.sh darwin arm64   # -> desktop-flightboard-darwin-arm64
./scripts/build.sh windows amd64  # -> desktop-flightboard-windows-amd64
```

`scripts/build.sh` runs `go vet`, `go test`, and a `CGO_ENABLED=0` build.

## How it works

1. A poller periodically asks the active provider for aircraft within a
   bounding box around the configured center/radius (bounding boxes cost
   fewer OpenSky credits than global queries).
2. Raw OpenSky state vectors are mapped to a provider-agnostic
   `domain.Flight` and stored in an in-memory TTL cache keyed by ICAO24.
3. The UI renders the cached flights; UI updates are marshaled onto the UI
   thread. On error, cached data is kept and the status line explains what
   happened.

The provider layer (`internal/providers.FlightProvider`) is the seam for
adding further flight-data sources after OpenSky.

## Project layout

```
cmd/desktop-flightboard/   entrypoint: mygo window, board, dialogs, wiring
internal/
  app/         legacy stub (bootstrap now lives in cmd/desktop-flightboard)
  cache/       in-memory TTL store of latest flights
  config/      JSON settings + auth-mode detection (env secrets)
  domain/      provider-agnostic Flight type
  logging/     log file creation + level parsing
  opensky/     OpenSky client, OAuth2 token manager, DTOs/mapper, region
  poller/      scheduled refresh with backoff (credit-aware)
  providers/   FlightProvider interface + registry (multi-source)
  ui/          presenters/view-models for board, detail, and settings
                 (pure Go, kept rendering-framework-free and unit-tested)
docs/                      field reference, UI spec, ADRs (docs/adr/)
scripts/build.sh           vet + test + cross-compile build
architecture.md            system overview and diagrams
PLAN.md                    phase plan and task checklist (strict TDD workflow)
```

## Documentation

- [architecture.md](architecture.md) — components, data flow, concurrency rules
- [docs/FIELDS.md](docs/FIELDS.md) — flight data fields explained
- [docs/UI-SPEC.md](docs/UI-SPEC.md) — board/detail/settings UI specification
- [docs/adr/](docs/adr/) — architecture decision records (e.g.
  [ADR 0010](docs/adr/0010-mygo-native-ui.md) on replacing Fyne with mygo)
- [LEARNING.md](LEARNING.md) — notes on the Go/Fyne/mygo patterns used

## Data source & disclaimer

Flight data is provided by the [OpenSky Network](https://opensky-network.org).
OpenSky data is for non-commercial use; if you publish results derived from
it, cite the OpenSky paper (see the API docs). This project is not affiliated
with or endorsed by the OpenSky Network, and the data may be incomplete,
delayed, or inaccurate — never use it for navigation or safety-critical
decisions.

## License

No license file has been added yet; treat this code as all rights reserved
until one is published.

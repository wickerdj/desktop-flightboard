# Learning Guide — Desktop-Flightboard (Go)

> Written for a developer with C# experience learning Go through this project.

## 1. Go vs C# — mental model

| C# concept | Go equivalent | Notes |
|---|---|---|
| `namespace` / project | `package` + module | `go.mod` defines module path; dirs are packages. |
| `class` | `struct` + methods | No classes/inheritance; use composition. |
| `interface` | `interface` | Satisfied implicitly (duck typing); no `implements`. |
| `public`/`private` | Capitalized / lowercase | Exported if first letter uppercase. |
| `try/catch` | multiple return values `(T, error)` | No exceptions; handle errors explicitly. |
| `null` | `nil` for pointers/slices/maps/interfaces | Value types have zero values, not null. |
| `async/await` | goroutines + channels | No await; use `sync.WaitGroup`, channels, context. |
| `lock` / `Monitor` | `sync.Mutex` / `sync.RWMutex` | Explicit lock/unlock; use `defer`. |
| `IDisposable` | `defer Close()` or explicit | No `using`; defer handles cleanup. |
| `IEnumerable` / LINQ | slices + `for range` | No LINQ; use loops or `samber/lo`. |
| `Task` | goroutine | Fire-and-forget; coordinate via channels/context. |
| `property` | exported field or getter method | No auto-properties; fields are public if capitalized. |
| `constructor` | `NewXxx()` function | Convention, not language feature. |
| `static` | package-level funcs/vars | No static keyword. |
| `partial` / `extension methods` | not supported | Use composition or new types. |
| `generics` | generics (Go 1.18+) | `func Foo[T any](x T)`. |
| `delegate` / `event` | function values | Pass functions as arguments. |
| `enum` | `const` + `iota` | No enum type; use typed constants. |

## 2. Go language basics used in this project

- **Packages**: each directory is a package; `package main` is the entrypoint. Import path = module path + dir.
- **Modules**: `go.mod` declares module path and Go version; `go get`/`go mod tidy` manage deps.
- **Structs & methods**: `type Flight struct {...}` with methods `(f Flight)` or pointer receivers `(f *Flight)`.
- **Interfaces**: `FlightProvider` defines behavior; any type implementing methods satisfies it (duck typing). No explicit `implements`.
- **Pointers**: `*float64` for nullable numeric fields; `&v` takes address; `*p` dereferences.
- **Error handling**: functions return `(value, error)`; callers check `if err != nil`. No try/catch.
- **Context**: `context.Context` carries cancellation/deadlines across layers; first param by convention.
- **Goroutines**: `go func() {...}()` for concurrent work (poller, countdown).
- **Channels**: typed pipes for goroutine communication; `select` for multiplexing.
- **sync.Mutex**: protects shared state (token cache, nextRefresh).
- **defer**: schedules cleanup (file close, mutex unlock) on function return.
- **Struct tags**: `json:"center_lat"` for serialization.
- **Closures**: functions capturing variables (refreshFn).
- **Zero values**: structs have safe zero values; tests check this.
- **Slices**: dynamic arrays; `append`, `len`, `cap`. Beware shared backing arrays.
- **Maps**: hash tables; `m[key]` with comma-ok idiom.
- **Variadic**: `func f(args ...int)`.
- **init()**: runs on package load; avoid side effects.

## 3. Design patterns used

### Interface-based provider
`providers.FlightProvider` abstracts data sources. OpenSky implements it; future providers can too. Enables mocking in tests. Mirrors C# interface + DI.

### Dependency injection
Constructors (`NewClient`, `NewTokenManager`, `NewBoard`) receive dependencies explicitly. No globals. Improves testability.

### Repository / cache
`cache.Store` is an in-memory TTL cache keyed by ICAO24. Decouples fetching from UI and reduces API calls.

### Poller (scheduler)
Runs a function on a fixed interval with context cancellation and graceful shutdown.

### Token manager
Caches OAuth2 tokens, refreshes 30s before expiry; single shared instance; supports anonymous mode.

### Threading model (Fyne)
All UI mutations wrapped in `fyne.Do`. Background goroutines never touch widgets directly. (C# equivalent: `Dispatcher.Invoke`.)

### Graceful shutdown
Context cancellation + `poller.Stop()` waits for goroutine exit.

## 4. Build process
- Prerequisites: Go 1.27, Fyne system deps (docs/FYNE-SETUP.md), Fyne CLI.
- Commands: `go build ./...`, `go test ./...`, `go vet ./...`, `gofmt -w .`.
- Fyne packaging: `fyne package -os <os>`; cross-build via `fyne-cross`.
- TDD: failing test first, then code, then refactor.

## 5. Deployment

### Local build
```bash
go build -o desktop-flightboard ./cmd/desktop-flightboard
```

### Linux package (Fyne)
```bash
go install fyne.io/fyne/v2/cmd/fyne@latest
# requires Icon.png in source dir
fyne package -os linux   # produces .tar.xz
```

### Cross-platform
```bash
# Windows
fyne package -os windows
# macOS (Intel)
fyne package -os darwin -arch amd64
# macOS (Apple Silicon)
fyne package -os darwin -arch arm64
```

### Linux (AMD64/Intel)
```bash
# Native build
go build -o desktop-flightboard-linux-amd64 ./cmd/desktop-flightboard
# Fyne package
fyne package -os linux -arch amd64
```

### macOS distribution
```bash
# Intel
fyne package -os darwin -arch amd64
# Apple Silicon
fyne package -os darwin -arch arm64
# Universal (if supported by toolchain)
fyne package -os darwin
```

### macOS build & release notes
- macOS apps must be built on macOS (Xcode command line tools required). Cross-compiling from Linux is not supported for Fyne.
- Use a macOS CI runner (e.g., GitHub Actions `macos-latest`) or a Mac machine.
- Code signing: use `codesign` with a Developer ID certificate; notarize with `xcrun notarytool`.
- Distribute as `.app` bundle inside a `.dmg` or `.zip`.
- Gatekeeper requires signed+notarized apps for smooth install.

### Notes
- Linux builds require the system deps in docs/FYNE-SETUP.md.
- macOS builds require Xcode command line tools.
- Set `GOOS`/`GOARCH` for `go build` cross-compilation when not using fyne.

## CI/CD (standard approach)

### GitHub Actions example
```yaml
name: build
on: [push, pull_request]
jobs:
  build:
    strategy:
      matrix:
        os: [ubuntu-latest, macos-latest, windows-latest]
    runs-on: ${{ matrix.os }}
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: '1.27'
      - name: Install Linux deps
        if: runner.os == 'Linux'
        run: |
          sudo apt-get update
          sudo apt-get install -y pkg-config libwayland-dev libx11-dev libxrandr-dev libxinerama-dev libxcursor-dev libxi-dev libgl1-mesa-dev libxkbcommon-dev libxxf86vm-dev
      - name: Build
        run: go build ./...
      - name: Test
        run: go test ./...
      - name: Vet
        run: go vet ./...
```

### Release pipeline
- Use GoReleaser or `fyne package` per OS in a release workflow.
- Sign binaries (cosign/gpg) and publish artifacts.
- Run tests and vet as gates before release.

### Release steps (manual)
1. Update version in `go.mod`? (not required; use git tag).
2. Run `go test ./...` and `go vet ./...`.
3. Tag: `git tag v0.1.0 && git push origin v0.1.0`.
4. Build per OS: `scripts/build.sh linux amd64`, etc.
5. Sign artifacts: `cosign sign-blob` or `gpg --detach-sign`.
6. Create GitHub/GitLab release and upload artifacts.
7. Update changelog.

### Local/CI script
- `scripts/build.sh [os] [arch]` runs vet, test, build, and fyne package.
- Use in any CI system (GitLab, Jenkins, etc.) by invoking the script.

### Distribution
- Ship the `.tar.xz` (Linux) / installer (Windows) / `.app` (macOS).
- Code signing per platform (not yet configured).
- Config/secrets via env vars; settings via JSON + UI.
- For headless/smoke testing: `xvfb-run -a ./desktop-flightboard`.

### Runtime requirements
- Linux: Wayland/X11 dev libs + runtime libs (see docs/FYNE-SETUP.md).
- OpenSky credentials optional (anonymous mode default).

## 6. Glossary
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
- **Module**: collection of packages versioned together via go.mod.
- **Package**: directory of .go files sharing a package name.

## 7. References (verified URLs)

### Go language
- Go Tour: https://go.dev/tour/
- Effective Go: https://go.dev/doc/effective_go
- Go by Example: https://gobyexample.com/
- Go standard library: https://pkg.go.dev/std
- Go modules reference: https://go.dev/ref/mod
- Go generics tutorial: https://go.dev/doc/tutorial/generics

### Testing
- Go testing package: https://pkg.go.dev/testing
- testify: https://github.com/stretchr/testify

### Fyne
- Fyne docs: https://docs.fyne.io/
- Fyne getting started: https://docs.fyne.io/started/
- Fyne widget catalog: https://docs.fyne.io/widget/
- Fyne API: https://pkg.go.dev/fyne.io/fyne/v2

### OpenSky Network
- OpenSky API docs: https://openskynetwork.github.io/opensky-api/
- REST API: https://openskynetwork.github.io/opensky-api/rest.html
- OpenSky terms: https://opensky-network.org/about/terms-of-use

### Project docs
- Architecture: architecture.md
- Fields: docs/FIELDS.md
- Fyne setup: docs/FYNE-SETUP.md
- UI spec: docs/UI-SPEC.md
- Remote dev: docs/REMOTE-DEV.md
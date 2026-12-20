# Platform Options — Running on Mac and Linux

## Goal
Run the Desktop-Flightboard app on macOS and Linux without owning a Mac.

## Constraints (user)
- No Mac available (won't buy one).
- No GitHub / GitHub Actions.
- Must stay in Go (no Rust).
- Need to build macOS binaries from Linux.

## Option A — Keep Fyne, build on macOS CI runner
- Build macOS binaries via a macOS CI runner (GitLab, Jenkins, etc.).
- Pros: native widgets, proven.
- Cons: cannot test/run locally on Linux; needs macOS runner for builds; cgo required.

## Option B — Switch to a pure-Go UI (Gio or mygo)

### Gio (gioui.org)
- **What**: Immediate-mode GUI in pure Go. Draws its own widgets via GPU/CPU. No cgo.
- **Cross-compile**: `CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build` works from Linux.
- **Pros**: Mature (v1.x), stable API, MIT/Apache, no C toolchain, small binaries, works on desktop + mobile + web (WASM), good for custom UIs.
- **Cons**: Immediate-mode is unfamiliar (stateless redraws), more boilerplate, fewer high-level widgets than Fyne, steeper learning curve, no native OS widgets (looks non-native).
- **Fit**: Good if we want native binary for Mac without a Mac; requires rewriting UI layer.

### mygo (github.com/egoist/mygo)
- **What**: Go framework with both webview (system webview) and native GPU-rendered UI. Pure Go, no cgo.
- **Cross-compile**: `CGO_ENABLED=0`, builds for macOS/Linux/Windows from any host.
- **Pros**: Both web and native UI in one framework, typed IPC, small binaries, cross-compiles, auto-update support, MIT.
- **Cons**: Very new (first commit Sep 2026, v0.7.x), AI-heavy codebase, rapidly changing API (migration guides per minor bump), 82+ open issues, no mobile, untested in production.
- **Fit**: Risky for a learning project; API instability could frustrate. Good to watch, not adopt yet.

### Comparison
| | Gio | mygo | Fyne (current) |
|---|---|---|---|
| Pure Go / no cgo | Yes | Yes | No (needs C compiler) |
| Cross-compile to macOS from Linux | Yes | Yes | No |
| Maturity | High | Low | High |
| UI style | Immediate-mode, custom | Web or native GPU | Retained, native-looking |
| Mobile | Yes | No | Yes |
| License | MIT/Apache | MIT | BSD-3 |

### Recommendation
- If switching: Gio is the safer, mature choice. mygo is promising but too young.
- Migration effort: medium (rewrite UI layer; business logic stays).

## Option C — Wails (Go + system webview)
- Go backend, web frontend. Cross-build to macOS requires macOS toolchain (not from Linux).
- Pros: rich web UI ecosystem.
- Cons: needs macOS runner for builds; webview deps.

## Option D — Tauri (Rust + webview)
- Smallest bundles; needs Rust + macOS runner for builds. Excluded (must stay in Go).

## Option E — Container serving a web UI
- Build the app as a Go web server (HTTP + HTML/JS frontend) and run it in a Linux container.
- The container runs on Mac (Docker Desktop) or Linux; users access via browser.
- No native desktop window; works on any OS with a browser.
- Pros: simplest cross-platform delivery, no install, auto-updates server-side, runs on Mac without Mac hardware.
- Cons: requires network, not a native app feel, offline use limited.

## Option F — Pure web app (Go backend, browser frontend)
- Go HTTP server serves HTML/JS; runs anywhere Go runs.
- Can be containerized or run as a service.
- Pros: maximum reach, no per-OS builds.
- Cons: no native OS integration (menus, notifications) unless using PWA.

## Option G — Container with native GUI (X11)
- Run a Linux desktop app in a container with X11 forwarding to host display (XQuartz on Mac).
- Heavy, poor UX, not recommended.

## Option H — macOS VM on Linux (UTM/QEMU)
- Run full macOS VM to build/test. Heavy; requires license/hardware.

## Option I — Darling / Reef (run macOS binaries on Linux)
- Darling: CLI works, GUI experimental.
- Cutefish Reef: GUI Mac apps on Cutefish only, proprietary.
- Not viable for development/testing today.

## Recommendation (updated)
Given constraints (no Mac, no GitHub, Go only):
- Best path for native macOS binary from Linux: **Gio** (pure Go, mature, cross-compiles).
- If a web/container delivery is acceptable: **Option E** (container serving web UI) works on Mac via browser with no Mac hardware.
- Fyne stays for current Linux builds until a migration decision is made.
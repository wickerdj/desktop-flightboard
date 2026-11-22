# Platform Options — Running on Mac and Linux

## Goal
Run the Desktop-Flightboard app on macOS and Linux without owning a Mac.

## Option A — Keep Fyne, build on macOS CI runner (recommended for native feel)
- Build macOS binaries via GitHub Actions `macos-latest` runner.
- Pros: native widgets, proven.
- Cons: cannot test/run locally on Linux; needs CI for macOS builds; cgo required.

## Option B — Switch to a pure-Go UI (Gio or mygo)
- Pure Go, `CGO_ENABLED=0`, cross-compiles from Linux to macOS without a Mac.
- Gio: immediate-mode, low-level, mature, MIT/Apache.
- mygo: newer, native UI + webview, cross-compiles, but very new (v0.7.x).
- Pros: build macOS binary locally from Linux.
- Cons: cannot run/test the macOS binary on Linux; API differences; mygo immature.

## Option C — Wails (Go + system webview)
- Go backend, web frontend. Cross-build to macOS requires macOS toolchain (not from Linux).
- Pros: rich web UI ecosystem.
- Cons: needs macOS runner for builds; webview deps.

## Option D — Tauri (Rust + webview)
- Smallest bundles; needs Rust + macOS runner for builds. Not Go-native.

## Option E — Container with X11 (Linux only)
- Run Linux app in Docker with X11 forwarding to host display.
- Does not produce macOS app; useful for Linux dev only.

## Option F — macOS VM on Linux (UTM/QEMU)
- Run a full macOS VM to build/test. Heavy; requires macOS license/hardware (Apple Silicon host).

## Option G — Darling / Reef (run macOS binaries on Linux)
- Darling: CLI works, GUI experimental.
- Cutefish Reef: GUI Mac apps on Cutefish only, proprietary.
- Not viable for development/testing today.

## Recommendation
- Short term: keep Fyne, use GitHub Actions macos runner for macOS builds (Option A). Add a Linux build script for local dev.
- If local macOS builds are required: evaluate Gio (Option B) as a pure-Go alternative, since it cross-compiles without cgo.
- For containers: use Docker + X11 for Linux dev only (Option E).
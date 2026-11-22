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

## Option E — Container serving a web UI
- Build the app as a Go web server (HTTP + HTML/JS frontend) and run it in a Linux container.
- The container runs on Mac (Docker Desktop) or Linux; users access via browser.
- No native desktop window; works on any OS with a browser.
- Pros: simplest cross-platform delivery, no install, auto-updates server-side.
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

## Option F — macOS VM on Linux (UTM/QEMU)
- Run a full macOS VM to build/test. Heavy; requires macOS license/hardware (Apple Silicon host).

## Option G — Darling / Reef (run macOS binaries on Linux)
- Darling: CLI works, GUI experimental.
- Cutefish Reef: GUI Mac apps on Cutefish only, proprietary.
- Not viable for development/testing today.

## Constraints (user)
- No Mac available (won't buy one).
- No GitHub / GitHub Actions.
- Must stay in Go (no Rust).
- Need to build macOS binaries from Linux.

## Recommendation (updated)
Given constraints, Option A (Fyne + macOS CI) and Option D (Tauri) are out.

Best path: switch to a pure-Go UI framework that cross-compiles from Linux:
- **Gio (gioui.org)**: mature, pure Go, `CGO_ENABLED=0`, cross-compiles to macOS from Linux. Immediate-mode, more boilerplate but stable.
- **mygo**: newer, native UI + webview, cross-compiles, but very young (v0.7.x) and AI-heavy. Higher risk.

Container option (Option E) is viable for Linux-only dev but does not produce macOS apps.

Decision: evaluate Gio first (mature, pure Go). If its immediate-mode model is too low-level, consider mygo. Fyne stays for current Linux builds until migration.
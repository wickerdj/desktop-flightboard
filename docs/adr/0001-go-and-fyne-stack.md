# ADR 0001 — Go + Fyne stack

## Status
Accepted

## Context
Need a cross-platform desktop app showing live flight data, starting with OpenSky Network, with potential additional providers.

## Decision
- Language: Go (minimum 1.27).
- Desktop UI: Fyne (pure Go, native widgets, no web runtime/Chromium).
- No JS/Node frontend unless a future provider requires it.
- Package management: Go modules.

## Consequences
- Fyne first build on Windows can take ~10 min (CGO/OpenGL).
- All UI is Go code via `fyne.io/fyne/v2/widget`; no HTML/CSS.
- Fyne has no built-in map widget; v1 is table-only.
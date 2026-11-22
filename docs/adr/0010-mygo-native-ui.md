# ADR 0010 — Replace Fyne with mygo native UI (v1.1)

## Status
Accepted (in progress)

## Context
Fyne requires cgo (OpenGL) and cannot be cross-compiled to macOS from Linux. The project needs native macOS/Linux/Windows binaries built from Linux without a Mac or CI runner (no GitHub Actions). mygo v0.10.0 is pure Go, no cgo, and provides a native GPU-rendered UI package (`ui`) written entirely in Go.

## Decision
- UI framework: mygo (`github.com/egoist/mygo`) using the **native UI** path (`ui` package), not the webview/HTML path.
- No HTML/JS/CSS frontend; all views remain Go code.
- Fyne dependency removed once mygo UI is wired and tests pass.
- Cross-build with `CGO_ENABLED=0`.

## Consequences
- UI layer must be rewritten against mygo's view-function model (`func (s *state) view(c *ui.Context)`); Fyne widgets/containers do not map 1:1.
- Fyne-specific tests in `internal/ui` must be replaced by presenter/view-model tests; rendering stays thin.
- mygo is pre-1.0 (v0.10.0); API may change between minor versions. Pin the module version.
- Linux native UI needs GTK 3 only (no WebKitGTK); Windows needs no runtime; macOS needs nothing.
# Fyne setup on Linux (this machine)

Fyne's glfw backend needs system dev headers and pkg-config. This machine currently lacks them, so `go build ./...` fails for `internal/app` and `main`.

## Install dependencies (Debian/Ubuntu)

```bash
sudo apt-get update
sudo apt-get install -y \
  pkg-config \
  libwayland-dev libx11-dev libxrandr-dev libxinerama-dev \
  libxcursor-dev libxi-dev libgl1-mesa-dev libxkbcommon-dev \
  libxxf86vm-dev
```

## Verify

```bash
go build ./...
go test ./...
```

## Notes
- Fyne tooling: `go install fyne.io/fyne/v2/cmd/fyne@latest`
- Cross-builds: `fyne-cross` (separate tool)
- First Fyne build on Windows can take ~10 min (CGO/OpenGL).
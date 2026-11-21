# Remote development (VS Code on another machine)

To edit and run this repo from a VS Code instance on another computer:

## Option 1 — SSH Remote (recommended)
1. Ensure SSH server running on this machine: `sudo apt-get install openssh-server && sudo systemctl enable --now ssh`.
2. From the other computer, in VS Code install the "Remote - SSH" extension.
3. Connect to `user@<this-machine-ip>`.
4. Open folder `/home/wick/Projects/desktop-flightboard`.
5. Use the integrated terminal to run `go build ./...`, `go test ./...`.

## Option 2 — VS Code Server (code-server)
1. Install code-server on this machine.
2. Run `code-server --bind-addr 0.0.0.0:8080`.
3. Open the URL from the other computer's browser.

## Notes
- Fyne builds require the system deps in docs/FYNE-SETUP.md installed on this machine.
- The app needs a display; use `xvfb-run` for headless runs.
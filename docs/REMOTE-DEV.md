# Remote development (VS Code on another machine)

To edit and run this repo from a VS Code instance on another computer:

## Option 1 — SSH Remote (recommended)
1. Ensure SSH server running on this machine: `sudo apt-get install openssh-server && sudo systemctl enable --now ssh`.
2. From the other computer, in VS Code install the "Remote - SSH" extension.
3. Connect to `user@<this-machine-ip>`.
4. Open folder `<project-dir>` — the clone location on this machine, e.g. `~/Projects/desktop-flightboard` (File → Open Folder). Do not run commands from the parent directory.
5. Use the integrated terminal to run `go build ./...` and `go test ./...` from the project root.

## Option 2 — VS Code Server (code-server)
1. Install code-server on this machine:
   ```bash
   curl -fsSL https://code-server.dev/install.sh | sh
   ```
2. Run it from the project directory (override the default localhost bind):
   ```bash
   cd <project-dir>  # e.g. ~/Projects/desktop-flightboard
   code-server --bind-addr 0.0.0.0:8080
   ```
   Note: `~/.config/code-server/config.yaml` defaults to `bind-addr: 127.0.0.1:8080`. Either edit that file to `0.0.0.0:8080` or always pass `--bind-addr`.
3. Open `http://<this-machine-ip>:8080` from the other computer's browser and enter the password shown in the terminal.

## Firewall (ufw)
If the remote connection times out, ufw may be blocking the port. On this machine run:

```bash
sudo ufw allow 22/tcp
sudo ufw allow 8080/tcp
sudo ufw reload
sudo ufw status
```

## Running the Fyne app remotely
Fyne is a desktop toolkit: launching the app opens a window on this machine's display, not in the browser. When running via VS Code Remote/SSH or code-server, there is no display, so the window will not appear.

Options to see the UI:
- X11 forwarding: add to your SSH config:
  ```
  Host <host-machine>
    HostName <this-machine-ip>
    User <user>
    ForwardX11 yes
    ForwardX11Trusted yes
  ```
  Then connect with `ssh -X <host-machine>` (or via VS Code Remote-SSH) and run the app; windows forward to your local X server. Both sides need X11 and `xauth` (present here). The server already has `X11Forwarding yes`.
- VNC: run a VNC server on this machine and connect with a VNC client.
- Headless smoke test only: `xvfb-run -a ./desktop-flightboard` (no visible window, but exercises the app).

## Notes
- Fyne builds require the system deps in docs/FYNE-SETUP.md installed on this machine.
- The app needs a display; use `xvfb-run` for headless runs.
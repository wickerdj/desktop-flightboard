# AGENTS.md — Desktop-Flightboard

## Execution protocol (read first — applies to every task)
Before writing any code:
1. Add the task to PLAN.md.
2. Write a failing test.
3. Run `go test` and confirm the failure.

Before claiming a task is done, verify ALL of:
- [ ] Failing test was written first.
- [ ] `go test ./...` passes.
- [ ] PLAN.md checkbox updated.
- [ ] Commit includes code + tests + doc updates together.

If any box is unchecked, the task is NOT done. Do not claim completion. Do not move on.

## Project
Desktop app showing live flight information ("flightboard"), pulling from multiple flight data APIs. First/primary source: OpenSky Network (https://opensky-network.org). Other sources to be added later. App is at v1.1.

## Stack (decided)
- Language: Go 1.27. Module: `github.com/wick/desktop-flightboard`.
- Desktop UI: Fyne v2.8.2 (pure Go, native widgets, no web runtime). Cross-platform (Linux/macOS/Windows).
- Package management: Go modules (`go.mod`).
- No JS/Node frontend unless a future provider requires it.
- Lint: `go vet` only (ADR 0008). No golangci-lint.

## Commands
- Build: `go build ./...`
- Test all: `go test ./...`
- Single package: `go test ./internal/ui/...`
- Single test: `go test ./internal/ui/ -run TestName -v`
- Vet: `go vet ./...`
- Format: `gofmt -w .`
- Run: `go run ./cmd/desktop-flightboard`
- Fyne package: `fyne package -os linux|windows|darwin`
- Full build/test/vet/package: `scripts/build.sh [os] [arch]`
- Pre-commit (installed as `.git/hooks/pre-commit`): `scripts/pre-commit.sh`

## OpenSky Network API (verified)
Base URL: `https://opensky-network.org/api`. Docs: https://openskynetwork.github.io/opensky-api/

- Auth: OAuth2 client credentials only. Basic auth no longer accepted. Token endpoint: `https://auth.opensky-network.org/auth/realms/opensky-network/protocol/openid-connect/token` with `grant_type=client_credentials`. Tokens expire after 30 min; refresh 30s before expiry; on `401`, refresh and retry.
- Credentials in env vars only — never commit: `OPENSKY_CLIENT_ID`, `OPENSKY_CLIENT_SECRET`. Anonymous mode when unset.
- Anonymous (IP-bucketed): `time` param ignored, 10s resolution, 400 credits/day. Authenticated: state vectors up to 1h back, 5s resolution, 4000 credits/day (standard).
- Credits are per-endpoint buckets (states/tracks/flights independent). `/states/all` cost 1–4 by bounding-box area (≤25 sq° = 1; global = 4). `/flights/*` and `/tracks/*` cost by day-partitions.
- Rate limit headers: `X-Rate-Limit-Remaining`, `X-Rate-Limit-Retry-After-Seconds` on `429`.
- State vectors are positional arrays (index 0 = icao24, 5 = longitude, 6 = latitude, 7 = baro_altitude, 9 = velocity, 10 = true_track, ...). Many fields nullable; guard against short vectors.
- `/flights/all` requires `begin`/`end` within 2 hours. `/flights/aircraft` and `/flights/arrival` within 2 days; flights updated nightly. `/flights/departure` interval must span > 2 days.
- `/tracks` experimental, ≤30 days history; `time=0` for live track.
- Non-commercial use only; cite OpenSky paper in publications. AWS/hyperscaler IPs may be blocked. Do not register multiple accounts.

## Branch / source-control workflow
- Git only — no GitHub, no GitHub Actions, no PRs. Integrate branches by merging to `main` locally.
- One branch per task, named `p<phase>-<short-slug>` using the plan/phase id (e.g. `p0-scaffolding`), created from `main`.
- Work and commit on that branch; merge to `main` when done.
- TDD: failing test first, then code, then refactor; run `go test ./...` after each change.

## TDD (mandatory — no exceptions)
Order of work for every change:
1. Write a failing test first (new or modified). The test must be meaningful and exercise real behavior; placeholder tests (e.g. `TestXxxCompiles`, empty bodies) are forbidden.
2. Run `go test` and confirm it fails for the expected reason.
3. Write the minimal code to make it pass.
4. Run `go test` and confirm it passes.
5. Refactor if needed, keeping tests green.
Never write implementation code before a failing test exists. Never use `--no-verify` to bypass hooks; fix the underlying issue instead.

## Definition of Done (mandatory — check every item before committing)
1. Failing test written FIRST, then code (TDD order).
2. `go test ./...` passes.
3. PLAN.md checkbox updated for the item.
4. Commit message references the phase/task.

If any item is missing, the work is NOT done. Do not claim completion.

## Documentation discipline (mandatory)
- PLAN.md is part of "done". Update checkboxes whenever a task or phase item is completed, in the same commit as the code change.
- Never claim a task is complete unless the corresponding checkbox is checked.
- When adding a new phase, add entries to PLAN.md before implementation.
- Pre-commit hook blocks commits that change code without updating PLAN.md.

## Conventions / gotchas
- Fyne first build on Windows can take ~10 min (CGO/OpenGL). Subsequent builds fast.
- Fyne renders natively (OpenGL) — no HTML. All UI is Go code via `fyne.io/fyne/v2/widget`.
- Handle nullable state-vector fields; aircraft may have no position for >15s (omitted).
- Polling live states: respect credit cost; prefer bounding boxes over global queries; cache token, refresh 30s before expiry.
- All UI mutations must be wrapped in `fyne.Do` / `fyne.DoAndWait` (Fyne threading model).
- Secrets are env-only and never committed.

## References
- OpenSky REST docs: https://openskynetwork.github.io/opensky-api/rest.html
- Fyne: https://fyne.io / https://github.com/fyne-io/fyne
- Architecture: architecture.md
- Decisions: docs/adr/ (ADRs 0001–0009)
- Learning guide: LEARNING.md
- Build/release: scripts/build.sh, LEARNING.md §4–5
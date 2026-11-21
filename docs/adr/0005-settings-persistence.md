# ADR 0005 — Settings via UI and JSON file

## Status
Accepted

## Context
User-configurable settings (location, radius, poll interval, refresh button visibility) must persist across launches. Secrets stay env-only.

## Decision
- Settings persisted in both UI and a JSON config file.
- JSON file is editable by hand; UI writes through to it.
- Secrets (OpenSky credentials) are never stored in the JSON file — env vars only.

## Consequences
- Need load-on-start and save-on-change logic with file watching or explicit reload.
- Config schema must be documented.
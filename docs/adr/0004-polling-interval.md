# ADR 0004 — Polling interval default 10 minutes, configurable

## Status
Accepted

## Context
OpenSky anonymous resolution is 10s; more frequent polling wastes credits with no new data. User wants 10-min updates.

## Decision
- Default poll interval: 10 minutes.
- Interval is configurable (UI + JSON settings).
- Minimum enforced: 10s (anonymous resolution floor).
- Polling auto-starts on app launch.

## Consequences
- Credit usage stays low (1 credit per bounding-box query at ≤25 sq°).
- Timer-driven with a manual "Refresh now" button (visibility configurable via config).
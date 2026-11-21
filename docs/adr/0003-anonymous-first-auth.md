# ADR 0003 — Anonymous-first auth, secret optional

## Status
Accepted

## Context
OpenSky requires OAuth2 client credentials for authenticated access; basic auth is deprecated. Anonymous access works with lower limits.

## Decision
- v1 defaults to anonymous access (no secrets required).
- Optional authenticated mode via `OPENSKY_CLIENT_ID`/`OPENSKY_CLIENT_SECRET` env vars.
- Auto-detect auth mode from presence of both env vars.

## Consequences
- Anonymous: `time` param ignored, 10s resolution, 400 credits/day.
- Authenticated: up to 1h history, 5s resolution, 4000 credits/day (standard).
- Credentials never committed; env-only.
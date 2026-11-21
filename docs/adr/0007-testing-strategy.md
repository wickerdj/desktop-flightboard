# ADR 0007 — Unit tests + TDD, integration deferred to v2

## Status
Accepted

## Context
Live OpenSky calls are rate-limited and require credentials; not suitable for default CI.

## Decision
- Follow TDD (red-green-refactor).
- Unit tests with a mock `FlightProvider` for cache, poller, mapping, config.
- Run unit tests after each change.
- Integration tests against live OpenSky deferred to v2 (opt-in via env flag).
- CI runs unit tests only.

## Consequences
- Provider interface must be mockable.
- No coverage target specified for v1.
# ADR 0006 — Show cached data + status indicator on errors

## Status
Accepted

## Context
Network failures and rate limits (429) should not wipe the board.

## Decision
- On error, keep showing last successfully cached data.
- Display a status indicator (status bar) describing the issue and retry.
- On 429, back off using `X-Rate-Limit-Retry-After-Seconds`.
- Cancel in-flight requests and stop poller gracefully on app close.

## Consequences
- Cache must retain last good data until replaced.
- UI needs a visible status component.
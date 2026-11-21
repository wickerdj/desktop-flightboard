# ADR 0002 — Radius-based region, default St. Louis

## Status
Accepted

## Context
OpenSky supports bounding boxes; a flightboard is more useful scoped to a point of interest than global (global costs 4 credits and returns 10k+ flights).

## Decision
- Region defined by center lat/lon + radius (miles), default 10 mi around St. Louis (KSTL).
- Convert radius to a bounding box for the OpenSky `/states/all` query.
- Radius is configurable.

## Consequences
- Must convert miles→degrees (lat: ~69 mi/deg; lon: varies by latitude).
- Location can be set via airport ICAO code lookup or manual lat/lon entry (both supported).
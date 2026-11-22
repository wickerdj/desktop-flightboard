# Flight Data Fields — Desktop-Flightboard

Source: OpenSky Network state vectors (see OpenSky REST docs).

## State vector fields (index → property)
- 0 `icao24` — unique ICAO 24-bit transponder address (hex).
- 1 `callsign` — flight callsign (8 chars), may be null.
- 2 `origin_country` — country inferred from ICAO address.
- 3 `time_position` — Unix timestamp of last position update (null if >15s).
- 4 `last_contact` — Unix timestamp of last update.
- 5 `longitude` — WGS-84 longitude (deg), may be null.
- 6 `latitude` — WGS-84 latitude (deg), may be null.
- 7 `baro_altitude` — barometric altitude (m), may be null.
- 8 `on_ground` — true if surface position report.
- 9 `velocity` — ground speed (m/s), may be null.
- 10 `true_track` — track (deg clockwise from north), may be null.
- 11 `vertical_rate` — climb/descent rate (m/s).
- 12 `sensors` — receiver IDs (null unless sensor filter).
- 13 `geo_altitude` — geometric altitude (m).
- 14 `squawk` — transponder code.
- 15 `spi` — special purpose indicator.
- 16 `position_source` — 0 ADS-B, 1 ASTERIX, 2 MLAT, 3 FLARM.
- 17 `category` — aircraft category (only with extended=1).

## Board columns (v1)
- Callsign (from callsign, trimmed)
- Altitude (baro_altitude, meters)
- Speed (velocity, m/s)
- Heading (true_track, degrees)
- Category (category code → name)

## Detail view fields
ICAO24, callsign, origin country, lat/lon, baro altitude, on-ground, velocity, true track, vertical rate, squawk, category, last contact.
# Flight Data Fields — Desktop-Flightboard

Source: OpenSky Network state vectors (REST `/states/all`, `/states/own`).

## State vector fields (index → property)

| Index | Property | Type | Nullable | Units / Notes |
|-------|----------|------|----------|---------------|
| 0 | `icao24` | string | no | Unique ICAO 24-bit transponder address (6 hex chars), e.g. `3c6444`. |
| 1 | `callsign` | string | yes | Flight callsign, 8 chars, space-padded; trimmed in UI. May be null if not received. |
| 2 | `origin_country` | string | no | Country inferred from ICAO address. |
| 3 | `time_position` | int | yes | Unix timestamp (s) of last position update; null if no position in past 15s. |
| 4 | `last_contact` | int | no | Unix timestamp (s) of last message from transponder. |
| 5 | `longitude` | float | yes | WGS-84 longitude in decimal degrees. |
| 6 | `latitude` | float | yes | WGS-84 latitude in decimal degrees. |
| 7 | `baro_altitude` | float | yes | Barometric altitude in meters. |
| 8 | `on_ground` | boolean | no | True if position from surface report. |
| 9 | `velocity` | float | yes | Ground speed in m/s. |
| 10 | `true_track` | float | yes | Track in degrees clockwise from north (0° = north). |
| 11 | `vertical_rate` | float | yes | Vertical rate in m/s (positive = climbing). |
| 12 | `sensors` | int[] | yes | Receiver IDs contributing; null unless sensor filter used. |
| 13 | `geo_altitude` | float | yes | Geometric altitude in meters. |
| 14 | `squawk` | string | yes | Transponder code (4 digits). |
| 15 | `spi` | boolean | no | Special purpose indicator. |
| 16 | `position_source` | int | no | 0 = ADS-B, 1 = ASTERIX, 2 = MLAT, 3 = FLARM. |
| 17 | `category` | int | no* | Aircraft category (0–20); only present when `extended=1` requested. |

\* Category defaults to 0 (No information) when extended param omitted.

## Aircraft category codes
- 0 No information, 1 No ADS-B category, 2 Light (<15500 lbs), 3 Small (15500–75000), 4 Large (75000–300000), 5 High vortex large (B-757), 6 Heavy (>300000), 7 High performance, 8 Rotorcraft, 9 Glider, 10 Lighter-than-air, 11 Parachutist, 12 Ultralight, 14 UAV, 15 Space, 16–17 Surface vehicle, 18–20 Obstacles.

## Board columns (v1)
- **Callsign**: field 1, trimmed.
- **Altitude (meters)**: field 7 (baro_altitude), meters.
- **Speed**: field 9 (velocity), m/s.
- **Heading (degrees)**: field 10 (true_track), degrees.
- **Vertical Rate**: field 11 (vertical_rate) shown as ↑ (positive), ↓ (negative), → (zero), blank (null).

## Detail view fields
ICAO24 (0), callsign (1), origin country (2), last position time (3), longitude (5), latitude (6), baro altitude (7), on-ground (8), velocity (9), true track (10), vertical rate (11), squawk (14), category (17), last contact (4).

## Notes on nullability
Position (5,6) and altitude (7) may be null when no recent position (>15s). UI shows "n/a" for null numeric fields. Velocity/track may be null similarly.
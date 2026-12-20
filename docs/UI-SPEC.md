# UI Specification — Desktop-Flightboard

## Layout
- Main window: 900x600 default.
- Top-level: Border layout with board (center), bottom bar (status + refresh button + settings button).

## Board table columns
1. Callsign (100px)
2. Altitude (meters) (90px)
3. Speed (80px)
4. Heading (degrees) (80px)
5. Vertical Rate (arrow: ↑/↓/→ or blank) (90px)

## Row coloring
- On ground: white background.
- Airborne: light blue background.
- Row height: 24px.

## Detail view
- Dialog on row click showing ICAO24, callsign, country, altitude, speed, heading, category, on-ground.

## Settings
- Center lat/lon, radius (miles), refresh button visibility, log level.

## Status bar
- Single label showing last update time and flight count or error.
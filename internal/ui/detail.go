package ui

import (
	"fmt"

	"github.com/wick/desktop-flightboard/internal/domain"
)

// FormatDetail is the exported form of formatDetail.
func FormatDetail(f domain.Flight) string { return formatDetail(f) }

// formatDetail builds the detail text for a flight.
func formatDetail(f domain.Flight) string {
	return fmt.Sprintf(
		"ICAO24: %s\nCallsign: %s\nCountry: %s\nAltitude (meters): %v\nSpeed (m/s): %v\nHeading (degrees): %v\nVertical rate (m/s): %v\nCategory: %s\nOn ground: %v",
		f.ICAO24, f.Callsign, f.OriginCountry, ptrStr(f.BaroAltitude), ptrStr(f.Velocity), ptrStr(f.TrueTrack), ptrStr(f.VerticalRate), categoryName(f.Category), f.OnGround,
	)
}

func ptrStr(p *float64) string {
	if p == nil {
		return "n/a"
	}
	return fmt.Sprintf("%.1f", *p)
}
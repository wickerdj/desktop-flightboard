package ui

import (
	"strings"
	"testing"

	"github.com/wick/desktop-flightboard/internal/domain"
)

func TestFormatDetail(t *testing.T) {
	v := 12.5
	vr := 3.0
	f := domain.Flight{
		ICAO24:        "abc123",
		Callsign:      "UAL1",
		OriginCountry: "United States",
		BaroAltitude:  &v,
		Velocity:      &v,
		TrueTrack:     &v,
		VerticalRate:  &vr,
		Category:      0,
		OnGround:      true,
	}
	msg := formatDetail(f)
	for _, want := range []string{
		"ICAO24: abc123",
		"Callsign: UAL1",
		"Country: United States",
		"Altitude (meters): 12.5",
		"Speed (m/s): 12.5",
		"Heading (degrees): 12.5",
		"Vertical rate (m/s): 3.0",
		"Category: No information",
		"On ground: true",
	} {
		if !strings.Contains(msg, want) {
			t.Fatalf("missing %q in: %s", want, msg)
		}
	}
}
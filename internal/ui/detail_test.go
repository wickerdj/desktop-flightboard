package ui

import (
	"strings"
	"testing"

	"github.com/wick/desktop-flightboard/internal/domain"
)

func TestFormatDetail(t *testing.T) {
	v := 12.5
	f := domain.Flight{
		ICAO24:       "abc123",
		Callsign:     "UAL1",
		OriginCountry: "United States",
		BaroAltitude: &v,
		Category:     0,
	}
	msg := formatDetail(f)
	if !strings.Contains(msg, "Altitude (meters): 12.5") {
		t.Fatalf("missing altitude label: %s", msg)
	}
	if !strings.Contains(msg, "Category: No information") {
		t.Fatalf("missing category translation: %s", msg)
	}
}
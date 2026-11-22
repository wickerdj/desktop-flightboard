package ui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"github.com/wick/desktop-flightboard/internal/domain"
)

// ShowDetail displays flight details in a dialog.
// formatDetail builds the detail text for a flight.
func formatDetail(f domain.Flight) string {
	return fmt.Sprintf(
		"ICAO24: %s\nCallsign: %s\nCountry: %s\nAltitude (meters): %v\nSpeed (m/s): %v\nHeading (degrees): %v\nVertical rate (m/s): %v\nCategory: %s\nOn ground: %v",
		f.ICAO24, f.Callsign, f.OriginCountry, ptrStr(f.BaroAltitude), ptrStr(f.Velocity), ptrStr(f.TrueTrack), ptrStr(f.VerticalRate), categoryName(f.Category), f.OnGround,
	)
}

func ShowDetail(parent fyne.Window, f domain.Flight) {
	msg := formatDetail(f)
	d := dialog.NewCustom("Flight Details", "Close", widget.NewLabel(msg), parent)
	d.Show()
}

func ptrStr(p *float64) string {
	if p == nil {
		return "n/a"
	}
	return fmt.Sprintf("%.1f", *p)
}
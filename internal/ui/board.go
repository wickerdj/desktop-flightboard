package ui

import (
	"fmt"
	"image/color"

	"github.com/wick/desktop-flightboard/internal/domain"
)

// boardCellText returns the text for a given flight and column.
func boardCellText(f domain.Flight, col int) string {
	switch col {
	case 0:
		return f.Callsign
	case 1:
		if f.BaroAltitude != nil {
			return fmt.Sprintf("%.0f", *f.BaroAltitude)
		}
		return "n/a"
	case 2:
		if f.Velocity != nil {
			return fmt.Sprintf("%.0f", *f.Velocity)
		}
		return "n/a"
	case 3:
		if f.TrueTrack != nil {
			return fmt.Sprintf("%.0f", *f.TrueTrack)
		}
		return "n/a"
	case 4:
		return verticalRateArrow(f.VerticalRate)
	}
	return ""
}

// rowBackgroundColor returns the row background color based on on-ground status.
func rowBackgroundColor(onGround bool) color.Color {
	if onGround {
		return color.White
	}
	return color.RGBA{R: 173, G: 216, B: 230, A: 255}
}

// VerticalRateArrow is the exported form of verticalRateArrow.
func VerticalRateArrow(v *float64) string { return verticalRateArrow(v) }

// verticalRateArrow returns an arrow glyph for a vertical rate.
func verticalRateArrow(v *float64) string {
	if v == nil {
		return ""
	}
	if *v > 0 {
		return "↑"
	}
	if *v < 0 {
		return "↓"
	}
	return "→"
}
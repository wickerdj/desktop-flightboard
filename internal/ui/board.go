package ui

import (
	"fmt"

	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/wick/desktop-flightboard/internal/domain"
)

// Board displays live flights in a table.
type Board struct {
	Window  fyne.Window
	Table   *widget.Table
	flights []domain.Flight
}

// NewBoard creates a board bound to the given window.
func NewBoard(w fyne.Window) *Board {
	b := &Board{Window: w}
	t := widget.NewTable(
		func() (int, int) { return len(b.flights), 5 },
		func() fyne.CanvasObject {
			rect := canvas.NewRectangle(color.White)
			lbl := widget.NewLabel("")
			return container.NewStack(rect, lbl)
		},
		func(id widget.TableCellID, o fyne.CanvasObject) {
			cont := o.(*fyne.Container)
			rect := cont.Objects[0].(*canvas.Rectangle)
			lbl := cont.Objects[1].(*widget.Label)
			if id.Row >= len(b.flights) {
				lbl.SetText("")
				rect.FillColor = color.White
				cont.Refresh()
				return
			}
			f := b.flights[id.Row]
			// row background based on on-ground
			if f.OnGround {
				rect.FillColor = color.White
			} else {
				rect.FillColor = color.RGBA{R: 173, G: 216, B: 230, A: 255} // light blue
			}
			switch id.Col {
			case 0:
				lbl.SetText(f.Callsign)
			case 1:
				if f.BaroAltitude != nil {
					lbl.SetText(fmt.Sprintf("%.0f", *f.BaroAltitude))
				} else {
					lbl.SetText("n/a")
				}
			case 2:
				if f.Velocity != nil {
					lbl.SetText(fmt.Sprintf("%.0f", *f.Velocity))
				} else {
					lbl.SetText("n/a")
				}
			case 3:
				if f.TrueTrack != nil {
					lbl.SetText(fmt.Sprintf("%.0f", *f.TrueTrack))
				} else {
					lbl.SetText("n/a")
				}
			case 4:
				lbl.SetText(verticalRateArrow(f.VerticalRate))
			}
			cont.Refresh()
		},
	)
	t.OnSelected = func(id widget.TableCellID) {
		if id.Row < len(b.flights) {
			ShowDetail(w, b.flights[id.Row])
		}
	}
	t.ShowHeaderRow = true
	t.CreateHeader = func() fyne.CanvasObject { return widget.NewLabel("") }
	t.UpdateHeader = func(id widget.TableCellID, o fyne.CanvasObject) {
		lbl := o.(*widget.Label)
		headers := []string{"Callsign", "Altitude (meters)", "Speed (m/s)", "Heading (degrees)", "Vertical Rate"}
		if id.Col >= 0 && id.Col < len(headers) {
			lbl.SetText(headers[id.Col])
		}
	}
	b.Table = t
	// Default sizing so labels are not clipped.
	b.Table.SetRowHeight(-1, 30) // header row
	b.Table.SetColumnWidth(0, 100) // callsign
	b.Table.SetColumnWidth(1, 120) // altitude (meters)
	b.Table.SetColumnWidth(2, 95)  // speed (m/s)
	b.Table.SetColumnWidth(3, 135) // heading (degrees)
	b.Table.SetColumnWidth(4, 100) // vertical rate
	return b
}

// SetFlights updates the displayed flights.
func (b *Board) SetFlights(flights []domain.Flight) {
	b.flights = flights
	for i := range flights {
		b.Table.SetRowHeight(i, 24)
	}
	b.Table.Refresh()
}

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

// Container returns the board's root container.
func (b *Board) Container() fyne.CanvasObject {
	return container.NewBorder(nil, nil, nil, nil, b.Table)
}

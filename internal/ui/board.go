package ui

import (
	"fmt"

	"fyne.io/fyne/v2"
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
		func() fyne.CanvasObject { return widget.NewLabel("") },
		func(id widget.TableCellID, o fyne.CanvasObject) {
			lbl := o.(*widget.Label)
			if id.Row >= len(b.flights) {
				lbl.SetText("")
				return
			}
			f := b.flights[id.Row]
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
				lbl.SetText(categoryName(f.Category))
			}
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
		headers := []string{"Callsign", "Altitude", "Speed", "Heading", "Category"}
		if id.Col >= 0 && id.Col < len(headers) {
			lbl.SetText(headers[id.Col])
		}
	}
	b.Table = t
	// Default sizing so labels are not clipped.
	b.Table.SetRowHeight(-1, 30) // header row
	b.Table.SetColumnWidth(0, 100) // callsign
	b.Table.SetColumnWidth(1, 90)  // altitude
	b.Table.SetColumnWidth(2, 80)  // speed
	b.Table.SetColumnWidth(3, 80)  // heading
	b.Table.SetColumnWidth(4, 100) // category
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

// Container returns the board's root container.
func (b *Board) Container() fyne.CanvasObject {
	return container.NewBorder(nil, nil, nil, nil, b.Table)
}

func categoryName(c int) string {
	names := map[int]string{
		2: "Light", 3: "Small", 4: "Large", 5: "HighVortex", 6: "Heavy",
		7: "HighPerf", 8: "Rotorcraft", 9: "Glider", 14: "UAV",
	}
	if n, ok := names[c]; ok {
		return n
	}
	return "Unknown"
}
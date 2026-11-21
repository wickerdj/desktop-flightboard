package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// Board displays live flights in a table.
type Board struct {
	Window fyne.Window
	Table  *widget.Table
}

// NewBoard creates a board bound to the given window.
func NewBoard(w fyne.Window) *Board {
	t := widget.NewTable(
		func() (int, int) { return 0, 5 },
		func() fyne.CanvasObject { return widget.NewLabel("") },
		func(id widget.TableCellID, o fyne.CanvasObject) {},
	)
	return &Board{Window: w, Table: t}
}

// Container returns the board's root container.
func (b *Board) Container() fyne.CanvasObject {
	return container.NewBorder(nil, nil, nil, nil, b.Table)
}
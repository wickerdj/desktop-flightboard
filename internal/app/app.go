package app

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"

	"github.com/wick/desktop-flightboard/internal/ui"
)

// New creates the Fyne application and main window.
func New() (fyne.App, fyne.Window) {
	a := app.NewWithID("com.wick.desktop-flightboard")
	w := a.NewWindow("Desktop Flightboard")
	b := ui.NewBoard(w)
	w.SetContent(b.Container())
	return a, w
}
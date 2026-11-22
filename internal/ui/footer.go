package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// Footer holds the bottom bar: status (left), countdown (center), buttons (right).
type Footer struct {
	StatusLabel     *widget.Label
	CountdownLabel  *widget.Label
	RefreshButton   *widget.Button
	SettingsButton  *widget.Button
	Container       fyne.CanvasObject
}

// NewFooter creates a footer. refreshVisible controls refresh button visibility.
func NewFooter(refreshVisible bool, onRefresh, onSettings func()) *Footer {
	f := &Footer{
		StatusLabel:    widget.NewLabel(""),
		CountdownLabel: widget.NewLabel(""),
		RefreshButton:  widget.NewButton("Refresh", onRefresh),
		SettingsButton:  widget.NewButton("Settings", onSettings),
	}
	if !refreshVisible {
		f.RefreshButton.Hide()
	}
	left := container.NewHBox(f.StatusLabel)
	center := container.NewCenter(f.CountdownLabel)
	right := container.NewHBox(f.RefreshButton, f.SettingsButton)
	f.Container = container.NewBorder(nil, nil, left, right, center)
	return f
}
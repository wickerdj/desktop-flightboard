package ui

import "fyne.io/fyne/v2/widget"

// RefreshButton wraps a button whose visibility is configurable.
type RefreshButton struct {
	Button *widget.Button
}

// NewRefreshButton creates a refresh button. visible controls initial visibility.
func NewRefreshButton(onClick func(), visible bool) *RefreshButton {
	b := widget.NewButton("Refresh", onClick)
	rb := &RefreshButton{Button: b}
	if !visible {
		b.Hide()
	}
	return rb
}
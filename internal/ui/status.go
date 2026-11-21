package ui

import "fyne.io/fyne/v2/widget"

// StatusBar displays status/error messages.
type StatusBar struct {
	Label *widget.Label
}

// NewStatusBar creates a status bar.
func NewStatusBar() *StatusBar {
	return &StatusBar{Label: widget.NewLabel("")}
}

// SetStatus updates the displayed message.
func (s *StatusBar) SetStatus(msg string) {
	s.Label.SetText(msg)
}
package ui

import (
	"testing"

	"fyne.io/fyne/v2/test"
)

func TestStatusBarSetStatus(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	sb := NewStatusBar()
	sb.SetStatus("ok")
	if sb.Label.Text != "ok" {
		t.Fatalf("expected ok, got %s", sb.Label.Text)
	}
}
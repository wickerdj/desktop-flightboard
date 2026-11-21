package ui

import (
	"testing"

	"fyne.io/fyne/v2/test"
)

func TestRefreshButtonVisibility(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	rb := NewRefreshButton(func() {}, false)
	if rb.Button.Visible() {
		t.Fatal("expected hidden when visible=false")
	}
	rb2 := NewRefreshButton(func() {}, true)
	if !rb2.Button.Visible() {
		t.Fatal("expected visible when visible=true")
	}
}
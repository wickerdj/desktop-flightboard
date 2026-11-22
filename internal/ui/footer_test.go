package ui

import (
	"testing"

	"fyne.io/fyne/v2/test"
)

func TestNewFooterCreatesContainer(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	f := NewFooter(true, func() {}, func() {})
	if f == nil || f.Container == nil {
		t.Fatal("expected footer container")
	}
}

func TestFooterRefreshVisibility(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	f := NewFooter(false, func() {}, func() {})
	if f.RefreshButton.Visible() {
		t.Fatal("expected refresh button hidden")
	}
}

func TestFooterLabelsAssignable(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	f := NewFooter(true, func() {}, func() {})
	f.StatusLabel.SetText("status")
	f.CountdownLabel.SetText("count")
	if f.StatusLabel.Text != "status" || f.CountdownLabel.Text != "count" {
		t.Fatal("labels not assignable")
	}
}
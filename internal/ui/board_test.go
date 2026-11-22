package ui

import (
	"testing"

	"fyne.io/fyne/v2/test"
)

func TestNewBoardDoesNotPanic(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	w := app.NewWindow("test")
	b := NewBoard(w)
	if b == nil {
		t.Fatal("expected board")
	}
}

func TestBoardHasHeaderRow(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	w := app.NewWindow("test")
	b := NewBoard(w)
	if !b.Table.ShowHeaderRow {
		t.Fatal("expected header row enabled")
	}
}
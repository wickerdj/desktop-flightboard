package app

import (
	"testing"

	"fyne.io/fyne/v2/test"
)

func TestNewCreatesWindow(t *testing.T) {
	test.NewApp()
	a, w := New()
	if a == nil || w == nil {
		t.Fatal("expected app and window")
	}
}
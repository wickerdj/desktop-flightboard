package ui

import (
	"image/color"
	"testing"

	"github.com/wick/desktop-flightboard/internal/domain"
)

func TestBoardCellText(t *testing.T) {
	v := 12.5
	f := domain.Flight{Callsign: "UAL1", BaroAltitude: &v, Velocity: nil, TrueTrack: nil, VerticalRate: nil}
	cases := []struct {
		col  int
		want string
	}{
		{0, "UAL1"},
		{1, "12"},
		{2, "n/a"},
		{3, "n/a"},
		{4, ""},
	}
	for _, c := range cases {
		if got := boardCellText(f, c.col); got != c.want {
			t.Errorf("col %d: got %q want %q", c.col, got, c.want)
		}
	}
}

func TestRowBackgroundColor(t *testing.T) {
	if got := rowBackgroundColor(true); got != color.White {
		t.Errorf("on-ground: got %v want white", got)
	}
	want := color.RGBA{R: 173, G: 216, B: 230, A: 255}
	if got := rowBackgroundColor(false); got != want {
		t.Errorf("airborne: got %v want %v", got, want)
	}
}
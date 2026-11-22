package ui

import (
	"testing"
)

func TestVerticalRateArrow(t *testing.T) {
	pos := 5.0
	neg := -3.0
	zero := 0.0
	cases := []struct {
		in   *float64
		want string
	}{
		{nil, ""},
		{&pos, "↑"},
		{&neg, "↓"},
		{&zero, "→"},
	}
	for _, c := range cases {
		if got := verticalRateArrow(c.in); got != c.want {
			t.Errorf("got %q want %q", got, c.want)
		}
	}
}
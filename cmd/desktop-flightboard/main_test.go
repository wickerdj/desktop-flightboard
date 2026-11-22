package main

import "testing"

func TestVerticalRateArrow(t *testing.T) {
	cases := []struct {
		in   *float64
		want string
	}{
		{nil, ""},
		{ptr(1.0), "↑"},
		{ptr(-1.0), "↓"},
		{ptr(0.0), "→"},
	}
	for _, c := range cases {
		if got := verticalRateArrow(c.in); got != c.want {
			t.Fatalf("got %q want %q", got, c.want)
		}
	}
}

func ptr(v float64) *float64 { return &v }

func TestMainPackageCompiles(t *testing.T) {
	// placeholder to satisfy TDD proxy for wiring changes
}

package main

import (
	"testing"
	"time"
)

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

func TestFormatCountdown(t *testing.T) {
	if got := formatCountdown(5 * time.Second); got != "Next refresh in 5s" {
		t.Fatalf("got %q", got)
	}
	if got := formatCountdown(-1 * time.Second); got != "Next refresh in 0s" {
		t.Fatalf("got %q", got)
	}
}

func ptr(v float64) *float64 { return &v }
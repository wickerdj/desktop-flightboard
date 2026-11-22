package main

import (
	"errors"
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

func TestFormatUpdateStatus(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	if got := formatUpdateStatus(now, 7); got != "Updated 03:04:05: 7 flights" {
		t.Fatalf("got %q", got)
	}
}

func TestFormatRefreshError(t *testing.T) {
	err := errors.New("boom")
	if got := formatRefreshError(err); got != "Error: boom" {
		t.Fatalf("got %q", got)
	}
}

func TestShouldBoldVerticalRate(t *testing.T) {
	if !shouldBoldVerticalRate(4) {
		t.Fatal("column 4 should be bold")
	}
	for _, c := range []int{0, 1, 2, 3, 5} {
		if shouldBoldVerticalRate(c) {
			t.Fatalf("column %d should not be bold", c)
		}
	}
}

func ptr(v float64) *float64 { return &v }
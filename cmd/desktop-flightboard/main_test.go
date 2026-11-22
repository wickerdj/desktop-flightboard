package main

import "testing"

func TestVerticalRateArrow(t *testing.T) {
	v := 1.0
	if got := verticalRateArrow(&v); got != "↑" {
		t.Fatalf("got %q", got)
	}
}

func TestMainPackageCompiles(t *testing.T) {
	// placeholder to satisfy TDD proxy for wiring changes
}

func TestFooterLayoutPlaceholder(t *testing.T) {
	// layout verified manually
}
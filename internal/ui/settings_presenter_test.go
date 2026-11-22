package ui

import (
	"testing"

	"github.com/wick/desktop-flightboard/internal/config"
)

func TestParseSettings(t *testing.T) {
	base := config.Settings{CenterLat: 1, CenterLon: 2, RadiusMiles: 3, RefreshButtonVisible: false, LogLevel: "info"}
	got := parseSettings(base, "4.5", "-9.25", "10", true, "debug")
	if got.CenterLat != 4.5 || got.CenterLon != -9.25 || got.RadiusMiles != 10 {
		t.Fatalf("numeric parse wrong: %+v", got)
	}
	if !got.RefreshButtonVisible {
		t.Fatal("refresh visible not set")
	}
	if got.LogLevel != "debug" {
		t.Fatalf("log level: %s", got.LogLevel)
	}
}
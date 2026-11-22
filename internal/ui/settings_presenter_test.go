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

func TestParseSettingsInvalidKeepsBase(t *testing.T) {
	base := config.Settings{CenterLat: 1, CenterLon: 2, RadiusMiles: 3, RefreshButtonVisible: true, LogLevel: "info"}
	got := parseSettings(base, "bad", "bad", "bad", false, "")
	if got.CenterLat != 1 || got.CenterLon != 2 || got.RadiusMiles != 3 {
		t.Fatalf("invalid input should keep base: %+v", got)
	}
	if got.RefreshButtonVisible {
		t.Fatal("refresh visible should be false")
	}
	if got.LogLevel != "info" {
		t.Fatalf("empty log level should keep base: %s", got.LogLevel)
	}
}
package ui

import (
	"strconv"

	"github.com/wick/desktop-flightboard/internal/config"
)

// ParseSettings is the exported form of parseSettings.
func ParseSettings(base config.Settings, latText, lonText, radiusText string, refreshVisible bool, logLevel string) config.Settings {
	return parseSettings(base, latText, lonText, radiusText, refreshVisible, logLevel)
}

// parseSettings applies form field values onto a base settings value.
func parseSettings(base config.Settings, latText, lonText, radiusText string, refreshVisible bool, logLevel string) config.Settings {
	ns := base
	if lat, err := strconv.ParseFloat(latText, 64); err == nil {
		ns.CenterLat = lat
	}
	if lon, err := strconv.ParseFloat(lonText, 64); err == nil {
		ns.CenterLon = lon
	}
	if r, err := strconv.Atoi(radiusText); err == nil {
		ns.RadiusMiles = r
	}
	ns.RefreshButtonVisible = refreshVisible
	if logLevel != "" {
		ns.LogLevel = logLevel
	}
	return ns
}
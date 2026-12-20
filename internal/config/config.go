package config

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// AuthMode indicates whether OpenSky credentials are available.
type AuthMode int

const (
	AuthAnonymous AuthMode = iota
	Authenticated
)

// Settings holds user-configurable (non-secret) configuration.
type Settings struct {
	CenterLat            float64       `json:"center_lat"`
	CenterLon            float64       `json:"center_lon"`
	RadiusMiles          int           `json:"radius_miles"`
	PollInterval         time.Duration `json:"poll_interval_ns"`
	RefreshButtonVisible bool          `json:"refresh_button_visible"`
	LogLevel             string        `json:"log_level"`
	LogFilePath          string        `json:"log_file_path"`
}

// Default returns sensible defaults (St. Louis, 10 mi, 10 min).
func Default() Settings {
	return Settings{
		CenterLat:            38.6270,
		CenterLon:            -90.1994,
		RadiusMiles:          10,
		PollInterval:         10 * time.Minute,
		RefreshButtonVisible: true,
		LogLevel:             "info",
		LogFilePath:          "desktop-flightboard.log",
	}
}

// Load reads settings from a JSON file. Returns defaults if file missing.
func Load(path string) (Settings, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return Default(), nil
		}
		return Settings{}, err
	}
	var s Settings
	if err := json.Unmarshal(data, &s); err != nil {
		return Settings{}, err
	}
	return s, nil
}

// Save writes settings to a JSON file.
func Save(path string, s Settings) error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// Validate checks settings constraints.
func (s Settings) Validate() error {
	if s.RadiusMiles <= 0 {
		return fmt.Errorf("radius must be > 0")
	}
	if s.PollInterval < 10*time.Second {
		return fmt.Errorf("poll interval must be >= 10s")
	}
	switch s.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("invalid log level: %s", s.LogLevel)
	}
	return nil
}

// ResolveAuthMode detects auth mode from env vars.
func ResolveAuthMode() AuthMode {
	if os.Getenv("OPENSKY_CLIENT_ID") != "" && os.Getenv("OPENSKY_CLIENT_SECRET") != "" {
		return Authenticated
	}
	return AuthAnonymous
}
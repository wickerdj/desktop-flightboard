package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestConfigRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	c := Default()
	c.CenterLat = 38.6
	c.CenterLon = -90.5
	c.RadiusMiles = 15
	if err := Save(path, c); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.CenterLat != 38.6 || got.RadiusMiles != 15 {
		t.Fatalf("mismatch: %+v", got)
	}
}

func TestConfigDefaults(t *testing.T) {
	c := Default()
	if c.PollInterval != 10*time.Minute {
		t.Fatalf("poll interval: %v", c.PollInterval)
	}
	if c.RadiusMiles != 10 {
		t.Fatalf("radius: %d", c.RadiusMiles)
	}
	if !c.RefreshButtonVisible {
		t.Fatal("refresh button should be visible by default")
	}
}

func TestResolveAuthMode(t *testing.T) {
	os.Unsetenv("OPENSKY_CLIENT_ID")
	os.Unsetenv("OPENSKY_CLIENT_SECRET")
	if ResolveAuthMode() != AuthAnonymous {
		t.Fatal("expected anonymous")
	}
	os.Setenv("OPENSKY_CLIENT_ID", "id")
	os.Setenv("OPENSKY_CLIENT_SECRET", "sec")
	defer os.Unsetenv("OPENSKY_CLIENT_ID")
	defer os.Unsetenv("OPENSKY_CLIENT_SECRET")
	if ResolveAuthMode() != Authenticated {
		t.Fatal("expected authenticated")
	}
}

func TestValidate(t *testing.T) {
	c := Default()
	c.RadiusMiles = 0
	if err := c.Validate(); err == nil {
		t.Fatal("expected error for zero radius")
	}
	c = Default()
	c.PollInterval = 5 * time.Second
	if err := c.Validate(); err == nil {
		t.Fatal("expected error for interval < 10s")
	}
}
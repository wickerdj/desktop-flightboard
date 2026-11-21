package cache

import (
	"testing"
	"time"

	"github.com/wick/desktop-flightboard/internal/domain"
)

func TestCachePutGet(t *testing.T) {
	c := New(1 * time.Minute)
	f := domain.Flight{ICAO24: "abc", Callsign: "UAL"}
	c.Put(f)
	got, ok := c.Get("abc")
	if !ok {
		t.Fatal("expected found")
	}
	if got.Callsign != "UAL" {
		t.Fatalf("got %s", got.Callsign)
	}
}

func TestCacheExpires(t *testing.T) {
	c := New(1 * time.Millisecond)
	c.Put(domain.Flight{ICAO24: "abc"})
	time.Sleep(5 * time.Millisecond)
	if _, ok := c.Get("abc"); ok {
		t.Fatal("expected expired")
	}
}

func TestCacheList(t *testing.T) {
	c := New(1 * time.Minute)
	c.Put(domain.Flight{ICAO24: "a"})
	c.Put(domain.Flight{ICAO24: "b"})
	if len(c.List()) != 2 {
		t.Fatalf("expected 2, got %d", len(c.List()))
	}
}
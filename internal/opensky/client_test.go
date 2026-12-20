package opensky

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/wick/desktop-flightboard/internal/domain"
)

func TestClientStatesParsesResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := map[string]any{
			"time": 1700000000,
			"states": [][]any{
				{"abc123", "UAL123  ", "United States", 1700000000, 1700000000, -90.5, 38.6, 10000.0, false, 250.0, 90.0, 5.0, nil, 10100.0, "1234", false, 0, 4},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	c := NewClient(srv.URL, NewTokenManager("", "", ""))
	flights, err := c.States(context.Background(), 38.6, -90.5, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(flights) != 1 {
		t.Fatalf("expected 1 flight, got %d", len(flights))
	}
	f := flights[0]
	if f.ICAO24 != "abc123" {
		t.Fatalf("icao24: %s", f.ICAO24)
	}
	if f.Callsign != "UAL123" {
		t.Fatalf("callsign: %q", f.Callsign)
	}
	if f.Category != 4 {
		t.Fatalf("category: %d", f.Category)
	}
	_ = domain.Flight{}
}

func TestClientStatesHandlesMissingExtendedFields(t *testing.T) {
	// OpenSky returns 17 fields unless extended=1 is requested.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := map[string]any{
			"time": 1700000000,
			"states": [][]any{
				{"abc123", "UAL123  ", "United States", 1700000000, 1700000000, -90.5, 38.6, 10000.0, false, 250.0, 90.0, 5.0, nil, 10100.0, "1234", false, 0},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	c := NewClient(srv.URL, NewTokenManager("", "", ""))
	flights, err := c.States(context.Background(), 38.6, -90.5, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(flights) != 1 {
		t.Fatalf("expected 1 flight, got %d", len(flights))
	}
	if flights[0].Category != 0 {
		t.Fatalf("expected category 0, got %d", flights[0].Category)
	}
}
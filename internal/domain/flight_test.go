package domain

import "testing"

func TestFlightZeroValueIsSafe(t *testing.T) {
	var f Flight
	if f.Callsign != "" {
		t.Fatalf("expected empty callsign, got %q", f.Callsign)
	}
	if f.OnGround {
		t.Fatal("expected OnGround false by default")
	}
}
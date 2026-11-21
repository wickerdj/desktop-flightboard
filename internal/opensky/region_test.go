package opensky

import "testing"

func TestBoundingBox(t *testing.T) {
	minLat, maxLat, minLon, maxLon := BoundingBox(38.6, -90.5, 10)
	if maxLat-minLat < 0.2 || maxLat-minLat > 0.4 {
		t.Fatalf("lat span unexpected: %f", maxLat-minLat)
	}
	if maxLon-minLon <= 0 {
		t.Fatal("lon span must be positive")
	}
	// center should be within box
	if !(minLat <= 38.6 && 38.6 <= maxLat) {
		t.Fatal("center lat outside box")
	}
	if !(minLon <= -90.5 && -90.5 <= maxLon) {
		t.Fatal("center lon outside box")
	}
}
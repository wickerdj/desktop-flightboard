package opensky

import "math"

// BoundingBox returns a lat/lon bounding box for a radius (miles) around a point.
func BoundingBox(lat, lon, radiusMiles float64) (minLat, maxLat, minLon, maxLon float64) {
	degLat := radiusMiles / 69.0
	degLon := radiusMiles / (69.0 * math.Cos(lat*math.Pi/180.0))
	if degLon < 0 {
		degLon = -degLon
	}
	return lat - degLat, lat + degLat, lon - degLon, lon + degLon
}
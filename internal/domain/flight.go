package domain

// Flight is a provider-agnostic view of an aircraft state vector.
type Flight struct {
	ICAO24       string
	Callsign     string
	OriginCountry string
	Longitude    *float64
	Latitude     *float64
	BaroAltitude *float64
	OnGround     bool
	Velocity     *float64
	TrueTrack    *float64
	VerticalRate *float64
	Squawk       string
	Category     int
	LastContact  int64
	LastPosition int64
}
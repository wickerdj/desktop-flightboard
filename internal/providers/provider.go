package providers

import (
	"context"

	"github.com/wick/desktop-flightboard/internal/domain"
)

// FlightProvider is the abstraction over any flight data source.
type FlightProvider interface {
	Name() string
	States(ctx context.Context, lat, lon, radiusMiles float64) ([]domain.Flight, error)
}

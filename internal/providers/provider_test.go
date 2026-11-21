package providers

import (
	"context"
	"testing"

	"github.com/wick/desktop-flightboard/internal/domain"
)

type mockProvider struct{}

func (mockProvider) Name() string { return "mock" }

func (mockProvider) States(_ context.Context, _, _, _ float64) ([]domain.Flight, error) {
	return nil, nil
}

func TestMockImplementsFlightProvider(t *testing.T) {
	var _ FlightProvider = mockProvider{}
}
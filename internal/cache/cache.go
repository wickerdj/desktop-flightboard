package cache

import (
	"sync"
	"time"

	"github.com/wick/desktop-flightboard/internal/domain"
)

type entry struct {
	flight domain.Flight
	expiry time.Time
}

// Store is an in-memory TTL cache keyed by ICAO24.
type Store struct {
	ttl   time.Duration
	mu    sync.RWMutex
	items map[string]entry
}

// New creates a store with the given TTL.
func New(ttl time.Duration) *Store {
	return &Store{ttl: ttl, items: make(map[string]entry)}
}

// Put stores/updates a flight.
func (s *Store) Put(f domain.Flight) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items[f.ICAO24] = entry{flight: f, expiry: time.Now().Add(s.ttl)}
}

// Get returns a flight if present and not expired.
func (s *Store) Get(key string) (domain.Flight, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.items[key]
	if !ok || time.Now().After(e.expiry) {
		return domain.Flight{}, false
	}
	return e.flight, true
}

// List returns all non-expired flights.
func (s *Store) List() []domain.Flight {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]domain.Flight, 0, len(s.items))
	now := time.Now()
	for _, e := range s.items {
		if now.Before(e.expiry) {
			out = append(out, e.flight)
		}
	}
	return out
}
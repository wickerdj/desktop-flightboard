package poller

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func TestPollerTicks(t *testing.T) {
	var count atomic.Int32
	p := New(10*time.Millisecond, func(ctx context.Context) error {
		count.Add(1)
		return nil
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	p.Start(ctx)
	time.Sleep(35 * time.Millisecond)
	p.Stop()
	if count.Load() < 2 {
		t.Fatalf("expected at least 2 ticks, got %d", count.Load())
	}
}

func TestPollerStopsGracefully(t *testing.T) {
	p := New(1 * time.Hour, func(ctx context.Context) error { return nil })
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	p.Start(ctx)
	done := make(chan struct{})
	go func() { p.Stop(); close(done) }()
	select {
	case <-done:
	case <-time.After(1 * time.Second):
		t.Fatal("stop did not return")
	}
}
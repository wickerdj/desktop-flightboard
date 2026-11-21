package poller

import (
	"context"
	"time"
)

// Poller runs a function on a fixed interval until stopped.
type Poller struct {
	interval time.Duration
	fn       func(ctx context.Context) error

	cancel context.CancelFunc
	done   chan struct{}
}

// New creates a poller.
func New(interval time.Duration, fn func(ctx context.Context) error) *Poller {
	return &Poller{interval: interval, fn: fn}
}

// Start begins polling. The function runs immediately, then on each tick.
func (p *Poller) Start(ctx context.Context) {
	ctx, cancel := context.WithCancel(ctx)
	p.cancel = cancel
	p.done = make(chan struct{})
	go func() {
		defer close(p.done)
		_ = p.fn(ctx)
		ticker := time.NewTicker(p.interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				_ = p.fn(ctx)
			}
		}
	}()
}

// Stop cancels polling and waits for the goroutine to finish.
func (p *Poller) Stop() {
	if p.cancel != nil {
		p.cancel()
	}
	if p.done != nil {
		<-p.done
	}
}
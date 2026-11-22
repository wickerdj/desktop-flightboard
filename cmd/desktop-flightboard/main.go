package main

import (
	"context"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/wick/desktop-flightboard/internal/cache"
	"github.com/wick/desktop-flightboard/internal/config"
	"github.com/wick/desktop-flightboard/internal/domain"
	"github.com/wick/desktop-flightboard/internal/logging"
	"github.com/wick/desktop-flightboard/internal/opensky"
	"github.com/wick/desktop-flightboard/internal/poller"
)

type appState struct {
	mu          sync.Mutex
	flights     []domain.Flight
	status      string
	countdown   string
	cfg         config.Settings
	store       *cache.Store // not actually used as pointer; keep for compat
	nextRefresh time.Time
	nextMu      sync.Mutex
}

func main() {
	cfg, err := config.Load("config.json")
	if err != nil {
		fmt.Println("config load error:", err)
		os.Exit(1)
	}
	if err := cfg.Validate(); err != nil {
		fmt.Println("config invalid:", err)
		os.Exit(1)
	}

	logger, closeLog, err := logging.Init(cfg.LogLevel, cfg.LogFilePath)
	if err != nil {
		fmt.Println("log init error:", err)
		os.Exit(1)
	}
	defer closeLog()
	_ = logger

	tm := opensky.NewTokenManager(os.Getenv("OPENSKY_CLIENT_ID"), os.Getenv("OPENSKY_CLIENT_SECRET"), "")
	client := opensky.NewClient("", tm)
	store := cache.New(cfg.PollInterval)

	state := &appState{cfg: cfg, status: "Starting...", countdown: "", nextRefresh: time.Now().Add(cfg.PollInterval)}

	refreshFn := func() {
		flights, err := client.States(context.Background(), cfg.CenterLat, cfg.CenterLon, float64(cfg.RadiusMiles))
		if err != nil {
			mygo.RunOnMain(func() {
				state.mu.Lock()
				state.status = "Error: " + err.Error()
				state.mu.Unlock()
			})
			return
		}
		for _, f := range flights {
			store.Put(f)
		}
		mygo.RunOnMain(func() {
			state.mu.Lock()
			state.flights = store.List()
			state.status = fmt.Sprintf("Updated %s: %d flights", time.Now().Format("15:04:05"), len(flights))
			state.mu.Unlock()
			state.nextMu.Lock()
			state.nextRefresh = time.Now().Add(cfg.PollInterval)
			state.nextMu.Unlock()
		})
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				state.nextMu.Lock()
				rem := time.Until(state.nextRefresh)
				state.nextMu.Unlock()
				if rem < 0 {
					rem = 0
				}
				mygo.RunOnMain(func() {
					state.mu.Lock()
					state.countdown = fmt.Sprintf("Next refresh in %ds", int(rem.Seconds()))
					state.mu.Unlock()
				})
			}
		}
	}()

	p := poller.New(cfg.PollInterval, func(ctx context.Context) error {
		refreshFn()
		return nil
	})
	p.Start(ctx)

	view := func(c *ui.Context) {
		state.mu.Lock()
		flights := append([]domain.Flight(nil), state.flights...)
		status := state.status
		countdown := state.countdown
		state.mu.Unlock()

		ui.Column(c).Fill().Gap(8).Children(func() {
			ui.Row(c).Gap(8).Children(func() {
				ui.Text(c, status)
				ui.Text(c, countdown)
				if ui.PrimaryButton(c, "Refresh").Clicked() {
					go refreshFn()
				}
			})
			cols := []ui.TableColumn{
				{Title: "Callsign"},
				{Title: "Altitude (meters)", Width: 120},
				{Title: "Speed (m/s)", Width: 95},
				{Title: "Heading (degrees)", Width: 135},
				{Title: "Vertical Rate", Width: 100},
			}
			ui.Table(c, nil, cols, len(flights), func(row, col int) {
				switch col {
				case 0:
					ui.Text(c, flights[row].Callsign).SingleLine()
				case 1:
					if flights[row].BaroAltitude != nil {
						ui.Text(c, fmt.Sprintf("%.0f", *flights[row].BaroAltitude)).SingleLine()
					} else {
						ui.Text(c, "n/a").SingleLine()
					}
				case 2:
					if flights[row].Velocity != nil {
						ui.Text(c, fmt.Sprintf("%.0f", *flights[row].Velocity)).SingleLine()
					} else {
						ui.Text(c, "n/a").SingleLine()
					}
				case 3:
					if flights[row].TrueTrack != nil {
						ui.Text(c, fmt.Sprintf("%.0f", *flights[row].TrueTrack)).SingleLine()
					} else {
						ui.Text(c, "n/a").SingleLine()
					}
				case 4:
					ui.Text(c, verticalRateArrow(flights[row].VerticalRate)).SingleLine()
				}
			}).Grow(1)
		})
	}

	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Desktop Flightboard",
			Width:   900,
			Height:  600,
			Content: ui.View(func(c *ui.Context) { view(c) }),
		})
	})
	if err := mygo.App.Run(); err != nil {
		fmt.Println("run error:", err)
		os.Exit(1)
	}

	p.Stop()
	cancel()
}

func verticalRateArrow(v *float64) string {
	if v == nil {
		return ""
	}
	if *v > 0 {
		return "↑"
	}
	if *v < 0 {
		return "↓"
	}
	return "→"
}
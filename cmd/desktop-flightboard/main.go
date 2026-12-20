package main

import (
	"context"
	"fmt"
	"os"
	"strconv"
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
	pres "github.com/wick/desktop-flightboard/internal/ui"
)

type appState struct {
	mu          sync.Mutex
	flights     []domain.Flight
	status      string
	countdown   string
	cfg         config.Settings
	store       *cache.Store
	nextRefresh time.Time
	nextMu      sync.Mutex

	showSettings bool
	setLat       string
	setLon       string
	setRadius    string
	setRefresh   bool
	setLogLevel  string

	showDetail bool
	detail     domain.Flight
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

	var appWindow *mygo.Window

	state := &appState{
		cfg:         cfg,
		status:      "Starting...",
		store:       store,
		nextRefresh: time.Now().Add(cfg.PollInterval),
		setLat:      fmt.Sprintf("%f", cfg.CenterLat),
		setLon:      fmt.Sprintf("%f", cfg.CenterLon),
		setRadius:   strconv.Itoa(cfg.RadiusMiles),
		setRefresh:  cfg.RefreshButtonVisible,
		setLogLevel: cfg.LogLevel,
	}

	refreshFn := func() {
		flights, err := client.States(context.Background(), cfg.CenterLat, cfg.CenterLon, float64(cfg.RadiusMiles))
		if err != nil {
			mygo.RunOnMain(func() {
				state.mu.Lock()
				state.status = formatRefreshError(err)
				state.mu.Unlock()
				if appWindow != nil {
					appWindow.Invalidate()
				}
			})
			return
		}
		for _, f := range flights {
			store.Put(f)
		}
		mygo.RunOnMain(func() {
			state.mu.Lock()
			state.flights = store.List()
			state.status = formatUpdateStatus(time.Now(), len(flights))
			state.mu.Unlock()
			state.nextMu.Lock()
			state.nextRefresh = time.Now().Add(cfg.PollInterval)
			state.nextMu.Unlock()
			if appWindow != nil {
				appWindow.Invalidate()
			}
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
					state.countdown = formatCountdown(rem)
					state.mu.Unlock()
					if appWindow != nil {
						appWindow.Invalidate()
					}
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
		cfg := state.cfg
		showSettings := state.showSettings
		showDetail := state.showDetail
		detail := state.detail
		state.mu.Unlock()

		ui.Column(c).Fill().Gap(8).Children(func() {
			cols := []ui.TableColumn{
				{Title: "Callsign"},
				{Title: "Altitude (meters)", Width: 120},
				{Title: "Speed (m/s)", Width: 95},
				{Title: "Heading (degrees)", Width: 135},
				{Title: "Vertical Rate", Width: 100},
			}
			ui.Table(c, nil, cols, len(flights), func(row, col int) {
				var txt string
				switch col {
				case 0:
					txt = flights[row].Callsign
				case 1:
					if flights[row].BaroAltitude != nil {
						txt = fmt.Sprintf("%.0f", *flights[row].BaroAltitude)
					} else {
						txt = "n/a"
					}
				case 2:
					if flights[row].Velocity != nil {
						txt = fmt.Sprintf("%.0f", *flights[row].Velocity)
					} else {
						txt = "n/a"
					}
				case 3:
					if flights[row].TrueTrack != nil {
						txt = fmt.Sprintf("%.0f", *flights[row].TrueTrack)
					} else {
						txt = "n/a"
					}
				case 4:
					txt = pres.VerticalRateArrow(flights[row].VerticalRate)
				}
				el := ui.Text(c, txt).SingleLine().Fill()
				if shouldBoldVerticalRate(col) {
					el.Bold().TextAlign(ui.Center)
				}
				if !flights[row].OnGround {
					el.Background(ui.RGBA(173, 216, 230, 255))
				} else {
					el.Background(ui.RGBA(255, 255, 255, 255))
				}
				_ = el
			}).Grow(1)

			ui.Row(c).Gap(8).Justify(ui.SpaceBetween).Padding(0, 0, 5, 0).Children(func() {
				ui.Text(c, status).Padding(0, 0, 0, 5)
				ui.Text(c, countdown)
				ui.Row(c).Gap(8).Padding(0, 5, 0, 0).Children(func() {
					if ui.PrimaryButton(c, "Refresh").Clicked() {
						go refreshFn()
					}
					if ui.Button(c, "Settings").Clicked() {
						mygo.RunOnMain(func() { state.mu.Lock(); state.showSettings = true; state.mu.Unlock(); if appWindow != nil { appWindow.Invalidate() } })
					}
				})
			})
		})

		// detail modal
		ui.Modal(c, &showDetail, func() {
			ui.Text(c, pres.FormatDetail(detail)).SingleLine()
			if ui.Button(c, "Close").Clicked() {
				mygo.RunOnMain(func() { state.mu.Lock(); state.showDetail = false; state.mu.Unlock(); if appWindow != nil { appWindow.Invalidate() } })
			}
		})
		_ = showDetail

		// settings modal
		ui.Modal(c, &showSettings, func() {
			ui.Text(c, "Settings").Bold()
			ui.Text(c, "Center latitude")
			ui.TextInput(c, &state.setLat)
			ui.Text(c, "Center longitude")
			ui.TextInput(c, &state.setLon)
			ui.Text(c, "Radius (miles)")
			ui.TextInput(c, &state.setRadius)
			ui.Checkbox(c, &state.setRefresh, "Show refresh button")
			ui.Text(c, "Log level")
			ui.TextInput(c, &state.setLogLevel)
			ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
				if ui.Button(c, "Cancel").Clicked() {
					mygo.RunOnMain(func() { state.mu.Lock(); state.showSettings = false; state.mu.Unlock(); if appWindow != nil { appWindow.Invalidate() } })
				}
				if ui.PrimaryButton(c, "Save").Clicked() {
					ns := pres.ParseSettings(cfg, state.setLat, state.setLon, state.setRadius, state.setRefresh, state.setLogLevel)
					mygo.RunOnMain(func() {
						state.mu.Lock()
						state.cfg = ns
						state.showSettings = false
						state.mu.Unlock()
						if appWindow != nil {
							appWindow.Invalidate()
						}
					})
					_ = config.Save("config.json", ns)
				}
			})
		})
		_ = cfg
	}

	mygo.App.WhenReady(func() {
		appWindow = mygo.NewWindow(mygo.WindowOptions{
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

// formatUpdateStatus formats the success status message.
func formatUpdateStatus(now time.Time, count int) string {
	return fmt.Sprintf("Updated %s: %d flights", now.Format("15:04:05"), count)
}

// formatRefreshError formats an error status message.
func formatRefreshError(err error) string {
	return "Error: " + err.Error()
}

// shouldBoldVerticalRate reports whether the given column is the vertical-rate column.
func shouldBoldVerticalRate(col int) bool {
	return col == 4
}

// formatCountdown formats remaining time until next refresh.
func formatCountdown(rem time.Duration) string {
	if rem < 0 {
		rem = 0
	}
	return fmt.Sprintf("Next refresh in %ds", int(rem.Seconds()))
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
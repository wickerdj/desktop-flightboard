package main

import (
	"context"
	"fmt"
	"os"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/wick/desktop-flightboard/internal/app"
	"github.com/wick/desktop-flightboard/internal/cache"
	"github.com/wick/desktop-flightboard/internal/config"
	"github.com/wick/desktop-flightboard/internal/logging"
	"github.com/wick/desktop-flightboard/internal/opensky"
	"github.com/wick/desktop-flightboard/internal/poller"
	"github.com/wick/desktop-flightboard/internal/ui"
)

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

	_, w := app.New()
	board := ui.NewBoard(w)
	status := ui.NewStatusBar()
	refresh := ui.NewRefreshButton(nil, cfg.RefreshButtonVisible)
	countdownLabel := widget.NewLabel("")

	var nextMu sync.Mutex
	nextRefresh := time.Now().Add(cfg.PollInterval)

	refreshFn := func() {
		flights, err := client.States(context.Background(), cfg.CenterLat, cfg.CenterLon, float64(cfg.RadiusMiles))
		if err != nil {
			fyne.Do(func() { status.SetStatus("Error: " + err.Error()) })
			return
		}
		for _, f := range flights {
			store.Put(f)
		}
		fyne.Do(func() {
			board.SetFlights(store.List())
			status.SetStatus(fmt.Sprintf("Updated %s: %d flights", time.Now().Format("15:04:05"), len(flights)))
		})
		nextMu.Lock()
		nextRefresh = time.Now().Add(cfg.PollInterval)
		nextMu.Unlock()
	}
	refresh.Button.OnTapped = refreshFn

	p := poller.New(cfg.PollInterval, func(ctx context.Context) error {
		refreshFn()
		return nil
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	p.Start(ctx)

	// countdown goroutine
	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				nextMu.Lock()
				rem := time.Until(nextRefresh)
				nextMu.Unlock()
				if rem < 0 {
					rem = 0
				}
				fyne.Do(func() {
					countdownLabel.SetText(fmt.Sprintf("Next refresh in %ds", int(rem.Seconds())))
				})
			}
		}
	}()

	// settings action
	settingsBtn := widget.NewButton("Settings", func() {
		ui.ShowSettings(w, cfg, func(ns config.Settings) {
			cfg = ns
			_ = config.Save("config.json", cfg)
			status.SetStatus("Settings saved")
		})
	})

	leftBox := container.NewHBox(status.Label)
	centerBox := container.NewCenter(countdownLabel)
	rightBox := container.NewHBox(refresh.Button, settingsBtn)
	footer := container.NewBorder(nil, nil, leftBox, rightBox, centerBox)
	w.SetContent(container.NewBorder(nil, footer, nil, nil, board.Container()))
	w.Resize(fyne.NewSize(900, 600))
	w.ShowAndRun()

	p.Stop()
	cancel()
}
package ui

import (
	"fmt"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"github.com/wick/desktop-flightboard/internal/config"
)

// ShowSettings opens a dialog to edit settings. onSave is called with updated settings on confirm.
func ShowSettings(parent fyne.Window, s config.Settings, onSave func(config.Settings)) {
	latEntry := widget.NewEntry()
	latEntry.SetText(fmt.Sprintf("%f", s.CenterLat))
	lonEntry := widget.NewEntry()
	lonEntry.SetText(fmt.Sprintf("%f", s.CenterLon))
	radiusEntry := widget.NewEntry()
	radiusEntry.SetText(strconv.Itoa(s.RadiusMiles))
	refreshCheck := widget.NewCheck("Show refresh button", nil)
	refreshCheck.SetChecked(s.RefreshButtonVisible)
	logLevelSelect := widget.NewSelect([]string{"debug", "info", "warn", "error"}, nil)
	logLevelSelect.SetSelected(s.LogLevel)
	if logLevelSelect.Selected == "" {
		logLevelSelect.SetSelected("info")
	}

	items := []*widget.FormItem{
		widget.NewFormItem("Center latitude", latEntry),
		widget.NewFormItem("Center longitude", lonEntry),
		widget.NewFormItem("Radius (miles)", radiusEntry),
		widget.NewFormItem("Refresh button", refreshCheck),
		widget.NewFormItem("Log level", logLevelSelect),
	}
	form := widget.NewForm(items...)

	d := dialog.NewCustomConfirm("Settings", "Save", "Cancel", form, func(ok bool) {
		if !ok {
			return
		}
		ns := parseSettings(s, latEntry.Text, lonEntry.Text, radiusEntry.Text, refreshCheck.Checked, logLevelSelect.Selected)
		onSave(ns)
	}, parent)
	d.Show()
}

// parseSettings applies form field values onto a base settings value.
func parseSettings(base config.Settings, latText, lonText, radiusText string, refreshVisible bool, logLevel string) config.Settings {
	ns := base
	if lat, err := strconv.ParseFloat(latText, 64); err == nil {
		ns.CenterLat = lat
	}
	if lon, err := strconv.ParseFloat(lonText, 64); err == nil {
		ns.CenterLon = lon
	}
	if r, err := strconv.Atoi(radiusText); err == nil {
		ns.RadiusMiles = r
	}
	ns.RefreshButtonVisible = refreshVisible
	if logLevel != "" {
		ns.LogLevel = logLevel
	}
	return ns
}
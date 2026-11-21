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
		lat, _ := strconv.ParseFloat(latEntry.Text, 64)
		lon, _ := strconv.ParseFloat(lonEntry.Text, 64)
		r, _ := strconv.Atoi(radiusEntry.Text)
		ns := s
		ns.CenterLat = lat
		ns.CenterLon = lon
		ns.RadiusMiles = r
		ns.RefreshButtonVisible = refreshCheck.Checked
		ns.LogLevel = logLevelSelect.Selected
		onSave(ns)
	}, parent)
	d.Show()
}
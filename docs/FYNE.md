# Fyne — Learning Guide

Fyne is a pure-Go, cross-platform GUI toolkit. No HTML/CSS/JS, no Chromium. Apps are built entirely in Go using `fyne.io/fyne/v2`.

## Concepts

- **App**: `app.New()` or `app.NewWithID(id)` creates an application. Holds settings, lifecycle.
- **Window**: `a.NewWindow(title)`; `w.SetContent(obj)` sets root canvas object; `w.ShowAndRun()` starts the event loop.
- **CanvasObject**: anything drawable. Widgets and containers implement it.
- **Widget**: interactive/display element (Label, Button, Entry, Table, Select, Check, Form).
- **Container**: lays out children (Border, VBox, HBox, GridWrap, Scroll).
- **Theme**: global styling via `app.Settings().SetTheme(...)`.
- **Binding**: `data/binding` links widget values to data sources for reactive updates.
- **Dialog**: modal windows (`dialog.ShowInformation`, `dialog.NewCustom`, `dialog.NewCustomConfirm`, file pickers).
- **Storage**: `storage` package for file URIs; `fyne.io/fyne/v2/storage`.

## Workflows

### Create a minimal app
```go
package main

import (
    "fyne.io/fyne/v2/app"
    "fyne.io/fyne/v2/widget"
)

func main() {
    a := app.New()
    w := a.NewWindow("Hello")
    w.SetContent(widget.NewLabel("Hello Fyne!"))
    w.ShowAndRun()
}
```

### Build and run
```bash
go mod init example.com/hello
go get fyne.io/fyne/v2
go run .
```

### Package for distribution
```bash
go install fyne.io/fyne/v2/cmd/fyne@latest
fyne package -os linux   # produces .tar.xz
fyne package -os windows # produces .exe installer
fyne package -os darwin  # produces .app
```

### Testing widgets headlessly
```go
import "fyne.io/fyne/v2/test"

func TestLabel(t *testing.T) {
    a := test.NewApp()
    defer a.Quit()
    w := a.NewWindow("test")
    // interact with widgets...
}
```

## Components

### Widgets
- `widget.NewLabel(text)` — text display.
- `widget.NewButton(label, onClick)` — clickable button.
- `widget.NewEntry()` / `NewPasswordEntry()` — text input.
- `widget.NewSelect(options, onChange)` — dropdown.
- `widget.NewCheck(label, onChange)` — checkbox.
- `widget.NewTable(lengthFn, createCell, updateCell)` — data table.
- `widget.NewForm(items...)` — form layout.
- `widget.NewCard(title, subtitle, content)` — card container.
- `widget.NewProgressBar()` / `NewProgressBarInfinite()`.
- `widget.NewSlider(min, max, onChange)`.
- `widget.NewRadioGroup(options, onChange)`.
- `widget.NewAccordion(items...)`.

### Containers
- `container.NewVBox(children...)` — vertical stack.
- `container.NewHBox(children...)` — horizontal row.
- `container.NewBorder(top, bottom, left, right, center)` — border layout.
- `container.NewGridWrap(cellSize, children...)` — grid.
- `container.NewScroll(content)` — scrollable.
- `container.NewCenter(content)`, `NewPadded(content)`.

### Dialogs
- `dialog.ShowInformation(title, msg, parent)`.
- `dialog.ShowError(err, parent)`.
- `dialog.NewCustom(title, dismiss, content, parent)`.
- `dialog.NewCustomConfirm(title, confirm, cancel, content, callback, parent)`.
- `dialog.NewFileOpen(callback, parent)`, `NewFileSave`.

### Data binding
```go
str := binding.NewString()
entry := widget.NewEntryWithData(str)
str.Set("hello")
```

## Table example
```go
t := widget.NewTable(
    func() (int, int) { return rows, cols },
    func() fyne.CanvasObject { return widget.NewLabel("") },
    func(id widget.TableCellID, o fyne.CanvasObject) {
        o.(*widget.Label).SetText(data[id.Row][id.Col])
    },
)
t.SetColumnWidth(0, 100)
t.SetRowHeight(-1, 24)
```

## Threading (critical)
- Fyne is not thread-safe for UI. All widget mutations from goroutines must be wrapped:
```go
fyne.Do(func() { label.SetText("updated") })
```
- The poller/UI pattern: background goroutine fetches data, then `fyne.Do` updates widgets.

## Sizing & layout tips
- Set explicit column widths and row heights for tables.
- Use `container.NewBorder` for app shell (top/bottom/left/right/center).
- Wrap long content in `container.NewScroll`.

## Packaging & deployment
- Requires an `Icon.png` in source dir.
- Linux needs dev headers (see docs/FYNE-SETUP.md).
- First Windows build can take ~10 min (CGO/OpenGL).

## Testing notes
- `test.NewApp()` provides a headless app; avoid `app.NewWithID` in tests (file watchers can hang).
- Use `test.Tap(button)` to simulate clicks.
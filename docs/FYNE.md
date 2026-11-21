# Fyne — Quick Reference

Fyne is a pure-Go, cross-platform GUI toolkit (no web runtime). Apps are built with Go code using `fyne.io/fyne/v2`.

## Core concepts
- `app.New()` / `app.NewWithID(id)` creates an app.
- `a.NewWindow(title)` creates a window; `w.SetContent(obj)` sets root.
- `w.ShowAndRun()` starts the event loop.
- Widgets: `widget.NewLabel`, `widget.NewButton`, `widget.NewTable`, `widget.NewEntry`, `widget.NewSelect`, `widget.NewCheck`.
- Containers: `container.NewBorder`, `container.NewVBox`, `container.NewHBox`, `container.NewGridWrap`.
- Dialogs: `dialog.NewCustom`, `dialog.NewCustomConfirm`.

## Threading
- All UI mutations must run on the main thread via `fyne.Do(func(){ ... })` or `fyne.DoAndWait`.
- Background goroutines (poller) must not touch widgets directly.

## Sizing
- `table.SetColumnWidth(col, width)`, `table.SetRowHeight(row, height)` (use -1 for default).
- Canvas objects expose `MinSize()`.

## Packaging
- `fyne package -os linux|windows|darwin`
- Requires an `Icon.png` in the source dir.

## Testing
- Use `fyne.io/fyne/v2/test` (`test.NewApp()`) for headless widget tests.
- Real `app.NewWithID` may hang in tests due to file watchers; avoid in unit tests.
package app

import (
	"math"

	"github.com/egoist/mygo"
)

// menusAppMenu installs the macOS application menu bar and Dock menu
// (menus_bar.go).
func (a *App) menusAppMenu() {
	a.menusAppMenuSync()
}

// menusTarget is BrowserWindow.getFocusedWindow(): the window the menu
// acts on, the main one when none has the focus.
func (a *App) menusTarget(w *mygo.Window) *mygo.Window {
	if w != nil && !w.IsDestroyed() {
		return w
	}
	if a.win != nil && !a.win.IsDestroyed() {
		return a.win
	}
	return nil
}

// menusTile is tileFocusedWindow: a half, all or the center of the work
// area of the display the window is on.
func menusTile(w *mygo.Window, mode string) {
	if w == nil {
		return
	}
	b := w.Bounds()
	wa := mygo.Screen.DisplayMatching(b).WorkArea
	hw, hh := wa.Width/2, wa.Height/2
	var r mygo.Rectangle
	switch mode {
	case "left":
		r = mygo.Rectangle{X: wa.X, Y: wa.Y, Width: hw, Height: wa.Height}
	case "right":
		r = mygo.Rectangle{X: wa.X + hw, Y: wa.Y, Width: wa.Width - hw, Height: wa.Height}
	case "top":
		r = mygo.Rectangle{X: wa.X, Y: wa.Y, Width: wa.Width, Height: hh}
	case "bottom":
		r = mygo.Rectangle{X: wa.X, Y: wa.Y + hh, Width: wa.Width, Height: wa.Height - hh}
	case "fill":
		r = wa
	case "center":
		r = mygo.Rectangle{
			X: wa.X + jsRound(float64(wa.Width-b.Width)/2), Y: wa.Y + jsRound(float64(wa.Height-b.Height)/2),
			Width: b.Width, Height: b.Height,
		}
	default:
		return
	}
	if w.IsMaximized() {
		w.Unmaximize()
	}
	w.SetBounds(r)
}

// menusMoveToDisplay is moveFocusedWindowToNextDisplay: the window keeps
// its size (clamped to the target's work area) and its relative place.
func menusMoveToDisplay(w *mygo.Window, dir int) {
	if w == nil {
		return
	}
	ds := mygo.Screen.Displays()
	if len(ds) < 2 {
		return
	}
	b := w.Bounds()
	cur := mygo.Screen.DisplayMatching(b)
	i := 0
	for j := range ds {
		if ds[j].ID == cur.ID {
			i = j
		}
	}
	n := len(ds)
	from, to := cur.WorkArea, ds[((i+dir)%n+n)%n].WorkArea
	width, height := min(b.Width, to.Width), min(b.Height, to.Height)
	rel := func(pos, start, span, size int) float64 {
		if span <= size {
			return 0
		}
		return math.Max(0, math.Min(1, float64(pos-start)/float64(span-size)))
	}
	rx, ry := rel(b.X, from.X, from.Width, b.Width), rel(b.Y, from.Y, from.Height, b.Height)
	x := to.X + jsRound(float64(max(0, to.Width-width))*rx)
	y := to.Y + jsRound(float64(max(0, to.Height-height))*ry)
	if w.IsMaximized() {
		w.Unmaximize()
	}
	w.SetBounds(mygo.Rectangle{X: x, Y: y, Width: width, Height: height})
}

// jsRound is Math.round: halves round up, also below zero.
func jsRound(v float64) int { return int(math.Floor(v + 0.5)) }

// menusCloseKey is ⌘W. In the main window it first closes what is open
// over the chat, the search or palette, then the right panel (T3Code's
// rightPanel.close), and only then the window.
func (a *App) menusCloseKey(w *mygo.Window) {
	if w = a.menusTarget(w); w == nil {
		return
	}
	if w != a.win {
		w.Close()
		return
	}
	a.update(func() {
		if !a.menusCloseInWindow() {
			w.Close()
		}
	})
}

// menusCloseInWindow closes the topmost layer ⌘W takes in the main
// window, reporting whether there was one.
func (a *App) menusCloseInWindow() bool {
	switch {
	case a.ps.open:
		a.ux18CloseSearch()
	case a.pal.open:
		a.closePalette()
	case a.current != "" && a.artS().open:
		a.artSetOpen(false)
	default:
		return false
	}
	return true
}

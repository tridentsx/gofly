package main

import (
	"kaijuengine.com/platform/hid"
)

// toggleFullscreen switches between a borderless window covering the
// monitor and the window size used before (F11 or -fullscreen).
func (g *game) toggleFullscreen() {
	w := g.host.Window
	if w.IsFullScreen() {
		width, height := g.windowed[0], g.windowed[1]
		if width <= 0 || height <= 0 {
			width, height, _, _ = initialGeometry(0, 0)
		}
		w.SetWindowed(width, height)
		return
	}
	g.windowed = [2]int{w.Width(), w.Height()}
	w.SetFullscreen()
}

// displayInput handles keys that work on every screen, before the menus
// and flight controls see them.
func (g *game) displayInput(kb *hid.Keyboard) {
	if kb.KeyDown(hid.KeyboardKeyF11) {
		g.toggleFullscreen()
	}
	w := g.host.Window
	if s := hudScale(displayScale(w), w.Width(), w.Height()); s != g.uiScale {
		g.applyUIScale(s)
	}
}

// applyUIScale resizes the flight HUD, wind panel, locator and menus.
func (g *game) applyUIScale(s float32) {
	g.uiScale = s
	g.settingsPanel.ui, g.controllerPanel.ui = s, s
	if g.hud != nil {
		layout := g.hud.Base().Layout()
		layout.SetOffset(16*s, 16*s)
		layout.SetPadding(12*s, 8*s, 12*s, 8*s)
		g.label.SetFontSize(18 * s)
	}
	g.marks.resize(s)
	if g.start != nil {
		g.start.lastWidth = 0 // redraw the menu and preview at the new scale
	}
}

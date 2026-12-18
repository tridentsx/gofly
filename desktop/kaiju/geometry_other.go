//go:build !windows

package main

import "kaijuengine.com/platform/windowing"

func nativeWindowIcon(*windowing.Window) bool { return false }

func enableDisplayScaling() {}

// initialGeometry opens at 1280x720 when no size is given. Kaiju creates the
// window before it can report the desktop size on these platforms.
func initialGeometry(w, h int) (int, int, int, int) {
	if w == 0 {
		return 1280, 720, -1, -1
	}
	return w, h, -1, -1
}

// displayScale uses Kaiju's desktop scale where it reports one (Linux).
func displayScale(w *windowing.Window) float32 { return w.DisplayScale() }

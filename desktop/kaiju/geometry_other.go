//go:build !windows

package main

import "kaijuengine.com/platform/windowing"

func nativeWindowIcon(*windowing.Window) bool { return false }

func enableDisplayScaling()                         {}
func initialGeometry(w, h int) (int, int, int, int) { return w, h, -1, -1 }

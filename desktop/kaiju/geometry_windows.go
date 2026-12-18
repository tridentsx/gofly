package main

import (
	"unsafe"

	"golang.org/x/sys/windows"
	"kaijuengine.com/platform/windowing"
)

var displayAPI = windows.NewLazySystemDLL("user32.dll")

// Opt out of Windows bitmap stretching before Kaiju creates any HWND.
func enableDisplayScaling() {
	setTaskbarIdentity()
	set := displayAPI.NewProc("SetProcessDpiAwarenessContext")
	if set.Find() == nil {
		const perMonitorV2 = ^uintptr(3) // DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 (-4)
		if ok, _, _ := set.Call(perMonitorV2); ok != 0 {
			return
		}
	}
	legacy := displayAPI.NewProc("SetProcessDPIAware")
	if legacy.Find() == nil {
		legacy.Call()
	}
}

func initialGeometry(w, h int) (int, int, int, int) {
	const getWorkArea = 0x30
	const overlappedWindow = 0x00CF0000 // same style as Kaiju's win32.New
	var area, frame windows.Rect
	fallback := func() (int, int, int, int) {
		if w == 0 {
			return 1280, 720, -1, -1
		}
		return w, h, -1, -1
	}
	ok, _, _ := displayAPI.NewProc("SystemParametersInfoW").Call(getWorkArea, 0, uintptr(unsafe.Pointer(&area)), 0)
	if ok == 0 {
		return fallback()
	}
	ok, _, _ = displayAPI.NewProc("AdjustWindowRectEx").Call(uintptr(unsafe.Pointer(&frame)), overlappedWindow, 0, 0)
	if ok == 0 {
		return fallback()
	}
	areaW, areaH := int(area.Right-area.Left), int(area.Bottom-area.Top)
	frameW, frameH := int(frame.Right-frame.Left), int(frame.Bottom-frame.Top)
	if w == 0 {
		w, h = defaultSize(areaW-frameW, areaH-frameH)
	}
	return fitWindow(w, h, int(area.Left), int(area.Top), areaW, areaH, frameW, frameH)
}

// displayScale is the Windows scale setting (1.5 for 150%). Kaiju reports
// it only on Linux, so ask Windows directly.
func displayScale(*windowing.Window) float32 {
	get := displayAPI.NewProc("GetDpiForSystem")
	if get.Find() != nil {
		return 1
	}
	dpi, _, _ := get.Call()
	if dpi == 0 {
		return 1
	}
	return float32(dpi) / 96
}

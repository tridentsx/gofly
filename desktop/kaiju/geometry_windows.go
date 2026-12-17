package main

import (
	"unsafe"

	"golang.org/x/sys/windows"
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
	ok, _, _ := displayAPI.NewProc("SystemParametersInfoW").Call(getWorkArea, 0, uintptr(unsafe.Pointer(&area)), 0)
	if ok == 0 {
		return w, h, -1, -1
	}
	ok, _, _ = displayAPI.NewProc("AdjustWindowRectEx").Call(uintptr(unsafe.Pointer(&frame)), overlappedWindow, 0, 0)
	if ok == 0 {
		return w, h, -1, -1
	}
	return fitWindow(w, h, int(area.Left), int(area.Top), int(area.Right-area.Left), int(area.Bottom-area.Top), int(frame.Right-frame.Left), int(frame.Bottom-frame.Top))
}

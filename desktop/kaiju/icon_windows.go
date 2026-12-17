package main

import (
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
	"kaijuengine.com/platform/windowing"
)

// A GUI build shouldn't open a second, console-host taskbar button. Reuse
// the invoking terminal for command-line diagnostics and calibration.
func init() {
	if len(os.Args) < 2 {
		return
	}
	kernel := windows.NewLazySystemDLL("kernel32.dll")
	if ok, _, _ := kernel.NewProc("AttachConsole").Call(0xffffffff); ok == 0 {
		return
	}
	for _, stream := range []struct {
		file **os.File
		id   uint32
	}{
		{&os.Stdin, windows.STD_INPUT_HANDLE}, {&os.Stdout, windows.STD_OUTPUT_HANDLE}, {&os.Stderr, windows.STD_ERROR_HANDLE},
	} {
		if h, err := windows.GetStdHandle(stream.id); err == nil && h != 0 && (*stream.file == nil || (*stream.file).Fd() == 0 || (*stream.file).Fd() == ^uintptr(0)) {
			*stream.file = os.NewFile(uintptr(h), "console")
		}
	}
}

func setTaskbarIdentity() {
	id, _ := windows.UTF16PtrFromString("GoFly.RC.Simulator")
	proc := windows.NewLazySystemDLL("shell32.dll").NewProc("SetCurrentProcessExplicitAppUserModelID")
	if proc.Find() == nil {
		proc.Call(uintptr(unsafe.Pointer(id)))
	}
}

// Kaiju registers its window class with IDI_APPLICATION. Replace both class
// defaults and both WM_SETICON slots with the executable's shared icon group.
func nativeWindowIcon(w *windowing.Window) bool {
	hwnd, instance := uintptr(w.PlatformWindow()), uintptr(w.PlatformInstance())
	if hwnd == 0 || instance == 0 {
		return false
	}
	load := displayAPI.NewProc("LoadImageW")
	setClass := displayAPI.NewProc("SetClassLongPtrW")
	if unsafe.Sizeof(hwnd) == 4 {
		setClass = displayAPI.NewProc("SetClassLongW")
	}
	send := displayAPI.NewProc("SendMessageW")
	const (
		group     = 1
		imageIcon = 1
		shared    = 0x8000
		wmSetIcon = 0x80
	)
	dpi := uintptr(96)
	if get := displayAPI.NewProc("GetDpiForWindow"); get.Find() == nil {
		if v, _, _ := get.Call(hwnd); v > 0 {
			dpi = v
		}
	}
	for _, slot := range []struct{ which, size, index uintptr }{
		{1, 32, ^uintptr(13)}, // ICON_BIG, GCLP_HICON (-14)
		{0, 16, ^uintptr(33)}, // ICON_SMALL, GCLP_HICONSM (-34)
	} {
		size := (slot.size*dpi + 48) / 96
		icon, _, _ := load.Call(instance, group, imageIcon, size, size, shared)
		if icon == 0 {
			return false
		}
		setClass.Call(hwnd, slot.index, icon)
		send.Call(hwnd, wmSetIcon, slot.which, icon)
	}
	return true
}

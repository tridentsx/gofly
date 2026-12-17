package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"runtime"

	"kaijuengine.com/platform/windowing"
)

// Keep the X11 _NET_WM_ICON property within the standard request size.
// Finder and the Dock use the full-resolution ICNS from the app bundle.
//
//go:embed icons/linux/share/icons/hicolor/192x192/apps/gofly.png
var windowIcon []byte

func setWindowIcon(w *windowing.Window) {
	if nativeWindowIcon(w) {
		return
	}
	if runtime.GOOS == "darwin" && filepath.Base(resourceDir) == "Resources" {
		return
	}
	img, err := png.Decode(bytes.NewReader(windowIcon))
	if err != nil {
		fmt.Fprintln(os.Stderr, "Window icon:", err)
		return
	}
	w.SetIcon(img)
}

// Locate all packaged assets relative to the binary, including launches
// from Finder and Linux desktop menus with an arbitrary working directory.
var resourceDir = func() string {
	exe, _ := os.Executable()
	return resourcesFor(exe, runtime.GOOS)
}()

func resourcesFor(exe, platform string) string {
	dir := filepath.Dir(exe)
	if platform == "darwin" && filepath.Base(dir) == "MacOS" && filepath.Base(filepath.Dir(dir)) == "Contents" {
		return filepath.Join(dir, "..", "Resources")
	}
	if platform == "linux" && filepath.Base(exe) == "gofly" {
		share := filepath.Join(dir, "..", "share", "gofly")
		if _, err := os.Stat(filepath.Join(share, "game_content", "basic.material")); err == nil {
			return share
		}
	}
	return dir
}

func defaultContent() string {
	for _, path := range []string{filepath.Join(resourceDir, "game_content"), filepath.Join(resourceDir, "kaiju", "game_content")} {
		if _, err := os.Stat(filepath.Join(path, "basic.material")); err == nil {
			return path
		}
	}
	return "../../bin/kaiju/game_content"
}

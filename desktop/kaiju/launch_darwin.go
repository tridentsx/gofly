package main

import (
	"runtime"

	"kaijuengine.com/bootstrap"
	"kaijuengine.com/platform/windowing"
)

// AppKit services Kaiju's synchronous window requests on the main thread.
func runKaiju(g *game) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	done := make(chan error, 1)
	go func() {
		done <- bootstrap.Main(g, nil)
		windowing.CocoaStopApp()
	}()
	windowing.CocoaRunApp()
	return <-done
}

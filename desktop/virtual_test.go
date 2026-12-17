//go:build virtual

package main

import (
	"runtime"
	"testing"
)

func TestVirtual(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	t.Setenv("SDL_VIDEODRIVER", "dummy")
	t.Setenv("SDL_JOYSTICK_ALLOW_BACKGROUND_EVENTS", "1")
	display, err := openScreen()
	if err != nil {
		t.Fatal(err)
	}
	defer display.close()
	index := attach()
	var s stick
	defer s.close()
	if index < 0 || !s.poll(index) {
		t.Fatal(sdlError())
	}
	simulate(&s, index)
	if !s.poll(index) || len(s.axes) != 6 || s.axes[4] != -23000 || !s.buttons[5] || s.hats[0] != 2 {
		t.Fatalf("virtual input: %+v", s)
	}
	detach(index)
	if s.poll(index) {
		t.Fatal("missed disconnect")
	}
	next := attach()
	defer detach(next)
	if !s.poll(next) {
		t.Fatal("missed reconnect")
	}
}

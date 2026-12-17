//go:build virtual

package main

/*
#cgo pkg-config: sdl2
#include <SDL.h>
*/
import "C"

// All generated input is restricted to a virtual test device.
func attach() int      { return int(C.SDL_JoystickAttachVirtual(C.SDL_JOYSTICK_TYPE_UNKNOWN, 6, 8, 1)) }
func detach(index int) { C.SDL_JoystickDetachVirtual(C.int(index)) }
func simulate(s *stick, index int) {
	if C.SDL_JoystickIsVirtual(C.int(index)) == 0 {
		panic("expected virtual device")
	}
	C.SDL_JoystickSetVirtualAxis(s.j, 4, -23000)
	C.SDL_JoystickSetVirtualButton(s.j, 5, 1)
	C.SDL_JoystickSetVirtualHat(s.j, 0, C.SDL_HAT_RIGHT)
}

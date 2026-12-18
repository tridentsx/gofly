package main

import "testing"

func TestJoystickEvents(t *testing.T) {
	var state axes
	for _, e := range [][]byte{
		{0, 0, 0, 0, 0x30, 0x75, jsAxis | jsInit, 2}, // initial state, axis 2 = 30000
		{0, 0, 0, 0, 0x00, 0x80, jsAxis, 0},          // axis 0 = -32768
		{0, 0, 0, 0, 0x01, 0x00, 0x01, 3},            // button 3 is ignored
		{0, 0, 0, 0, 0x01, 0x00, jsAxis, 12},         // beyond the tracked axes
	} {
		jsEvent(&state, e)
	}
	if state != (axes{-32768, 0, 30000}) {
		t.Fatal(state)
	}
}

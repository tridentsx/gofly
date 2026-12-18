package main

import (
	"testing"

	"example.com/rcsim/internal/input"

	"example.com/rcsim/internal/field"
	"example.com/rcsim/internal/sim"
)

// A Circuit chosen on Cedar Lake from the menu must not wait for Space, with
// either the keyboard or a USB controller selected, and must fly off the water.
func TestLakeCircuitFromMenu(t *testing.T) {
	for _, usb := range []bool{false, true} {
		stick := &fakeStick{}
		g, m := setupGame(t, stick)
		m2, err := newFlightMenu(t.TempDir(), "cub", field.Lake, sim.GrassGear(), sim.Weather{}, g)
		if err != nil {
			t.Fatal(err)
		}
		m = m2
		g.start = m
		if usb {
			p, _ := calibratedProfile()
			if err := saveProfile(g.config, stick.info(), p); err != nil {
				t.Fatal(err)
			}
			m.refreshControllers(g, "test:1")
		}
		m.index[2] = 2 // Circuit
		if err := m.prepare(g); err != nil {
			t.Fatal(err)
		}
		if !g.circuit || g.gate.Paused || (g.radio != nil) != usb {
			t.Fatalf("usb %t: circuit %t paused %t", usb, g.circuit, g.gate.Paused)
		}
		src := g.circuitSource()
		for range 10 * 60 {
			if err := g.flight.Frame(1./60, src); err != nil {
				t.Fatal(err)
			}
		}
		if alt := -g.flight.Now.Position.Z; alt < 3 || g.flight.Now.Crashed {
			t.Fatalf("usb %t: still on the water, altitude %.2f", usb, alt)
		}
	}
	// Manual starts with live sticks still wait for low throttle and Space.
	stick := &fakeStick{}
	g, m := setupGame(t, stick)
	p, _ := calibratedProfile()
	if err := saveProfile(g.config, stick.info(), p); err != nil {
		t.Fatal(err)
	}
	m.refreshControllers(g, "test:1")
	m.index[2] = 1 // Airborne
	if err := m.prepare(g); err != nil || !g.gate.Paused {
		t.Fatal("USB airborne start must begin paused", err)
	}
}

func calibratedProfile() (input.Profile, error) {
	var p input.Profile
	for i := range p {
		p[i] = input.Channel{Axis: i, Min: -30000, Max: 30000, Deadband: .03}
	}
	return p, p.Validate(len(axes{}))
}

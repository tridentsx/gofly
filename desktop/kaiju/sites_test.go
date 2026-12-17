package main

import (
	"example.com/rcsim/internal/field"
	"example.com/rcsim/internal/sim"
	"testing"
)

func TestNewAirfields(t *testing.T) {
	for _, id := range []string{field.Winter, field.Lake, field.Alpine} {
		for _, craft := range fleet {
			g := game{}
			m, err := newFlightMenu(t.TempDir(), craft, id, sim.GrassGear(), sim.Weather{}, &g)
			if err != nil {
				t.Fatal(err)
			}
			g.start = m
			if err := m.prepare(&g); err != nil {
				t.Fatal(craft, id, err)
			}
			if g.field.name != id || !g.gate.Paused {
				t.Fatal(craft, id, g.field.name)
			}
			if id == field.Alpine && (g.flight.Now.Servo.Throttle != 0 || g.flight.Weather.From != 90 || m.value(2) != "Slope launch") {
				t.Fatal(craft, id)
			}
			if id == field.Lake && g.flight.Now.Position.Z != -sim.FloatKeel {
				t.Fatal(craft, id)
			}
		}
		land := siteLand(id)
		for _, v := range land.verts {
			x, y, z := v.Position[0], v.Position[1], v.Position[2]
			h := float32(field.SiteHeight(id, float64(x), float64(z)))
			if y != h-.015 || !(v.Normal[1] > 0) {
				t.Fatal(id, v.Position, h)
			}
		}
	}
}

func TestFrostValleyCircuit(t *testing.T) {
	g := game{circuit: true}
	m, err := newFlightMenu(t.TempDir(), "pt60", field.Winter, sim.GrassGear(), sim.Weather{}, &g)
	if err != nil {
		t.Fatal(err)
	}
	if err = m.prepare(&g); err != nil {
		t.Fatal(err)
	}
	high := 0.
	for i := range 65 * 60 {
		if err = g.flight.Frame(1./60, g.circuitSource()); err != nil || g.flight.Now.Crashed {
			t.Fatal(i, err, g.flight.Now.Position)
		}
		high = max(high, -g.flight.Now.Position.Z)
	}
	if high < 5 || !g.flight.Ground().Supported() {
		t.Fatal("failed snow circuit", high, g.flight.Now.Position)
	}
}

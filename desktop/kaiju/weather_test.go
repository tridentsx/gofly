package main

import (
	"math"
	"testing"

	"example.com/rcsim/internal/sim"
	"kaijuengine.com/engine"
	"kaijuengine.com/matrix"
)

func TestWindDirection(t *testing.T) {
	var sock windsock
	for i := range sock {
		sock[i] = engine.NewEntity(nil)
	}
	for i, want := range []matrix.Vec3{{0, 0, 1}, {-1, 0, 0}, {0, 0, -1}, {1, 0, 0}} {
		w := sim.Weather{From: float64(i) * 90, Speed: 4}
		wind := w.WindAt(0)
		if world(wind).Subtract(want.Scale(4)).Length() > .00001 {
			t.Fatal(wind)
		}
		sock.move(wind, 0)
		tip := sock[4].Transform.WorldMatrix().TransformPoint(matrix.Vec3{0, 0, .37})
		if tip.Subtract(mastTop).Dot(want) < 1.9 {
			t.Fatal("sock facing wrong way", tip)
		}
		e := effects{enabled: true, wind: world(wind)}
		e.step(0, 0, matrix.Vec3{}, false)
		e.step(.1, .1, matrix.Vec3{}, false)
		pos := e.particles[0].origin
		e.step(.2, .1, matrix.Vec3{}, false)
		if e.particles[0].origin.Subtract(pos).Subtract(want.Scale(.4)).Length() > .0001 {
			t.Fatal("smoke drift")
		}
	}
	sock.move(sim.Vec{}, 0)
	if sock[4].Transform.WorldPosition()[1] >= 2 {
		t.Fatal("calm sock should hang down")
	}
}
func TestWeatherMenu(t *testing.T) {
	g := game{}
	g.adjust(1)
	if g.flight.Weather != preset(1, 0) {
		t.Fatal("preset")
	}
	g.menu.row = 1
	g.adjust(-1)
	if g.flight.Weather.From != 345 {
		t.Fatal("bearing")
	}
	g.menu.row = 3
	g.adjust(1)
	if forecastIndex(g.flight.Weather) != -1 {
		t.Fatal("custom")
	}
	if _, err := (weatherOptions{name: "calm", from: math.NaN()}).weather(); err == nil {
		t.Fatal("invalid bearing")
	}
}

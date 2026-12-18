package main

import (
	"math"
	"testing"

	"example.com/rcsim/internal/sim"
	"kaijuengine.com/matrix"
)

func TestArrowPixels(t *testing.T) {
	// The upright arrow is opaque near its tip and clear in the corners.
	up := arrowPixels(windArrow, 0, [3]byte{255, 255, 255})
	at := func(px []byte, x, y int) byte { return px[(y*arrowSize+x)*4+3] }
	if at(up, arrowSize/2, 10) == 0 || at(up, 2, 2) != 0 || at(up, arrowSize/2, arrowSize-10) == 0 {
		t.Fatal("upright arrow")
	}
	// Turned 90 degrees clockwise, the tip is on the right.
	right := arrowPixels(windArrow, 90, [3]byte{255, 255, 255})
	if at(right, arrowSize-10, arrowSize/2) == 0 || at(right, arrowSize/2, 10) != 0 {
		t.Fatal("rotated arrow")
	}
	if arrowStep(-5) != arrowSteps-1 || arrowStep(359) != 0 || arrowStep(92) != 18 {
		t.Fatal("steps")
	}
}

func TestRelativeWind(t *testing.T) {
	north := matrix.Vec3{0, 0, -1}
	east := matrix.Vec3{1, 0, 0}
	// Wind from the south blows north: away from a pilot looking north.
	south := sim.Weather{Speed: 3, From: 180}.WindAt(0)
	if a := relativeWind(south, north); math.Abs(a) > 1e-6 && math.Abs(a-360) > 1e-6 {
		t.Fatal(a)
	}
	// Looking east, a northbound wind crosses from right to left.
	if a := relativeWind(south, east); math.Abs(a-270) > 1e-6 {
		t.Fatal(a)
	}
	if b := bearing(east); math.Abs(b-90) > 1e-6 {
		t.Fatal(b)
	}
}

func TestLocator(t *testing.T) {
	eye, target, up := matrix.Vec3{}, matrix.Vec3{0, 0, -10}, matrix.Vec3Up()
	ahead := project(eye, target, up, 90, 16./9, matrix.Vec3{0, 0, -50})
	if !ahead.visible() || math.Abs(ahead.right) > 1e-6 {
		t.Fatal("centre", ahead)
	}
	right := project(eye, target, up, 90, 16./9, matrix.Vec3{100, 0, -50})
	if right.visible() {
		t.Fatal("right of view", right)
	}
	if x, y, a := right.edge(1920, 1080, 48, hudClear); math.Abs(x-(1920-48)) > 1e-6 || math.Abs(y-540) > 1e-6 || math.Abs(a-90) > 1e-6 {
		t.Fatal("right edge", x, y, a)
	}
	behind := project(eye, target, up, 90, 16./9, matrix.Vec3{-5, 0, 40})
	if behind.ahead || behind.visible() {
		t.Fatal("behind", behind)
	}
	if x, _, a := behind.edge(1920, 1080, 48, hudClear); x > 960 || a < 180 {
		t.Fatal("behind on the left should point left", x, a)
	}
	// Straight behind points to a side, the way to turn round.
	if x, y, a := project(eye, target, up, 90, 16./9, matrix.Vec3{0, 0, 40}).edge(1920, 1080, 48, hudClear); math.Abs(y-540) > 1e-6 || (a != 90 && a != 270) || (x > 48 && x < 1920-48) {
		t.Fatal("straight behind", x, y, a)
	}
	// High and behind on the right: right edge, above centre, below the HUD.
	if x, y, _ := project(eye, target, up, 30, 16./9, matrix.Vec3{7, 6, 22}).edge(1920, 1080, 48, hudClear); x < 1800 || y >= 540 || y < hudClear {
		t.Fatal("high behind", x, y)
	}
}

func TestRandomWeather(t *testing.T) {
	a, b := randomWeather(1), randomWeather(2)
	if a == b || randomWeather(1) != a {
		t.Fatal("seeded rolls")
	}
	for seed := range uint64(200) {
		w := randomWeather(seed)
		if w.Speed < 1 || w.Speed > 4 || w.From < 0 || w.From >= 360 || w.Veer < 10 || w.Veer > 25 || w.Seed == 0 {
			t.Fatal(w)
		}
	}
	g := game{}
	for range len(forecasts) + 1 {
		g.adjust(1)
	}
	if g.randomWind {
		t.Fatal("wrapped back to calm")
	}
	g.adjust(-1)
	if !g.randomWind || g.settingsValues()[0] != "RANDOM" {
		t.Fatal("random entry", g.settingsValues()[0])
	}
	g.menu.row = 2
	g.adjust(1)
	if g.randomWind {
		t.Fatal("editing makes it custom")
	}
	if _, err := (weatherOptions{name: "random"}).weather(); err != nil {
		t.Fatal(err)
	}
}

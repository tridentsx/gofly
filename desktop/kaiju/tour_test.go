package main

import (
	"example.com/rcsim/internal/field"
	"example.com/rcsim/internal/sim"
	"math"
	"testing"
)

func TestTour(t *testing.T) {
	for wind := range forecasts {
		for _, id := range fleet {
			g := game{circuit: true}
			m, err := newFlightMenu(t.TempDir(), id, "ridge-hd", sim.GrassGear(), preset(wind, 0), &g)
			if err != nil {
				t.Fatal(err)
			}
			if err = m.prepare(&g); err != nil {
				t.Fatal(err)
			}
			g.assist = true
			l := &g.flight
			source := g.circuitSource()
			var prev, sweep float64
			backLeg := false
			for i := range 80 * 60 {
				if err = l.Frame(1./60, source); err != nil || l.Now.Crashed {
					t.Errorf("crash %s %d %v %v %v", id, i/60, l.Now.Position, l.Now.Velocity, err)
					break
				}
				g.follow(l.Now.Position, sim.Vec{Z: -1.65}, 1./60, true)
				eye := sim.Vec{Z: -1.65}
				p, hfov := g.circuitView(eye, 16./9)
				plane := l.Now.Position
				if plane.Y < -42 {
					backLeg = true
					// Keep the horizon below the aircraft.
					half := float64(verticalFOV(hfov, 16./9)) * math.Pi / 360
					pitch := math.Atan2(eye.Z-p.Z, math.Hypot(p.X, p.Y))
					elevation := math.Atan2(eye.Z-plane.Z, math.Hypot(plane.X, plane.Y))
					if pitch > half*.8 || elevation-pitch > half*.8 {
						t.Fatalf("%s %d sky framing %v", id, wind, plane)
					}
				}
				// Check the line of sight from eye height through the pit area.
				if plane.Y < -12 {
					for x := -13.; x >= field.ClubBack && x >= plane.Y; x -= .1 {
						f := x / plane.Y
						if field.Obstacle(x, -f*plane.X, 1.65+f*(-plane.Z-1.65)) {
							t.Fatalf("%s %d scenery obscures aircraft at %v, x %.1f", id, wind, plane, x)
						}
					}
				}
				a := math.Atan2(p.Y, p.X)
				if i > 0 {
					sweep += math.Remainder(prev-a, 2*math.Pi)
				}
				prev = a
				// Stop measuring at the end of rollout. Wind may move an
				// unbraked aircraft again after it first comes to rest.
				if sweep >= 2*math.Pi && l.Ground().Supported() && l.Now.Velocity.Length() < .1 {
					break
				}
			}
			if !backLeg || sweep < 2*math.Pi || !l.Ground().Supported() || math.Abs(l.Now.Position.X) > 60 || math.Abs(l.Now.Position.Y-22) > 5 || l.Now.Velocity.Length() > .15 {
				t.Errorf("%s %s sweep %.1f degrees, position %v, speed %.3f", id, forecasts[wind], sweep*180/math.Pi, l.Now.Position, l.Now.Velocity.Length())
			}
		}
	}
}

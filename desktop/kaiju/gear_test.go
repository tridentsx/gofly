package main

import (
	"testing"

	"example.com/rcsim/internal/pilot"
	"example.com/rcsim/internal/sim"
	"kaijuengine.com/engine"
	"kaijuengine.com/matrix"
)

func TestGearFollowsAircraft(t *testing.T) {
	for _, id := range fleet {
		l, err := pilot.NewAircraft(sim.GrassGear(), id)
		if err != nil {
			t.Fatal(err)
		}
		l.Runway()
		g := game{wheelLayout: sim.GrassGear().ForAircraft(l.Aircraft().Source), plane: engine.NewEntity(nil)}
		for i := range g.wheels {
			g.wheels[i] = engine.NewEntity(nil)
			g.wheels[i].SetParent(g.plane)
			g.struts[i] = engine.NewEntity(nil)
			g.struts[i].SetParent(g.plane)
		}
		var flying, banked, landed bool
		for tick := 0; tick < 60*sim.Hz; tick++ {
			if err := l.Frame(1./sim.Hz, pilot.Circuit{Loop: &l}); err != nil {
				t.Fatal(err)
			}
			s := l.Snapshot()
			g.plane.Transform.SetPosition(world(s.Position))
			g.plane.Transform.SetRotation(attitude(s.Attitude))
			g.positionGear(s)
			if s.Position.Z < -2 {
				flying = true
			}
			if flying && s.Attitude.Rotate(sim.Vec{Y: 1}).Z > .15 {
				banked = true
			}
			if flying && l.Ground().Supported() {
				landed = true
			}
			for i, c := range g.wheelLayout.WheelCenters(s) {
				want := world(s.Position.Add(s.Attitude.Rotate(c)))
				end := g.struts[i].Transform.WorldMatrix().TransformPoint(matrix.Vec3{0, -.5, 0})
				if d := end.Subtract(want).Length(); d > .001 {
					t.Fatalf("%s tick %d strut %d missed axle by %.5f m", id, tick, i, d)
				}
				got := g.wheels[i].Transform.WorldMatrix().TransformPoint(matrix.Vec3{})
				if d := got.Subtract(want).Length(); d > .001 {
					t.Fatalf("%s tick %d wheel %d missed axle by %.5f m", id, tick, i, d)
				}
			}
		}
		if !flying || !banked || !landed {
			t.Fatal("circuit missing takeoff, turn or landing")
		}
	}
}

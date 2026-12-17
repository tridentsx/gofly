package pilot

import (
	"testing"

	"example.com/rcsim/internal/sim"
)

func TestCubTakeoffAndLanding(t *testing.T) {
	l, err := NewAircraft(sim.GrassGear(), "cub")
	if err != nil {
		t.Fatal(err)
	}
	l.Runway()
	if l.Now.Attitude.Rotate(sim.Vec{X: 1}).Z > -.15 {
		t.Fatal("expected nose up")
	}
	tailUp, airborne := false, false
	for tick := range 60 * sim.Hz {
		if err := l.Frame(1./sim.Hz, Circuit{&l}); err != nil {
			t.Fatal(err)
		}
		wheels := l.Ground().Wheels
		if !airborne && wheels[1].Normal > 0 && wheels[2].Normal > 0 && wheels[0].Normal == 0 && l.Now.Attitude.Rotate(sim.Vec{X: 1}).Z > -.12 {
			if !tailUp {
				t.Log("tail lift", tick, l.Now.Velocity.Length())
			}
			tailUp = true
		}
		if l.Now.Position.Z < -1 {
			airborne = true
		}
	}
	t.Log(l.Now.Position, l.Ground().Wheels)
	if !tailUp || !airborne || l.Now.Crashed {
		t.Fatal("incomplete takeoff or landing", tailUp, airborne)
	}
	for _, wheel := range l.Ground().Wheels {
		if wheel.Normal <= 0 {
			t.Fatal("wheel unloaded after rollout", wheel)
		}
	}
}

package pilot

import (
	"example.com/rcsim/internal/input"
	"example.com/rcsim/internal/sim"
	"math"
	"testing"
)

func TestCircuit(t *testing.T) {
	l, err := New()
	if err != nil {
		t.Fatal(err)
	}
	l.Runway()
	start := l.Now
	var trace []sim.Flight
	trace = append(trace, start)
	downwind, final, landed := false, false, false
	for i := 0; i < 60*sim.Hz; i++ {
		if err := l.Frame(.004, Circuit{&l}); err != nil {
			t.Fatal(err)
		}
		f := l.Now
		trace = append(trace, f)
		if l.Now.Crashed {
			t.Fatal("crash", i)
		}
		if f.Position.Z < -5 && f.Velocity.X < -10 && f.Position.Y > 55 {
			downwind = true
		}
		if downwind && f.Velocity.X > 10 && f.Position.X < -45 && math.Abs(f.Position.Y-22) < 2 {
			final = true
		}
		if final && l.Ground().Supported() {
			landed = true
		}
	}
	if !landed || l.Now.Velocity.Length() > .01 || math.Abs(l.Now.Position.Y-22) > 5 || math.Abs(l.Now.Position.X) > 60 {
		t.Fatal("failed circuit", l.Now)
	}
	first, end := l.Range()
	if first != 30*sim.Hz || end != 60*sim.Hz || l.Seek(first-1) == nil {
		t.Fatal("window", first, end)
	}
	for _, tick := range []uint64{first, first + 1, 9762, end, 9762, 9763} {
		if err := l.Seek(tick); err != nil || l.Now != trace[tick] {
			t.Fatal("restore", tick, err)
		}
	}
	if err := l.Seek(35 * sim.Hz); err != nil {
		t.Fatal(err)
	}
	before := l.Now.Tick
	expected := l.Now
	if err := l.trainer.Step(&expected, l.previous, sim.Vec{}, sim.Hz); err != nil {
		t.Fatal(err)
	}
	for range 70 {
		if err := l.Frame(.004, Live{Value: input.Command{Throttle: .85, Pitch: .45}}); err != nil {
			t.Fatal(err)
		}
		if l.Now.Tick == before+1 && l.Now != expected {
			t.Fatal("abrupt handover")
		}
	}
	changed := l.Now
	if changed == trace[changed.Tick] || l.Seek(end) == nil {
		t.Fatal("failed to branch")
	}
	if err := l.Seek(changed.Tick); err != nil || l.Now != changed {
		t.Fatal("could not replay changed inputs")
	}
	l.Runway()
	if l.Now != start || l.Seek(1) == nil {
		t.Fatal("reset")
	}
}
func TestApproachAndCrash(t *testing.T) {
	l, err := New()
	if err != nil {
		t.Fatal(err)
	}
	l.Approach()
	if l.Now.Velocity.Z <= 0 || l.Now.Position.Z >= -1 {
		t.Fatal(l.Now)
	}
	l.HalfSpeed = true
	if err := l.Frame(.04, Live{}); err != nil || l.Now.Tick != 5 {
		t.Fatal(err, l.Now)
	}
	l.Runway()
	l.Now.Velocity.Z = 4
	if err := l.Frame(.024, Live{}); err != nil || !l.Now.Crashed {
		t.Fatal(err, l.Now)
	}
	l.Reset()
	if l.Now.Crashed {
		t.Fatal("crash latch survived reset")
	}
}

func TestNewAircraftCircuit(t *testing.T) {
	for _, id := range []string{"swift", "meadow", "cessna", "cub"} {
		t.Run(id, func(t *testing.T) {
			l, err := NewAircraft(sim.GrassGear(), id)
			if err != nil {
				t.Fatal(err)
			}
			l.Runway()
			airborne := false
			for range 60 * sim.Hz {
				if err := l.Frame(1./sim.Hz, Circuit{&l}); err != nil {
					t.Fatal(err)
				}
				if l.Now.Crashed {
					t.Fatal("crash", l.Now.Seconds(), l.Now.Position)
				}
				airborne = airborne || l.Now.Position.Z < -5
			}
			if !airborne || !l.Ground().Supported() || l.Now.Velocity.Length() > .01 || math.Abs(l.Now.Position.X) > 60 || math.Abs(l.Now.Position.Y-22) > 5 {
				t.Fatal(l.Now.Position, l.Now.Velocity)
			}
		})
	}
}

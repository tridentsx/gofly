package pilot

import (
	"example.com/rcsim/internal/sim"
	"math"
	"testing"
)

func TestPT60(t *testing.T) {
	l, err := NewProfile(sim.GrassGear(), true)
	if err != nil {
		t.Fatal(err)
	}
	l.Runway()
	for i := 0; i < 60*sim.Hz; i++ {
		if err := l.Frame(1./sim.Hz, Circuit{&l}); err != nil {
			t.Fatal(err)
		}
		if l.Now.Crashed {
			t.Fatal("crash", i, l.Now)
		}
		p := l.Now.Position
		if i == 8*sim.Hz && -p.Z < 5 || i == 20*sim.Hz && (p.Y < 50 || l.Now.Velocity.X >= 0) || i == 36*sim.Hz && (p.X > 0 || math.Abs(p.Y-22) > 5 || -p.Z > 4) {
			t.Fatalf("missed circuit leg at tick %d: %v", i, p)
		}
	}
	if math.Abs(l.Now.Position.Y-22) > 5 || math.Abs(l.Now.Position.X) > 60 || l.Now.Velocity.Length() > .1 {
		t.Fatal("missed runway")
	}
}

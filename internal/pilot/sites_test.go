package pilot

import (
	"example.com/rcsim/internal/field"
	"example.com/rcsim/internal/sim"
	"testing"
)

func TestLakeCircuit(t *testing.T) {
	for _, id := range []string{"trainer", "cub", "pt60", "meadow", "cessna", "swift"} {
		g := sim.GrassGear()
		g.Site = field.Lake
		l, err := NewAircraft(g, id)
		if err != nil {
			t.Fatal(err)
		}
		l.Runway()
		high := 0.
		for i := range 60 * 70 {
			if err := l.Frame(1./60, Circuit{&l}); err != nil || l.Now.Crashed {
				t.Errorf("%s %.2fs %v pos %v velocity %v", id, float64(i)/60, err, l.Now.Position, l.Now.Velocity)
				break
			}
			high = max(high, -l.Now.Position.Z)
		}
		t.Log(id, high, l.Now.Position, l.Now.Velocity)
		if high < 5 || !l.Ground().Supported() {
			t.Errorf("%s failed water circuit", id)
		}
	}
}

func TestSlopeGlide(t *testing.T) {
	g := sim.GrassGear()
	g.Site = field.Alpine
	l, err := NewAircraft(g, "meadow")
	if err != nil {
		t.Fatal(err)
	}
	l.Weather = sim.Weather{Speed: 3.5, From: 90}
	l.Reset()
	start := l.Now
	for range 60 * 9 {
		if err := l.Frame(1./60, Live{Trim: l.Level.Command.Pitch}); err != nil || l.Now.Crashed {
			t.Fatal(err, l.Now)
		}
	}
	t.Log(start.Position, l.Now.Position, l.Now.Velocity)
	if l.Now.Servo.Throttle != 0 || l.Now.Position.Z > start.Position.Z {
		t.Fatal("lost altitude in lift")
	}
	end := l.Now
	if err := l.Back(2); err != nil {
		t.Fatal(err)
	}
	for range 120 {
		if err := l.Frame(1./60, Live{Trim: l.Level.Command.Pitch}); err != nil {
			t.Fatal(err)
		}
	}
	if l.Now != end {
		t.Fatal("slope replay diverged")
	}
}

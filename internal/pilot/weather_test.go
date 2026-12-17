package pilot

import (
	"math"
	"testing"

	"example.com/rcsim/internal/sim"
)

func TestWindReplay(t *testing.T) {
	l, err := NewProfile(sim.GrassGear(), true)
	if err != nil {
		t.Fatal(err)
	}
	l.Runway()
	light := sim.Weather{Speed: 1.5, From: 90, Gust: .375, Turbulence: .09, Seed: 42}
	l.Weather = light
	trace := []sim.Flight{l.Now}
	for i := 0; i < 60*sim.Hz; i++ {
		// A mid-checkpoint change must survive a ring-buffer wrap.
		if i == 8123 {
			l.Weather = sim.Weather{}
		}
		if i == 8187 {
			l.Weather = light
		}
		if err := l.Frame(.004, Circuit{&l}); err != nil {
			t.Fatal(err)
		}
		trace = append(trace, l.Now)
	}
	if l.Now.Crashed || !l.Ground().Supported() || math.Abs(l.Now.Position.Y-22) > 5 {
		t.Fatal("light crosswind landing", l.Now)
	}
	if l.history.Header.WindSeed != 42 {
		t.Fatal("wind seed missing")
	}
	for _, tick := range []uint64{7500, 8123, 8124, 8187, 8188, 8249, 10001, 14999} {
		if err := l.Seek(tick); err != nil {
			t.Fatal(err)
		}
		want := light
		if tick > 8123 && tick <= 8187 {
			want = sim.Weather{}
		}
		if l.Now != trace[tick] || l.Weather != want {
			t.Fatalf("rewind mismatch at %d", tick)
		}
	}
}

func TestLightCrosswind(t *testing.T) {
	for _, from := range []float64{90, 270} {
		l, err := NewProfile(sim.GrassGear(), true)
		if err != nil {
			t.Fatal(err)
		}
		l.Runway()
		l.Weather = sim.Weather{Speed: 1.5, From: from, Gust: .375, Turbulence: .09, Seed: 42}
		for i := 0; i < 60*sim.Hz; i++ {
			if err := l.Frame(.004, Circuit{&l}); err != nil {
				t.Fatal(err)
			}
			if l.Now.Crashed {
				t.Fatalf("wind from %g, crash at %d", from, i)
			}
			if i == 20*sim.Hz && l.Now.Position.Z > -3 {
				t.Fatal("missed downwind")
			}
		}
		if !l.Ground().Supported() || math.Abs(l.Now.Position.Y-22) > 5 || math.Abs(l.Now.Position.X) > 60 {
			t.Fatal("missed runway", l.Now)
		}
	}
}

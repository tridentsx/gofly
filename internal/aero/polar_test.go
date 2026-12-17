package aero

import (
	"math"
	"testing"
)

func TestPolar(t *testing.T) {
	knots := []Knot{{-1, -1, .5}, {0, .5, 0}, {1, 1, .25}}
	p, err := NewPolar(knots)
	if err != nil {
		t.Fatal(err)
	}
	knots[0].CL = 55
	for _, tc := range []struct {
		x, l, d float64
		outside bool
	}{
		{-2, -1, .5, true}, {-1, -1, .5, false}, {-.5, -.25, .25, false}, {0, .5, 0, false},
		{.5, .75, .125, false}, {1, 1, .25, false}, {2, 1, .25, true},
	} {
		l, d, o, err := p.Lookup(tc.x)
		if err != nil || l != tc.l || d != tc.d || o != tc.outside {
			t.Errorf("at %g got %g %g %v %v", tc.x, l, d, o, err)
		}
		for _, delta := range []float64{-1e-10, 1e-10} {
			l, d, _, err := p.Lookup(tc.x + delta)
			if err != nil || math.Abs(l-tc.l) > 1e-9 || math.Abs(d-tc.d) > 1e-9 {
				t.Errorf("discontinuity at %g", tc.x)
			}
		}
	}
	for _, x := range []float64{math.NaN(), math.Inf(1)} {
		if _, _, _, err := p.Lookup(x); err == nil {
			t.Fatal("accepted nonfinite angle")
		}
	}
}
func TestInvalidPolars(t *testing.T) {
	for _, ks := range [][]Knot{
		nil, {{}}, {{}, {}}, {{1, 0, 0}, {}}, {{}, {1, 1, -1}}, {{}, {math.NaN(), 1, 0}}, {{}, {1, math.Inf(1), 0}}, {{}, {1, 0, math.NaN()}},
	} {
		if _, err := NewPolar(ks); err == nil {
			t.Errorf("accepted %v", ks)
		}
	}
}

package aero

import (
	"math"
	"testing"
)

func TestEvaluate(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   Conditions
		want Loads
	}{
		{"reference", Conditions{1.2, 10, .30, .60, .04}, Loads{60, 10.8, .72}},
		{"double speed", Conditions{1.2, 20, .30, .60, .04}, Loads{240, 43.2, 2.88}},
		{"stationary", Conditions{1.2, 0, .30, .60, .04}, Loads{}},
		{"vacuum", Conditions{0, 10, .30, .60, .04}, Loads{}},
		{"negative lift", Conditions{1.2, 10, .30, -.60, 0}, Loads{60, -10.8, 0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Evaluate(tc.in)
			closeEnough := func(a, b float64) bool { return math.Abs(a-b) <= 1e-9 }
			if err != nil || !closeEnough(got.Pressure, tc.want.Pressure) || !closeEnough(got.Lift, tc.want.Lift) || !closeEnough(got.Drag, tc.want.Drag) {
				t.Fatalf("got %+v, %v, want %+v", got, err, tc.want)
			}
		})
	}
}

func TestInvalidConditions(t *testing.T) {
	invalid := []Conditions{
		{-1, 10, 1, 1, 1}, {1, -1, 1, 1, 1}, {1, 10, 0, 1, 1}, {1, 10, -1, 1, 1}, {1, 10, 1, 1, -1},
		{1, math.MaxFloat64, 1, 1, 1}, {1, 10, 1, math.MaxFloat64, 1},
	}
	for _, x := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		invalid = append(invalid, Conditions{x, 10, 1, 1, 1}, Conditions{1, x, 1, 1, 1}, Conditions{1, 10, x, 1, 1}, Conditions{1, 10, 1, x, 1}, Conditions{1, 10, 1, 1, x})
	}
	for _, c := range invalid {
		if _, err := Evaluate(c); err == nil {
			t.Errorf("accepted %+v", c)
		}
	}
}

func BenchmarkEvaluate(b *testing.B) {
	c := Conditions{1.2, 10, .30, .60, .04}
	for i := 0; i < b.N; i++ {
		if _, err := Evaluate(c); err != nil {
			b.Fatal(err)
		}
	}
}

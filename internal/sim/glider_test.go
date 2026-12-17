package sim

import (
	"math"
	"testing"
)

func TestGlideTrim(t *testing.T) {
	for _, cg := range []float64{-.02, .02, .04} {
		g := Glider{CG: cg}
		for _, speed := range []float64{10, 12, 16} {
			tr, err := g.Trim(speed)
			if err != nil {
				t.Fatal(err)
			}
			s := tr.State
			weight := gliderBody.Mass * Gravity
			l, err := g.Loads(s, tr.Elevator)
			if err != nil {
				t.Fatal(err)
			}
			residual := s.Attitude.Rotate(l.Force).Add(Vec{Z: weight})
			near(t, math.Hypot(residual.X, residual.Z), 0, .01*weight)
			near(t, l.Moment.Y, 0, .01*weight*Chord)
			near(t, math.Hypot(tr.Along, tr.Normal), 0, .01*weight)
			near(t, tr.Moment, l.Moment.Y, 1e-9)
			if s.Velocity.Z <= 0 || s.Velocity.X <= 0 {
				t.Fatal("invalid glide direction")
			}
			for range 5 * Hz {
				if err := g.Step(&s, tr.Elevator); err != nil {
					t.Fatal(err)
				}
			}
			near(t, s.Velocity.X, tr.State.Velocity.X, 1e-6)
			near(t, s.Velocity.Z, tr.State.Velocity.Z, 1e-6)
			near(t, Pitch(s), Pitch(tr.State), 1e-6)
		}
	}
}

func TestPitchResponse(t *testing.T) {
	g := Glider{CG: .02}
	tr, err := g.Trim(12)
	if err != nil {
		t.Fatal(err)
	}
	s := tr.State
	perturbed := glideState(12, Alpha(s)+rad, tr.Descent)
	l, err := g.Loads(perturbed, tr.Elevator)
	if err != nil || !(l.Moment.Y < 0) {
		t.Fatal(l, err)
	}
	t.Logf("+1 degree restoring moment %.6f N m", l.Moment.Y)
	if err := g.Step(&s, tr.Elevator+3*rad); err != nil {
		t.Fatal(err)
	}
	if s.Omega.Y <= 0 || Pitch(s) <= Pitch(tr.State) {
		t.Fatal("pull must pitch up")
	}
}

func TestCGDatum(t *testing.T) {
	s := glideState(12, 2*rad, 0)
	a, err := (Glider{CG: .02}).Loads(s, 0)
	if err != nil {
		t.Fatal(err)
	}
	b, err := (Glider{CG: -.02}).Loads(s, 0)
	if err != nil || a.Force != b.Force {
		t.Fatal(a, b, err)
	}
	near(t, b.Moment.Y-a.Moment.Y, -.04*a.Force.Z, 1e-10)
}

func TestGliderLimits(t *testing.T) {
	g := Glider{CG: .02}
	for _, v := range []float64{0, 2, math.Inf(1), math.NaN()} {
		if _, err := g.Trim(v); err == nil {
			t.Fatalf("trim accepted %g", v)
		}
	}
	s := initial()
	if l, err := g.Loads(s, 0); err != nil || l != (Loads{}) {
		t.Fatal(l, err)
	}
	s.Velocity.Y = 1
	if err := g.Step(&s, 0); err == nil {
		t.Fatal("accepted lateral motion")
	}
	s = glideState(12, 23*rad, 0)
	before := s
	if err := g.Step(&s, 0); err == nil || s != before {
		t.Fatal("accepted unsupported alpha")
	}
}

func BenchmarkGlideSecond(b *testing.B) {
	g := Glider{CG: .02}
	tr, err := g.Trim(12)
	if err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s := tr.State
		for range Hz {
			if err := g.Step(&s, tr.Elevator); err != nil {
				b.Fatal(err)
			}
		}
	}
	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/Hz, "ns/step")
}

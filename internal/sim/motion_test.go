package sim

import (
	"math"
	"testing"
)

var body = Model{2, Vec{2, 3, 4}}

func initial() State { return State{Attitude: Quaternion{W: 1}} }

func near(t *testing.T, got, want, tol float64) {
	t.Helper()
	if !(math.Abs(got-want) <= tol) {
		t.Fatalf("got %.15g, want %.15g within %g", got, want, tol)
	}
}

func TestFrames(t *testing.T) {
	v := Vec{1, 2, 3}
	if initial().Attitude.Rotate(v) != v {
		t.Fatal("identity changed vector")
	}
	yaw := Quaternion{W: math.Sqrt(.5), Z: math.Sqrt(.5)}
	east := yaw.Rotate(Vec{X: 1})
	near(t, east.X, 0, 1e-12)
	near(t, east.Y, 1, 1e-12)
	near(t, east.Z, 0, 1e-12)
	s := initial()
	s.Attitude = yaw
	for range 250 {
		if err := Step(&s, body, Loads{Force: Vec{X: 2}}); err != nil {
			t.Fatal(err)
		}
	}
	near(t, s.Position.Y, .5, 1e-9)
	near(t, s.Velocity.Y, 1, 1e-9)
}

func TestDrop(t *testing.T) {
	s := initial()
	for range 500 {
		if err := Step(&s, body, Loads{}); err != nil {
			t.Fatal(err)
		}
	}
	if s.Tick != 500 || s.Seconds() != 2 {
		t.Fatal(s)
	}
	near(t, s.Position.Z, 19.6133, 1e-6)
	near(t, s.Velocity.Z, 19.6133, 1e-6)
}

func TestRollTorque(t *testing.T) {
	l := ForceAt(Vec{Y: 1}, Vec{Z: -1})
	if l.Moment != (Vec{X: -1}) {
		t.Fatal(l)
	}
	s := initial()
	for range 500 {
		if err := Step(&s, body, l); err != nil {
			t.Fatal(err)
		}
	}
	// Constant -0.5 rad/s² for two seconds gives -1 rad about X.
	near(t, s.Omega.X, -1, 1e-10)
	near(t, s.Attitude.W, math.Cos(-.5), 1e-6)
	near(t, s.Attitude.X, math.Sin(-.5), 1e-6)
}

func TestFreeRotation(t *testing.T) {
	s := initial()
	s.Omega.Z = 1
	for range 60 * 250 {
		if err := Step(&s, body, Loads{}); err != nil {
			t.Fatal(err)
		}
		near(t, s.Attitude.norm(), 1, 1e-9)
		angle := s.Seconds()
		forward := s.Attitude.Rotate(Vec{X: 1})
		near(t, forward.X, math.Cos(angle), 3e-5)
		near(t, forward.Y, math.Sin(angle), 3e-5)
	}
}

func TestMidpointForce(t *testing.T) {
	s := initial()
	s.Omega.Z = 1
	if err := Step(&s, body, Loads{Force: Vec{X: 2}}); err != nil {
		t.Fatal(err)
	}
	near(t, s.Velocity.Y, dt*math.Sin(dt/2), 1e-11)
}

func TestGyroscopicTerm(t *testing.T) {
	s := initial()
	s.Omega = Vec{1, 2, 3}
	got := evaluate(s, body, Loads{}).angularAcceleration
	if got != (Vec{-3, 2, -.5}) {
		t.Fatal(got)
	}
}

func TestRejectedStep(t *testing.T) {
	for _, tc := range []struct {
		s State
		m Model
		l Loads
	}{
		{initial(), Model{0, body.Inertia}, Loads{}},
		{initial(), Model{1, Vec{1, -1, 1}}, Loads{}},
		{State{}, body, Loads{}},
		{initial(), body, Loads{Force: Vec{X: math.NaN()}}},
		{initial(), body, Loads{Moment: Vec{Y: math.Inf(1)}}},
	} {
		s := tc.s
		if Step(&s, tc.m, tc.l) == nil || s != tc.s {
			t.Fatal("accepted invalid step or mutated state")
		}
	}
}

func BenchmarkSimulatedSecond(b *testing.B) {
	for i := 0; i < b.N; i++ {
		s := initial()
		for range Hz {
			if err := Step(&s, body, Loads{}); err != nil {
				b.Fatal(err)
			}
		}
	}
	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/Hz, "ns/step")
}

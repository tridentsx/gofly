package sim

import (
	"math"
	"testing"

	"example.com/rcsim/internal/aircraft"
)

func TestPT60MirroredFlight(t *testing.T) {
	m, err := aircraft.PT60()
	if err != nil {
		t.Fatal(err)
	}
	a, err := NewTrainer(m, 6, true)
	if err != nil {
		t.Fatal(err)
	}
	if a.sections[0].incidence <= a.sections[5].incidence {
		t.Fatal("missing tip washout")
	}
	level, err := a.LevelTrim(12)
	if err != nil {
		t.Fatal(err)
	}
	fly := func(sign float64) Flight {
		f, u := level.Flight, level.Command
		f.Position.Z = -50
		u.Roll = .35 * sign
		u.Yaw = .1 * sign
		for i := 0; i < Hz/2; i++ {
			if err := a.Step(&f, u, Vec{Y: .3 * sign}, Hz); err != nil {
				t.Fatal(err)
			}
		}
		return f
	}
	right, left := fly(1), fly(-1)
	if right.Attitude.Rotate(Vec{Y: 1}).Z <= 0 {
		t.Fatal("reversed roll")
	}
	mirror := func(v Vec) Vec { return Vec{v.X, -v.Y, v.Z} }
	check := func(r, l Vec) {
		if mirror(r).Add(l.Scale(-1)).Length() > 1e-9 {
			t.Fatalf("asymmetric response %v %v", r, l)
		}
	}
	check(right.Position, left.Position)
	check(right.Velocity, left.Velocity)
	check(right.Attitude.Rotate(Vec{Z: 1}), left.Attitude.Rotate(Vec{Z: 1}))
}

func TestPT60Throws(t *testing.T) {
	m, err := aircraft.PT60()
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct{ arm, angle, travel float64 }{
		{1.5, m.Wing.Limit, 7. / 16}, {1.5, m.Wing.Limit * m.AileronDown, 5. / 16},
		{2, m.Tail.Limit, .5}, {2.5, m.Fin.Limit, .75},
	} {
		if got := test.arm * math.Sin(test.angle); math.Abs(got-test.travel) > 1e-5 {
			t.Errorf("travel %.6f in, want %.6f", got, test.travel)
		}
	}
}

func TestGlowPropeller(t *testing.T) {
	m, err := aircraft.PT60()
	if err != nil {
		t.Fatal(err)
	}
	motor := m.Motor
	if MotorRPM(motor, 0) != 1800 || MotorRPM(motor, 1) != 10800 {
		t.Fatal("rpm limits")
	}
	if propFraction(motor, 0, 0) <= 0 || propFraction(motor, 0, 12) >= 0 || propFraction(motor, 1, 0) != 1 {
		t.Fatal("idle, drag or static thrust")
	}
	a, err := NewTrainer(m, 6, true)
	if err != nil {
		t.Fatal(err)
	}
	f := runway()
	f.Position.Z = -50
	if err := a.Step(&f, Controls{Throttle: 1}, Vec{}, Hz); err != nil {
		t.Fatal(err)
	}
	if f.Omega.X >= 0 || f.Servo.Throttle <= 0 || f.Servo.Throttle >= 1 {
		t.Fatal("missing spool reaction", f)
	}
	a = a.WithGear(GrassGear())
	f = runway()
	for range 5 * Hz {
		if err := a.Step(&f, Controls{}, Vec{}, Hz); err != nil {
			t.Fatal(err)
		}
	}
	if f.Velocity.Length() > .01 {
		t.Fatal("idle creep", f.Velocity)
	}
}

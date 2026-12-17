package sim

import (
	"math"
	"testing"

	"example.com/rcsim/internal/aircraft"
)

func trainer(t testing.TB, n int, wash bool) Trainer {
	t.Helper()
	m, err := aircraft.Default()
	if err != nil {
		t.Fatal(err)
	}
	a, err := NewTrainer(m, n, wash)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestTrainer(t *testing.T) {
	for _, n := range []int{6, 12} {
		a := trainer(t, n, false)
		area := 0.
		for _, s := range a.sections {
			if s.part <= Right {
				area += s.area
			}
		}
		near(t, area, .3, 1e-12)
		f := Flight{State: glideState(12, 2*rad, 0)}
		r, err := a.Evaluate(f, Vec{})
		if err != nil {
			t.Fatal(err)
		}
		near(t, r.Total.Moment.X, 0, 1e-12)
		near(t, r.Total.Moment.Z, 0, 1e-12)
		near(t, r.Total.Force.Y, 0, 1e-12)
		level, err := a.LevelTrim(12)
		if err != nil {
			t.Fatal(err)
		}
		for i, u := range []Controls{{Roll: .5}, {Pitch: .5}, {Yaw: .5}} {
			s := level.Flight
			u.Pitch += level.Command.Pitch
			u.Throttle = level.Command.Throttle
			if err := a.Step(&s, u, Vec{}, Hz); err != nil {
				t.Fatal(err)
			}
			if !([3]float64{s.Omega.X, s.Omega.Y, s.Omega.Z}[i] > 0) {
				t.Fatalf("control %d rates %+v", i, s.Omega)
			}
		}
		f.Servo = Controls{.05, .1, .02, .4}
		f.Omega = Vec{.1, .2, .3}
		r, err = a.Evaluate(f, Vec{})
		if err != nil {
			t.Fatal(err)
		}
		w := Vec{3, -4, 1}
		f.Velocity = f.Velocity.Add(w)
		shifted, err := a.Evaluate(f, w)
		if err != nil || shifted.Components != r.Components || shifted.Groundspeed == r.Groundspeed {
			t.Fatal("wind invariance", err)
		}
	}
}

func TestPowered(t *testing.T) {
	a := trainer(t, 6, true)
	l, err := a.LevelTrim(12)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("alpha %.6f elevator %.6f throttle %.6f residual %+v", Alpha(l.Flight.State)/rad, l.Flight.Servo.Pitch/rad, l.Command.Throttle, l.Residual)
	f := l.Flight
	for range 5 * Hz {
		if err := a.Step(&f, l.Command, Vec{}, Hz); err != nil {
			t.Fatal(err)
		}
	}
	near(t, f.Position.Z, 0, 1e-5)
	near(t, f.Position.X, 60, 1e-5)
	if _, err := a.LevelTrim(2); err == nil {
		t.Fatal("impossible trim")
	}
}

func TestConvergence(t *testing.T) {
	var traces [3][]Flight
	for k, c := range [][2]int{{6, 250}, {6, 500}, {12, 250}} {
		a := trainer(t, c[0], true)
		l, err := a.LevelTrim(12)
		if err != nil {
			t.Fatal(err)
		}
		f := l.Flight
		hz := c[1]
		for i := 0; i < 5*hz; i++ {
			u := Maneuver(l.Command, (float64(i)+.5)/float64(hz))
			if err := a.Step(&f, u, Vec{}, hz); err != nil {
				t.Fatalf("tick %d: %v", i, err)
			}
			near(t, f.Seconds(), float64(i+1)/float64(hz), 1e-12)
			if (i+1)%(hz/Hz) == 0 {
				traces[k] = append(traces[k], f)
			}
		}
	}
	for j, label := range []string{"250 vs 500 Hz", "6 vs 12 strips"} {
		var distance, angle float64
		for i, f := range traces[0] {
			other := traces[j+1][i]
			distance = max(distance, f.Position.Add(other.Position.Scale(-1)).Length())
			q, p := f.Attitude, other.Attitude
			angle = max(angle, 2*math.Acos(min(1., math.Abs(q.W*p.W+q.X*p.X+q.Y*p.Y+q.Z*p.Z)))/rad)
		}
		t.Logf("%s max %.8f m %.8f deg", label, distance, angle)
		if !(distance < .1 && angle < .5) {
			t.Fatal("investigate divergence")
		}
	}
}

func TestActuatorsAndPropwash(t *testing.T) {
	a := trainer(t, 6, true)
	cmd := Controls{2, -2, 2, 2}
	v := a.actuate(Controls{}, cmd, .004)
	if !(v.Roll > 0 && v.Roll < a.model.Wing.Limit && v.Throttle > 0 && v.Throttle < v.Roll/a.model.Wing.Limit) {
		t.Fatal(v)
	}
	v = a.actuate(v, cmd, 10)
	near(t, v.Roll, a.model.Wing.Limit, 1e-12)
	near(t, v.Pitch, -a.model.Tail.Limit, 1e-12)
	near(t, v.Yaw, a.model.Fin.Limit, 1e-12)
	near(t, v.Throttle, 1, 1e-12)
	f := Flight{State: initial(), Servo: v}
	r, err := a.Evaluate(f, Vec{})
	if err != nil || r.Components[Stabilizer].Force.Z >= 0 || r.Components[Fin].Force.Y >= 0 {
		t.Fatal(r, err)
	}
	near(t, r.Components[Propeller].Force.X, 12, 1e-12)
	a.wash = false
	r, err = a.Evaluate(f, Vec{})
	if err != nil || r.Components[Stabilizer] != (Loads{}) || r.Components[Fin] != (Loads{}) {
		t.Fatal(r, err)
	}
	f.Velocity = Vec{X: 30, Z: 30}
	r, err = a.Evaluate(f, Vec{})
	if err != nil || !r.Outside[Left] || r.Components[Propeller] != (Loads{}) {
		t.Fatal(r, err)
	}
}

func BenchmarkTrainerSecond(b *testing.B) {
	a := trainer(b, 6, true)
	l, err := a.LevelTrim(12)
	if err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		f := l.Flight
		for range Hz {
			if err := a.Step(&f, l.Command, Vec{}, Hz); err != nil {
				b.Fatal(err)
			}
		}
	}
	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/Hz, "ns/step")
}

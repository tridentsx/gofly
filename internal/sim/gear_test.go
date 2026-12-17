package sim

import (
	"math"
	"testing"
)

func runway() Flight {
	s := initial()
	s.Position.Z = -.23
	return Flight{State: s}
}
func TestGear(t *testing.T) {
	g := GrassGear()
	a := trainer(t, 6, true).WithGear(g)
	f := runway()
	f.Position.Z = -.28
	for i := 0; i < 5*Hz; i++ {
		if err := a.Step(&f, Controls{}, Vec{}, Hz); err != nil {
			t.Fatal(err)
		}
		if i > 3*Hz {
			near(t, f.Velocity.Length(), 0, 1e-6)
			near(t, f.Position.Z, -.23+1.5*Gravity/(2.5*g.Stiffness), 1e-6)
		}
	}
	f.Velocity.Z = -2
	if g.Contact(f).Supported() {
		t.Fatal("attractive normal force")
	}
	f.Velocity = Vec{X: 6, Y: .5}
	ground := g.Contact(f)
	if ground.Loads.Force.Y >= 0 || ground.Loads.Force.X >= 0 {
		t.Fatal(ground)
	}
	f.Velocity.Y = 0
	f.Servo.Yaw = .25
	if g.Contact(f).Loads.Moment.Z <= 0 {
		t.Fatal("wrong steering direction")
	}
	f.Servo.Yaw = 0
	for i := 0; i < 15*Hz; i++ {
		old := f.Velocity.X
		if err := a.Step(&f, Controls{}, Vec{}, Hz); err != nil {
			t.Fatal(err)
		}
		if math.Abs(f.Velocity.X) > math.Abs(old)+1e-6 {
			t.Fatalf("rollout accelerated at %d", i)
		}
	}
	near(t, f.Velocity.X, 0, .01)
}
func TestBounce(t *testing.T) {
	for _, damping := range []float64{12, 27, 45} {
		var peaks [2]float64
		for j, hz := range []int{250, 500} {
			g := GrassGear()
			g.Damping = damping
			a := trainer(t, 6, true).WithGear(g)
			f := runway()
			f.Velocity.Z = 1.6
			for range hz {
				if err := a.Step(&f, Controls{}, Vec{}, hz); err != nil {
					t.Fatal(err)
				}
				peaks[j] = max(peaks[j], -f.Position.Z-.23)
			}
		}
		near(t, peaks[0], peaks[1], .0002)
		t.Logf("damping %.0f rebound %.3f / %.3f mm", damping, peaks[0]*1000, peaks[1]*1000)
		if damping == 12 && peaks[0] < .025 || damping == 45 && peaks[0] > .01 {
			t.Fatal(peaks)
		}
	}
}

func TestContactConvergence(t *testing.T) {
	var reference float64
	for _, hz := range []int{4000, 2000, 1000, 500, 250} {
		a := trainer(t, 6, true).WithGear(GrassGear())
		f := runway()
		f.Velocity.Z = 1.6
		peak := 0.
		for range Hz {
			if err := a.step(&f, Controls{}, Vec{}, Hz, hz); err != nil {
				t.Fatal(err)
			}
			peak = max(peak, -f.Position.Z-.23)
		}
		if hz == 4000 {
			reference = peak
		}
		t.Logf("%d Hz contact rebound %.4f mm", hz, 1000*peak)
		if hz == 1000 {
			near(t, peak, reference, .0002)
		}
	}
}

func BenchmarkGroundSecond(b *testing.B) {
	a := trainer(b, 6, true).WithGear(GrassGear())
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		f := runway()
		f.Velocity.X = 6
		for range Hz {
			if err := a.Step(&f, Controls{}, Vec{}, Hz); err != nil {
				b.Fatal(err)
			}
		}
	}
	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/Hz, "ns/step")
}

func TestCubTailwheelSteering(t *testing.T) {
	g := GrassGear().ForAircraft("cub-rc-v1")
	f := Flight{State: g.RunwayState()}
	for _, p := range g.WheelPoints() {
		near(t, f.Position.Z+f.Attitude.Rotate(p).Z, 0, 1e-10)
	}
	f.Position.Z += .004
	f.Velocity.X = 3
	for _, sign := range []float64{-1, 1} {
		f.Servo.Yaw = sign * .25
		contact := g.Contact(f)
		if contact.Crashed || g.Steering(f.Servo.Yaw)*sign >= 0 || contact.Loads.Moment.Z*sign <= 0 {
			t.Fatal("incorrect tailwheel steering", sign, contact)
		}
	}
	f.Attitude = Quaternion{W: 1}
	f.Position.Z = -.23
	contact := g.Contact(f)
	if contact.Wheels[0].Normal != 0 || !contact.Supported() || math.Abs(contact.Loads.Moment.Z) > 1e-10 {
		t.Fatal("tailwheel steering with tail up", contact)
	}
}

package main

import (
	"example.com/rcsim/internal/input"
	"example.com/rcsim/internal/pilot"
	"example.com/rcsim/internal/sim"
	"math"
	"testing"
)

type recorder struct {
	pilot.Script
	l     *pilot.Loop
	trace []sim.Flight
}

func (r *recorder) Command(tick uint64) input.Command {
	r.trace = append(r.trace, r.l.Now)
	return r.Script.Command(tick)
}
func TestFrameRates(t *testing.T) {
	var baseline []sim.Flight
	for _, fps := range []int{30, 60, 144} {
		l, err := pilot.New()
		if err != nil {
			t.Fatal(err)
		}
		source := recorder{Script: pilot.Script{Trim: l.Level.Command}, l: &l}
		for range 5 * fps {
			if err := l.Frame(1./float64(fps), &source); err != nil {
				t.Fatal(err)
			}
			_ = l.Snapshot()
		}
		trace := append(source.trace, l.Now)
		if len(trace) != 1251 {
			t.Fatalf("%d FPS gave %d states", fps, len(trace))
		}
		if baseline == nil {
			baseline = trace
		}
		for i, s := range trace {
			if s != baseline[i] || int(s.Tick) != i {
				t.Fatalf("diverged at tick %d at %d fps", i, fps)
			}
		}
	}
}
func TestLag(t *testing.T) {
	l, err := pilot.New()
	if err != nil {
		t.Fatal(err)
	}
	if err = l.Frame(2, pilot.Script{Trim: l.Level.Command}); err != nil || l.Now.Tick != 16 || !l.Lag {
		t.Fatal(err)
	}
	l.Pause()
	if l.Remainder != 0 || l.Prev != l.Now || l.Lag {
		t.Fatal("pause retained backlog")
	}
}
func TestReload(t *testing.T) {
	dir := t.TempDir()
	var r radio
	r.axes = make([]int, 4)
	r.id = "transmitter 1"
	r.load(dir)
	for i := range 4 {
		for _, x := range []int{0, 30000, -30000} {
			r.axes[i] = x
			if err := r.capture(); err != nil {
				t.Fatal(err)
			}
		}
		r.axes[i] = 0
	}
	original := r.profile
	r.load(dir)
	if !r.calibrated || original != r.profile {
		t.Fatal("reload failed")
	}
	r.id = "transmitter 2"
	r.load(dir)
	if r.calibrated {
		t.Fatal("profile leaked")
	}
}
func TestPilotView(t *testing.T) {
	var c camera
	pos := vec{X: -26, Y: 22, Z: -3.4}
	c.track(pos, 0, false)
	if math.Abs(360/math.Tan(math.Pi/8)-c.focal*360/640) > 1e-9 {
		t.Fatal("wrong FOV")
	}
	if c.project(pos.Add(vec{X: 1})).x >= c.project(pos).x {
		t.Fatal("nose should point left")
	}
	roll := sim.Quaternion{W: math.Cos(.3), X: math.Sin(.3)}
	right := roll.Rotate(vec{Y: 1})
	if c.project(pos.Add(right)).y <= c.project(pos.Add(right.Scale(-1))).y {
		t.Fatal("right wing should drop")
	}
	if c.project(shadowPoint(pos)).y <= c.project(pos).y || shadowPoint(pos).Z != 0 {
		t.Fatal("shadow must be on ground")
	}
}

package main

import (
	"bytes"
	"math"
	"strings"
	"testing"
	"time"

	"example.com/rcsim/internal/sim"
)

func TestUnevenPan(t *testing.T) {
	var c tracking
	eye := sim.Vec{Z: -1.65}
	p := sim.Vec{X: 22, Z: -5}
	c.follow(p, eye, 0, false)
	const speed = 12.
	var elapsed, old, peak, oldPeak float64
	for i := 0; i < 300; i++ {
		dt := []float64{.008, .025, .011, .019, .033}[i%5]
		elapsed += dt
		p.Y = speed * elapsed
		c.follow(p, eye, dt, false)
		old += (p.Y - old) * (1 - math.Exp(-dt/.065))
		// Constant velocity gives a closed-form target for every sample time.
		want := speed * (elapsed - .065*(1-math.Exp(-elapsed/.065)))
		peak = max(peak, math.Abs(c.target.Y-want))
		oldPeak = max(oldPeak, math.Abs(old-want))
	}
	t.Logf("peak positional error: previous %.6g m, current %.6g m", oldPeak, peak)
	if peak > 1e-10 || c.hfov != 45 {
		t.Fatal(c)
	}
	c.hfov = 0
	c.follow(sim.Vec{X: 200}, eye, 0, true)
	if c.target.Y != 0 || c.hfov != 7 {
		t.Fatal("stale camera after reset", c)
	}
}

func TestUpdateIntervals(t *testing.T) {
	var timing timing
	var out bytes.Buffer
	now := time.Unix(100, 0)
	timing.record(now, &out)
	for i := 0; i < 100; i++ {
		now = now.Add(time.Duration(i+1) * time.Millisecond)
		timing.record(now, &out)
	}
	if !strings.Contains(out.String(), "median 50.00 ms | p95 95.00 ms | p99 99.00 ms | max 100.00 ms") || len(timing.samples) != 0 {
		t.Fatal(out.String())
	}
}

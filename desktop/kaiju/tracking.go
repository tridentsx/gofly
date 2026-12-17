package main

import (
	"math"

	"example.com/rcsim/internal/sim"
)

type tracking struct {
	closeUp              bool
	target, lastPosition sim.Vec
	hfov, lastZoom       float64
}

// Integrate a first-order lag along a linearly moving input. Sampling only
// the end point introduces a frame-length-dependent lead during a pan.
func (c *tracking) follow(p, eye sim.Vec, dt float64, assist bool) {
	if !c.closeUp {
		p.Z += min(1.25, .15-.32*p.Z)
	}
	snap := c.hfov == 0
	if !snap && dt <= 0 {
		return
	}
	var k, ramp float64
	if snap {
		c.target = p
	} else {
		x := dt / .065
		k = -math.Expm1(-x)
		ramp = 1 - k/x
		c.target = c.target.Add(c.lastPosition.Add(c.target.Scale(-1)).Scale(k)).Add(p.Add(c.lastPosition.Scale(-1)).Scale(ramp))
	}
	c.lastPosition = p
	zoom := 45.
	if c.closeUp {
		zoom = min(48., max(2., 360/math.Pi*math.Atan(2.5/c.target.Add(eye.Scale(-1)).Length())))
	} else if assist {
		zoom = min(48., max(7., 360/math.Pi*math.Atan(6.5/c.target.Add(eye.Scale(-1)).Length())))
	}
	if snap {
		c.hfov = zoom
	} else {
		c.hfov += k*(c.lastZoom-c.hfov) + ramp*(zoom-c.lastZoom)
	}
	c.lastZoom = zoom
}

// Frame the back leg with the aircraft just above the middle of the view.
// Express the vertical span at the tracked aircraft, independent of aspect.
// Only adjust the camera, leaving tracking history and audio untouched.
func (g *game) circuitView(eye sim.Vec, aspect float64) (sim.Vec, float64) {
	aim, fov := g.target, g.hfov
	if !g.circuit || !g.ridgeTour() || !g.assist || g.closeUp || g.rear {
		return aim, fov
	}
	weight := smooth((12 - aim.Y) / 52)
	distance := math.Hypot(aim.X-eye.X, aim.Y-eye.Y)
	aim.Z += 3 * weight
	wide := min(48., 360/math.Pi*math.Atan2(10.5*aspect, distance))
	return aim, blend(fov, max(fov, wide), weight)
}

// Package input maps raw transmitter channels to normalized pilot commands.
package input

import (
	"errors"
	"math"
)

type Channel struct {
	Axis             int
	Min, Center, Max int
	Reverse          bool
	Deadband         float64
}
type Profile [4]Channel
type Command struct{ Roll, Pitch, Yaw, Throttle float64 }

func (p Profile) Validate(axes int) error {
	for i, c := range p {
		if c.Axis < 0 || c.Axis >= axes || c.Min >= c.Center || c.Center >= c.Max || c.Min < -32768 || c.Max > 32767 || !(c.Deadband >= 0 && c.Deadband < 1) {
			return errors.New("invalid channel calibration")
		}
		for _, prior := range p[:i] {
			if prior.Axis == c.Axis {
				return errors.New("duplicate axis")
			}
		}
	}
	return nil
}

func (p Profile) Read(raw []int) (Command, error) {
	if err := p.Validate(len(raw)); err != nil {
		return Command{}, err
	}
	var v [4]float64
	for i, c := range p {
		x := max(c.Min, min(c.Max, raw[c.Axis]))
		scale := c.Max - c.Center
		if x < c.Center {
			scale = c.Center - c.Min
		}
		y := float64(x-c.Center) / float64(scale)
		if c.Reverse {
			y = -y
		}
		if i == 3 {
			y = (y + 1) / 2
		}
		v[i] = math.Copysign(max(0, math.Abs(y)-c.Deadband)/(1-c.Deadband), y)
	}
	return Command{v[0], v[1], v[2], v[3]}, nil
}

// Discover uses three snapshots in neutral, positive and negative order.
// For throttle the neutral snapshot is ignored and the midpoint is derived.
func Discover(neutral, positive, negative []int, throttle bool) (Channel, error) {
	if len(positive) != len(negative) || len(neutral) != len(positive) {
		return Channel{}, errors.New("device changed")
	}
	axis, travel := -1, 0
	for i, v := range positive {
		d := int(math.Abs(float64(v - negative[i])))
		if d > travel {
			axis, travel = i, d
		}
	}
	if travel < 4096 {
		return Channel{}, errors.New("move one stick through full travel")
	}
	a, b := positive[axis], negative[axis]
	c := Channel{axis, min(a, b), neutral[axis], max(a, b), a < b, .03}
	if throttle {
		c.Center = (a + b) / 2
	}
	if c.Center <= c.Min || c.Center >= c.Max {
		return Channel{}, errors.New("center outside endpoints")
	}
	return c, nil
}

// Gate latches on loss of focus or input. Reconnection alone never resumes.
type Gate struct{ Paused bool }

func (g *Gate) Allow(ready, resume bool, throttle float64) bool {
	if !ready {
		g.Paused = true
	} else if resume && throttle >= 0 && throttle <= .05 {
		g.Paused = false
	}
	return !g.Paused
}

// Sample crosses the local pipe from the SDL reader to the renderer.
type Sample struct {
	Connected  bool
	Command    Command
	UnixMillis int64
}

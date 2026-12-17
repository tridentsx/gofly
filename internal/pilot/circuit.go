package pilot

import (
	"math"

	"example.com/rcsim/internal/input"
	"example.com/rcsim/internal/sim"
)

// Circuit flies two right-hand half turns linked by a downwind leg.
// Feedback only changes pilot inputs, never the simulated aircraft state.
type Circuit struct{ Loop *Loop }

func clamp(x, limit float64) float64 { return min(limit, max(-limit, x)) }
func (c Circuit) Command(tick uint64) input.Command {
	return c.command(tick, false)
}

// ScenicCircuit carries the tracked aircraft around the pilot station
// before returning to the same runway. Used for panoramic field tours.
type ScenicCircuit struct{ Loop *Loop }

func (c ScenicCircuit) Command(tick uint64) input.Command {
	return Circuit{c.Loop}.command(tick, true)
}
func (c Circuit) command(tick uint64, scenic bool) input.Command {
	f := c.Loop.Now
	trim := c.Loop.Level.Command
	t := float64(tick) / sim.Hz
	nose := f.Attitude.Rotate(sim.Vec{X: 1})
	right := f.Attitude.Rotate(sim.Vec{Y: 1})
	down := f.Attitude.Rotate(sim.Vec{Z: 1})
	bank := math.Atan2(right.Z, down.Z)
	pitch := math.Asin(-nose.Z)
	course := math.Atan2(f.Velocity.Y, f.Velocity.X)
	wind := c.Loop.Weather.WindAt(tick)
	speed := f.Velocity.Add(wind.Scale(-1)).Length()
	height := -f.Position.Z
	heading := math.Pi * (clamp(max(0., (t-8)/6), 1) + clamp(max(0., (t-26)/6), 1))
	target := 8.
	final := 32.
	if scenic {
		// A left crosswind leg takes the aircraft across the runway offset
		// and onto the clubhouse side of the pilot. Climb for roof clearance.
		heading = -math.Pi * (clamp(max(0., (t-8)/10), 1) + clamp(max(0., (t-29)/10), 1))
		final = 39
		target = 8 + 3*min(1., max(0., (t-10)/5))
		// Start descending in the base turn to leave enough rollout distance.
		target -= min(5., max(0., (t-30)*.65))
	}
	if t >= final {
		heading = clamp((22-f.Position.Y)*.045, .5)
		target = min(target, max(0., (-f.Position.X-45)*.075))
	}
	err := math.Remainder(heading-course, 2*math.Pi)
	desired := clamp(2*err, .68)
	roll := .65*(desired-bank) - .13*f.Omega.X
	yaw := .22*desired - .07*f.Omega.Z
	// Blend into stronger runway steering as the crosswind rises.
	straight := clamp(.7*err-.12*f.Omega.Z, .2)
	cross := clamp(1.1*err-.25*f.Omega.Z+.14*wind.Y, .85)
	mix := min(1., math.Abs(wind.Y)/.5)
	if t < 5 && height < .35 {
		yaw += (cross - yaw) * mix
	}
	climb := clamp(.7*(target-height), 1.65)
	throttle := trim.Throttle + .13*(12-speed) + .095*climb + .13*bank*bank
	theta := .032 + climb/12 + .15*bank*bank
	if t < 5 {
		throttle = 1
		theta = clamp((speed-9)*.06, .16)
		if speed < 9 {
			theta = 0
		}
	}
	if t > final && height < 1.2 {
		throttle = 0
		theta = .06
		if height < .35 {
			theta = 0
		}
	}
	elevator := trim.Pitch + 1.55*(theta-pitch) - .17*f.Omega.Y
	if t > final && height < .28 {
		// Steer the nose wheel back to the centreline during rollout.
		if f.Velocity.Length() > 1 {
			return input.Command{Yaw: straight + (cross-straight)*mix}
		}
		return input.Command{}
	}
	return input.Command{Roll: roll, Pitch: elevator, Yaw: yaw, Throttle: throttle}
}

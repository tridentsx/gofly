package main

import (
	"fmt"
	"math"

	"example.com/rcsim/internal/aircraft"
	"example.com/rcsim/internal/sim"
	"kaijuengine.com/matrix"
)

// The parked demonstration drives the visual hinges only. The pilot loop
// stays on the runway with zero throttle and an unchanged replay buffer.
func controlSweep(seconds float64, m aircraft.Model) (sim.Controls, string) {
	t := math.Mod(seconds, 15)
	// Hold each endpoint long enough to see both halves of the movement.
	a := math.Sin(2 * math.Pi * math.Mod(t, 5) / 5)
	travel := min(1., max(-1., 1.5*a))
	switch {
	case t < 5:
		return sim.Controls{Roll: travel * m.Wing.Limit}, "AILERONS"
	case t < 10:
		return sim.Controls{Pitch: travel * m.Tail.Limit}, "ELEVATOR"
	default:
		return sim.Controls{Yaw: travel * m.Fin.Limit}, "RUDDER"
	}
}

func surfaceReadout(u sim.Controls, ratio float64) string {
	a := u.SurfaceAngles(ratio)
	degrees := func(x float64, positive, negative string) string {
		v := x * 180 / math.Pi
		if math.Abs(v) < .05 {
			return "0.0"
		}
		if v < 0 {
			return fmt.Sprintf("%.1f %s", -v, negative)
		}
		return fmt.Sprintf("%.1f %s", v, positive)
	}
	return fmt.Sprintf("DEG   L AIL %s    R AIL %s    ELEV %s    RUD %s",
		degrees(-a[sim.Left], "UP", "DN"), degrees(a[sim.Right], "UP", "DN"),
		degrees(a[sim.Stabilizer], "UP", "DN"), degrees(a[sim.Fin], "R", "L"))
}

// Lock the view to the aircraft so rolling and pitching do not obscure
// deflection. A tighter tail shot is safe only during the parked sweep.
func inspectionView(s sim.State, tail bool, aspect float64) (eye, target, up matrix.Vec3, hfov float64) {
	offset := sim.Vec{X: -2.55, Y: .28, Z: -.64}
	aim := sim.Vec{X: -.22, Z: -.09}
	width := 2.18
	if tail {
		offset = sim.Vec{X: -1.79, Y: .24, Z: -.34}
		aim = sim.Vec{X: -.81, Z: -.115}
		width = .9
	}
	point := func(v sim.Vec) matrix.Vec3 { return world(s.Position.Add(s.Attitude.Rotate(v))) }
	hfov = 360 / math.Pi * math.Atan(max(width, aspect*.62)/(2*offset.Add(aim.Scale(-1)).Length()))
	return point(offset), point(aim), world(s.Attitude.Rotate(sim.Vec{Z: -1})), hfov
}

func (g *game) previewRadio() bool {
	return g.rear && g.manualRadio() && g.signal && g.gate.Paused && !g.flight.Now.Crashed && !g.menu.open
}

// Show settled servo positions without stepping physics or driving the motor.
func (g *game) previewSurfaces() sim.Controls {
	m := g.flight.Aircraft()
	return sim.Controls{
		Roll:  g.sticks.Roll * m.Wing.Limit,
		Pitch: min(1., max(-1., g.sticks.Pitch+g.flight.Level.Command.Pitch)) * m.Tail.Limit,
		Yaw:   g.sticks.Yaw * m.Fin.Limit,
	}
}

// flightReport summarizes the simulation for -stats, so a stalled flight can
// be told apart from a stalled renderer.
func (g *game) flightReport() string {
	if g.start != nil || g.splash != nil {
		return "Flight: menu"
	}
	s := g.flight.Now
	mode := "keyboard"
	switch {
	case g.circuit:
		mode = "circuit"
	case g.demo:
		mode = "demo"
	case g.radio != nil:
		mode = "usb"
	}
	return fmt.Sprintf("Flight: %s sim %.1fs | pos %.1f %.1f alt %.2f m | %.1f m/s | paused %t focused %t crashed %t lag %t | %s",
		mode, s.Seconds(), s.Position.X, s.Position.Y, -s.Position.Z, s.Velocity.Length(), g.gate.Paused, g.host.Window.IsFocused(), s.Crashed, g.flight.Lag, g.lastStatus)
}

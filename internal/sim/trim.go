package sim

import (
	"fmt"
	"math"
)

type Trim struct {
	State                 State
	Elevator, Descent     float64 // radians, positive pull and positive down
	Along, Normal, Moment float64 // residual N, N, N m
}

func glideState(speed, alpha, descent float64) State {
	half := (alpha - descent) / 2
	return State{Velocity: Vec{X: speed * math.Cos(descent), Z: speed * math.Sin(descent)}, Attitude: Quaternion{W: math.Cos(half), Y: math.Sin(half)}}
}

// balance solves pitch first, then returns the excess aerodynamic force
// magnitude over weight. Rotating the flight path does not change air loads.
func (g Glider) balance(speed, alpha float64) (Trim, float64, error) {
	s := glideState(speed, alpha, 0)
	lo, hi := -elevatorLimit, elevatorLimit
	for range 40 {
		e := (lo + hi) / 2
		l, err := g.Loads(s, e)
		if err != nil {
			return Trim{}, 0, err
		}
		if l.Moment.Y < 0 {
			lo = e
		} else {
			hi = e
		}
		if math.Abs(l.Moment.Y) > 1e-10 {
			continue
		}
		force := s.Attitude.Rotate(l.Force)
		lift, drag := -force.Z, -force.X
		weight := gliderBody.Mass * Gravity
		descent := math.Atan2(drag, lift)
		t := Trim{State: glideState(speed, alpha, descent), Elevator: e, Descent: descent,
			Along: weight*math.Sin(descent) - drag, Normal: lift - weight*math.Cos(descent), Moment: l.Moment.Y}
		return t, math.Hypot(lift, drag) - weight, nil
	}
	return Trim{}, 0, fmt.Errorf("pitch balance exceeds elevator authority at %.3f degrees", alpha/rad)
}

// Trim searches the rising wing branch for an upright steady glide.
func (g Glider) Trim(speed float64) (Trim, error) {
	if !finite(speed) || speed <= 0 || !finite(g.CG) || math.Abs(g.CG) > .05 {
		return Trim{}, fmt.Errorf("trim requires positive finite speed and CG within ±0.05 m")
	}
	var lo float64
	bracket := false
	for i := -8; i <= 20; i++ {
		hi := float64(i) * .5 * rad
		t, excess, err := g.balance(speed, hi)
		if err != nil || t.Descent >= math.Pi/2 {
			bracket = false
			continue
		}
		if math.Abs(excess) < 1e-8 {
			return t, nil
		}
		if excess < 0 {
			lo = hi
			bracket = true
			continue
		}
		if !bracket {
			break
		}
		for range 40 {
			mid := (lo + hi) / 2
			t, excess, err = g.balance(speed, mid)
			if err != nil {
				return Trim{}, err
			}
			if math.Abs(excess) < 1e-8 {
				return t, nil
			}
			if excess < 0 {
				lo = mid
			} else {
				hi = mid
			}
		}
		break
	}
	return Trim{}, fmt.Errorf("no steady glide trim at %g m/s with CG %g m within angle and elevator limits", speed, g.CG)
}

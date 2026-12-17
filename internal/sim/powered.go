package sim

import (
	"errors"
	"math"
)

type Level struct {
	Flight   Flight
	Command  Controls
	Residual Loads // world net force and body moment
}

func (t Trainer) trimPoint(speed float64, x Vec, glide bool) (Level, error) {
	descent, throttle := 0., x.Z
	if glide {
		descent, throttle = x.Z, 0
	}
	f := Flight{State: glideState(speed, x.X, descent), Servo: Controls{Pitch: x.Y, Throttle: throttle}}
	r, err := t.Evaluate(f, Vec{})
	if err != nil {
		return Level{}, err
	}
	force := f.Attitude.Rotate(r.Total.Force)
	force.Z += t.body.Mass * Gravity
	cmd := Controls{Pitch: x.Y / t.model.Tail.Limit, Throttle: throttle}
	return Level{f, cmd, Loads{force, r.Total.Moment}}, nil
}
func (l Level) residual() Vec {
	return Vec{l.Residual.Force.X, l.Residual.Force.Z, l.Residual.Moment.Y}
}

// LevelTrim solves for pitch, elevator and throttle by bounded Newton steps.
func (t Trainer) LevelTrim(speed float64) (Level, error) {
	if !finite(speed) || speed <= 0 {
		return Level{}, errors.New("invalid trim speed")
	}
	return t.solveTrim(speed, false)
}

// GlideTrim solves for angle of attack, elevator and descent angle at
// idle using the selected aircraft's own polar, mass and propeller drag.
func (t Trainer) GlideTrim(speed float64) (Level, error) {
	if !finite(speed) || speed <= 0 {
		return Level{}, errors.New("invalid glide speed")
	}
	return t.solveTrim(speed, true)
}

func (t Trainer) solveTrim(speed float64, glide bool) (Level, error) {
	x := Vec{2 * rad, 5 * rad, .3}
	if glide {
		x.Z = .12
	}
	for range 25 {
		l, err := t.trimPoint(speed, x, glide)
		if err != nil {
			return Level{}, err
		}
		if l.Residual.Force.Length() < 1e-7 && l.Residual.Moment.Length() < 1e-8 {
			return l, nil
		}
		b := l.residual()
		const eps = 1e-6
		var cols [3]Vec
		for j, d := range []Vec{{X: eps}, {Y: eps}, {Z: eps}} {
			trial, err := t.trimPoint(speed, x.Add(d), glide)
			if err != nil {
				return Level{}, err
			}
			cols[j] = trial.residual().Add(b.Scale(-1)).Scale(1 / eps)
		}
		a, c, d := cols[0], cols[1], cols[2]
		det := a.dot(c.Cross(d))
		if math.Abs(det) < 1e-12 {
			break
		}
		correction := Vec{b.dot(c.Cross(d)), b.dot(d.Cross(a)), b.dot(a.Cross(c))}
		x = x.Add(correction.Scale(-1 / det))
		x.X = min(10*rad, max(-4*rad, x.X))
		limit := t.model.Tail.Limit
		x.Y = min(limit, max(-limit, x.Y))
		x.Z = min(1., max(0., x.Z))
	}
	if glide {
		return Level{}, errors.New("no glide trim at selected speed")
	}
	return Level{}, errors.New("no powered level trim within speed, elevator and thrust limits")
}

// Maneuver is a smooth five-second command sequence relative to trim.
func Maneuver(trim Controls, seconds float64) Controls {
	if seconds <= 0 || seconds >= 5 {
		return trim
	}
	phase := 2 * math.Pi * seconds / 5
	envelope := .5 * (1 - math.Cos(phase))
	trim.Roll += .08 * envelope * math.Sin(2*phase)
	trim.Pitch += .05 * envelope * math.Sin(phase)
	trim.Yaw += .06 * envelope * math.Sin(2*phase)
	trim.Throttle += .06 * envelope
	return trim
}

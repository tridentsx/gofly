package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"math"

	"example.com/rcsim/internal/aero"
	"example.com/rcsim/internal/sim"
)

const degree = math.Pi / 180

var polar = aero.SyntheticWing()

type settings struct {
	Axis                     string
	Angle, Speed, Area, Mass float64
}

func defaults() settings { return settings{"angle", 4, 10, .3, 1.5} }

type point struct {
	Angle, Speed, CL, CD, Weight float64
	aero.Loads
	Clamped bool
}

func (s settings) sample() (point, error) {
	p := point{Angle: s.Angle, Speed: s.Speed, Weight: s.Mass * sim.Gravity}
	if !(p.Weight > 0) || math.IsInf(p.Weight, 0) {
		return point{}, errors.New("mass must be positive and weight finite")
	}
	var err error
	p.CL, p.CD, p.Clamped, err = polar.Lookup(s.Angle * degree)
	if err != nil {
		return point{}, err
	}
	p.Loads, err = aero.Evaluate(aero.Conditions{Density: 1.2, Speed: s.Speed, Area: s.Area, CL: p.CL, CD: p.CD})
	return p, err
}

type experiment struct {
	Current point
	Curve   []point
}

func calculate(s settings) (experiment, error) {
	current, err := s.sample()
	if err != nil {
		return experiment{}, err
	}
	e := experiment{Current: current}
	var lo, hi int
	switch s.Axis {
	case "angle":
		lo, hi = -20, 24
	case "speed":
		lo, hi = 0, 40
	default:
		return experiment{}, errors.New("axis must be angle or speed")
	}
	for x := lo; x <= hi; x++ {
		if s.Axis == "angle" {
			s.Angle = float64(x)
		} else {
			s.Speed = float64(x)
		}
		p, err := s.sample()
		if err != nil {
			return experiment{}, err
		}
		e.Curve = append(e.Curve, p)
	}
	return e, nil
}

func sweep(args []string, out, diag io.Writer) error {
	s := defaults()
	f := flag.NewFlagSet("sweep", flag.ContinueOnError)
	f.SetOutput(diag)
	f.StringVar(&s.Axis, "axis", s.Axis, "angle or speed")
	f.Float64Var(&s.Angle, "angle", s.Angle, "fixed incidence in degrees for speed sweep")
	f.Float64Var(&s.Speed, "speed", s.Speed, "fixed airspeed in m/s for angle sweep")
	f.Float64Var(&s.Area, "area", s.Area, "wing area in m²")
	f.Float64Var(&s.Mass, "mass", s.Mass, "mass in kg")
	if err := f.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if f.NArg() != 0 {
		return errors.New("unexpected sweep arguments")
	}
	e, err := calculate(s)
	if err != nil {
		return err
	}
	if _, err = fmt.Fprintln(out, "fixture,angle_deg,speed_m_s,cl,cd,pressure_pa,lift_n,drag_n,weight_n,clamped"); err != nil {
		return err
	}
	for _, p := range e.Curve {
		if _, err = fmt.Fprintf(out, "synthetic-v1,%g,%g,%g,%g,%g,%g,%g,%g,%t\n", p.Angle, p.Speed, p.CL, p.CD, p.Pressure, p.Lift, p.Drag, p.Weight, p.Clamped); err != nil {
			return err
		}
	}
	if e.Curve[0].Clamped {
		fmt.Fprintln(diag, "warning: outside synthetic range [-20°, 24°], using endpoint coefficients")
	}
	return nil
}

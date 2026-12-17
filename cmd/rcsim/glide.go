package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"math"

	"example.com/rcsim/internal/sim"
)

type sample struct {
	time, pull float64
	values     [4]float64
}

func flight(g sim.Glider, t sim.Trim) ([]sample, error) {
	s := t.State
	s.Position.Z = -50
	rows := make([]sample, 0, 10*sim.Hz+1)
	for {
		pull := 0.
		if s.Tick >= sim.Hz && s.Tick < sim.Hz+sim.Hz/2 {
			pull = 3
		}
		rows = append(rows, sample{s.Seconds(), pull, [4]float64{sim.Pitch(s) / degree, sim.Alpha(s) / degree, -s.Position.Z, math.Hypot(s.Velocity.X, s.Velocity.Z)}})
		if s.Tick == 10*sim.Hz {
			return rows, nil
		}
		if err := g.Step(&s, t.Elevator+pull*degree); err != nil {
			return nil, fmt.Errorf("tick %d: %w", s.Tick, err)
		}
	}
}

func glide(args []string, out, diag io.Writer) error {
	f := flag.NewFlagSet("glide", flag.ContinueOnError)
	f.SetOutput(diag)
	speed := f.Float64("speed", 12, "trim airspeed in m/s")
	cg := f.Float64("cg", .02, "CG in metres forward of wing centre")
	trimOnly := f.Bool("trim", false, "report steady glide without applying a pulse")
	csv := f.Bool("csv", false, "write full pulse trace")
	svg := f.Bool("svg", false, "write four-panel SVG plot")
	if err := f.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if f.NArg() != 0 || *csv && *svg || *trimOnly && (*csv || *svg) {
		return errors.New("usage: rcsim glide [-speed m/s] [-cg metres] [-csv | -svg | -trim]")
	}
	g := sim.Glider{CG: *cg}
	t, err := g.Trim(*speed)
	if err != nil {
		return err
	}
	if !*csv && !*svg {
		_, err = fmt.Fprintf(out, "Synthetic glider v1  |  %.2f m/s  |  CG %+.3f m\nTrim: alpha %.3f°, descent %.3f°, elevator %+.3f°\nResiduals: along %.3g N, normal %.3g N, pitch %.3g N·m\n", *speed, *cg, sim.Alpha(t.State)/degree, t.Descent/degree, t.Elevator/degree, t.Along, t.Normal, t.Moment)
		if err != nil {
			return err
		}
		if *trimOnly {
			return nil
		}
	}
	rows, err := flight(g, t)
	if err != nil {
		return err
	}
	if *svg {
		return plotFlight(out, rows, *cg, *speed)
	}
	if *csv {
		if _, err = fmt.Fprintln(out, "time_s,pull_deg,pitch_deg,alpha_deg,height_m,speed_m_s"); err != nil {
			return err
		}
		for _, r := range rows {
			v := r.values
			if _, err = fmt.Fprintf(out, "%g,%g,%g,%g,%g,%g\n", r.time, r.pull, v[0], v[1], v[2], v[3]); err != nil {
				return err
			}
		}
		return nil
	}
	if _, err = fmt.Fprintln(out, "\n time (s)  pull (°)  pitch (°)  alpha (°)  height (m)  speed (m/s)"); err != nil {
		return err
	}
	for i, r := range rows {
		if i%(sim.Hz/2) != 0 {
			continue
		}
		v := r.values
		if _, err = fmt.Fprintf(out, "%9.1f%10.1f%11.3f%11.3f%12.3f%13.3f\n", r.time, r.pull, v[0], v[1], v[2], v[3]); err != nil {
			return err
		}
	}
	return nil
}

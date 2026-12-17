package main

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"example.com/rcsim/internal/sim"
)

func drop(args []string, out, diag io.Writer) error {
	flags := flag.NewFlagSet("drop", flag.ContinueOnError)
	flags.SetOutput(diag)
	ticks := flags.Int("ticks", 2*sim.Hz, "number of 4 ms steps")
	csv := flags.Bool("csv", false, "write initial state and every tick")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 || *ticks < 0 {
		return errors.New("usage: rcsim drop [-ticks nonnegative_integer] [-csv]")
	}
	m := sim.Model{Mass: 1.5, Inertia: sim.Vec{X: 1, Y: 1, Z: 1}}
	s := sim.State{Attitude: sim.Quaternion{W: 1}}
	if *csv {
		if _, err := fmt.Fprintln(out, "tick,time_s,x_m,y_m,z_m,vx_m_s,vy_m_s,vz_m_s,qw,qx,qy,qz,p_rad_s,q_rad_s,r_rad_s"); err != nil {
			return err
		}
	}
	for {
		if *csv {
			p, v, q, w := s.Position, s.Velocity, s.Attitude, s.Omega
			if _, err := fmt.Fprintf(out, "%d,%g,%g,%g,%g,%g,%g,%g,%g,%g,%g,%g,%g,%g,%g\n", s.Tick, s.Seconds(), p.X, p.Y, p.Z, v.X, v.Y, v.Z, q.W, q.X, q.Y, q.Z, w.X, w.Y, w.Z); err != nil {
				return err
			}
		}
		if s.Tick == uint64(*ticks) {
			break
		}
		if err := sim.Step(&s, m, sim.Loads{}); err != nil {
			return fmt.Errorf("tick %d: %w", s.Tick+1, err)
		}
	}
	if *csv {
		return nil
	}
	_, err := fmt.Fprintf(out, "Tick: %d\nTime: %g s\nDownward travel: %.10g m\nDownward speed: %.10g m/s\n", s.Tick, s.Seconds(), s.Position.Z, s.Velocity.Z)
	return err
}

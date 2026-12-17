package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"math"

	"example.com/rcsim/internal/aircraft"
	"example.com/rcsim/internal/pilot"
	"example.com/rcsim/internal/sim"
)

func practice(args []string, out, diag io.Writer) error {
	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	flags.SetOutput(diag)
	csv := flags.Bool("csv", false, "export every tick")
	gear := sim.GrassGear()
	var pt60 bool
	if args[0] == "circuit" {
		flags.BoolVar(&pt60, "pt60", false, "experimental PT-60")
	}
	sink := 1.6
	bounce := args[0] == "bounce"
	flags.Float64Var(&gear.Damping, "damping", gear.Damping, "main-wheel damping in N s/m")
	flags.Float64Var(&gear.Stiffness, "stiffness", gear.Stiffness, "main-wheel stiffness in N/m")
	if bounce {
		flags.Float64Var(&sink, "sink", sink, "downward speed at contact in m/s")
	}
	if err := flags.Parse(args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("unexpected practice arguments")
	}
	if err := gear.Validate(); err != nil {
		return err
	}
	if *csv {
		if _, err := fmt.Fprintln(out, "tick,time_s,north_m,east_m,height_m,speed_m_s,down_m_s,nose_mm,left_mm,right_mm,nose_n,left_n,right_n,crashed"); err != nil {
			return err
		}
	}
	if bounce {
		return dropGear(out, gear, sink, *csv)
	}
	l, err := pilot.NewProfile(gear, pt60)
	if err != nil {
		return err
	}
	l.Runway()
	demo := pilot.Circuit{Loop: &l}
	airborne, landed := false, false
	for i := 0; i <= 60*sim.Hz; i++ {
		f := l.Now
		g := l.Ground()
		if f.Crashed {
			return fmt.Errorf("crash at tick %d", i)
		}
		event := ""
		switch {
		case i == 0:
			event = "start"
		case !airborne && f.Position.Z < -.30:
			airborne = true
			event = "takeoff"
		case i == 20*sim.Hz:
			event = "downwind"
		case i == 36*sim.Hz:
			event = "approach"
		case airborne && !landed && g.Supported():
			landed = true
			event = "touchdown"
		case i == 60*sim.Hz:
			event = "stop"
		}
		if *csv {
			err = writeGear(out, f, g)
		} else if event != "" {
			_, err = fmt.Fprintf(out, "%6.2f s  %-10s north %7.2f m  east %6.2f m  height %4.2f m  speed %5.2f m/s\n", f.Seconds(), event, f.Position.X, f.Position.Y, -f.Position.Z, f.Velocity.Length())
		}
		if err != nil {
			return err
		}
		if i < 60*sim.Hz {
			if err = l.Frame(1./sim.Hz, demo); err != nil {
				return err
			}
		}
	}
	if !landed || l.Now.Velocity.Length() > .01 {
		return errors.New("circuit did not settle")
	}
	l.Runway()
	if !*csv {
		_, err = fmt.Fprintln(out, "Runway reset at tick", l.Now.Tick)
	}
	return err
}

func writeGear(out io.Writer, f sim.Flight, g sim.Ground) error {
	w := g.Wheels
	_, err := fmt.Fprintf(out, "%d,%g,%g,%g,%g,%g,%g,%g,%g,%g,%g,%g,%g,%t\n", f.Tick, f.Seconds(), f.Position.X, f.Position.Y, -f.Position.Z, f.Velocity.Length(), f.Velocity.Z, 1000*w[0].Compression, 1000*w[1].Compression, 1000*w[2].Compression, w[0].Normal, w[1].Normal, w[2].Normal, f.Crashed)
	return err
}

func dropGear(out io.Writer, g sim.Gear, sink float64, csv bool) error {
	if !(sink > 0 && sink <= 5) {
		return errors.New("expected sink in (0,5] m/s")
	}
	m, err := aircraft.Default()
	if err != nil {
		return err
	}
	a, err := sim.NewTrainer(m, 6, true)
	if err != nil {
		return err
	}
	a = a.WithGear(g)
	height := sim.WheelPoints()[0].Z
	f := sim.Flight{State: sim.State{Attitude: sim.Quaternion{W: 1}, Position: sim.Vec{Z: -height}, Velocity: sim.Vec{Z: sink}}}
	var compression, rebound, peak float64
	for i := 0; i <= sim.Hz*2; i++ {
		contact := g.Contact(f)
		if csv {
			if err := writeGear(out, f, contact); err != nil {
				return err
			}
		}
		normal := 0.
		for _, w := range contact.Wheels {
			compression = max(compression, w.Compression)
			normal += w.Normal
		}
		peak = math.Max(peak, normal)
		rebound = max(rebound, -f.Position.Z-height)
		if f.Crashed || i == 2*sim.Hz {
			break
		}
		if err := a.Step(&f, sim.Controls{}, sim.Vec{}, sim.Hz); err != nil {
			return err
		}
	}
	if csv {
		return nil
	}
	_, err = fmt.Fprintf(out, "Synthetic tyre and gear drop at %.2f m/s\nPeak compression: %.2f mm\nRebound above first contact: %.2f mm\nPeak total normal load: %.2f N\nCrash: %t\n", sink, 1000*compression, 1000*rebound, peak, f.Crashed)
	return err
}

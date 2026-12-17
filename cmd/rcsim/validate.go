package main

import (
	"flag"
	"fmt"
	"io"
	"math"

	"example.com/rcsim/internal/aircraft"
	"example.com/rcsim/internal/sim"
)

// Each manoeuvre starts from its own level trim in calm air.
func validateFlight(args []string, out, diag io.Writer) error {
	flags := flag.NewFlagSet("validate", flag.ContinueOnError)
	flags.SetOutput(diag)
	baseline := flags.Bool("baseline", false, "use the original synthetic trainer")
	trace := flags.Bool("trace", false, "emit 10 Hz CSV traces")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}
	model := aircraft.PT60
	if *baseline {
		model = aircraft.Default
	}
	m, err := model()
	if err != nil {
		return err
	}
	a, err := sim.NewTrainer(m, 6, true)
	if err != nil {
		return err
	}
	level, err := a.LevelTrim(12)
	if err != nil {
		return err
	}
	if *trace {
		_, err = fmt.Fprintln(out, "profile,metric,tick,north_m,east_m,height_m,airspeed_m_s,bank_deg,alpha_deg,roll_cmd,pitch_cmd,yaw_cmd,throttle_cmd,motor_fraction,clamped_so_far")
	} else {
		_, err = fmt.Fprintln(out, m.Source, "experimental | independent measurements pending")
	}
	if err != nil {
		return err
	}
	for _, test := range []struct {
		name  string
		ticks int
	}{
		{"cut_loss_m", 5 * sim.Hz}, {"full_gain_m", 3 * sim.Hz}, {"holdout_bank_deg", sim.Hz / 2},
	} {
		f, u := level.Flight, level.Command
		f.Position.Z = -50
		switch test.name {
		case "cut_loss_m":
			u.Throttle = 0
		case "full_gain_m":
			u.Throttle = 1
		case "holdout_bank_deg":
			u.Roll = .35
		}
		clamped := false
		for i := 0; i <= test.ticks; i++ {
			if i > 0 {
				if err := a.Step(&f, u, sim.Vec{}, sim.Hz); err != nil {
					return err
				}
			}
			r, err := a.Evaluate(f, sim.Vec{})
			if err != nil {
				return err
			}
			clamped = clamped || r.Outside != [sim.Parts]bool{}
			if i%(sim.Hz/10) != 0 && i != test.ticks {
				continue
			}
			bank := math.Atan2(f.Attitude.Rotate(sim.Vec{Y: 1}).Z, f.Attitude.Rotate(sim.Vec{Z: 1}).Z) / degree
			if *trace {
				_, err = fmt.Fprintf(out, "%s,%s,%d,%.6f,%.6f,%.6f,%.6f,%.6f,%.6f,%.6f,%.6f,%.6f,%.6f,%.6f,%t\n", m.Source, test.name, i, f.Position.X, f.Position.Y, -f.Position.Z, r.Airspeed, bank, r.Alpha/degree, u.Roll, u.Pitch, u.Yaw, u.Throttle, f.Servo.Throttle, clamped)
			} else if i == test.ticks {
				value := f.Position.Z + 50
				if test.name == "full_gain_m" {
					value = -value
				}
				if test.name == "holdout_bank_deg" {
					value = bank
				}
				_, err = fmt.Fprintf(out, "%s %.4f (polar clamped: %t)\n", test.name, value, clamped)
			}
			if err != nil {
				return err
			}
		}
	}
	return nil
}

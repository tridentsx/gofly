package main

import (
	"encoding/csv"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"example.com/rcsim/internal/aircraft"
	"example.com/rcsim/internal/sim"
)

func runTrainer(args []string, out, diag io.Writer) error {
	flags := flag.NewFlagSet("trainer", flag.ContinueOnError)
	flags.SetOutput(diag)
	path := flags.String("aircraft", "", "version 1 JSON (default embedded trainer)")
	speed := flags.Float64("speed", 12, "level trim airspeed (m/s)")
	strips := flags.Int("strips", 6, "strips per half-wing (6 or 12)")
	hz := flags.Int("hz", 250, "ticks per second (250 or 500)")
	wind := sim.Vec{}
	flags.Float64Var(&wind.X, "north", 0, "wind north (m/s)")
	flags.Float64Var(&wind.Y, "east", 0, "wind east (m/s)")
	flags.Float64Var(&wind.Z, "down", 0, "wind down (m/s)")
	wash := flags.Bool("wash", true, "apply propwash to tail and fin")
	steady := flags.Bool("steady", false, "hold trim instead of flying the scripted manoeuvre")
	export := flags.Bool("csv", false, "export per-component diagnostics at every tick")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 || (*hz != 250 && *hz != 500) {
		return errors.New("expected trainer flags and 250 or 500 Hz")
	}
	m, err := aircraft.Default()
	if *path != "" {
		file, e := os.Open(*path)
		if e != nil {
			return e
		}
		defer file.Close()
		m, err = aircraft.Decode(file)
	}
	if err != nil {
		return err
	}
	a, err := sim.NewTrainer(m, *strips, *wash)
	if err != nil {
		return err
	}
	level, err := a.LevelTrim(*speed)
	if err != nil {
		return err
	}
	f := level.Flight
	f.Position.Z = -50
	f.Velocity = f.Velocity.Add(wind)
	w := csv.NewWriter(out)
	if *export {
		if err := w.Write(strings.Split("tick,time_s,x_m,y_m,z_m,qw,qx,qy,qz,airspeed_m_s,groundspeed_m_s,alpha_deg,beta_deg,aileron_deg,elevator_deg,rudder_deg,motor_fraction,normal_g,component,fx_n,fy_n,fz_n,mx_nm,my_nm,mz_nm,polar_clamped", ",")); err != nil {
			return err
		}
	} else {
		fmt.Fprintf(out, "%s | %d Hz | %d strips per side | wash %t\nTrim at %.2f m/s: alpha %.3f°, elevator %.3f°, throttle %.2f%%\nResidual %.3g N, %.3g N·m\n", m.Source, *hz, *strips, *wash, *speed, sim.Alpha(f.State)/degree, f.Servo.Pitch/degree, 100*level.Command.Throttle, level.Residual.Force.Length(), level.Residual.Moment.Length())
	}
	for i := 0; i <= 5*(*hz); i++ {
		sec := f.Seconds()
		r, err := a.Evaluate(f, wind)
		if err != nil {
			return fmt.Errorf("tick %d: %w", i, err)
		}
		if *export {
			if err := writeReport(w, sec, f, r); err != nil {
				return err
			}
		} else {
			if r.Outside != [sim.Parts]bool{} {
				fmt.Fprintf(diag, "tick %d: polar clamped %v\n", i, r.Outside)
			}
			if i%*hz == 0 {
				_, err = fmt.Fprintf(out, "%.0f s  N/E/height %.3f %.3f %.3f m  air %.3f m/s  ground %.3f m/s  normal %.3f g\n", sec, f.Position.X, f.Position.Y, -f.Position.Z, r.Airspeed, r.Groundspeed, r.NormalG)
				if err != nil {
					return err
				}
			}
		}
		if i == 5*(*hz) {
			break
		}
		u := level.Command
		if !*steady {
			u = sim.Maneuver(u, (float64(i)+.5)/float64(*hz))
		}
		if err := a.Step(&f, u, wind, *hz); err != nil {
			return fmt.Errorf("tick %d: %w", i, err)
		}
	}
	w.Flush()
	return w.Error()
}

func writeReport(w *csv.Writer, sec float64, f sim.Flight, r sim.Report) error {
	names := [sim.Parts]string{"left_wing", "right_wing", "tail", "fin", "fuselage", "propeller"}
	row := []string{strconv.FormatUint(f.Tick, 10)}
	p, q, s := f.Position, f.Attitude, f.Servo
	for _, v := range []float64{sec, p.X, p.Y, p.Z, q.W, q.X, q.Y, q.Z, r.Airspeed, r.Groundspeed, r.Alpha / degree, r.Beta / degree, s.Roll / degree, s.Pitch / degree, s.Yaw / degree, s.Throttle, r.NormalG} {
		row = append(row, strconv.FormatFloat(v, 'g', -1, 64))
	}
	for i, l := range r.Components {
		record := append(row, names[i])
		for _, v := range []float64{l.Force.X, l.Force.Y, l.Force.Z, l.Moment.X, l.Moment.Y, l.Moment.Z} {
			record = append(record, strconv.FormatFloat(v, 'g', -1, 64))
		}
		if err := w.Write(append(record, strconv.FormatBool(r.Outside[i]))); err != nil {
			return err
		}
	}
	return nil
}

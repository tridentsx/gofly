package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"example.com/rcsim/internal/aero"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, out, diagnostics io.Writer) error {
	if len(args) > 0 {
		switch args[0] {
		case "tunnel":
			return tunnel(args[1:], out, diagnostics)
		case "circuit", "bounce":
			return practice(args, out, diagnostics)
		case "validate":
			return validateFlight(args[1:], out, diagnostics)
		case "trainer":
			return runTrainer(args[1:], out, diagnostics)
		case "glide":
			return glide(args[1:], out, diagnostics)
		case "drop":
			return drop(args[1:], out, diagnostics)
		case "sweep":
			return sweep(args[1:], out, diagnostics)
		case "lab":
			return lab(args[1:], out, diagnostics)
		}
	}
	return errors.New("usage: rcsim {tunnel|drop|sweep|lab|glide|trainer|circuit|validate|bounce} [flags]")
}

func tunnel(args []string, out, diagnostics io.Writer) error {
	flags := flag.NewFlagSet("tunnel", flag.ContinueOnError)
	flags.SetOutput(diagnostics)
	var c aero.Conditions
	flags.Float64Var(&c.Density, "rho", 1.2, "air density (kg/m³)")
	flags.Float64Var(&c.Speed, "speed", 10, "airspeed (m/s)")
	flags.Float64Var(&c.Area, "area", 0.30, "reference area (m²)")
	flags.Float64Var(&c.CL, "cl", 0.60, "lift coefficient")
	flags.Float64Var(&c.CD, "cd", 0.04, "drag coefficient")
	csv := flags.Bool("csv", false, "write CSV with a header")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}
	loads, err := aero.Evaluate(c)
	if err != nil {
		return err
	}
	if *csv {
		_, err = fmt.Fprintf(out, "dynamic_pressure_pa,lift_n,drag_n\n%g,%g,%g\n", loads.Pressure, loads.Lift, loads.Drag)
	} else {
		_, err = fmt.Fprintf(out, "Dynamic pressure: %.12g Pa\nLift: %.12g N\nDrag: %.12g N\n", loads.Pressure, loads.Lift, loads.Drag)
	}
	return err
}

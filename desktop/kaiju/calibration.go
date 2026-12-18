package main

import (
	"bufio"
	"fmt"
	"io"

	"example.com/rcsim/internal/input"
)

func calibrateRadio(in io.Reader, out io.Writer, read func() (axes, error)) (input.Profile, error) {
	scanner := bufio.NewScanner(in)
	var c calibrator
	fmt.Fprintln(out, "Keep other sticks still. Hold each position and press Enter.")
	for {
		step := c.step
		fmt.Fprintf(out, "%s > ", calibrationSteps[step/3][step%3])
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				return c.profile, err
			}
			return c.profile, io.ErrUnexpectedEOF
		}
		v, err := read()
		if err != nil {
			return c.profile, err
		}
		done, err := c.capture(v)
		if err != nil {
			return c.profile, err
		}
		if step%3 == 2 {
			ch := c.profile[step/3]
			fmt.Fprintf(out, "Axis %d, reversed %t\n", ch.Axis, ch.Reverse)
		}
		if done {
			return c.profile, nil
		}
	}
}

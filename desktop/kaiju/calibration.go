package main

import (
	"bufio"
	"fmt"
	"io"

	"example.com/rcsim/internal/input"
)

type axes [6]int

func calibrateRadio(in io.Reader, out io.Writer, read func() (axes, error)) (input.Profile, error) {
	scanner := bufio.NewScanner(in)
	var p input.Profile
	fmt.Fprintln(out, "Keep other sticks still. Hold each position and press Enter.")
	for i, steps := range [4][3]string{
		{"Roll center", "Roll right", "Roll left"},
		{"Elevator center", "Elevator pull", "Elevator push"},
		{"Rudder center", "Rudder right", "Rudder left"},
		{"Throttle low", "Throttle high", "Throttle low"},
	} {
		var values [3]axes
		for j, prompt := range steps {
			fmt.Fprintf(out, "%s > ", prompt)
			if !scanner.Scan() {
				if err := scanner.Err(); err != nil {
					return p, err
				}
				return p, io.ErrUnexpectedEOF
			}
			v, err := read()
			if err != nil {
				return p, err
			}
			values[j] = v
		}
		ch, err := input.Discover(values[0][:], values[1][:], values[2][:], i == 3)
		if err != nil {
			return p, err
		}
		for _, prev := range p[:i] {
			if prev.Axis == ch.Axis {
				return p, fmt.Errorf("axis %d already assigned", ch.Axis)
			}
		}
		p[i] = ch
		fmt.Fprintf(out, "Axis %d, reversed %t\n", ch.Axis, ch.Reverse)
	}
	return p, p.Validate(len(axes{}))
}

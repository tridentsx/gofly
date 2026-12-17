package main

import (
	"io"
	"strings"
	"testing"

	"example.com/rcsim/internal/input"
)

func TestWindowsCalibration(t *testing.T) {
	var samples [12]axes
	for i, axis := range []int{2, 0, 5, 3} {
		samples[i*3+1][axis] = 30000
		samples[i*3+2][axis] = -30000
	}
	samples[4], samples[5] = samples[5], samples[4]
	run := func() (input.Profile, error) {
		i := 0
		return calibrateRadio(strings.NewReader(strings.Repeat("\n", 12)), io.Discard, func() (axes, error) { i++; return samples[i-1], nil })
	}
	p, err := run()
	if err != nil {
		t.Fatal(err)
	}
	got, err := p.Read([]int{-30000, 0, 30000, -30000, 0, -30000})
	if err != nil || got != (input.Command{Roll: 1, Pitch: 1, Yaw: -1}) {
		t.Fatal(got, err)
	}
	samples[4], samples[5] = samples[1], samples[2]
	if _, err := run(); err == nil {
		t.Fatal("duplicate assignment accepted")
	}
	if _, err := calibrateRadio(strings.NewReader(""), io.Discard, nil); err != io.ErrUnexpectedEOF {
		t.Fatal(err)
	}
}

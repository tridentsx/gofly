package main

import (
	"bytes"
	"encoding/csv"
	"io"
	"math"
	"strconv"
	"testing"
)

func TestDropCSV(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"drop", "-csv"}, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(&out).ReadAll()
	if err != nil || len(rows) != 502 || len(rows[0]) != 15 {
		t.Fatalf("rows %d, error %v", len(rows), err)
	}
	for tick, row := range rows[1:] {
		sec := float64(tick) / 250
		want := []float64{float64(tick), sec, 0, 0, 9.80665 * sec * sec / 2, 0, 0, 9.80665 * sec, 1, 0, 0, 0, 0, 0, 0}
		for j, field := range row {
			v, err := strconv.ParseFloat(field, 64)
			if err != nil || !(math.Abs(v-want[j]) <= 1e-9) {
				t.Fatalf("tick %d column %s got %q want %g", tick, rows[0][j], field, want[j])
			}
		}
	}
}

func TestDropTicks(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"drop", "-ticks", "0"}, &out, io.Discard); err != nil || out.String() != "Tick: 0\nTime: 0 s\nDownward travel: 0 m\nDownward speed: 0 m/s\n" {
		t.Fatal(out.String(), err)
	}
	if run([]string{"drop", "-ticks", "-1"}, io.Discard, io.Discard) == nil {
		t.Fatal("accepted negative ticks")
	}
}

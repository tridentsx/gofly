package main

import (
	"bytes"
	"encoding/csv"
	"io"
	"testing"
)

func TestTrainerCSV(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"trainer", "-csv", "-steady", "-east", "3", "-hz", "500", "-strips", "12", "-wash=false"}, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	r := csv.NewReader(&out)
	header, err := r.Read()
	if err != nil || len(header) != 26 {
		t.Fatal(header, err)
	}
	for tick := 0; tick <= 2500; tick++ {
		for _, part := range []string{"left_wing", "right_wing", "tail", "fin", "fuselage", "propeller"} {
			row, err := r.Read()
			if err != nil || row[18] != part || row[25] != "false" {
				t.Fatal(tick, row, err)
			}
			if tick == 2500 && (row[1] != "5" || row[9] == row[10]) {
				t.Fatal(row)
			}
		}
	}
	if _, err := r.Read(); err != io.EOF {
		t.Fatal("unexpected CSV length")
	}
}

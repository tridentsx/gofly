package main

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

func TestPractice(t *testing.T) {
	for _, tc := range []struct{ args, want string }{
		{"bounce", "4.49 mm"}, {"bounce -damping 12", "35.39 mm"}, {"bounce -sink 4", "Crash: true"}, {"bounce -csv", "nose_mm,left_mm,right_mm"}, {"circuit", "Runway reset at tick 0"},
	} {
		var out bytes.Buffer
		if err := run(strings.Fields(tc.args), &out, io.Discard); err != nil || !strings.Contains(out.String(), tc.want) {
			t.Fatal(tc.args, err)
		}
	}
	for _, bad := range []string{"bounce -damping -1", "bounce -sink NaN", "circuit -stiffness Inf"} {
		if err := run(strings.Fields(bad), io.Discard, io.Discard); err == nil {
			t.Fatal("accepted", bad)
		}
	}
}

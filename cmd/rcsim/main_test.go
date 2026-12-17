package main

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

func TestTunnel(t *testing.T) {
	for _, tc := range []struct{ args, want string }{
		{"tunnel -rho 1.2 -speed 10 -area 0.30 -cl 0.60 -cd 0.04", "Dynamic pressure: 60 Pa\nLift: 10.8 N\nDrag: 0.72 N\n"},
		{"tunnel -speed 2 -rho 1 -area 2 -cl -1 -cd 0.5 -csv", "dynamic_pressure_pa,lift_n,drag_n\n2,-4,2\n"},
	} {
		var out, diag bytes.Buffer
		err := run(strings.Fields(tc.args), &out, &diag)
		if err != nil || diag.Len() != 0 || out.String() != tc.want {
			t.Errorf("%s got %q diagnostics %q err %v", tc.args, out.String(), diag.String(), err)
		}
	}
}

func TestCommandErrors(t *testing.T) {
	for _, args := range []string{"", "unknown", "tunnel -speed NaN", "tunnel -area 0 -csv", "tunnel extra", "tunnel -cd oops"} {
		var out bytes.Buffer
		if err := run(strings.Fields(args), &out, io.Discard); err == nil || out.Len() != 0 {
			t.Errorf("%q got %q err %v", args, out.String(), err)
		}
	}
}

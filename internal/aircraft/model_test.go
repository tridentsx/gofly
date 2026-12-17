package aircraft

import (
	"math"
	"strings"
	"testing"
)

func TestDefinition(t *testing.T) {
	m, err := Default()
	if err != nil || math.Abs(m.Wing.Dihedral-4*math.Pi/180) > 1e-12 {
		t.Fatal(m, err)
	}
	for _, change := range [][2]string{
		{`"version": 1`, `"version": 2`},
		{`"version": 1`, `"version": 1, "version": 1`},
		{`"cg_m": [0.02, 0, 0],`, ""},
		{`"mass_kg"`, `"mass"`},
		{`"axis": [1, 0, 0]`, `"axis": [1, 0]`},
		{`"axis": [1, 0, 0]`, `"axis": [2, 0, 0]`},
		{`"dihedral_deg": 4`, `"dihedral_deg": null`},
		{"wing-v1", "bogus"}, {"0.75", "1.2"}, {"0.18", "-1"},
		{"0.07", "0"}, {"0.24", "0"}, {"0.12", "-1"},
	} {
		bad := strings.Replace(string(fixture), change[0], change[1], 1)
		if _, err := Decode(strings.NewReader(bad)); err == nil {
			t.Errorf("accepted %v", change)
		}
	}
	if _, err := Decode(strings.NewReader(string(fixture) + "{}")); err == nil {
		t.Fatal("accepted extra object")
	}
}

func TestPT60Installation(t *testing.T) {
	m, err := PT60()
	if err != nil {
		t.Fatal(err)
	}
	p := m.Motor.Installation
	if p.Engine != "SuperTigre .90 glow" || p.Diameter != .3048 || p.Pitch != .2032 {
		t.Fatal(p)
	}
	for _, bad := range []string{"0", "-1", "null"} {
		if _, err := Decode(strings.NewReader(strings.Replace(string(pt60), "0.2032", bad, 1))); err == nil {
			t.Errorf("accepted pitch %s", bad)
		}
	}
}

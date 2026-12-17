package main

import (
	"example.com/rcsim/internal/field"
	"example.com/rcsim/internal/pilot"
	"example.com/rcsim/internal/sim"
	"math"
	"testing"
)

func TestPineRidge(t *testing.T) {
	land, props := ridgeMeshes()
	if len(props.indices) < 10000 {
		t.Fatal("missing scenery")
	}
	for _, v := range land.verts[:field.Size*field.Size] {
		p := v.Position
		if math.Abs(float64(p[1])+.025-field.Height(float64(p[0]), float64(p[2]))) > 1e-4 {
			t.Fatal("height mismatch", p)
		}
	}
	for i := 0; i < 6*(field.Size-1)*(field.Size-1); i += 3 {
		a, b, c := land.verts[land.indices[i]].Position, land.verts[land.indices[i+1]].Position, land.verts[land.indices[i+2]].Position
		if b.Subtract(a).Cross(c.Subtract(a))[1] <= 0 {
			t.Fatal("terrain winding")
		}
		p := a.Add(b).Add(c).Scale(1. / 3)
		if math.Abs(float64(p[1])+.025-field.Height(float64(p[0]), float64(p[2]))) > .001 {
			t.Fatal("triangle interpolation", p)
		}
	}
	for _, fieldID := range []string{"ridge", "ridge-hd"} {
		for _, id := range fleet {
			g := game{circuit: true}
			m, err := newFlightMenu(t.TempDir(), id, fieldID, sim.GrassGear(), sim.Weather{}, &g)
			if err != nil {
				t.Fatal(err)
			}
			if err = m.prepare(&g); err != nil || g.field.name != fieldID {
				t.Fatal(err)
			}
			l := &g.flight
			for range 60 * sim.Hz {
				if err = l.Frame(1./sim.Hz, pilot.Circuit{Loop: l}); err != nil || l.Now.Crashed {
					t.Fatal(id, l.Now.Position, err)
				}
			}
			if !l.Ground().Supported() || l.Now.Velocity.Length() > .01 {
				t.Fatal(id, l.Now.Position)
			}
		}
	}
}

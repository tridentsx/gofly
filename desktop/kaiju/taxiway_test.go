package main

import (
	"example.com/rcsim/internal/field"
	"kaijuengine.com/matrix"
	"testing"
)

func TestTaxiway(t *testing.T) {
	var s skin
	taxiway(&s, matrix.ColorWhite())
	if field.ClubZ+field.BayOffset != field.TaxiZ {
		t.Fatal("bay misaligned")
	}
	// Each pair of triangles shares its full edge with the next section.
	last := float32(field.ClubFront)
	for i := 0; i < len(s.verts); i += 4 {
		a, b, c, d := s.verts[i], s.verts[i+1], s.verts[i+2], s.verts[i+3]
		if a.Position[0] != last || b.Position[0] != last || c.Position[0] <= last || c.Position[0] != d.Position[0] || a.Normal[1] < .99 {
			t.Fatal("section gap", i)
		}
		if i > 0 && (a.Position != s.verts[i-1].Position || b.Position != s.verts[i-2].Position) {
			t.Fatal("edge mismatch")
		}
		if b.Position[2]-a.Position[2] < 4.59 || a.Position[2]+b.Position[2] != 2*field.TaxiZ {
			t.Fatal("insufficient clear width")
		}
		last = c.Position[0]
	}
	if last != 17 {
		t.Fatal("missing runway connection")
	}
	// Check the corridor for the entire span of the model in the bay.
	for x := float64(field.ClubFront) + .1; x < taxiEnd; x += .1 {
		for z := field.TaxiZ - 1.8; z <= field.TaxiZ+1.8; z += .1 {
			if field.Height(x, z) != 0 || field.Obstacle(x, z, .25) {
				t.Fatal("blocked taxiway", x, z)
			}
		}
	}
	var pits skin
	ridgePits(&pits)
	for _, v := range pits.verts {
		if v.Position[2] >= field.TaxiZ-4 && v.Position[2] <= field.TaxiZ+4 {
			t.Fatal("furniture in corridor", v.Position)
		}
	}
}

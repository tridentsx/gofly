package main

import (
	"math"
	"testing"

	"example.com/rcsim/internal/aircraft"
)

func TestTrainerMesh(t *testing.T) {
	for _, id := range fleet {
		m, _, err := aircraft.Profile(id)
		if err != nil {
			t.Fatal(err)
		}
		s := trainerSkin(m)
		var width float64
		for _, v := range s.verts {
			width = max(width, 2*math.Abs(float64(v.Position[0])))
		}
		if math.Abs(width-m.Wing.Span*math.Cos(m.Wing.Dihedral)) > 1e-6 {
			t.Fatal("span", width)
		}
		for i := 0; i < len(s.indices); i += 3 {
			a, b, c := s.verts[s.indices[i]], s.verts[s.indices[i+1]], s.verts[s.indices[i+2]]
			n := b.Position.Subtract(a.Position).Cross(c.Position.Subtract(a.Position))
			if !(n.Length() > 0 && n.Normal().Subtract(a.Normal).Length() < .3) {
				t.Fatalf("%s triangle %d has invalid winding or normal", m.Source, i/3)
			}
		}
	}
}

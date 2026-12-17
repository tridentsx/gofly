package main

import (
	"testing"

	"example.com/rcsim/internal/field"
)

func TestParkedCub(t *testing.T) {
	s := parkedCub()
	low, high := float32(100), float32(0)
	var contacts [3]bool
	for _, v := range s.verts {
		x, y, z := v.Position[0]-field.ClubFront, v.Position[1], v.Position[2]-field.TaxiZ
		low = min(low, z)
		high = max(high, z)
		if y < benchTop-.005 || y > 2.51 || x < -2.94 || z < -2.23 || z > 2.23 {
			t.Fatalf("outside bay %v", v.Position)
		}
		if y < benchTop+.006 {
			if x < -2.4 || x > .06 || z < -.89 || z > .89 {
				t.Fatal("off bench")
			}
			switch {
			case x < -1:
				contacts[0] = true
			case z < .32:
				contacts[1] = true
			default:
				contacts[2] = true
			}
		}
	}
	if high-low < 3.3 || contacts != [3]bool{true, true, true} {
		t.Fatalf("span %v wheel contacts %v", high-low, contacts)
	}
}

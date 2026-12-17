package sim

import (
	"example.com/rcsim/internal/field"
	"testing"
)

func TestRidgeContact(t *testing.T) {
	g := GrassGear()
	g.Ridge = true
	tree := field.Pines[0]
	for _, p := range []Vec{{-field.ClubZ, field.ClubFront - 4, -4}, {0, 700, -field.Height(700, 0)}, {-tree.Z, tree.X, -tree.Base - tree.H/2}, {0, 970, -100}} {
		f := runway()
		f.Position = p
		if !g.hitScenery(f.State) || GrassGear().hitScenery(f.State) {
			t.Fatal(p)
		}
		if err := trainer(t, 6, true).WithGear(g).Step(&f, Controls{}, Vec{}, Hz); err != nil || !f.Crashed {
			t.Fatal(p, err)
		}
	}
	if g.hitScenery(g.RunwayState()) {
		t.Fatal("blocked runway")
	}
}

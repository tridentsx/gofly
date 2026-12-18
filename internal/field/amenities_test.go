package field

import (
	"math"
	"testing"
)

func TestAmenities(t *testing.T) {
	for _, id := range []string{Winter, Lake} {
		a, ok := SiteAmenities(id)
		if !ok || len(a.Cars) == 0 || len(a.Picnic) == 0 || len(a.Benches) == 0 {
			t.Fatal(id, "missing facilities")
		}
		h := a.Hangar
		_, floor := h.Level(id)
		// Solid below the roof line, clear above the ridge and outside.
		if !SiteObstacle(id, h.X, h.Z, floor+h.Height-.2) || SiteObstacle(id, h.X, h.Z, floor+h.Height+.2) {
			t.Fatal(id, "hangar ridge")
		}
		if !SiteObstacle(id, h.X, h.Z+h.HalfZ-.1, floor+a.HangarEave-.2) || SiteObstacle(id, h.X, h.Z+h.HalfZ-.1, floor+a.HangarEave+.3) {
			t.Fatal(id, "hangar eave")
		}
		_, lot := a.Lot.Level(id)
		for _, c := range a.Cars {
			s := CarSizes[c.Model]
			if !a.Lot.contains(c.X, c.Z-c.HalfZ+.01, 0) || !a.Lot.contains(c.X+c.HalfX, c.Z+c.HalfZ, 0) ||
				!SiteObstacle(id, c.X, c.Z, lot+s[1]-.1) || SiteObstacle(id, c.X, c.Z, lot+s[1]+.1) {
				t.Fatal(id, "car", c)
			}
			// Each car sits in a bay, inside its painted lines.
			inBay := false
			for _, b := range a.Bays {
				inBay = inBay || math.Abs(c.X-b) < .01
			}
			if !inBay || c.HalfX*2 > BayWidth-.6 || c.Z+c.HalfZ > a.Lot.Z-a.Lot.HalfZ+BayDepth {
				t.Fatal(id, "car outside its bay", c)
			}
		}
		if first, last := a.Bays[0]-BayWidth/2, a.Bays[len(a.Bays)-1]+BayWidth/2; first < a.Lot.X-a.Lot.HalfX || last > a.Lot.X+a.Lot.HalfX {
			t.Fatal(id, "bays overrun the lot", first, last)
		}
		for _, p := range Trees(id) {
			if keepClear(id, p.X, p.Z) {
				t.Fatal(id, "tree in facilities", p)
			}
		}
		// Nothing obstructs the pilot stand or the runway centreline.
		for z := -60.; z <= 60; z += 2 {
			for _, x := range []float64{0, 22} {
				if amenityObstacle(id, x, z, 1) {
					t.Fatal(id, "blocks", x, z)
				}
			}
		}
	}
}

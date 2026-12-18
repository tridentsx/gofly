package field

import "testing"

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
			if !a.Lot.contains(c.X, c.Z, -c.HalfX) || !SiteObstacle(id, c.X, c.Z, lot+1) || SiteObstacle(id, c.X, c.Z, lot+c.Height+.1) {
				t.Fatal(id, "car", c)
			}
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

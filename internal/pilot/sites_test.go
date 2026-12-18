package pilot

import (
	"example.com/rcsim/internal/field"
	"example.com/rcsim/internal/sim"
	"testing"
)

func TestLakeCircuit(t *testing.T) {
	for _, id := range []string{"trainer", "cub", "pt60", "meadow", "cessna", "swift"} {
		g := sim.GrassGear()
		g.Site = field.Lake
		l, err := NewAircraft(g, id)
		if err != nil {
			t.Fatal(err)
		}
		l.Runway()
		high := 0.
		for i := range 60 * 70 {
			if err := l.Frame(1./60, Circuit{&l}); err != nil || l.Now.Crashed {
				t.Errorf("%s %.2fs %v pos %v velocity %v", id, float64(i)/60, err, l.Now.Position, l.Now.Velocity)
				break
			}
			high = max(high, -l.Now.Position.Z)
		}
		t.Log(id, high, l.Now.Position, l.Now.Velocity)
		if high < 5 || !l.Ground().Supported() {
			t.Errorf("%s failed water circuit", id)
		}
	}
}

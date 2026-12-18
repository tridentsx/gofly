package sim

import (
	"math"
	"testing"
)

func TestWindVeer(t *testing.T) {
	w := Weather{Speed: 4, From: 90, Veer: 20, Seed: 7}
	lo, hi := 360., 0.
	for tick := uint64(0); tick < 120*Hz; tick += 10 {
		v := w.WindAt(tick)
		from := math.Mod(360+math.Atan2(-v.Y, -v.X)*180/math.Pi, 360)
		lo, hi = min(lo, from), max(hi, from)
		if math.Abs(math.Hypot(v.X, v.Y)-4) > 1e-9 {
			t.Fatal("veer changed the speed")
		}
	}
	if lo < 69.9 || hi > 110.1 || hi-lo < 25 {
		t.Fatal("veer range", lo, hi)
	}
	if (Weather{Speed: 4, From: 90}).WindAt(500) != (Weather{Speed: 4, From: 90}).WindAt(0) {
		t.Fatal("steady wind must not veer")
	}
}

package field

import "math"

// Common dimensions for the Ridge scenery and its simulation envelopes.
const (
	ClubFront = -26
	ClubBack  = ClubFront - 8
	TaxiZ     = 36
	BayOffset = -4.2
	ClubZ     = TaxiZ - BayOffset
	ClubHalf  = 7
	ClubEave  = 2.85
	ClubPeak  = 4.45
	ToiletX   = ClubFront + 2
	ToiletZ   = ClubZ - 10
	ShadeHalf = 1.65
	ShadeEave = 2.32
	ShadePeak = 3.12
)

var Shades = [...]struct{ X, Z float64 }{{-21, -5}, {-21, 8}, {-16, 17}}

func clubObstacle(x, z, h float64) bool {
	if h > ClubPeak {
		return false
	}
	if d := math.Abs(z - ClubZ); x >= ClubBack && x <= ClubFront && d <= ClubHalf && h <= ClubPeak-d*(ClubPeak-ClubEave)/ClubHalf {
		return true
	}
	if math.Abs(x-ToiletX) <= .6 && math.Abs(z-ToiletZ) <= .59 && h <= 2.35 {
		return true
	}
	for _, p := range Shades {
		dx, dz := math.Abs(x-p.X), math.Abs(z-p.Z)
		r := max(dx, dz)
		if r > ShadeHalf {
			continue
		}
		// The sides are open below the valance, except for the four legs.
		if h >= ShadeEave-.18 && h <= ShadePeak-r*(ShadePeak-ShadeEave)/ShadeHalf {
			return true
		}
		if h < ShadeEave && math.Abs(dx-1.54) < .04 && math.Abs(dz-1.54) < .04 {
			return true
		}
	}
	return false
}

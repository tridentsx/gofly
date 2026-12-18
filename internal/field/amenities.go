package field

import "math"

// Spot is a footprint on the ground: centre, half extents and the height of
// the solid part above the local ground. The renderer and the crash checks
// share these numbers.
type Spot struct{ X, Z, HalfX, HalfZ, Height float64 }

func (s Spot) contains(x, z, margin float64) bool {
	return math.Abs(x-s.X) <= s.HalfX+margin && math.Abs(z-s.Z) <= s.HalfZ+margin
}

// Amenities are the club facilities behind the pilot stand at a built-in
// site. The pilot looks east (+X), so they sit at negative X. The hangar door
// faces the strip or the water.
type Amenities struct {
	Hangar          Spot
	HangarEave      float64
	Lot             Spot
	Cars            []Spot
	Picnic, Benches [][2]float64
}

const carHalfX, carHalfZ, carHeight = .9, 2.2, 1.5

func parkedRow(x0, z float64, n int, skip int) []Spot {
	var cars []Spot
	for i := range n {
		if i == skip {
			continue
		}
		cars = append(cars, Spot{x0 + 3*float64(i), z, carHalfX, carHalfZ, carHeight})
	}
	return cars
}

var amenities = map[string]Amenities{
	Winter: {
		Hangar: Spot{-52, -30, 9, 8, 6.4}, HangarEave: 4.6,
		Lot:     Spot{-34, 27, 9.5, 5, 0},
		Cars:    parkedRow(-40, 27, 5, 2),
		Picnic:  [][2]float64{{-15, -11}, {-15, -5.5}},
		Benches: [][2]float64{{-10, 4}, {-10, 9}, {-10, 14}},
	},
	Lake: {
		// Close to the shore, where the ground is nearly level.
		Hangar: Spot{-17, 34, 8, 7, 5.8}, HangarEave: 4.2,
		Lot:     Spot{-12, -30, 6, 5, 0},
		Cars:    parkedRow(-16.5, -30, 4, 2),
		Picnic:  [][2]float64{{-9, -13}, {-11, -18.5}, {-4.5, -19}},
		Benches: [][2]float64{{-8, -2}, {-8, 3}},
	},
}

// SiteAmenities returns the facilities for a built-in site, if any.
func SiteAmenities(id string) (Amenities, bool) {
	a, ok := amenities[id]
	return a, ok
}

// Level returns the lowest and highest ground under a footprint. Buildings
// and the parking lot stand on a level pad at the highest corner, with a
// foundation down to the lowest, so nothing floats or sinks on a slope.
func (s Spot) Level(id string) (low, high float64) {
	low, high = math.Inf(1), math.Inf(-1)
	for _, dx := range []float64{-1, 0, 1} {
		for _, dz := range []float64{-1, 0, 1} {
			h := SiteHeight(id, s.X+dx*s.HalfX, s.Z+dz*s.HalfZ)
			low, high = min(low, h), max(high, h)
		}
	}
	return low, high
}

// keepClear reports whether a tree at x, z would stand in a facility.
func keepClear(id string, x, z float64) bool {
	a, ok := amenities[id]
	if !ok {
		return false
	}
	if a.Hangar.contains(x, z, 6) || a.Lot.contains(x, z, 4) {
		return true
	}
	for _, p := range append(a.Picnic, a.Benches...) {
		if math.Abs(x-p[0]) < 4 && math.Abs(z-p[1]) < 4 {
			return true
		}
	}
	return false
}

// amenityObstacle treats the hangar, with its gable roof, and the parked cars
// as solid. Tables and benches are low enough to ignore.
func amenityObstacle(id string, x, z, alt float64) bool {
	a, ok := amenities[id]
	if !ok {
		return false
	}
	if h := a.Hangar; h.contains(x, z, 0) {
		_, base := h.Level(id)
		roof := h.Height - math.Abs(z-h.Z)/h.HalfZ*(h.Height-a.HangarEave)
		if alt < base+roof {
			return true
		}
	}
	_, lot := a.Lot.Level(id)
	for _, c := range a.Cars {
		if c.contains(x, z, 0) && alt < lot+c.Height {
			return true
		}
	}
	return false
}

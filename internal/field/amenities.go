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
	Hangar     Spot
	HangarEave float64
	Lot        Spot
	// Bays are the painted bay centres along x. Each is BayWidth wide and
	// BayDepth deep from the lot's north (-Z) edge; the rest is the aisle.
	Bays            []float64
	Cars            []Car
	Picnic, Benches [][2]float64
}

// Car is a parked model, nose toward -Z (the head of its bay).
type Car struct {
	Spot
	Model int
}

const (
	BayWidth, BayDepth = 3., 5.6
	// CarNose is the gap from the head of a bay to the front bumper.
	CarNose = .35
)

// CarSizes are width, height and length in metres of the models baked by
// tools/bake_cars.py, in its output order.
var CarSizes = [...][3]float64{
	{1.74, 1.35, 3.96}, // hatchback
	{1.94, 1.34, 4.36}, // sedan
	{1.95, 1.38, 4.38}, // wagon
	{2.07, 1.73, 4.61}, // SUV
	{1.61, 1.32, 3.26}, // compact
	{2.07, 1.70, 5.18}, // pickup
	{1.87, 1.76, 4.61}, // minivan
	{1.96, 1.57, 3.94}, // off-road
	{1.88, 1.28, 4.24}, // coupe
	{1.77, 1.04, 3.91}, // sports car
}

// lot lays out n bays across the north side of the lot and parks the
// given models; a negative model leaves that bay empty.
func lot(l Spot, models ...int) (bays []float64, cars []Car) {
	for i, m := range models {
		x := l.X - float64(len(models))*BayWidth/2 + (float64(i)+.5)*BayWidth
		bays = append(bays, x)
		if m < 0 {
			continue
		}
		s := CarSizes[m]
		z := l.Z - l.HalfZ + CarNose + s[2]/2
		cars = append(cars, Car{Spot{x, z, s[0] / 2, s[2] / 2, s[1]}, m})
	}
	return bays, cars
}

func withLot(a Amenities, models ...int) Amenities {
	a.Bays, a.Cars = lot(a.Lot, models...)
	return a
}

// Winter drivers favour SUVs, pickups and four-wheel drives; the lake
// club gets everyday cars and one weekend toy.
var amenities = map[string]Amenities{
	Winter: withLot(Amenities{
		Hangar: Spot{-52, -30, 9, 8, 6.4}, HangarEave: 4.6,
		Lot:     Spot{-34, 27, 9.5, 5, 0},
		Picnic:  [][2]float64{{-15, -11}, {-15, -5.5}},
		Benches: [][2]float64{{-10, 4}, {-10, 9}, {-10, 14}},
	}, 3, 5, -1, 7, 2, -1),
	Lake: withLot(Amenities{
		// Close to the shore, where the ground is nearly level.
		Hangar: Spot{-17, 34, 8, 7, 5.8}, HangarEave: 4.2,
		Lot:     Spot{-12, -30, 6, 5, 0},
		Picnic:  [][2]float64{{-9, -13}, {-11, -18.5}, {-4.5, -19}},
		Benches: [][2]float64{{-8, -2}, {-8, 3}},
	}, 0, 6, -1, 9),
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

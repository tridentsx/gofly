package main

import (
	"example.com/rcsim/internal/field"
	"kaijuengine.com/matrix"
)

// siteAmenities builds the club facilities behind the pilot stand from the
// layout shared with the crash checks: a hangar, a parking lot with cars,
// picnic tables and service benches.
func siteAmenities(id string) skin {
	var s skin
	a, ok := field.SiteAmenities(id)
	if !ok {
		return s
	}
	snow := id == field.Winter
	at := func(x, z float64, y float64) pitBuilder {
		return pitBuilder{&s, matrix.Vec3{float32(x), float32(y), float32(z)}}
	}
	low, high := a.Hangar.Level(id)
	at(a.Hangar.X, a.Hangar.Z, high).hangar(a.Hangar, a.HangarEave, float32(high-low), snow)

	low, high = a.Lot.Level(id)
	lot := at(a.Lot.X, a.Lot.Z, high)
	lot.parkingLot(a.Lot, float32(high-low), snow)
	for i, c := range a.Cars {
		at(c.X, c.Z, high).car(carPaints[i%len(carPaints)], snow)
	}
	for _, p := range a.Picnic {
		at(p[0], p[1], field.SiteHeight(id, p[0], p[1])).picnicTable()
	}
	for _, p := range a.Benches {
		at(p[0], p[1], field.SiteHeight(id, p[0], p[1])).mechanicsTable()
	}
	return s
}

var carPaints = []matrix.Color{
	matrix.NewColor(.62, .07, .05, 1), matrix.NewColor(.08, .17, .36, 1),
	matrix.NewColor(.78, .79, .8, 1), matrix.NewColor(.09, .095, .1, 1),
	matrix.NewColor(.2, .33, .22, 1),
}

// hangar is a steel-clad gable shed with its door facing +X. Local origin is
// the floor centre. drop extends the foundation down a sloping site.
func (b pitBuilder) hangar(f field.Spot, eaveHeight float64, drop float32, snow bool) {
	hx, hz := float32(f.HalfX), float32(f.HalfZ)
	eave, peak := float32(eaveHeight), float32(f.Height)
	const door = 4.1
	concrete := matrix.NewColor(.5, .49, .46, 1)
	cladding := matrix.NewColor(.55, .6, .62, 1)
	rib := matrix.NewColor(.43, .48, .5, 1)
	trim := matrix.NewColor(.13, .23, .33, 1)
	roof := matrix.NewColor(.42, .12, .08, 1)
	if snow {
		roof = matrix.NewColor(.88, .91, .95, 1)
	}
	dark := matrix.NewColor(.035, .04, .045, 1)
	v := func(x, y, z float32) matrix.Vec3 { return b.origin.Add(matrix.Vec3{x, y, z}) }

	// Foundation and a concrete apron in front of the door.
	b.box(0, -.5*drop+.02, 0, 2*hx+.4, drop+.1, 2*hz+.4, concrete)
	b.box(hx+3, -.5*drop+.01, 0, 6, drop+.06, 2*hz-1, concrete)
	// A dark interior shows through the open door.
	b.box(-.2, door/2, 0, 2*hx-.6, door, 2*hz-.5, dark)
	// Back and side walls with vertical ribs.
	b.box(-hx+.07, eave/2, 0, .14, eave, 2*hz, cladding)
	for _, side := range []float32{-1, 1} {
		b.box(0, eave/2, side*(hz-.07), 2*hx, eave, .14, cladding)
		for x := -hx + .5; x < hx; x += .62 {
			b.box(x, eave/2, side*(hz+.005), .07, eave, .03, rib)
		}
		// Clerestory windows along each side.
		for x := -hx + 2; x < hx-1; x += 3 {
			b.box(x, eave-.75, side*(hz+.02), 1.6, .55, .03, matrix.NewColor(.16, .27, .33, 1))
		}
		// Corner trim.
		for _, x := range []float32{-hx, hx} {
			b.box(x, eave/2, side*hz, .18, eave, .18, trim)
		}
	}
	// Front: posts beside the opening and a header beam above it.
	for _, side := range []float32{-1, 1} {
		b.box(hx-.07, door/2, side*(hz-.45), .14, door, .9, cladding)
	}
	b.box(hx-.07, (door+eave)/2, 0, .14, eave-door, 2*hz, cladding)
	b.box(hx+.05, door+.06, 0, .14, .12, 2*hz, trim)
	// Sliding doors, one closed across the left half, one slid open.
	b.box(hx+.12, door/2-.02, -hz/2+.2, .08, door-.1, hz-.6, matrix.NewColor(.6, .64, .66, 1))
	b.box(hx+.22, door/2-.02, hz-1.6, .08, door-.1, 2.6, matrix.NewColor(.6, .64, .66, 1))
	// Gable ends and a pitched roof with overhangs and a ridge cap.
	for _, x := range []float32{-hx, hx} {
		out := matrix.Vec3{x / hx, 0, 0}
		b.panel(v(x, eave, -hz), v(x, eave, hz), v(x, peak, 0), v(x, peak, 0), out, cladding)
	}
	for _, side := range []float32{-1, 1} {
		up := matrix.Vec3{0, hz, side * (peak - eave)}.Normal()
		a, c := v(-hx-.35, peak+.02, 0), v(hx+.35, peak+.02, 0)
		d, e := v(hx+.35, eave-.08, side*(hz+.45)), v(-hx-.35, eave-.08, side*(hz+.45))
		b.panel(a, c, d, e, up, roof)
		b.panel(a, c, d, e, up.Scale(-1), roof)
		b.box(0, eave-.12, side*(hz+.4), 2*hx+.7, .16, .1, trim)
	}
	b.box(0, peak+.05, 0, 2*hx+.7, .1, .3, trim)
}

// parkingLot is a level gravel or ploughed pad with painted bays.
func (b pitBuilder) parkingLot(f field.Spot, drop float32, snow bool) {
	hx, hz := float32(f.HalfX), float32(f.HalfZ)
	surface := matrix.NewColor(.23, .23, .24, 1)
	line := matrix.NewColor(.86, .85, .78, 1)
	if snow {
		surface = matrix.NewColor(.47, .5, .55, 1)
		line = matrix.NewColor(.96, .62, .12, 1)
	}
	b.box(0, -.5*drop+.01, 0, 2*hx, drop+.06, 2*hz, surface)
	for x := -hx + .5; x <= hx; x += 3 {
		b.box(x, .045, -.4, .1, .005, 2*hz-1.6, line)
	}
	// Wheel stops at the head of each bay.
	for x := -hx + 2; x < hx; x += 3 {
		b.box(x, .08, -hz+.9, 1.5, .12, .2, matrix.NewColor(.62, .61, .58, 1))
	}
}

// car is a generic hatchback, nose toward -Z, standing on the local origin.
func (b pitBuilder) car(paint matrix.Color, snow bool) {
	glass := matrix.NewColor(.07, .1, .13, 1)
	black := matrix.NewColor(.04, .04, .045, 1)
	b.box(0, .62, 0, 1.76, .6, 4.2, paint)
	b.box(0, .4, -2.12, 1.7, .22, .12, black)
	b.box(0, .4, 2.12, 1.7, .22, .12, black)
	b.box(0, 1.17, .3, 1.58, .52, 2.3, glass)
	b.box(0, 1.45, .35, 1.5, .06, 2.05, paint)
	for _, side := range []float32{-1, 1} {
		b.box(side*.5, .78, -2.11, .32, .12, .04, matrix.NewColor(.95, .93, .82, 1))
		b.box(side*.62, .78, 2.11, .3, .1, .04, matrix.NewColor(.7, .05, .04, 1))
	}
	if snow {
		b.box(0, 1.5, .35, 1.4, .05, 1.9, matrix.NewColor(.92, .94, .97, 1))
		b.box(0, .935, -1.5, 1.6, .03, 1.1, matrix.NewColor(.92, .94, .97, 1))
	}
	for _, x := range []float32{-.8, .8} {
		for _, z := range []float32{-1.35, 1.35} {
			b.skin.parkedWheel(b.origin.Add(matrix.Vec3{x, .33, z}), .33)
		}
	}
}

package field

import "math"

// Mountain relief for the built-in sites. Ridged multifractal noise gives
// sharp crests, spurs and V-shaped valleys, the shapes erosion cuts into
// real ranges, instead of evenly spaced rounded domes. Everything is a pure
// function of position, so the renderer, collision and tests agree.

func hash(ix, iz int64, seed uint32) uint32 {
	h := uint32(ix)*0x8da6b343 ^ uint32(iz)*0xd8163841 ^ seed*0xcb1ab31f
	h ^= h >> 13
	h *= 0x5bd1e995
	return h ^ h>>15
}

// gradient is 2D Perlin noise in roughly [-1, 1].
func gradient(x, z float64, seed uint32) float64 {
	fx, fz := math.Floor(x), math.Floor(z)
	ix, iz := int64(fx), int64(fz)
	dx, dz := x-fx, z-fz
	dot := func(i, j int64, ox, oz float64) float64 {
		a := float64(hash(ix+i, iz+j, seed)) * (2 * math.Pi / (1 << 32))
		return math.Cos(a)*ox + math.Sin(a)*oz
	}
	fade := func(t float64) float64 { return t * t * t * (t*(t*6-15) + 10) }
	u, v := fade(dx), fade(dz)
	a := dot(0, 0, dx, dz) + u*(dot(1, 0, dx-1, dz)-dot(0, 0, dx, dz))
	b := dot(0, 1, dx, dz-1) + u*(dot(1, 1, dx-1, dz-1)-dot(0, 1, dx, dz-1))
	return 1.41 * (a + v*(b-a))
}

// ridges returns 0 in valleys to about 1 on the highest crests. wavelength
// sets the spacing of the main ridgelines in metres.
func ridges(x, z, wavelength float64, seed uint32) float64 {
	// Bend the ridgelines so they wander instead of running straight.
	w := .45 * wavelength
	x, z = x+w*gradient(x/(2.3*wavelength), z/(2.3*wavelength), seed+101),
		z+w*gradient(x/(2.3*wavelength)+5.2, z/(2.3*wavelength)+1.3, seed+202)
	const turn = .6435 // rotate each octave to hide the lattice
	c, s := math.Cos(turn), math.Sin(turn)
	sum, norm, amp, weight := 0., 0., 1., 1.
	f := 1 / wavelength
	for octave := range 5 {
		n := 1 - math.Abs(gradient(x*f, z*f, seed+uint32(octave)))
		n *= n * weight
		// Detail grows on the crests and stays out of the valley floors.
		weight = min(1, max(0, 1.8*n))
		sum += n * amp
		norm += amp
		amp *= .47
		f *= 2.07
		x, z = c*x-s*z, s*x+c*z
	}
	// The sum stays below 1. The power deepens valleys and sharpens summits.
	return math.Pow(sum/norm, 1.2)
}

// massif varies the overall height so some peaks stand clear of the range.
func massif(x, z float64, seed uint32) float64 {
	return .5 + .5*gradient(x/900, z/900, seed+303)
}

package aero

import "math"

const degree = math.Pi / 180

// SyntheticWing returns the synthetic v1 polar, for teaching only. See docs/physics/polar.md.
func SyntheticWing() Polar {
	p, err := NewPolar([]Knot{
		{Alpha: -20 * degree, CL: -.65, CD: .32},
		{Alpha: -12 * degree, CL: -.9, CD: .12},
		{Alpha: -4 * degree, CL: -.2, CD: .04},
		{Alpha: 0, CL: .2, CD: .025},
		{Alpha: 4 * degree, CL: .6, CD: .04},
		{Alpha: 8 * degree, CL: 1, CD: .065},
		{Alpha: 12 * degree, CL: 1.2, CD: .10},
		{Alpha: 16 * degree, CL: .95, CD: .19},
		{Alpha: 20 * degree, CL: .75, CD: .31},
		{Alpha: 24 * degree, CL: .6, CD: .46},
	})
	if err != nil {
		panic(err)
	}
	return p
}

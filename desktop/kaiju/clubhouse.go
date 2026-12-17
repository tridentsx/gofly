package main

import (
	"example.com/rcsim/internal/field"
	"kaijuengine.com/matrix"
)

// The clubhouse facade faces the strip. Positive local X points outward.
type clubFinish struct{ siding, panes skin }

func ridgeClub(s *skin, finish *clubFinish) {
	b := pitBuilder{s, matrix.Vec3{field.ClubFront, 0, field.ClubZ}}
	b.clubhouse(finish)
	pitBuilder{s, matrix.Vec3{field.ToiletX, 0, field.ToiletZ}}.portableToilet()
	for i, p := range field.Shades {
		pitBuilder{s, matrix.Vec3{float32(p.X), 0, float32(p.Z)}}.shade(i != 1)
	}
}

func (b pitBuilder) clubhouse(finish *clubFinish) {
	wall, glass := b, b
	if finish != nil {
		wall.skin, glass.skin = &finish.siding, &finish.panes
	}
	const depth = field.ClubFront - field.ClubBack
	const eave, peak, w = field.ClubEave, field.ClubPeak, field.ClubHalf
	chalk := matrix.NewColor(.85, .85, .78, 1)
	red := matrix.NewColor(.66, .054, .048, 1)
	dark := matrix.NewColor(.075, .11, .14, 1)
	window := matrix.NewColor(.13, .28, .35, 1)
	v := func(x, y, z float32) matrix.Vec3 { return b.origin.Add(matrix.Vec3{x, y, z}) }
	// Slab, rear wall, and a recessed workshop on the right of the entrance.
	b.box(-3.25, .002, 0, depth+1.5, .058, 14.3, matrix.NewColor(.46, .45, .41, 1))
	wall.box(-depth+.06, 1.4, 0, .12, 2.9, 14, chalk)
	wall.box(-.06, 1.4, 2.55, .12, 2.9, 8.9, chalk)
	wall.box(-.06, 1.4, -6.75, .12, 2.9, .5, chalk)
	wall.box(-.06, 2.68, field.BayOffset, .12, .34, 4.6, chalk)
	b.box(-3, 1.27, field.BayOffset, .1, 2.52, 4.6, dark)
	for _, z := range []float32{-6.5, -1.9} {
		b.box(-1.5, 1.28, z, 3.05, 2.56, .1, dark)
		b.box(.028, 1.27, z, .09, 2.55, .12, red)
	}
	b.box(.025, 2.58, field.BayOffset, .16, .15, 4.87, red)
	b.box(.024, .32, 2.55, .06, .57, 8.9, red)
	for _, sign := range []float32{-1, 1} {
		z := sign * w
		wall.box(-4, 1.41, z-sign*.06, depth, 2.88, .12, chalk)
		b.box(-4, .32, z, .08+depth, .57, .055, red)
		// Gabled sheet roof and front bargeboards.
		b.panel(v(.36, peak, 0), v(-depth-.24, peak, 0), v(-depth-.24, eave, z), v(.36, eave, z), matrix.Vec3Up(), matrix.NewColor(.43, .078, .056, 1))
		b.brace(matrix.Vec3{.36, peak, 0}, matrix.Vec3{.36, eave, z}, .14, .14, red)
		b.box(-4, eave, z, 8.68, .16, .14, red)
		for j := range 13 {
			x := -.23 - .62*float32(j)
			b.brace(matrix.Vec3{x, peak + .01, 0}, matrix.Vec3{x, eave + .01, z}, .04, .036, red)
		}
		for j := range 5 {
			x := -.82 - 1.55*float32(j)
			b.box(x, 1.74, z+sign*.035, 1.26, 1.08, .08, dark)
			glass.box(x, 1.74, z+sign*.085, 1.12, .92, .04, window)
			b.box(x, 1.74, z+sign*.115, .044, .96, .04, chalk)
		}
	}
	for _, x := range []float32{0, -depth} {
		tip := v(x, peak, 0)
		wall.panel(v(x, eave-.01, -w), v(x, eave-.01, w), tip, tip, matrix.Vec3{x + 4, 0, 0}, chalk)
	}
	// Windows, glazed entrance and a small red porch canopy.
	for _, z := range []float32{1.1, 3.35, 5.6} {
		b.box(.04, 1.59, z, .11, 1.24, 1.98, dark)
		glass.box(.11, 1.59, z, .05, 1.1, 1.84, window)
		b.box(.15, 1.59, z, .05, 1.11, .045, chalk)
		b.box(.15, 1.84, z, .05, .048, 1.85, chalk)
		b.box(.14, .94, z, .24, .07, 2.08, chalk)
	}
	b.box(.05, 1.15, -.91, .13, 2.25, 1.22, dark)
	b.box(.13, 1.15, -.91, .055, 2.13, 1.08, red)
	glass.box(.17, 1.55, -.91, .04, 1.03, .88, window)
	b.box(.21, .97, -.5, .08, .055, .17, chalk)
	b.box(.84, 2.52, 2.51, 1.78, .13, 8.94, red)
	for _, z := range []float32{-1.77, 2.23, 6.79} {
		b.box(1.46, 1.24, z, .105, 2.5, .105, chalk)
	}
	// Assembly bench under the giant-scale Cub.
	b.box(-1.17, benchTop-.04, field.BayOffset, 2.46, .08, 1.78, chalk)
	for _, side := range []float32{-1, 1} {
		z := float32(field.BayOffset) + side*.73
		for _, x := range []float32{-2.2, -.18} {
			b.box(x, .33, z, .085, .6, .085, window)
		}
		b.brace(matrix.Vec3{-2.2, .12, z}, matrix.Vec3{-.18, .59, z}, .056, .056, window)
	}
}

func (b pitBuilder) portableToilet() {
	teal := matrix.NewColor(.025, .47, .54, 1)
	rim := matrix.NewColor(.02, .27, .32, 1)
	white := matrix.NewColor(.93, .94, .89, 1)
	b.box(0, .07, 0, 1.2, .19, 1.18, rim)
	b.box(0, 1.16, 0, 1.09, 2.05, 1.1, teal)
	b.box(0, 2.22, 0, 1.2, .17, 1.18, white)
	b.box(0, 2.32, 0, 1.05, .06, 1.04, white)
	b.box(.55, 1.12, 0, .04, 1.97, .95, rim)
	b.box(.58, 1.13, 0, .03, 1.87, .83, teal)
	b.box(.62, 1.06, -.325, .07, .24, .05, rim)
	b.box(.61, 1.65, 0, .025, .24, .27, white)
	// WC on the door plaque, read from the runway side.
	for row, line := range []string{"#...#..###", "#...#.#...", "#.#.#.#...", "#.#.#.#...", ".#.#...###"} {
		for col, c := range line {
			if c == '#' {
				b.box(.626, 1.71-.03*float32(row), .108-.024*float32(col), .01, .031, .025, rim)
			}
		}
	}
	for _, side := range []float32{-1, 1} {
		for j := range 5 {
			b.box(-.4+.2*float32(j), 1.09, side*.55, .065, 1.62, .058, rim)
		}
		for j := range 3 {
			b.box(0, 1.98+float32(j)*.06, side*.55, .88, .03, .04, rim)
		}
	}
}

func (b pitBuilder) shade(blue bool) {
	const r, h = field.ShadeHalf, field.ShadeEave
	frame := matrix.NewColor(.78, .79, .76, 1)
	cloth := matrix.NewColor(.92, .91, .83, 1)
	if blue {
		cloth = matrix.NewColor(.05, .29, .66, 1)
	}
	tip := b.origin.Add(matrix.Vec3{0, field.ShadePeak, 0})
	for _, axis := range []matrix.Vec3{{r, 0, 0}, {0, 0, r}, {-r, 0, 0}, {0, 0, -r}} {
		side := matrix.Vec3{-axis[2], 0, axis[0]}
		corner := axis.Add(side)
		b.box(corner[0]*1.54/r, 1.14, corner[2]*1.54/r, .07, 2.36, .07, frame)
		a := b.origin.Add(corner).Add(matrix.Vec3{0, h, 0})
		c := a.Subtract(side.Scale(2))
		lip := matrix.Vec3{0, -.18, 0}
		for _, sign := range []float32{-1, 1} {
			b.panel(a, c, tip, tip, matrix.Vec3Up().Scale(sign), cloth)
			b.panel(a, c, c.Add(lip), a.Add(lip), axis.Scale(sign), cloth)
		}
		b.brace(matrix.Vec3{0, field.ShadePeak - .04, 0}, corner.Add(matrix.Vec3{0, h - .04, 0}), .04, .04, frame)
	}
}

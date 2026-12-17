package main

import (
	"math"

	"example.com/rcsim/internal/aircraft"
	"kaijuengine.com/matrix"
)

// Round the outlines around straight hinge lines. Each moving half lives
// in its own pivot coordinates, including the narrow exposed hinge edge.
func cubTail(s *airframe, m aircraft.Model, yellow, black matrix.Color) {
	for i, surface := range []aircraft.Surface{m.Tail, m.Fin} {
		f := &s.tailControls[i]
		f.pivot = matrix.Vec3{0, 0, float32(m.CG[0] - surface.Origin[0] + surface.Chord*(surface.Hinge-.25))}
		f.axis[i] = 1
		normal := matrix.Vec3{}
		normal[1-i] = 1
		for _, side := range []float32{-1, 1} {
			span := float32(surface.Span)
			if i == 0 {
				span *= .5
			} else if side < 0 {
				continue
			}
			for half := range 2 {
				dst := &s.skin
				origin := f.pivot
				chord := -float32(surface.Chord * surface.Hinge)
				if half == 1 {
					dst = &f.skin
					origin = matrix.Vec3{}
					chord = float32(surface.Chord * (1 - surface.Hinge))
				}
				const steps = 24
				section := func(j int) (matrix.Vec3, matrix.Vec3) {
					t := float64(j) * 1.55 / steps
					a := origin.Add(f.axis.Scale(side * span * float32(math.Sin(t))))
					b := a
					b[2] += chord * float32(math.Cos(t))
					return a, b
				}
				thick := normal.Scale(.004)
				for j := range steps {
					a, b := section(j)
					c, d := section(j + 1)
					paint := yellow
					if i == 1 && j >= 11 && j <= 12 {
						paint = black
					}
					for _, dir := range []float32{-1, 1} {
						h := thick.Scale(dir)
						dst.panel(a.Add(h), b.Add(h), d.Add(h), c.Add(h), normal.Scale(dir), paint)
					}
					dst.panel(a.Add(thick), a.Subtract(thick), c.Subtract(thick), c.Add(thick), matrix.Vec3{0, 0, -chord}, black)
					dst.panel(b.Add(thick), b.Subtract(thick), d.Subtract(thick), d.Add(thick), matrix.Vec3{0, 0, chord}, paint)
					if j == steps-1 {
						dst.panel(c.Add(thick), d.Add(thick), d.Subtract(thick), c.Subtract(thick), f.axis.Scale(side), yellow)
					}
				}
			}
		}
	}
}

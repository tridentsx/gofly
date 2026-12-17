package main

import (
	"math"

	"example.com/rcsim/internal/sim"
	"kaijuengine.com/engine"
	"kaijuengine.com/matrix"
)

// The pole stands beyond the far edge of the runway, six metres north
// of the pilot. The open end of the tapered sleeve points downwind.
var mastTop = matrix.Vec3{31, 3, -6}

type windsock [5]*engine.Entity

func sockBand(i int) skin {
	var mesh skin
	color := matrix.NewColor(1, .15, .015, 1)
	if i%2 == 1 {
		color = matrix.ColorWhite()
	}
	point := func(j, end int) matrix.Vec3 {
		a := 2 * math.Pi * float64(j) / 20
		r := .19 - .021*float64(i+end)
		return matrix.Vec3{float32(r * math.Cos(a)), float32(r * math.Sin(a)), float32(end) * .37}
	}
	for j := 0; j < 20; j++ {
		a, b, c, d := point(j, 0), point(j+1, 0), point(j+1, 1), point(j, 1)
		mesh.panel(a, b, c, d, a, color)
		mesh.panel(a, b, c, d, a.Scale(-1), color)
	}
	return mesh
}

func sockDirection(w sim.Vec, sec float64, i int) matrix.Vec3 {
	horizontal := math.Hypot(w.X, w.Y)
	stretch := 1 - math.Exp(-horizontal/2.4)
	sag := (1 - stretch) * (1 + .18*float64(i))
	flutter := .055 * stretch * math.Sin(sec*9-float64(i)*.9)
	return matrix.Vec3{float32(w.Y), float32(-sag - .15*w.Z + flutter), float32(-w.X)}.Normal()
}
func (s windsock) move(w sim.Vec, sec float64) {
	s.moveFrom(mastTop, w, sec)
}
func (s windsock) moveFrom(pos matrix.Vec3, w sim.Vec, sec float64) {
	for i, e := range s {
		dir := sockDirection(w, sec, i)
		if i == 0 {
			pos = pos.Add(dir.Scale(.22))
		}
		e.Transform.SetPosition(pos)
		e.Transform.SetRotation(matrix.QuaternionLookAt(matrix.Vec3{}, dir).ToEuler())
		pos = pos.Add(dir.Scale(.35))
	}
}

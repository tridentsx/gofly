package main

import (
	"example.com/rcsim/internal/field"
	"kaijuengine.com/matrix"
	"math"
)

// The 4.6 m wide strip follows the bay centre through the fence opening.
// Flare both ends for turning, meeting the runway exactly at its west edge.
const taxiEnd = 17
const taxiWidth = 8

func taxiway(s *skin, tint matrix.Color) {
	sections := [...]struct{ x, half float32 }{
		{field.ClubFront, 3.5}, {field.ClubFront + 2, 3.5}, {field.ClubFront + 6, 2.3},
		{taxiEnd - 5, 2.3}, {taxiEnd - 2, 2.85}, {taxiEnd, 4},
	}
	for i, a := range sections[1:] {
		b := sections[i]
		start := len(s.verts)
		s.panel(matrix.Vec3{b.x, 0, field.TaxiZ - b.half}, matrix.Vec3{b.x, 0, field.TaxiZ + b.half}, matrix.Vec3{a.x, 0, field.TaxiZ + a.half}, matrix.Vec3{a.x, 0, field.TaxiZ - a.half}, matrix.Vec3Up(), tint)
		for j := start; j < len(s.verts); j++ {
			p := s.verts[j].Position
			s.verts[j].UV0 = matrix.Vec2{.5 + (p[2]-field.TaxiZ)/taxiWidth, (p[0] - field.ClubFront) / (taxiEnd - field.ClubFront)}
		}
	}
}

// One continuous map keeps the faded centreline straight through the
// tapered sections. Stop it before the paired transverse holding marks.
func taxiMaps(tile []byte) surfaceMaps {
	m := makeMaps(taxiWidth*texelsPerMetre, (taxiEnd-field.ClubFront)*texelsPerMetre)
	h := make([]float32, m.w*m.h)
	for j := range m.h {
		remaining := (float64(m.h-j) - .5) / texelsPerMetre
		for i := range m.w {
			cross := math.Abs((float64(i)+.5)/texelsPerMetre - taxiWidth/2)
			k := j*m.w + i
			grain := float64(patchHash(i, j)) / 4294967296
			n := detail(tile, 768, i*3, j*3) + .23*(grain-.5)
			base := 82*n + 8*pasture(cross, remaining, 2) - 7*smooth((.32-math.Abs(cross-.54))/.32)
			paint := 0.
			if (cross < .065 && remaining > 5.5) || (cross < 2.15 && (math.Abs(remaining-5) < .075 || math.Abs(remaining-5.32) < .075)) {
				paint = .67 + .33*grain
			}
			m.pixel(k, base+139*paint, base+3+99*paint, base+5-16*paint, 241)
			h[k] = float32(.32*n + .06*paint)
		}
	}
	m.relief(h)
	return m
}

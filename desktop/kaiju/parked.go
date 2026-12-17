package main

import (
	"math"

	"example.com/rcsim/internal/aircraft"
	"example.com/rcsim/internal/field"
	"example.com/rcsim/internal/sim"
	"kaijuengine.com/matrix"
)

const benchTop = .70

func (s *skin) appendSkin(part skin, offset matrix.Vec3) {
	base := uint32(len(s.verts))
	for _, v := range part.verts {
		v.Position = v.Position.Add(offset)
		s.verts = append(s.verts, v)
	}
	for _, i := range part.indices {
		s.indices = append(s.indices, base+i)
	}
}

// Bake the flyable airframe at neutral deflections into one static drawing.
func parkedCub() skin {
	m, _, err := aircraft.Profile("cub")
	if err != nil {
		panic(err)
	}
	frame := trainerSkin(m)
	s := frame.skin
	for _, pair := range [][2]hingedSkin{frame.ailerons, frame.tailControls} {
		for _, part := range pair {
			s.appendSkin(part.skin, part.pivot)
		}
	}
	blades, _ := propeller(.17)
	// Stop the blades diagonally so they clear the windscreen in the pilot view.
	tilt := func(p matrix.Vec3) matrix.Vec3 { return matrix.Vec3{.8*p[0] - .6*p[1], .6*p[0] + .8*p[1], p[2]} }
	for i := range blades.verts {
		v := &blades.verts[i]
		v.Position = tilt(v.Position)
		v.Normal = tilt(v.Normal)
	}
	s.appendSkin(blades, matrix.Vec3{0, 0, -.35})
	gear := sim.GrassGear().ForAircraft(m.Source)
	pose := gear.RunwayState()
	b := pitBuilder{skin: &s}
	metal := matrix.NewColor(.09, .1, .12, 1)
	for i, c := range gear.WheelCenters(pose) {
		axle := world(c)
		if i == 0 {
			b.brace(matrix.Vec3{0, 0, axle[2] - .035}, axle, .01, .01, metal)
		} else {
			for _, z := range []float32{-.09, .055} {
				b.brace(matrix.Vec3{axle[0] * .25, -.045, z}, axle, .012, .012, metal)
			}
		}
		s.parkedWheel(axle, float32(gear.Radius(i)))
	}
	// Use the same tail-down attitude as on the runway, facing out of the bay.
	scale := float32(3.6 / m.Wing.Span)
	origin := matrix.Vec3{field.ClubFront - .48, benchTop - scale*float32(pose.Position.Z), field.TaxiZ + .32}
	sn, cs := math.Sincos(-5 * math.Pi / 180)
	rotate := func(p matrix.Vec3) matrix.Vec3 {
		v := pose.Attitude.Rotate(sim.Vec{X: -float64(p[2]), Y: float64(p[0]), Z: -float64(p[1])})
		return matrix.Vec3{float32(cs*v.X + sn*v.Y), float32(-v.Z), float32(cs*v.Y - sn*v.X)}
	}
	for i := range s.verts {
		v := &s.verts[i]
		v.Position = origin.Add(rotate(v.Position).Scale(scale))
		v.Normal = rotate(v.Normal)
	}
	return s
}

func (s *skin) parkedWheel(axle matrix.Vec3, r float32) {
	rubber := matrix.NewColor(.023, .025, .03, 1)
	rim := matrix.NewColor(.82, .78, .63, 1)
	radial := func(i int) matrix.Vec3 {
		y, z := math.Sincos(float64(i) * math.Pi / 10)
		return matrix.Vec3{0, float32(y), float32(z)}
	}
	for i := range 20 {
		a, b := radial(i), radial(i+1)
		for _, side := range []float32{-1, 1} {
			out := matrix.Vec3{side, 0, 0}
			hub := axle.Add(out.Scale(.31 * r))
			edge := hub.Add(a.Scale(r))
			s.panel(axle.Add(a.Scale(r)), edge, hub.Add(b.Scale(r)), axle.Add(b.Scale(r)), a, rubber)
			u, v := hub.Add(a.Scale(.53*r)), hub.Add(b.Scale(.53*r))
			s.panel(edge, hub.Add(b.Scale(r)), v, u, out, rubber)
			s.panel(hub, u, v, v, out, rim)
		}
	}
}

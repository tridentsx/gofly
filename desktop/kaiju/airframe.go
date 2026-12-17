package main

import (
	"math"

	"example.com/rcsim/internal/aircraft"
	"kaijuengine.com/matrix"
	"kaijuengine.com/rendering"
)

type skin struct {
	verts   []rendering.Vertex
	indices []uint32
}

// Outward winding and flat colour per panel keep stripes sharp at distance.
func (s *skin) panel(a, b, c, d, out matrix.Vec3, paint matrix.Color) {
	n := b.Subtract(a).Cross(c.Subtract(a)).Normal()
	if n[0]*out[0]+n[1]*out[1]+n[2]*out[2] < 0 {
		if c == d {
			b, c, d = c, b, b
		} else {
			b, d = d, b
		}
		n = n.Scale(-1)
	}
	i := uint32(len(s.verts))
	for _, p := range []matrix.Vec3{a, b, c, d} {
		s.verts = append(s.verts, rendering.Vertex{Position: p, Normal: n, Color: paint})
	}
	s.indices = append(s.indices, i, i+1, i+2)
	if c != d {
		s.indices = append(s.indices, i, i+2, i+3)
	}
}

type hingedSkin struct {
	skin
	pivot, axis matrix.Vec3
}

type airframe struct {
	skin
	ailerons     [2]hingedSkin
	tailControls [2]hingedSkin
}

func airframeColor(source string) matrix.Color {
	switch source {
	case "cub-rc-v1":
		return matrix.NewColor(1, .60, .018, 1)
	case "swift-v1":
		return matrix.NewColor(.92, .025, .09, 1)
	case "meadow-v1":
		return matrix.NewColor(.02, .63, .47, 1)
	case "pt60-experimental-v1":
		return matrix.NewColor(.055, .30, .92, 1)
	}
	return matrix.NewColor(1, .17, .018, 1)
}
func trainerSkin(m aircraft.Model) airframe {
	if m.Source == "cessna172-rc-v1" {
		return cessnaSkin(m)
	}
	var s airframe
	orange := airframeColor(m.Source)
	ivory := matrix.NewColor(1, .96, .82, 1)
	navy := matrix.NewColor(.018, .065, .17, 1)
	glass := matrix.NewColor(.065, .22, .32, 1)
	cub := m.Source == "cub-rc-v1"
	if cub {
		ivory = orange
		navy = matrix.NewColor(.025, .022, .018, 1)
	}
	tail := float32(m.CG[0] - m.Tail.Origin[0])
	// Rounded cowling, cabin glazing and a tapering rear boom.
	type station struct{ z, width, y, height float32 }
	rings := []station{{-.374, .003, 0, .003}, {-.364, .024, 0, .024}, {-.343, .034, 0, .034}, {-.339, .059, 0, .058}, {-.30, .071, 0, .07}, {-.20, .073, 0, .071}, {-.14, .076, .01, .083}, {-.064, .076, .037, .11}, {.113, .073, .037, .11}, {.18, .07, .012, .086}, {.25, .064, 0, .07}, {tail, .018, 0, .026}, {tail + .10, .006, 0, .01}}
	// The sport canopy sits lower, while the long-wing cabin is narrower.
	for i := 4; i < len(rings)-2; i++ {
		r := &rings[i]
		switch m.Source {
		case "swift-v1":
			r.height *= .78
			r.y *= .72
		case "cub-rc-v1":
			r.width *= .82
		case "meadow-v1":
			r.width *= .83
		}
	}
	const steps = 36
	point := func(r station, i int) matrix.Vec3 {
		a := float64(i) * 2 * math.Pi / steps
		return matrix.Vec3{r.width * float32(math.Cos(a)), r.y + r.height*float32(math.Sin(a)), r.z}
	}
	for j, b := range rings[1:] {
		a := rings[j]
		for i := 0; i < steps; i++ {
			u, v := point(a, i), point(a, i+1)
			y := (u[1] + v[1]) / 2
			col := ivory
			switch {
			case j < 4:
				col = orange
			case j >= 6 && j <= 8 && y > .055 && y < .145:
				col = glass
				// Frame the windscreen and separate the front and rear glazing.
				if i == steps/4 || (j == 7 && (i == 3 || i == 14)) {
					col = ivory
				}
			case cub && y > -.012 && y < .005:
				col = navy
			case cub:
				col = orange
			case y < -.026:
				col = navy
			case y < .002:
				col = orange
			}
			s.panel(u, v, point(b, i+1), point(b, i), matrix.Vec3{u[0], u[1] - a.y, 0}, col)
		}
	}
	// Paired lift struts meet the Meadow wing near the main spar.
	if m.Source == "meadow-v1" || cub {
		for _, side := range []float32{-1, 1} {
			a := matrix.Vec3{side * .04, -.035, .025}
			b := matrix.Vec3{side * .53, .15 + .53*float32(math.Tan(m.Wing.Dihedral)), .025}
			lateral := matrix.Vec3{b[1] - a[1], a[0] - b[0], 0}.Normal().Scale(.004)
			depth := matrix.Vec3{0, 0, .008}
			edges := []matrix.Vec3{lateral, depth, lateral.Scale(-1), depth.Scale(-1)}
			for i, u := range edges {
				v := edges[(i+1)%4]
				s.panel(a.Add(u), a.Add(v), b.Add(v), b.Add(u), u.Add(v), navy)
			}
		}
	}
	// Sample a rounded leading edge and a cambered section along each half.
	w := m.Wing
	for index, side := range []float64{-1, 1} {
		flap := &s.ailerons[index]
		const sections = 32
		const first, last = 4, 29
		// Concentrate samples around the nose and leave four panels aft of the hinge.
		fraction := func(j int) float64 {
			if j >= 20 {
				return w.Hinge + (1-w.Hinge)*float64(j-20)/4
			}
			return w.Hinge * (1 - math.Cos(math.Pi*float64(j)/24)) / (1 - math.Cos(math.Pi*20/24))
		}
		for _, face := range []float64{-1, 1} {
			sample := func(t, x, surface float64) matrix.Vec3 {
				length := w.Span * .5 * t
				chord := w.Chord * (1 - .14*math.Pow(t, 32))
				angle := w.Incidence - m.Washout*t
				depth := (x - .25) * chord
				thickness := .65 * (.2969*math.Sqrt(x) - .126*x - .3516*x*x + .2843*x*x*x - .1036*x*x*x*x)
				mount := .15
				if m.Source == "swift-v1" {
					// A low wing with mild sweep and a straight hinge line.
					mount = -.028
				}
				y := mount + length*math.Sin(w.Dihedral) - depth*math.Sin(angle) + chord*(.08*x*(1-x)+surface*thickness)
				aft := m.CG[0] - w.Origin[0] + depth*math.Cos(angle)
				if m.Source == "swift-v1" {
					aft += .082 * t
				}
				return matrix.Vec3{float32(side * length * math.Cos(w.Dihedral)), float32(y), float32(aft)}
			}
			flap.pivot = sample(float64(first)/sections, w.Hinge, 0)
			flap.axis = sample(float64(last)/sections, w.Hinge, 0).Subtract(flap.pivot).Normal().Scale(float32(side))
			for i := 0; i < sections; i++ {
				a, b := float64(i)/sections, float64(i+1)/sections
				for j := 0; j < 24; j++ {
					x, z := fraction(j), fraction(j+1)
					moving := i >= first && i < last
					dst := &s.skin
					if moving && j >= 20 {
						dst = &flap.skin
					}
					// Cap both sides of the hinge so the wing stays closed under deflection.
					if moving && j == 20 && face > 0 {
						a1, a2 := sample(a, x, 1), sample(a, x, -1)
						b1, b2 := sample(b, x, 1), sample(b, x, -1)
						s.panel(a1, b1, b2, a2, matrix.Vec3{0, 0, 1}, navy)
						flap.panel(a1, b1, b2, a2, matrix.Vec3{0, 0, -1}, navy)
					}
					if face > 0 && j >= 20 && (i == first || i == last) {
						out := matrix.Vec3{float32(side), 0, 0}
						if i == first {
							out = out.Scale(-1)
						}
						top, low := sample(a, x, 1), sample(a, x, -1)
						end, base := sample(a, z, 1), sample(a, z, -1)
						if j == 23 {
							base = low
						}
						flap.panel(top, end, base, low, out, orange)
						s.panel(top, end, base, low, out.Scale(-1), navy)
					}
					col := orange
					if face < 0 {
						col = navy
					}
					if i == 22 || i == 23 || i == 26 || i >= 30 || j < 4 {
						col = ivory
					}
					if i >= 27 && i < 30 && face < 0 {
						col = orange
					}
					// Asymmetric tip markings help distinguish bank direction.
					if side < 0 && i >= 27 && i < 30 && j >= 4 {
						col = matrix.NewColor(1, .84, .065, 1)
					}
					if moving && j >= 20 {
						col = matrix.NewColor(1, .84, .065, 1)
						if i == 22 || i == 23 || i == 26 {
							col = navy
						}
					}
					if j == 19 && moving {
						col = navy
					}
					if cub {
						col = orange
						if j == 19 && moving || i == 28 && side < 0 {
							col = navy
						}
					}
					dst.panel(sample(a, x, face), sample(b, x, face), sample(b, z, face), sample(a, z, face), matrix.Vec3{0, float32(face), 0}, col)
					if i == sections-1 && face > 0 {
						top1, top2 := sample(b, x, face), sample(b, z, face)
						// Mirror section thickness about the local camber line.

						bottom1, bottom2 := sample(b, x, -1), sample(b, z, -1)

						if j == 0 {
							s.panel(top2, top1, bottom2, bottom2, matrix.Vec3{float32(side), 0, 0}, orange)
						} else {
							s.panel(top1, top2, bottom1, bottom1, matrix.Vec3{float32(side), 0, 0}, orange)
							if j < 23 {
								s.panel(top2, bottom2, bottom1, bottom1, matrix.Vec3{float32(side), 0, 0}, orange)
							}
						}
					}
				}
			}
		}
	}
	for i := range s.ailerons {
		f := &s.ailerons[i]
		for j := range f.verts {
			v := &f.verts[j]
			v.Position = v.Position.Subtract(f.pivot)
		}
	}
	if cub {
		cubTail(&s, m, orange, navy)
	}
	return s
}

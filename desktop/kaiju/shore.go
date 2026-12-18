package main

import (
	"math"
	"math/rand/v2"

	"example.com/rcsim/internal/field"
	"kaijuengine.com/matrix"
)

// Build short, irregular clumps along the waterline. Keep the dock approach
// clear and the tops below the sight line to aircraft on the water lane.
func lakeMargin() skin {
	var s skin
	r := rand.New(rand.NewPCG(1201, 42))
	for i := 0; i < 175; i++ {
		z := r.Float64()*92 - 46
		if math.Abs(z-11) < 1.65 {
			continue
		}
		x := 4.85 + .65*pasture(0, z, 3) + .55*(r.Float64()-.5)
		for j := 0; j < 7; j++ {
			dx, dz := x+1.15*(r.Float64()-.5), z+1.68*(r.Float64()-.5)
			radius := .035 + .15*math.Pow(r.Float64(), 3)
			if j == 0 {
				radius *= 2.3
			}
			shoreStone(&s, r, dx, dz, radius)
		}
		if pasture(4, z, 5) < -.08 || r.Float64() < .19 {
			continue
		}
		height := .25 + .32*r.Float32()
		for j := 0; j < 28; j++ {
			dx, dz := x+.39*(r.Float64()-.5), z+.8*(r.Float64()-.5)
			p := matrix.Vec3{float32(dx), float32(field.SiteHeight(field.Lake, dx, dz)) - .028, float32(dz)}
			blade := height * (.41 + .64*r.Float32())
			tip := p.Add(matrix.Vec3{.26 * (r.Float32() - .47), blade, .31 * (r.Float32() - .5)})
			w := matrix.Vec3{.006, 0, .009 + .009*r.Float32()}
			c := matrix.NewColor(.09+.12*r.Float32(), .18+.18*r.Float32(), .028, 1)
			if j%6 == 0 {
				c = matrix.NewColor(.39, .25, .084, 1)
			}
			for _, sign := range []float32{-1, 1} {
				edge := w.Scale(sign)
				s.panel(p.Subtract(edge), p.Add(edge), tip, tip, matrix.Vec3{-sign, 0, 0}, c)
			}
		}
	}
	return s
}

// Two irregular rings make flattened, weathered pebbles. Embed their bases
// into the same terrain triangles as the visible sand.
func shoreStone(s *skin, r *rand.Rand, x, z, radius float64) {
	const sides = 9
	start := len(s.verts)
	var bottom, top [sides]matrix.Vec3
	center := matrix.Vec3{float32(x), float32(field.SiteHeight(field.Lake, x, z)) - .022, float32(z)}
	shade := .054 + .16*r.Float32()
	if x > 4.6 {
		shade *= .58
	}
	col := matrix.NewColor(shade*1.05, shade, shade*(.78+.3*r.Float32()), 1)
	for i := range sides {
		a := 2 * math.Pi * (float64(i) + .3*r.Float64()) / sides
		y := float32(radius)
		offset := matrix.Vec3{float32(radius * math.Cos(a)), 0, float32(radius * 1.24 * math.Sin(a))}
		bottom[i] = center.Add(offset).Subtract(matrix.Vec3{0, y * .34, 0})
		top[i] = center.Add(offset.Scale(.47 + .26*r.Float32())).Add(matrix.Vec3{0, y * (.32 + .29*r.Float32()), 0})
	}
	peak := center.Add(matrix.Vec3{0, float32(radius) * .67, 0})
	for i := range sides {
		j := (i + 1) % sides
		s.panel(bottom[i], bottom[j], top[j], top[i], bottom[i].Subtract(center), col)
		s.panel(top[i], top[j], peak, peak, matrix.Vec3Up(), col)
	}
	// Round each stone with ellipsoid normals. Darken the base where the
	// stone meets wet sand, retaining a little variation between facets.
	for i := start; i < len(s.verts); i++ {
		v := &s.verts[i]
		delta := v.Position.Subtract(center)
		delta[1] *= 2.2
		delta[2] *= .68
		v.Normal = delta.Normal().Add(v.Normal.Scale(.17)).Normal()
		light := float32(.38 + .62*smooth(float64(v.Position[1]-center[1])/radius*1.8))
		for k := range 3 {
			v.Color[k] *= light
		}
	}
}

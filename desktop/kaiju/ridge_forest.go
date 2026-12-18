package main

import (
	"fmt"
	"kaijuengine.com/engine"
	"kaijuengine.com/engine/geometry"
	"kaijuengine.com/rendering/textures"
	"math"
	"math/rand/v2"
	"slices"

	"example.com/rcsim/internal/field"
	"kaijuengine.com/matrix"
	"kaijuengine.com/rendering"
)

type pineBatches struct {
	crowns [pineVariants][]matrix.Mat4
	trunks []matrix.Mat4
}

func pineTrunk() skin {
	var s skin
	// A tapered base. Instance rotation exposes different strips of bark.
	const sides = 9
	point := func(i int, y float32) matrix.Vec3 {
		sn, cs := math.Sincos(2 * math.Pi * float64(i%sides) / sides)
		radius := 1.08 - .34*y
		return matrix.Vec3{radius * float32(cs), y, radius * float32(sn)}
	}
	for i := range sides {
		u, v := point(i, 0), point(i+1, 0)
		tone := .68 + .65*float32(patchHash(i, 39))/4294967296
		s.panel(u, v, point(i+1, 1), point(i, 1), u.Add(v), matrix.NewColor(.16*tone, .087*tone, .046*tone, 1))
		for j := len(s.verts) - 4; j < len(s.verts); j++ {
			v := &s.verts[j]
			if v.Position[1] == 0 {
				for k := range 3 {
					v.Color[k] *= .65
				}
			}
		}
	}
	return s
}

// Choose detail from angular size
// at the pilot station so trees never change shape as the camera pans.
func addPine(s *skin, foliage *pineBatches, p field.Pine, id int) {
	r := rand.New(rand.NewPCG(391, uint64(id)+1))
	center := matrix.Vec3{float32(p.X), float32(p.Base), float32(p.Z)}
	h := float32(p.H)
	large := p.H/math.Hypot(p.X, p.Z) > .048
	sides, layers := 7, 3
	if large {
		sides, layers = 11, 5
	}
	phase := r.Float64() * 2 * math.Pi
	lean := matrix.Vec3{r.Float32() - .5, 0, r.Float32() - .5}.Scale(h * .048)
	width := h * (.14 + .065*r.Float32())
	tint := r.Float32()
	green := matrix.NewColor(.045+.075*tint, .17+.115*tint, .085+.048*r.Float32(), 1)
	if large && foliage != nil {
		// Start below the slope and meet the painted trunk below the boughs.
		x, z := float32(math.Cos(phase))*h*.014, float32(math.Sin(phase))*h*.014
		foliage.trunks = append(foliage.trunks, matrix.Mat4{
			x, 0, z, 0,
			lean[0] * .08, 1 + h*.08, lean[2] * .08, 0,
			-z, 0, x, 0,
			center[0], center[1] - 1, center[2], 1,
		})
	}
	if foliage != nil {
		pineCards(foliage, p, id, phase, width, lean)
	} else {
		// Ground the solid fallback even without the painted trunk.
		for j := range layers {
			f := float32(j) / float32(layers-1)
			base := .08 + .62*f
			if !large {
				base -= .065
			}
			if j == 0 {
				base = -.025
			}
			root := center.Add(lean.Scale(base)).Add(matrix.Vec3{0, h * base, 0})
			top := center.Add(lean).Add(matrix.Vec3{0, h * (.48 + .52*f), 0})
			radius := width * (1 - .65*f)
			phase += 2.4
			crown(s, r, root, top, radius, phase, sides, green, .76+.34*f)
		}
	}
}

// Irregular branch tips, dark lower edges and a lighter growing tip.
func crown(s *skin, r *rand.Rand, root, top matrix.Vec3, radius float32, phase float64, sides int, tint matrix.Color, light float32) {
	start := uint32(len(s.verts))
	shade := func(v float32) matrix.Color { return matrix.NewColor(tint[0]*v, tint[1]*v, tint[2]*v, 1) }
	s.verts = append(s.verts, rendering.Vertex{Position: top, Normal: matrix.Vec3Up(), Color: shade(light * 1.3)})
	for i := range sides {
		a := phase + 2*math.Pi*(float64(i)+r.Float64()*.24)/float64(sides)
		dir := matrix.Vec3{float32(math.Cos(a)), 0, float32(math.Sin(a))}
		length := radius * (.78 + r.Float32()*.22)
		if i%2 == 1 {
			length *= .68
		}
		pos := root.Add(dir.Scale(length))
		pos[1] += radius * (.21*r.Float32() - .14)
		dir[1] = .48
		s.verts = append(s.verts, rendering.Vertex{Position: pos, Normal: dir.Normal(), Color: shade(light * (.56 + .39*r.Float32()))})
		s.indices = append(s.indices, start, start+1+uint32((i+1)%sides), start+1+uint32(i))
	}
}

// Both tiers use the same trunk axis and bounds so the camera and shadow
// passes can select a whole tree at a time, including during zoom.
var pineBounds = geometry.NewAABB(matrix.Vec3{0, .5, 0}, matrix.Vec3{1, .5, 1})
var pineTiers = [...]struct {
	minPixels, maxPixels float32
	rows                 int
}{
	{0, 60, 6}, {60, 0, 12},
}

// Mix broadleaf stands into the lower slopes, with shorter trees more
// likely to occupy the sunny edge. Preserve every collision position.
func treeVariant(p field.Pine, id int) int {
	if pasture(p.X+28, p.Z, 64)+.024*(14-p.H)-.004*p.Base > .29 {
		return conifers + id%2
	}
	return id * 5 % conifers
}

func pineCards(s *pineBatches, p field.Pine, id int, phase float64, width float32, lean matrix.Vec3) {
	angle := math.Atan2(-p.Z, -p.X) + .12*math.Sin(phase)
	x, z := float32(math.Cos(angle))*width*1.09, float32(math.Sin(angle))*width*1.09
	k := treeVariant(p, id)
	if k >= conifers {
		x *= 1.32
		z *= 1.32
	}
	s.crowns[k] = append(s.crowns[k], matrix.Mat4{
		z, 0, -x, 0,
		lean[0], float32(p.H) + .22, lean[2], 0,
		x, 0, z, 0,
		float32(p.X), float32(p.Base) - .22, float32(p.Z), 1,
	})
}

// Low secondary growth inside the existing tree envelopes. Reuse the
// masked crown batches so these clumps do not require another draw pass.
func undergrowth(b *pineBatches, trees []field.Pine, site string) {
	rng := rand.New(rand.NewPCG(218, 17))
	for i, p := range trees {
		if p.H < 9 || pasture(p.X, p.Z, 31) < -.23 {
			continue
		}
		for j := range 2 {
			phase := rng.Float64() * 2 * math.Pi
			sn, cs := math.Sincos(phase)
			reach := .125 * p.H
			x, z := p.X+reach*cs, p.Z+reach*sn
			var base float64
			if field.IsSite(site) {
				base = field.SiteHeight(site, x, z)
			} else {
				base = field.Height(x, z)
			}
			if (base < 0 && site == field.Lake) || math.Abs(base-p.Base) > 1.5 {
				continue
			}
			height := p.H * (.12 + .17*rng.Float64())
			shrub := field.Pine{X: x, Z: z, Base: base - .12, H: height}
			pineCards(b, shrub, 7*i+j, phase, float32(.22*height), matrix.Vec3{})
		}
	}
}

// Bound each horizontal strip by its outermost needles. Share the wider
// span at each join and leave a margin for texture filtering.
func pineSpans(pixels []byte, k, rows int) []float32 {
	w := make([]float32, rows+1)
	for y := range pineH {
		row := (pineH - 1 - y) * rows / pineH
		offset := ((k/4*pineH+y)*atlasWidth + k%4*pineW) * 4
		for x := range pineW {
			if pixels[offset+x*4+3] == 0 {
				continue
			}
			span := min(float32(1), (matrix.Abs(float32(x)-127.5)+5)/128)
			w[row] = max(w[row], span)
			w[row+1] = max(w[row+1], span)
		}
	}
	return w
}

func pineCrown(pixels []byte, k, tier int) skin {
	var s skin
	detail := pineTiers[tier]
	// A single continuous surface avoids the self-shadow line where
	// intersecting cards used to meet. Local +Z faces the pilot.
	tile := k
	w := pineSpans(pixels, tile, detail.rows)
	for row, span := range w {
		y := float32(row) / float32(detail.rows)
		start := uint32(len(s.verts))
		for _, x := range []float32{-span, 0, span} {
			shade := (.69 + .31*y) * (.97 + .03*matrix.Abs(x))
			s.verts = append(s.verts, rendering.Vertex{
				Position: matrix.Vec3{x, y, -.32 * matrix.Abs(x)},
				// Smooth normals across the curved crown.
				Normal: matrix.Vec3{1.15 * x, .6, 1}.Normal(),
				UV0:    matrix.Vec2{float32(tile%4)*.25 + (x+1)*.125, float32(tile/4)*.5 + (1-y)*.5},
				Color:  matrix.NewColor(shade, shade, shade, 1),
			})
		}
		if row > 0 {
			for i := start - 3; i < start-1; i++ {
				s.indices = append(s.indices, i, i+1, i+4, i, i+4, i+3)
			}
		}
	}
	return s
}

func pineMaterial(h *engine.Host, pixels []byte) (*rendering.Material, error) {
	mat, err := h.MaterialCache().Material("pbr_masked.material")
	if err != nil {
		return nil, err
	}
	if len(mat.Textures) != 4 {
		return nil, fmt.Errorf("unexpected masked material layout")
	}
	tex := slices.Clone(mat.Textures)
	tex[0], err = h.TextureCache().InsertRawLinearTextureWithPriority("pine-needles", pixels, atlasWidth, atlasHeight, textures.TextureFilterLinear, rendering.TextureUploadPriorityNormal)
	if err != nil {
		return nil, err
	}
	return mat.CreateInstance(tex), nil
}

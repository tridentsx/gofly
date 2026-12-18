package main

import (
	"math"
	"math/rand/v2"

	"example.com/rcsim/internal/field"
	"kaijuengine.com/engine"
	"kaijuengine.com/matrix"
	"kaijuengine.com/rendering"
)

// lotSurface is the height of the asphalt above the level pad.
const lotSurface = .04

// lotMaps paints the parking lot like the Pine Ridge runway: the same road
// photograph and aggregate grain, with bay lines, polished wheel paths,
// oil drips under engines, aisle tyre tracks and sealed cracks. Winter adds
// ploughed snow along the edges, slush, salt stains and a wetter surface.
// Texture columns run east (+X) and rows south (+Z) from the north-west corner.
func lotMaps(tile []byte, a field.Amenities, snow bool) surfaceMaps {
	l := a.Lot
	m := makeMaps(int(2*l.HalfX*texelsPerMetre), int(2*l.HalfZ*texelsPerMetre))
	h := make([]float32, m.w*m.h)
	r := rand.New(rand.NewPCG(83, 29))
	west := l.X - l.HalfX
	for j := range m.h {
		z := (float64(j) + .5) / texelsPerMetre // metres from the north edge
		for i := range m.w {
			x := (float64(i) + .5) / texelsPerMetre
			k := j*m.w + i
			n := detail(tile, 768, i*3+211, j*3+97) + .23*(r.Float64()-.5)
			age := pasture(x, z, 2.4) + .36*pasture(x, z, .3)
			base := 84*n + 10*age
			rough := 241 + 7*(n-1)
			paint, wear := 0., 0.
			// Bay lines between and either side of every bay, stopping short
			// of the aisle, and a line across the head of the bays.
			wx := west + x
			for b, c := range a.Bays {
				for _, edge := range []float64{c - field.BayWidth/2, c + field.BayWidth/2} {
					if (b == 0 || edge > c) && math.Abs(wx-edge) < .06 && z > .15 && z < field.BayDepth {
						paint = 1
					}
				}
				if math.Abs(wx-c) < field.BayWidth/2 && z < field.BayDepth {
					// Polished wheel paths and drips where the engine stands.
					for _, side := range []float64{-.78, .78} {
						wear = max(wear, smooth(1-math.Abs(wx-c-side)/.32)*smooth((z-.6)/1.2))
					}
					drip := math.Hypot((wx-c)/.55, (z-field.CarNose-1.1)/.75)
					base -= 26 * smooth(1-drip) * (.6 + .4*pasture(x*5, z*5, .5))
				}
			}
			if math.Abs(z-.12) < .06 {
				paint = 1
			}
			// Tyre tracks curve into the bays along the aisle.
			aisle := z - field.BayDepth
			if aisle > 0 {
				for _, lane := range []float64{1.15, 2.85} {
					wear = max(wear, .7*smooth(1-math.Abs(aisle-lane-.25*math.Sin(x*.7))/.35))
				}
			}
			if paint > 0 && r.Float64() < .07 {
				paint *= .3 // chipped paint
			}
			base -= 12 * wear
			rough -= 9 * wear
			red, green, blue := base, base+3, base+5
			if snow {
				// Ploughed banks along the edges, melting into grey slush.
				edge := min(x, z, 2*l.HalfX-x, 2*l.HalfZ-z)
				bank := smooth((1.1 - edge + .5*pasture(x, z, .9)) / .9)
				salt := smooth((pasture(x+7, z+3, 1.3) - .15) * 3)
				wet := smooth((pasture(x, z+11, 3) + .1) * 2)
				red += 22*salt - 10*wet
				green += 22*salt - 10*wet
				blue += 24*salt - 8*wet
				rough -= 40 * wet * (1 - bank)
				red, green, blue = blend(red, 228, bank), blend(green, 233, bank), blend(blue, 240, bank)
				rough = blend(rough, 225, bank)
				paint *= 1 - bank
				h[k] = float32(.9 * bank)
			}
			red, green, blue = red+paint*(140-red*.4), green+paint*(136-green*.4), blue+paint*(124-blue*.4)
			m.pixel(k, red, green, blue, max(150., rough-4*paint))
			h[k] += float32(.3*n + .08*paint - .05*wear)
		}
	}
	// Sealed hairline cracks across the asphalt.
	for start := 40 + r.IntN(60); start < m.h-30; start += 70 + r.IntN(110) {
		y := start
		for x := range m.w {
			y = max(0, min(m.h-1, y+r.IntN(3)-1))
			if r.Float64() < .25 {
				continue
			}
			i := y*m.w + x
			h[i] -= .22
			for c := range 3 {
				m.color[4*i+c] = byte(float64(m.color[4*i+c]) * .6)
			}
		}
	}
	m.relief(h)
	return m
}

// lotGeometry is the asphalt top of the parking pad, in world coordinates.
func lotGeometry(l field.Spot, y float64) ([]rendering.Vertex, []uint32) {
	verts, indices := rendering.MeshQuadData()
	for i, v := range verts {
		// The quad's V runs opposite to its Y, so V follows world +Z.
		verts[i].Position = matrix.Vec3{float32(l.X + float64(v.Position[0])*2*l.HalfX), float32(y), float32(l.Z - float64(v.Position[1])*2*l.HalfZ)}
		verts[i].Normal = matrix.Vec3{0, 1, 0}
	}
	return verts, indices
}

func (g *game) drawLot(id string, solid *rendering.Material, packed bool) {
	a, ok := field.SiteAmenities(id)
	if !ok {
		return
	}
	h := g.host
	_, high := a.Lot.Level(id)
	verts, indices := lotGeometry(a.Lot, high+lotSurface)
	mat := surfaceMaterial(h, packed, solid, id+"-lot", lotMaps(readTile("road", 768), a, id == field.Winter))
	drawPBR(h, engine.NewEntity(h.WorkGroup()), h.MeshCache().Mesh(id+"-lot", verts, indices), mat, matrix.ColorWhite(), 1)
}

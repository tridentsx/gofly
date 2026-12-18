package main

import (
	"compress/gzip"
	"embed"
	"io"
	"math"
	"math/rand/v2"
	"os"

	"example.com/rcsim/internal/field"
	"kaijuengine.com/matrix"
	"kaijuengine.com/rendering"
)

type surfaceMaps struct {
	w, h               int
	color, normal, orm []byte
}

// Road and verge detail from Alexander Scholten's Rural Asphalt Road HDRI
// (Poly Haven, CC0), cut out by tools/ridge_assets.py. A freshly generated
// local copy beside the resources takes precedence over the embedded one.
//
//go:embed surface/road.rgb.gz surface/grass.rgb.gz
var surfaceTiles embed.FS

func readTile(name string, size int) []byte {
	if data, err := os.ReadFile(hdFile(name + ".rgb")); err == nil && len(data) == 3*size*size {
		return data
	}
	f, err := surfaceTiles.Open("surface/" + name + ".rgb.gz")
	if err != nil {
		return nil
	}
	defer f.Close()
	r, err := gzip.NewReader(f)
	if err != nil {
		return nil
	}
	data, err := io.ReadAll(r)
	if err != nil || len(data) != 3*size*size {
		return nil
	}
	return data
}
func channel(v float64) byte { return byte(max(0., min(255., v))) }

// Mirror at tile boundaries so the photograph repeats without hard seams.
func detail(tile []byte, size, x, y int) float64 {
	if len(tile) == 0 {
		return 1
	}
	mirror := func(n int) int {
		n %= 2 * size
		if n < 0 {
			n += 2 * size
		}
		return min(n, 2*size-1-n)
	}
	i := 3 * (mirror(y)*size + mirror(x))
	return (float64(tile[i]) + 2*float64(tile[i+1]) + float64(tile[i+2])) / 512
}

func makeMaps(w, h int) surfaceMaps {
	return surfaceMaps{w, h, make([]byte, w*h*4), make([]byte, w*h*4), make([]byte, w*h*4)}
}
func (m surfaceMaps) pixel(i int, r, g, b, rough float64) {
	j := 4 * i
	m.color[j], m.color[j+1], m.color[j+2], m.color[j+3] = channel(r), channel(g), channel(b), 255
	m.orm[j], m.orm[j+1], m.orm[j+2], m.orm[j+3] = 255, channel(rough), 0, 255
}
func (m surfaceMaps) relief(elevation []float32) {
	for y := range m.h {
		for x := range m.w {
			i := y*m.w + x
			dx := elevation[y*m.w+(x+m.w-1)%m.w] - elevation[y*m.w+(x+1)%m.w]
			dy := elevation[((y+m.h-1)%m.h)*m.w+x] - elevation[((y+1)%m.h)*m.w+x]
			n := matrix.Vec3{dx, dy, 1}.Normal()
			for k := range 3 {
				m.normal[i*4+k] = byte(128 + 127*n[k])
			}
			m.normal[i*4+3] = 255
		}
	}
}
func turfClumps(x, y int) float64 {
	const period = 1024
	noise := func(span int) float64 {
		i, j := x/span, y/span
		u, v := smooth(float64(x%span)/float64(span)), smooth(float64(y%span)/float64(span))
		at := func(i, j int) float64 { return float64(patchHash(i%(period/span), j%(period/span)))/2147483648 - 1 }
		return blend(blend(at(i, j), at(i+1, j), u), blend(at(i, j+1), at(i+1, j+1), u), v)
	}
	return noise(32)*.64 + noise(8)*.36
}

func turfMaps(tile []byte) surfaceMaps {
	const size = 1024
	m := makeMaps(size, size)
	h := make([]float32, size*size)
	r := rand.New(rand.NewPCG(15, 71))
	for y := range size {
		for x := range size {
			i := y*size + x
			// Keep only fine relief in the repeating map. Broad changes in
			// colour live in world coordinates on the terrain vertices.
			n := turfDetail(tile, x, y) + .19*(r.Float64()-.5)
			// Periodic fine-scale patches of thatch, including matching
			// height and roughness variation in the same material.
			dry := smooth((turfClumps(x, y) + .1) * 1.4)
			h[i] = float32(n*.68 - .055*dry)
			m.pixel(i, (178+25*dry)*n, (192-8*dry)*n, (149-22*dry)*n, 213+18*dry+30*(n-1))
		}
	}
	m.relief(h)
	return m
}
func asphaltMaps(tile []byte) surfaceMaps {
	m := makeMaps(runwayWidth, runwayLength)
	paint := runwayPixels()
	h := make([]float32, m.w*m.h)
	r := rand.New(rand.NewPCG(45, 18))
	for y := range m.h {
		z := float64(y) / texelsPerMetre
		for x := range m.w {
			i := y*m.w + x
			n := detail(tile, 768, x*3, y*3) + .23*(r.Float64()-.5)
			lane := math.Abs(float64(x)/texelsPerMetre - 5)
			rubber := max(0., 1-math.Abs(lane-.83)*3) * max(0., 1-math.Abs(math.Abs(z-60)-38)/18)
			grit := max(0., lane-4.55) * r.Float64()
			// Weathered aggregate and uneven resurfacing between the wheel lanes.
			cross := float64(x) / texelsPerMetre
			age := pasture(cross, z, 2.6) + .36*pasture(cross, z, .32)
			base := n*88 - 19*rubber + 64*grit + 10*age
			stripe := max(0., (float64(paint[i*4])-47)/208)
			if r.Float64() < .065 {
				stripe *= .28
			}
			m.pixel(i, base+stripe*131+12*grit, base+3+stripe*119, base+5+stripe*94-18*grit, max(230., 244-6*stripe-8*rubber+7*(n-1)))
			h[i] = float32(.32*n + .09*stripe)
		}
	}
	// Discontinuous hairline repairs across the asphalt.
	for start := 130; start < m.h-90; start += 250 + r.IntN(450) {
		y := start
		for x := range m.w {
			y = max(0, min(m.h-1, y+r.IntN(3)-1))
			if r.Float64() < .20 {
				continue
			}
			i := y*m.w + x
			h[i] -= .28
			for k := range 3 {
				m.color[4*i+k] = byte(float64(m.color[4*i+k]) * .55)
			}
		}
	}
	m.relief(h)
	return m
}
func shoulders() skin {
	var s skin
	r := rand.New(rand.NewPCG(33, 2))
	for _, side := range []float32{-1, 1} {
		x := 22 + side*5
		edge := x + side*.49
		for i := -120; i < 120; i++ {
			next := x + side*(.35+.32*r.Float32())
			z := float32(i) * .5
			if side < 0 && z >= field.TaxiZ-4 && z < field.TaxiZ+4 {
				edge = next
				continue
			}
			tone := .255 + .032*float32(pasture(float64(x), float64(z), 2.3)) + .025*r.Float32()
			start := len(s.verts)
			s.panel(matrix.Vec3{x, -.005, z}, matrix.Vec3{edge, -.005, z}, matrix.Vec3{next, -.005, z + .5}, matrix.Vec3{x, -.005, z + .5}, matrix.Vec3Up(), matrix.NewColor(tone, tone*.79, tone*.53, 1))
			for j := start; j < len(s.verts); j++ {
				v := &s.verts[j]
				v.UV0 = matrix.Vec2{v.Position[0] * .37, v.Position[2] * .37}
			}
			edge = next
		}
	}
	return s
}

func grassBlades() skin {
	var s skin
	r := rand.New(rand.NewPCG(318, 4))
	for range 2050 {
		x, z := .9+15*r.Float32(), (r.Float32()-.5)*34
		// Taper the wind-animated patch into the surrounding turf.
		fade := float32(smooth(float64(16-x)/3.7) * smooth((17-math.Abs(float64(z)))/5))
		if fade < .04 {
			continue
		}
		for range 6 {
			p := matrix.Vec3{x + r.Float32()*.24, -.026, z + r.Float32()*.24}
			a := r.Float64() * math.Pi
			edge := matrix.Vec3{float32(math.Cos(a)) * .0065, 0, float32(math.Sin(a)) * .0065}
			tip := p.Add(matrix.Vec3{r.Float32() * .04, .033 + fade*(.021+.079*r.Float32()), r.Float32() * .035})
			shade := .165 + .177*r.Float32()
			col := matrix.NewColor(shade*.48, shade, .025, 1)
			for _, sign := range []float32{-1, 1} {
				start := uint32(len(s.verts))
				for k, v := range []matrix.Vec3{p.Subtract(edge.Scale(sign)), p.Add(edge.Scale(sign)), tip} {
					tint := col
					if k < 2 {
						tint[0] *= .48
						tint[1] *= .52
						tint[2] *= .33
					}
					s.verts = append(s.verts, rendering.Vertex{Position: v, Normal: matrix.Vec3Up(), Color: tint})
				}
				s.indices = append(s.indices, start, start+1, start+2)
			}
		}
	}
	return s
}

// Project continuous courses across the wall boxes and gable triangles.
// Use the same vertical datum around every corner of the building.
func (f *clubFinish) projectSiding() {
	for i := range f.siding.verts {
		v := &f.siding.verts[i]
		x, y, z := v.Position[0], v.Position[1], v.Position[2]
		switch {
		case v.Normal[1] != 0:
			v.UV0 = matrix.Vec2{x / 3.2, z / 1.6}
		case v.Normal[0] != 0:
			v.UV0 = matrix.Vec2{z / 3.2, y / 1.6}
		default:
			v.UV0 = matrix.Vec2{x / 3.2, y / 1.6}
		}
		// Rain splash darkens the lowest courses.
		fade := float32(.78 + .22*smooth(float64(y)/.65))
		for c := range 3 {
			v.Color[c] *= fade
		}
	}
}

// Ten overlapping 160 mm painted boards per repeat. The lip, grime and
// paint wear share one height field so they respond to changing sun angle.
func sidingMaps() surfaceMaps {
	const w, h = 1024, 512
	m := makeMaps(w, h)
	height := make([]float32, w*h)
	r := rand.New(rand.NewPCG(245, 19))
	for y := range h {
		course := 10 * float64(y) / h
		t := course - math.Floor(course)
		board := float64(patchHash(int(course), 77)) / 4294967296
		lip := smooth(t / .07)
		for x := range w {
			i := y*w + x
			u := float64(x) * 2 * math.Pi / w
			streak := math.Sin(17*u+board*25) + .5*math.Sin(43*u+board*12)
			grain := math.Sin(47*t + 2*math.Sin(2*u) + .4*streak)
			wear := r.Float64() - .5
			dirt := (1 - lip) * (.95 + .12*streak)
			value := 231 + 14*board + 5*grain + 8*wear - 68*dirt + 3*streak
			m.pixel(i, value, value-1, value-5, 159+17*board+35*dirt+16*wear)
			height[i] = float32(1.8*(lip-t) + .036*grain + .05*wear)
		}
	}
	m.relief(height)
	return m
}

package main

import (
	"example.com/rcsim/internal/field"
	"example.com/rcsim/internal/sim"
	"fmt"
	"kaijuengine.com/engine"
	"kaijuengine.com/matrix"
	"kaijuengine.com/registry/shader_data_registry"
	"kaijuengine.com/rendering"
	"math"
	"os"
)

func (g *game) mast() matrix.Vec3 {
	switch g.field.name {
	case field.Lake:
		return matrix.Vec3{3, 3.25, 11}
	}
	return mastTop
}

// Keep neighbouring triangles together for Kaiju's static range culling.
func siteLand(id string) skin {
	const n = field.Half*2/field.Spacing + 1
	s := skin{verts: make([]rendering.Vertex, n*n), indices: make([]uint32, 0, 6*(n-1)*(n-1))}
	for j := range n {
		for i := range n {
			x, z := float64(i*field.Spacing-field.Half), float64(j*field.Spacing-field.Half)
			h := field.SiteSample(id, x, z)
			s.verts[j*n+i].Position = matrix.Vec3{float32(x), float32(h) - .015, float32(z)}
		}
	}
	at := func(i, j int) float32 { return s.verts[min(n-1, max(0, j))*n+min(n-1, max(0, i))].Position[1] }
	for j := range n {
		for i := range n {
			v := &s.verts[j*n+i]
			x, h, z := float64(v.Position[0]), float64(v.Position[1]), float64(v.Position[2])
			v.Normal = matrix.Vec3{at(i-1, j) - at(i+1, j), 2 * field.Spacing, at(i, j-1) - at(i, j+1)}.Normal()
			v.UV0 = groundUV(x, z)
			p := pasture(x, z, 38) + .37*pasture(x, z, 11)
			steep := 1 - float64(v.Normal[1])
			rock := smooth((steep-.06)*5 + .32*p)
			snow := smooth((h-100+27*p)/80) * (1 - rock)
			if id == field.Winter {
				snow = 1 - .9*rock
			}
			grass := matrix.Vec3{.14, .26, .075}.Scale(float32(1 + .33*p))
			if id == field.Lake && h < 1 {
				grass = matrix.Vec3{.41, .32, .18}.Scale(float32(.75 + .18*p))
			}
			c := grass.Scale(float32(1 - rock)).Add(matrix.Vec3{.24, .21, .19}.Scale(float32(rock * (.9 + .43*p))))
			c = c.Scale(float32(1 - snow)).Add(matrix.Vec3{.76, .84, .95}.Scale(float32(snow * (.94 + .06*p))))
			v.Color = matrix.NewColor(c[0], c[1], c[2], 1)
		}
	}
	for z := 0; z < n-1; z += 8 {
		for x := 0; x < n-1; x += 8 {
			for j := range 8 {
				for i := range 8 {
					k := uint32((z+j)*n + x + i)
					s.indices = append(s.indices, k, k+n, k+1, k+n+1, k+1, k+n)
				}
			}
		}
	}
	return s
}

// Neutral granular material allows grass, scree and snow to share a draw.
func siteMaps() surfaceMaps {
	const n = 512
	m := makeMaps(n, n)
	h := make([]float32, n*n)
	for y := range n {
		for x := range n {
			i := y*n + x
			grit := float64(patchHash(x, y))/4294967296 - .5
			drift := turfClumps(2*x, 2*y)
			t := 222 + 28*grit + 22*drift
			m.pixel(i, t, t, t, 212+32*grit)
			h[i] = float32(.16*grit + .49*drift)
		}
	}
	m.relief(h)
	return m
}

func snowNeedles(p []byte) {
	for y := 6; y < atlasHeight; y++ {
		for x := range atlasWidth {
			i := (y*atlasWidth + x) * 4
			if p[i+3] == 0 || p[i] > p[i+1] {
				continue
			}
			// Accumulate on the exposed upper edge of each spray.
			d := 2 + int(patchHash(x/8, y/8)%5)
			if p[i-4*atlasWidth*d+3] == 0 || p[i+1] > 140 {
				t := min(225, 116+int(p[i+1])/2)
				p[i], p[i+1], p[i+2] = byte(t), byte(t+10), byte(t+23)
			}
		}
	}
}

func winterStrip() skin {
	var s skin
	b := pitBuilder{skin: &s}
	// Compacted snow with blue-grey wheel tracks and pairs of marker poles.
	b.box(22, -.02, 0, 10, .05, 120, matrix.NewColor(.245, .32, .435, 1))
	for _, side := range []float32{-1, 1} {
		for _, d := range []float32{.28, 1.7} {
			b.box(22+side*d, .006, 0, .085, .003, 119, matrix.NewColor(.175, .25, .34, 1))
		}
		for z := -60; z <= 60; z += 15 {
			x := 22 + side*5.6
			b.box(x, .26, float32(z), .07, .56, .07, matrix.NewColor(.92, .13, .014, 1))
			b.box(x, .39, float32(z), .072, .088, .072, matrix.ColorWhite())
		}
	}
	for z := -54; z <= 54; z += 9 {
		b.box(22, .008, float32(z), .14, .004, 3, matrix.NewColor(.12, .2, .32, 1))
	}
	return s
}

func (g *game) drawSite(base *rendering.Material) {
	id, h := g.field.name, g.host
	land := siteLand(id)
	solid, packed := g.groundMaterial(base)
	if packed {
		switch id {
		case field.Winter:
			tagSurface(land, winterSurface)
		case field.Lake:
			tagSurface(land, shoreSurface)
		}
	}
	g.drawStaticField(id+"-land", land, surfaceMaterial(h, packed, solid, id, siteMaps()))
	var details skin
	switch id {
	case field.Winter:
		details = winterStrip()
		if packed {
			tagSurface(details, packedSnow)
		}
	case field.Lake:
		details = lakeDock()
		g.drawStaticField("shoreline", lakeMargin(), solid)
		if packed {
			tagSurface(details, dockTimber)
		}
		g.drawWater(base)
	}
	details.appendSkin(siteAmenities(id), matrix.Vec3{})
	g.drawStaticField(id+"-details", details, solid)
	g.drawLot(id, solid, packed)
	var forest skin
	var batch pineBatches
	for i, p := range field.Trees(id) {
		addPine(&forest, &batch, p, i)
	}
	undergrowth(&batch, field.Trees(id), id)
	if err := drawPineCards(h, &batch, base, id == field.Winter); err != nil {
		fmt.Fprintln(os.Stderr, "Falling back to solid trees:", err)
		for i, p := range field.Trees(id) {
			addPine(&forest, nil, p, i)
		}
		g.drawStaticField(id+"-trees", forest, base)
	}
}

type lakeSurface struct {
	ocean *shader_data_registry.ShaderDataOcean
	wake  floatWake
}

// Approximate the reflected skyline seen from the pilot stand. Sample
// the actual terrain once per bearing, not once per pixel or frame.
func lakeHorizon() [512]float32 {
	var skyline [512]float32
	for i := range skyline {
		a := math.Pi * (float64(i)/float64(len(skyline)-1) - .5)
		z, x := math.Sincos(a)
		for r := 200.; r <= field.Half; r += 5 {
			skyline[i] = max(skyline[i], float32(field.SiteSample(field.Lake, x*r, z*r)/r))
		}
	}
	return skyline
}

func lakeMesh() skin {
	skyline := lakeHorizon()
	const columns, rows = 240, 360
	var s skin
	for j := 0; j <= rows; j++ {
		for i := 0; i <= columns; i++ {
			x, z := float32(i)*1.25, float32(j)*1.5-270
			k := int(math.Round((.5 + math.Atan2(float64(z), float64(x))/math.Pi) * float64(len(skyline)-1)))
			s.verts = append(s.verts, rendering.Vertex{Position: matrix.Vec3{x, 0, z}, UV0: matrix.Vec2{skyline[k], float32(field.SiteSample(field.Lake, float64(x), float64(z)))}, Normal: matrix.Vec3Up(), Color: matrix.ColorWhite()})
			if i < columns && j < rows {
				k := uint32(j*(columns+1) + i)
				s.indices = append(s.indices, k, k+columns+1, k+1, k+columns+2, k+1, k+columns+1)
			}
		}
	}
	return s
}

func (g *game) drawWater(base *rendering.Material) {
	s := lakeMesh()
	h := g.host
	mesh := h.MeshCache().Mesh("lake-water", s.verts, s.indices)
	e := engine.NewEntity(h.WorkGroup())
	mat, err := h.MaterialCache().Material("ocean.material")
	if err != nil {
		fmt.Fprintln(os.Stderr, "Using flat PBR water:", err)
		drawPBR(h, e, mesh, base, matrix.NewColor(.018, .078, .117, 1), .23)
	} else {
		d := shader_data_registry.Create("ocean").(*shader_data_registry.ShaderDataOcean)
		d.ShallowColor = matrix.NewColor(.18, .49, .52, 1)
		d.DeepColor = matrix.NewColor(.055, .24, .34, 1)
		d.WaveParams = matrix.Vec4{.016, 1.2, 1.14, .25}
		g.water.ocean = d
		addDrawing(h, rendering.Drawing{Mesh: mesh, Transform: &e.Transform, ShaderData: d, ViewCuller: &h.Cameras.Primary, Material: mat})
	}
	if err := g.water.wake.init(h); err != nil {
		fmt.Fprintln(os.Stderr, "Lake wake unavailable:", err)
	}
}

func lakeDock() skin {
	var s skin
	b := pitBuilder{skin: &s}
	for i := range 50 {
		t := .75 + .22*float32(patchHash(i, 24))/4294967296
		b.box(2.1+.2*float32(i), .255, 11, .195, .09, 2.4, matrix.NewColor(.42*t, .24*t, .12*t, 1))
	}
	for _, z := range []float32{9.94, 12.06} {
		b.box(7, .14, z, 10, .14, .11, matrix.NewColor(.23, .115, .046, 1))
		for i := range 5 {
			x := 3 + 2.2*float32(i)
			b.box(x, -.72, z, .146, 2.72, .146, matrix.NewColor(.19, .11, .062, 1))
			b.box(x, .63, z, .16, .033, .16, matrix.NewColor(.082, .09, .1, 1))
			b.box(x, .415, z, .15, .03, .15, matrix.NewColor(.055, .052, .037, 1))
			if i < 4 {
				rope := matrix.NewColor(.37, .274, .145, 1)
				point := func(u float32) matrix.Vec3 { return matrix.Vec3{x + 2.2*u, .51 - .45*u*(1-u), z} }
				for j := range 10 {
					b.brace(point(float32(j)/10), point(float32(j+1)/10), .021, .021, rope)
				}
			}
		}
	}
	for _, x := range []float32{14, 30} {
		for _, z := range []float32{-62, 62} {
			b.box(x, .07, z, .42, .24, .42, matrix.NewColor(.98, .17, .01, 1))
			b.box(x, .22, z, .22, .13, .22, matrix.ColorWhite())
		}
	}
	return s
}

func pontoons() skin {
	var s skin
	b := pitBuilder{skin: &s}
	for _, x := range []float32{-sim.FloatTrack, sim.FloatTrack} {
		for _, z := range []float32{-.16, .16} {
			b.brace(matrix.Vec3{x * .2, -.045, z}, matrix.Vec3{x, -.22, z}, .015, .016, matrix.NewColor(.12, .14, .17, 1))
		}
		// Stations from the upswept bow through the step to the transom.
		var prev [6]matrix.Vec3
		for i, r := range [][3]float32{{-.58, .006, .236}, {-.45, .046, .288}, {-.25, .055, sim.FloatKeel}, {.04, .055, sim.FloatKeel}, {.05, .052, .303}, {.24, .047, .30}, {.48, .022, .264}} {
			z, w, k := r[0], r[1], r[2]
			ring := [6]matrix.Vec3{{x - w, -.214, z}, {x + w, -.214, z}, {x + w, -min(.246, k-.006), z}, {x + w*.73, -k, z}, {x - w*.73, -k, z}, {x - w, -min(.246, k-.006), z}}
			if i == 0 || i == 6 {
				n := matrix.Vec3{0, 0, 1}
				if i == 0 {
					n[2] = -1
				}
				for j := 1; j < 5; j++ {
					s.panel(ring[0], ring[j], ring[j+1], ring[j+1], n, matrix.NewColor(.29, .36, .45, 1))
				}
			}
			if i > 0 {
				for j, n := range []matrix.Vec3{{0, 1, 0}, {1, 0, 0}, {1, -1, 0}, {0, -1, 0}, {-1, -1, 0}, {-1, 0, 0}} {
					col := matrix.NewColor(.81, .86, .89, 1)
					if j == 1 || j == 5 {
						col = matrix.NewColor(.055, .17, .34, 1)
					}
					next := (j + 1) % 6
					s.panel(prev[j], prev[next], ring[next], ring[j], n, col)
				}
			}
			prev = ring
		}
	}
	return s
}

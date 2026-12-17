package main

import (
	"cmp"
	"math"
	"slices"

	"example.com/rcsim/internal/field"
	"kaijuengine.com/box3d"
	"kaijuengine.com/engine"
	"kaijuengine.com/engine/assets"
	"kaijuengine.com/matrix"
	"kaijuengine.com/registry/shader_data_registry"
	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/textures"
)

// Build the indexed ground mesh directly from Kaiju's compressed height field.
// The 1/512 m spacing preserves the original elevation samples exactly.
func ridgeMeshes() (land, props skin) { return ridgeGeometry(false) }

// Kaiju builds its range tree over consecutive groups of 128 triangles.
// Keep each 8x8 patch together, with the apron first and hills roughly
// front to back from the pilot. No new vertices or patch seams are needed.
func pilotFirst(land *skin) {
	type tile struct {
		apron bool
		x, z  int
	}
	type patch struct {
		key   tile
		cells []uint32
	}
	byTile := make(map[tile]*patch)
	var patches []*patch
	for i := 0; i < len(land.indices); i += 6 {
		k := land.indices[i]
		v := land.verts[k].Position
		fine := k >= field.Size*field.Size
		step := 8 * field.Step
		if fine {
			step = 8
		}
		key := tile{fine, int(math.Floor(float64(v[0]) / float64(step))), int(math.Floor(float64(v[2]) / float64(step)))}
		p := byTile[key]
		if p == nil {
			p = &patch{key, make([]uint32, 0, 64*6)}
			byTile[key] = p
			patches = append(patches, p)
		}
		p.cells = append(p.cells, land.indices[i:i+6]...)
	}
	radius := func(t tile) int { return max(t.x, -1-t.x, t.z, -1-t.z) }
	slices.SortStableFunc(patches, func(a, b *patch) int {
		// Group partial tiles bordering the apron at the end to preserve
		// 128-triangle alignment everywhere else.
		if len(a.cells) != len(b.cells) {
			return cmp.Compare(len(b.cells), len(a.cells))
		}
		if a.key.apron != b.key.apron {
			if a.key.apron {
				return -1
			}
			return 1
		}
		return cmp.Compare(radius(a.key), radius(b.key))
	})
	land.indices = land.indices[:0]
	for _, p := range patches {
		// Walk north-facing rows outwards, retaining the cell diagonals.
		if p.key.z < 0 {
			for i := len(p.cells) - 6; i >= 0; i -= 6 {
				land.indices = append(land.indices, p.cells[i:i+6]...)
			}
		} else {
			land.indices = append(land.indices, p.cells...)
		}
	}
}

func ridgeGeometry(hd bool) (land, props skin) {
	return ridgeParts(hd, nil)
}

func ridgeParts(hd bool, finish *clubFinish) (land, props skin) {
	const n = field.Size
	heights := make([]float32, n*n)
	for i := range heights {
		heights[i] = float32(field.Sample(i%n, i/n))
	}
	hf := box3d.CreateHeightField(&box3d.HeightFieldDef{Heights: heights, CountX: n, CountZ: n, Scale: box3d.Vec3{X: field.Step, Y: 1, Z: field.Step}, GlobalMaximumHeight: 65535. / 512})
	defer box3d.DestroyHeightField(hf)
	at := func(x, z int) float32 {
		return float32(hf.CompressedHeights[max(0, min(n-1, z))*n+max(0, min(n-1, x))]) * hf.HeightScale
	}
	up := matrix.Vec3{0, 1, 0}
	for j := range n {
		for i := range n {
			x, z := float32(i*field.Step-field.Half), float32(j*field.Step-field.Half)
			h := at(i, j)
			normal := matrix.Vec3{at(i-1, j) - at(i+1, j), 2 * field.Step, at(i, j-1) - at(i, j+1)}.Normal()

			grass := float32(.035*math.Sin(float64(i*11+j*13)) + .04*math.Cos(float64(i+j/5)))
			col := matrix.NewColor(.25+grass, .45+grass, .095, 1)
			vertex := rendering.Vertex{Position: matrix.Vec3{x, h - .025, z}, Normal: normal, Color: col}
			if hd {
				vertex.Color = groundTint(float64(x), float64(z))
				vertex.UV0 = groundUV(float64(x), float64(z))
			}
			if h > 20 {
				relief := ridgeRelief(at, i, j)
				vertex.Color = ridgeTint(vertex.Color, float64(x), float64(z), float64(h), float64(normal[1]), relief, hd)
			}
			land.verts = append(land.verts, vertex)
			if hd && x >= apronLeft && x < apronRight && z >= -apronEnd && z < apronEnd {
				continue
			}
			if i+1 < n && j+1 < n {
				k := uint32(j*n + i)
				land.indices = append(land.indices, k, k+n, k+1, k+n+1, k+1, k+n)
			}
		}
	}
	if hd {
		hdApron(&land)
		pilotFirst(&land)
	} else {
		// Alternating mower passes stop short of the field boundary.
		for j := -30; j < 30; j++ {
			z := float32(j * 4)
			a := float32((j & 1)) * .034
			col := matrix.NewColor(.29+a, .54+a, .13+a, 1)
			land.panel(matrix.Vec3{-12, -.012, z}, matrix.Vec3{78, -.012, z}, matrix.Vec3{78, -.012, z + 4}, matrix.Vec3{-12, -.012, z + 4}, up, col)
		}
	}
	if !hd {
		for i, p := range field.Pines {
			x, z, h, y := float32(p.X), float32(p.Z), float32(p.H), float32(p.Base)
			tint := float32(i%9) * .009
			for layer := range 3 {
				base := float32(layer) * .23
				radius := h * (.225 - .044*float32(layer))
				tip := matrix.Vec3{x, y + h*(.54+base), z}
				ring := func(j int) matrix.Vec3 {
					a := float64(j)*math.Pi/3 + float64(i)
					return matrix.Vec3{x + radius*float32(math.Cos(a)), y + base*h - .35, z + radius*float32(math.Sin(a))}
				}
				for k := range 6 {
					a, b := ring(k), ring(k+1)
					props.panel(a, b, tip, tip, up, matrix.NewColor(.046+tint, .18+tint+.025*float32(layer), .115+tint, 1))
				}
			}
		}
	}
	ridgeClub(&props, finish)
	if hd {
		ridgePits(&props)
	} else {
		props.appendSkin(parkedCub(), matrix.Vec3{})
		taxiway(&props, matrix.NewColor(.22, .235, .25, 1))
	}
	return
}

// A seamless detail tile gives the pilot near-ground motion cues. Kaiju
// generates mip levels for the distant slopes and the runway approaches.
func grassTile() []byte {
	pixels := make([]byte, 512*512*4)
	seed := uint32(789)
	for i := 0; i < len(pixels); i += 4 {
		seed = seed*1664525 + 1013904223
		v := byte(178 + (seed >> 26))
		pixels[i], pixels[i+1], pixels[i+2], pixels[i+3] = v, v+10, v-12, 255
	}
	return pixels
}

// The inside of the sky cylinder meets the clear colour above the hills.
func ridgeSky() skin {
	var s skin
	const sides = 96
	for j := 0; j <= 12; j++ {
		t := float32(j) / 12
		haze := (1 - t) * (1 - t)
		for i := 0; i <= sides; i++ {
			angle := 2 * math.Pi * float64(i) / sides
			v := matrix.Vec3{1450 * float32(math.Cos(angle)), t*620 - 30, 1450 * float32(math.Sin(angle))}
			s.verts = append(s.verts, rendering.Vertex{Position: v, Normal: v.Normal().Scale(-1), Color: matrix.NewColor(.4+.42*haze, .72+.15*haze, .96-.04*haze, 1)})
			if i < sides && j < 12 {
				k := uint32(j*(sides+1) + i)
				s.indices = append(s.indices, k, k+1, k+sides+1, k+sides+1, k+1, k+sides+2)
			}
		}
	}
	return s
}
func drawRidge(h *engine.Host, material *rendering.Material, white *rendering.Texture) error {
	grass, err := h.TextureCache().InsertRawLinearTextureWithPriority("ridge-grass", grassTile(), 512, 512, textures.TextureFilterLinear, rendering.TextureUploadPriorityNormal)
	if err != nil {
		return err
	}
	land, props := ridgeMeshes()
	for i := range land.verts {
		v := &land.verts[i]
		v.UV0 = matrix.Vec2{v.Position[0] / 12, v.Position[2] / 12}
	}
	for i, s := range []skin{land, props} {
		texture := grass
		key := "ridge-land"
		if i == 1 {
			texture = white
			key = "ridge-props"
		}
		data := shader_data_registry.Create("basic").(*shader_data_registry.ShaderDataStandard)
		data.Color = matrix.ColorWhite()
		e := engine.NewEntity(h.WorkGroup())
		h.Drawings.AddDrawing(rendering.Drawing{Mesh: h.MeshCache().Mesh(key, s.verts, s.indices), Transform: &e.Transform, ShaderData: data, ViewCuller: &h.Cameras.Primary, Material: material.CreateInstance([]*rendering.Texture{texture})})
	}
	mat, err := h.MaterialCache().Material(assets.MaterialDefinitionUnlit)
	if err != nil {
		return err
	}
	sky := ridgeSky()
	data := shader_data_registry.Create("unlit").(*shader_data_registry.ShaderDataUnlit)
	data.UVs = matrix.Vec4{0, 0, 1, 1}
	data.Color = matrix.ColorWhite()
	e := engine.NewEntity(h.WorkGroup())
	h.Drawings.AddDrawing(rendering.Drawing{Mesh: h.MeshCache().Mesh("ridge-sky", sky.verts, sky.indices), Transform: &e.Transform, ShaderData: data, ViewCuller: &h.Cameras.Primary, Material: mat.CreateInstance([]*rendering.Texture{white})})
	return nil
}

package main

import (
	"cmp"
	"math"
	"slices"

	"example.com/rcsim/internal/field"
	"kaijuengine.com/box3d"
	"kaijuengine.com/matrix"
	"kaijuengine.com/rendering"
)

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

func ridgeGeometry() (land, props skin) {
	return ridgeParts(nil)
}

// Build the indexed ground mesh directly from Kaiju's compressed height field.
// The 1/512 m spacing preserves the original elevation samples exactly.
func ridgeParts(finish *clubFinish) (land, props skin) {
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
	for j := range n {
		for i := range n {
			x, z := float32(i*field.Step-field.Half), float32(j*field.Step-field.Half)
			h := at(i, j)
			normal := matrix.Vec3{at(i-1, j) - at(i+1, j), 2 * field.Step, at(i, j-1) - at(i, j+1)}.Normal()
			vertex := rendering.Vertex{Position: matrix.Vec3{x, h - .025, z}, Normal: normal,
				Color: groundTint(float64(x), float64(z)), UV0: groundUV(float64(x), float64(z))}
			if h > 20 {
				relief := ridgeRelief(at, i, j)
				vertex.Color = ridgeTint(vertex.Color, float64(x), float64(z), float64(h), float64(normal[1]), relief, true)
			}
			land.verts = append(land.verts, vertex)
			if x >= apronLeft && x < apronRight && z >= -apronEnd && z < apronEnd {
				continue
			}
			if i+1 < n && j+1 < n {
				k := uint32(j*n + i)
				land.indices = append(land.indices, k, k+n, k+1, k+n+1, k+1, k+n)
			}
		}
	}
	hdApron(&land)
	pilotFirst(&land)
	ridgeClub(&props, finish)
	ridgePits(&props)
	return
}

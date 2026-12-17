package main

import (
	"math"

	"kaijuengine.com/engine"
	"kaijuengine.com/matrix"
	"kaijuengine.com/registry/shader_data_registry"
	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/textures"
)

const (
	texelsPerMetre = 32
	runwayWidth    = 10 * texelsPerMetre
	runwayLength   = 120 * texelsPerMetre
)

// Paint into one surface so Vulkan's mip filtering can average narrow
// markings at grazing angles. Integrate partial coverage at stripe edges.
func runwayPixels() []byte {
	pixels := make([]byte, runwayWidth*runwayLength*4)
	seed := uint32(17)
	for i := 0; i < len(pixels); i += 4 {
		seed = seed*1664525 + 1013904223
		grain := byte(seed >> 29)
		pixels[i], pixels[i+1], pixels[i+2], pixels[i+3] = 40+grain, 52+grain, 55+grain, 255
	}
	stripe := func(x, z, width, length float64) {
		left, right := (x-width/2)*texelsPerMetre, (x+width/2)*texelsPerMetre
		top, bottom := (z-length/2)*texelsPerMetre, (z+length/2)*texelsPerMetre
		for y := int(top); y < int(math.Ceil(bottom)); y++ {
			for col := int(left); col < int(math.Ceil(right)); col++ {
				coverage := (min(float64(col+1), right) - max(float64(col), left)) * (min(float64(y+1), bottom) - max(float64(y), top))
				i := (y*runwayWidth + col) * 4
				for c, v := range [3]float64{255, 242, 199} {
					pixels[i+c] = byte((1-coverage)*float64(pixels[i+c]) + coverage*v + .5)
				}
			}
		}
	}
	for z := 3; z < 120; z += 6 {
		stripe(5, float64(z), .18, 3)
	}
	for _, x := range []float64{.2, 9.8} {
		stripe(x, 60, .12, 120)
	}
	for _, z := range []float64{3, 117} {
		for i := 0; i < 8; i++ {
			stripe(1.5+float64(i), z, .42, 3)
		}
	}
	return pixels
}

func drawRunway(h *engine.Host, material *rendering.Material) error {
	tex, err := h.TextureCache().InsertRawLinearTextureWithPriority("gofly-runway", runwayPixels(), runwayWidth, runwayLength, textures.TextureFilterLinear, rendering.TextureUploadPriorityNormal)
	if err != nil {
		return err
	}
	verts, indices := runwayGeometry()
	entity := engine.NewEntity(h.WorkGroup())
	entity.Transform.SetPosition(matrix.Vec3{22, 0, 0})
	data := shader_data_registry.Create("basic").(*shader_data_registry.ShaderDataStandard)
	data.Color = matrix.ColorWhite()
	h.Drawings.AddDrawing(rendering.Drawing{Mesh: h.MeshCache().Mesh("runway", verts, indices), Transform: &entity.Transform, ShaderData: data, ViewCuller: &h.Cameras.Primary, Material: material.CreateInstance([]*rendering.Texture{tex})})
	return nil
}
func runwayGeometry() ([]rendering.Vertex, []uint32) {
	verts, indices := rendering.MeshQuadData()
	for i, v := range verts {
		verts[i].Position = matrix.Vec3{v.Position[0] * 10, 0, -v.Position[1] * 120}
		verts[i].Normal = matrix.Vec3{0, 1, 0}
	}
	return verts, indices
}

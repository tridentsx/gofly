package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"image/png"
	"math"
	"os"

	"kaijuengine.com/engine"
	"kaijuengine.com/engine/assets"
	"kaijuengine.com/matrix"
	"kaijuengine.com/registry/shader_data_registry"
	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/textures"
)

//go:embed startup/menu.png
var menuBackdrop []byte

// The menu backdrop is a 3D quad far behind the showroom aircraft, since UI
// panels always draw over the scene. It is mirrored so the painted aircraft
// sits on the left, behind the menu, leaving the right column for the model.
const backdropDistance = 60

type backdrop struct {
	entity *engine.Entity
	data   *shader_data_registry.ShaderDataUnlit
	aspect float32 // image width / height
}

func newBackdrop(h *engine.Host) (*backdrop, error) {
	cfg, err := png.DecodeConfig(bytes.NewReader(menuBackdrop))
	if err != nil {
		return nil, err
	}
	tex, err := h.TextureCache().InsertImageTexture("gofly-menu-backdrop.png", menuBackdrop, textures.TextureFilterLinear)
	if err != nil {
		return nil, err
	}
	mat, err := h.MaterialCache().Material(assets.MaterialDefinitionUnlit)
	if err != nil {
		return nil, err
	}
	verts, indices := backdropQuad()
	b := &backdrop{entity: engine.NewEntity(h.WorkGroup()), aspect: float32(cfg.Width) / float32(cfg.Height)}
	b.data = shader_data_registry.Create("unlit").(*shader_data_registry.ShaderDataUnlit)
	b.data.UVs = matrix.Vec4{0, 0, 1, 1}
	h.Drawings.AddDrawing(rendering.Drawing{Mesh: h.MeshCache().Mesh("gofly-menu-backdrop", verts, indices), Transform: &b.entity.Transform,
		ShaderData: b.data, ViewCuller: &h.Cameras.Primary, Material: mat.CreateInstance([]*rendering.Texture{tex})})
	return b, nil
}

// backdropQuad is a unit square facing +Z with the image mirrored left to right.
func backdropQuad() ([]rendering.Vertex, []uint32) {
	verts, indices := rendering.MeshQuadData()
	for i := range verts {
		verts[i].UV0[0] = 1 - verts[i].UV0[0]
		verts[i].Normal = matrix.Vec3{0, 0, 1}
	}
	return verts, indices
}

// coverSize is the quad size that fills a view of the given vertical field of
// view and aspect at distance d, keeping the image's own aspect (cropping the
// overflow like CSS background-size: cover).
func coverSize(fovDegrees, viewAspect, imageAspect, d float32) (w, h float32) {
	h = 2 * d * float32(math.Tan(float64(fovDegrees)*math.Pi/360))
	w = h * viewAspect
	if w/h > imageAspect {
		return w * 1.02, w * 1.02 / imageAspect
	}
	return h * imageAspect * 1.02, h * 1.02
}

// place sets the quad square to a camera at eye looking along forward
// (pitch below the horizon in radians, looking toward -Z).
func (b *backdrop) place(eye matrix.Vec3, pitch float64, fovDegrees, viewAspect float32) {
	sn, cs := float32(math.Sin(pitch)), float32(math.Cos(pitch))
	forward := matrix.Vec3{0, -sn, -cs}
	b.entity.Transform.SetPosition(eye.Add(forward.Scale(backdropDistance)))
	b.entity.Transform.SetRotation(matrix.Vec3{float32(-pitch * 180 / math.Pi), 0, 0})
	w, h := coverSize(fovDegrees, viewAspect, b.aspect, backdropDistance)
	b.entity.Transform.SetScale(matrix.Vec3{w, h, 1})
	b.data.Activate()
}
func (b *backdrop) hide() {
	if b != nil {
		b.data.Deactivate()
	}
}

func (s *showroom) ensureBackdrop(g *game) *backdrop {
	if s.backdrop == nil && !s.noBackdrop {
		b, err := newBackdrop(g.host)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Menu backdrop:", err)
			s.noBackdrop = true
			return nil
		}
		s.backdrop = b
	}
	return s.backdrop
}

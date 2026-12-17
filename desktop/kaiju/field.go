package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"image/jpeg"
	"io"
	"path/filepath"

	"kaijuengine.com/engine"
	"kaijuengine.com/engine/assets"
	"kaijuengine.com/matrix"
	"kaijuengine.com/registry/shader_data_registry"
	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/textures"
)

type fieldSpec struct {
	archive, prefix, ext string
	side, cap            int
}

var fields = map[string]fieldSpec{
	"osage":     {"Osage_Park_Winter_HD", "cvimg", "png", 4096, 2048},
	"oaxaca":    {"Oaxaca_HD", "cvimg", "jpg", 4096, 2048},
	"cabo":      {"Cabo_HD", "cvimg", "jpg", 4096, 2048},
	"primavera": {"Primavera_HD", "cvimg", "jpg", 4096, 2048},
	"valley":    {"CentralValley", "img000", "jpg", 1024, 1024},
	"mountain":  {"HiddenMountain", "img000", "jpg", 1024, 1024},
	"sedona":    {"Sedona", "img000", "jpg", 1024, 1024},
}

type panorama struct {
	sphere *sphere
	name   string
	faces  [6][]byte
	height float32
}

// Read only the six image entries. Never extract or evaluate scenery scripts.
func loadField(root, name string) (panorama, error) {
	return readFieldFaces(root, name, 6)
}

func readFieldFaces(root, name string, count int) (panorama, error) {
	spec, ok := fields[name]
	if !ok {
		return panorama{}, fmt.Errorf("unknown field %q (see -help)", name)
	}
	z, err := zip.OpenReader(filepath.Join(root, spec.archive+".zip"))
	if err != nil {
		return panorama{}, err
	}
	defer z.Close()
	p := panorama{name: name, height: 1024 / float32(spec.side)}
	for i := range p.faces[:count] {
		key := fmt.Sprintf("%s%d.%s", spec.prefix, i+1, spec.ext)
		for _, file := range z.File {
			if filepath.Base(file.Name) != key {
				continue
			}
			if p.faces[i] != nil || file.UncompressedSize64 > 16<<20 {
				return panorama{}, fmt.Errorf("duplicate or oversized %s", key)
			}
			r, err := file.Open()
			if err != nil {
				return panorama{}, err
			}
			data, err := io.ReadAll(io.LimitReader(r, (16<<20)+1))
			r.Close()
			if err != nil {
				return panorama{}, err
			}
			// Osage's .png entries contain JPEG data.
			cfg, err := jpeg.DecodeConfig(bytes.NewReader(data))
			w, h := spec.side, 1024
			if i >= 4 {
				w, h = spec.cap, spec.cap
			}
			if err != nil || cfg.Width != w || cfg.Height != h || len(data) > 16<<20 {
				return panorama{}, fmt.Errorf("invalid %s, expected %dx%d JPEG", key, w, h)
			}
			p.faces[i] = data
		}
		if p.faces[i] == nil {
			return panorama{}, fmt.Errorf("missing %s in %s", key, spec.archive)
		}
	}
	return p, nil
}

// Inward-facing quads ordered bottom left, top left, top right, bottom right.
// The HD sets use a shallow rectangular box with square sky and ground caps.
func fieldCorners(h float32) [6][4]matrix.Vec3 {
	var faces [6][4]matrix.Vec3
	rim := [4]matrix.Vec3{{1, h, -1}, {1, h, 1}, {-1, h, 1}, {-1, h, -1}}
	for i, a := range rim {
		b := rim[(i+1)%4]
		faces[i] = [4]matrix.Vec3{{a[0], -h, a[2]}, a, b, {b[0], -h, b[2]}}
	}
	faces[4] = [4]matrix.Vec3{rim[0], rim[3], rim[2], rim[1]}
	faces[5] = [4]matrix.Vec3{faces[3][0], faces[0][0], faces[1][0], faces[2][0]}
	return faces
}

func (p panorama) draw(h *engine.Host) error {
	if p.sphere != nil {
		return p.sphere.draw(h)
	}
	mat, err := h.MaterialCache().Material(assets.MaterialDefinitionUnlit)
	if err != nil {
		return err
	}
	for i, corners := range fieldCorners(p.height) {
		key := fmt.Sprintf("field-%s-%d.jpg", p.name, i)
		tex, err := h.TextureCache().InsertImageTexture(key, p.faces[i], textures.TextureFilterLinear)
		if err != nil {
			return err
		}
		verts, indices := rendering.MeshQuadData()
		for j, pos := range corners {
			verts[j].Position = pos.Scale(900)
			verts[j].Normal = corners[2].Subtract(corners[0]).Cross(corners[1].Subtract(corners[0])).Normal()
		}
		mesh := h.MeshCache().Mesh(key, verts, indices)
		e := engine.NewEntity(h.WorkGroup())
		e.Transform.SetPosition(matrix.Vec3{0, 1.65, 0})
		data := shader_data_registry.Create("unlit").(*shader_data_registry.ShaderDataUnlit)
		data.UVs = matrix.Vec4{0, 0, 1, 1}
		h.Drawings.AddDrawing(rendering.Drawing{Mesh: mesh, Transform: &e.Transform, ShaderData: data, ViewCuller: &h.Cameras.Primary, Material: mat.CreateInstance([]*rendering.Texture{tex})})
	}
	return nil
}

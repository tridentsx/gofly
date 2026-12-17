package main

import (
	"fmt"
	"image"
	"image/draw"
	"math"

	"example.com/rcsim/internal/photo"
	"kaijuengine.com/engine"
	"kaijuengine.com/engine/assets"
	"kaijuengine.com/matrix"
	"kaijuengine.com/registry/shader_data_registry"
	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/textures"
)

type sphere struct {
	photo.Field
	pixels image.Image
}

// The runway midpoint is east (+X). Rotate the photographed horizon onto
// the horizontal plane, keeping the poles and seam joined.
func (s sphere) point(u, v float64) matrix.Vec3 {
	lon := 2 * math.Pi * (u - s.Center/100)
	lat := math.Pi * (.5 - v)
	a, b := math.Sincos(lon)
	c, d := math.Sincos(lat)
	t, r := math.Sincos(s.Tilt * math.Pi / 180)
	return matrix.Vec3{float32(b*d*r - c*t), float32(b*d*t + c*r), float32(a * d)}
}

// Each patch spans at most 90 degrees and 4094 pixels. The extra one-pixel
// border samples neighbouring tiles for bilinear filtering across edges.
func sphereTile(src image.Image, rect image.Rectangle) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, rect.Dx()+2, rect.Dy()+2))
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	draw.Draw(dst, dst.Bounds(), src, rect.Min.Sub(image.Pt(1, 1)), draw.Src)
	for y := 0; y < dst.Rect.Dy(); y++ {
		sy := max(0, min(h-1, rect.Min.Y+y-1))
		dst.Set(0, y, src.At((rect.Min.X+w-1)%w, sy))
		dst.Set(dst.Rect.Max.X-1, y, src.At(rect.Max.X%w, sy))
	}
	for x := 1; x <= rect.Dx(); x++ {
		dst.Set(x, 0, src.At(rect.Min.X+x-1, max(0, rect.Min.Y-1)))
		dst.Set(x, rect.Dy()+1, src.At(rect.Min.X+x-1, min(h-1, rect.Max.Y)))
	}
	return dst
}

func (s sphere) patch(rect image.Rectangle) ([]rendering.Vertex, []uint32) {
	const steps = 96
	verts := make([]rendering.Vertex, 0, (steps+1)*(steps+1))
	indices := make([]uint32, 0, steps*steps*6)
	for j := 0; j <= steps; j++ {
		for i := 0; i <= steps; i++ {
			x, y := float64(rect.Dx()*i)/steps, float64(rect.Dy()*j)/steps
			p := s.point((float64(rect.Min.X)+x)/float64(s.pixels.Bounds().Dx()), (float64(rect.Min.Y)+y)/float64(s.pixels.Bounds().Dy()))
			n := uint32(len(verts))
			verts = append(verts, rendering.Vertex{Position: p.Scale(900), Normal: p.Scale(-1), Color: matrix.ColorWhite(), UV0: matrix.Vec2{float32((x + 1) / float64(rect.Dx()+2)), float32((y + 1) / float64(rect.Dy()+2))}})
			if i < steps && j < steps {
				bottom := n + steps + 1
				indices = append(indices, bottom, n+1, n, bottom, bottom+1, n+1)
			}
		}
	}
	return verts, indices
}

func (s *sphere) draw(h *engine.Host) error {
	mat, err := h.MaterialCache().Material(assets.MaterialDefinitionUnlit)
	if err != nil {
		return err
	}
	e := engine.NewEntity(h.WorkGroup())
	e.Transform.SetPosition(matrix.Vec3{0, float32(s.Height), 0})
	w, height := s.pixels.Bounds().Dx(), s.pixels.Bounds().Dy()
	cols, rows := max(4, (w+4093)/4094), max(2, (height+4093)/4094)
	for y := 0; y < rows; y++ {
		for x := 0; x < cols; x++ {
			rect := image.Rect(w*x/cols, height*y/rows, w*(x+1)/cols, height*(y+1)/rows)
			key := fmt.Sprintf("pano-%d-%d", x, y)
			tile := sphereTile(s.pixels, rect)
			tex, err := h.TextureCache().InsertRawTexture(key, tile.Pix, tile.Rect.Dx(), tile.Rect.Dy(), textures.TextureFilterLinear)
			if err != nil {
				return err
			}
			verts, indices := s.patch(rect)
			data := shader_data_registry.Create("unlit").(*shader_data_registry.ShaderDataUnlit)
			data.UVs = matrix.Vec4{0, 0, 1, 1}
			h.Drawings.AddDrawing(rendering.Drawing{Mesh: h.MeshCache().Mesh(key, verts, indices), Transform: &e.Transform, ShaderData: data, ViewCuller: &h.Cameras.Primary, Material: mat.CreateInstance([]*rendering.Texture{tex})})
		}
	}
	s.pixels = nil
	return nil
}

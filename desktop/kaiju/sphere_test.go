package main

import (
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"

	"example.com/rcsim/internal/photo"
	"example.com/rcsim/internal/sim"
	"kaijuengine.com/matrix"
)

func TestSphereAlignment(t *testing.T) {
	s := sphere{Field: photo.Field{Center: 25, Tilt: 9}}
	if p := s.point(.25, .55); p.Subtract(matrix.Vec3{1, 0, 0}).Length() > 1e-6 {
		t.Fatal(p)
	}
	if p := s.point(.50, .5); p.Subtract(matrix.Vec3{0, 0, 1}).Length() > 1e-6 {
		t.Fatal(p)
	}
	if s.point(0, .2).Subtract(s.point(1, .2)).Length() > 1e-6 {
		t.Fatal("open seam")
	}
	im := image.NewRGBA(image.Rect(0, 0, 8, 4))
	for y := 0; y < 4; y++ {
		for x := 0; x < 8; x++ {
			im.SetRGBA(x, y, color.RGBA{uint8(x), uint8(y), 0, 255})
		}
	}
	tile := sphereTile(im, image.Rect(0, 0, 4, 2))
	for _, pair := range [][4]int{{0, 0, 7, 0}, {1, 1, 0, 0}, {4, 2, 3, 1}, {5, 3, 4, 2}} {
		if tile.RGBAAt(pair[0], pair[1]) != im.RGBAAt(pair[2], pair[3]) {
			t.Fatal(pair)
		}
	}
}

func TestCommunityFlight(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "DJI.jpg")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err = jpeg.Encode(file, image.NewRGBA(image.Rect(0, 0, 1024, 512)), nil); err != nil {
		t.Fatal(err)
	}
	file.Close()
	id := "photo-demo"
	if err = photo.Import(filepath.Join(root, "airfields", id), path, photo.Field{Name: "Demo", Author: "Tester", License: "private", Height: 1.8, Center: 45}); err != nil {
		t.Fatal(err)
	}
	g := &game{}
	m, err := newFlightMenu(root, "trainer", id, sim.GrassGear(), sim.Weather{}, g)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = fieldThumbnail(root, id); err != nil {
		t.Fatal(err)
	}
	if err = m.prepare(g); err != nil {
		t.Fatal(err)
	}
	if g.field.sphere == nil || g.field.sphere.Height != 1.8 || g.field.sphere.pixels.Bounds().Dx() != 1024 {
		t.Fatal("missing full-resolution photo")
	}
}

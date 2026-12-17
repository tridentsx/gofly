package main

import (
	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/textures"
	"os"
	"testing"
)

func TestFieldCorners(t *testing.T) {
	for _, h := range []float32{1, .25} {
		for i, c := range fieldCorners(h) {
			normal := c[2].Subtract(c[0]).Cross(c[1].Subtract(c[0]))
			if normal[0]*c[0][0]+normal[1]*c[0][1]+normal[2]*c[0][2] >= 0 {
				t.Errorf("face %d faces out", i)
			}
		}
	}
	if _, err := loadField(t.TempDir(), "../test"); err == nil {
		t.Fatal("unknown field accepted")
	}
}

func TestFieldDownloads(t *testing.T) {
	root := os.Getenv("GOFLY_RC_ASSETS")
	if root == "" {
		t.Skip("set GOFLY_RC_ASSETS")
	}
	for name, spec := range fields {
		t.Run(name, func(t *testing.T) {
			field, err := loadField(root, name)
			if err != nil {
				t.Fatal(err)
			}
			for i, data := range field.faces {
				tex, err := rendering.NewTextureFromMemory("test.jpg", data, 0, 0, textures.TextureFilterLinear)
				if err != nil {
					t.Fatal(err)
				}
				w, h := spec.side, 1024
				if i >= 4 {
					w, h = spec.cap, spec.cap
				}
				if tex.Width != w || tex.Height != h {
					t.Fatalf("bad face %d", i)
				}
			}
		})
	}
}

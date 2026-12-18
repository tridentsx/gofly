package main

import (
	"bytes"
	"example.com/rcsim/internal/sim"
	"image/jpeg"
	"kaijuengine.com/engine"
	"kaijuengine.com/engine/assets"
	"kaijuengine.com/engine/cameras"
	"kaijuengine.com/matrix"
	"os"
	"testing"
)

func TestPreviewBounds(t *testing.T) {
	for _, size := range [][2]float32{{640, 360}, {800, 600}, {1280, 720}, {1920, 1080}, {2560, 1080}, {3840, 2160}, {900, 900}} {
		w, h := size[0], size[1]
		l := previewBounds(w, h)
		x, _, mw, _, _ := menuBounds(l.menuWidth, h, len(rows), 1)
		if l.diameter <= 0 || x+mw > l.x-l.diameter/2 || l.x+l.diameter/2 > w || l.x-l.photoWidth/2 < x+mw || l.x+l.photoWidth/2 > w || l.photoY+l.photoWidth/3 > h || l.y-l.diameter/3 < 0 || l.y+l.diameter/3 > l.photoY {
			t.Fatal(size, l)
		}
	}
}
func TestFieldThumbnails(t *testing.T) {
	root := os.Getenv("GOFLY_RC_ASSETS")
	for _, id := range airfields {
		if !isRidge(id) && !isHDField(id) && root == "" {
			continue
		}
		data, err := fieldThumbnail(root, id)
		if err != nil {
			t.Fatal(id, err)
		}
		cfg, err := jpeg.DecodeConfig(bytes.NewReader(data))
		if err != nil || cfg.Width != 768 || cfg.Height != 256 {
			t.Fatal(id, cfg, err)
		}
	}
	if _, err := fieldThumbnail(t.TempDir(), "osage"); err == nil {
		t.Fatal("missing field")
	}
}
func TestShowroomRotation(t *testing.T) {
	host := engine.NewHost("preview", nil, assets.NewMockDB(nil))
	s := newShowroom()
	s.current = &displayPlane{root: engine.NewEntity(host.WorkGroup())}
	start := s.angle
	for range 60 {
		s.spin(1. / 60)
	}
	if s.angle-start < 21.99 || s.angle-start > 22.01 {
		t.Fatal(s.angle)
	}
}

type testPart bool

func (p *testPart) Activate()   { *p = true }
func (p *testPart) Deactivate() { *p = false }

func TestShowroomFraming(t *testing.T) {
	host := engine.NewHost("framing", nil, assets.NewMockDB(nil))
	g := game{host: host}
	m, err := newFlightMenu(t.TempDir(), "trainer", "", sim.GrassGear(), sim.Weather{}, &g)
	if err != nil {
		t.Fatal(err)
	}
	s := newShowroom()
	s.photos[m.value(1)] = nil
	s.noBackdrop = true // needs a GPU texture cache; covered by TestBackdropCoversView
	for i, id := range fleet {
		m.index[0] = i
		p := &displayPlane{root: engine.NewEntity(host.WorkGroup())}
		var active testPart
		p.parts = append(p.parts, &active)
		s.planes[id] = p
		skin := trainerSkin(m.models[id])
		for _, size := range [][2]float32{{1280, 720}, {1920, 1080}, {800, 600}, {2560, 1080}, {360, 640}, {768, 1024}} {
			w, h := size[0], size[1]
			l := previewBounds(w, h)
			g.camera = cameras.NewDefaultCamera(w, h)
			s.show(&g, m, l)
			if !active {
				t.Fatal("hidden")
			}
			for yaw := 0; yaw < 360; yaw += 10 {
				s.angle = float64(yaw)
				s.spin(0)
				tr := p.root.Transform.WorldMatrix()
				for j := 0; j < len(skin.verts); j += 17 {
					pos := tr.TransformPoint(skin.verts[j].Position)
					screen, ok := matrix.Mat4ToScreenSpace(pos, g.camera.View(), g.camera.Projection(), matrix.Vec4{0, 0, w, h})
					x, _, mw, _, _ := menuBounds(l.menuWidth, l.menuHeight, len(rows), 1)
					left, top := x+mw, float32(0)
					if l.menuHeight < h {
						left, top = 0, l.menuHeight
					}
					if !ok || screen[0] < left || screen[0] > w || screen[1] < top || screen[1] > l.photoY {
						t.Fatal(id, size, yaw, screen, l)
					}
				}
			}
			s.hide()
			if active {
				t.Fatal("preview still visible")
			}
		}
	}
}

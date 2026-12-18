package main

import (
	"bytes"
	"image/png"
	"math"
	"testing"

	"kaijuengine.com/matrix"
	"kaijuengine.com/platform/hid"
)

func TestBackdropImage(t *testing.T) {
	cfg, err := png.DecodeConfig(bytes.NewReader(menuBackdrop))
	if err != nil || cfg.Width < 1280 || cfg.Height < 720 {
		t.Fatal(cfg, err)
	}
}

// The quad must face the menu camera, stay upright and mirrored, and cover the
// whole view at every window shape without stretching the picture.
func TestBackdropCoversView(t *testing.T) {
	const pitch = .42
	eye := matrix.Vec3{0, 7 * float32(math.Sin(pitch)), 7 * float32(math.Cos(pitch))}
	sn, cs := float32(math.Sin(pitch)), float32(math.Cos(pitch))
	forward := matrix.Vec3{0, -sn, -cs}
	up := matrix.Vec3{0, cs, -sn}
	right := matrix.Vec3{1, 0, 0}
	verts, indices := backdropQuad()
	for _, view := range [][3]float32{{30, 16. / 9, 1672. / 941}, {45, 4. / 3, 1672. / 941}, {20, 21. / 9, 1672. / 941}, {60, 9. / 16, 1672. / 941}} {
		fov, aspect := view[0], view[1]
		b := &backdrop{aspect: view[2]}
		var tr matrix.Transform
		tr.SetupRawTransform()
		sw, sh := coverSize(fov, aspect, b.aspect, backdropDistance)
		if math.Abs(float64(sw/sh-b.aspect)) > 1e-4 {
			t.Fatal("stretched", sw/sh)
		}
		tr.SetPosition(eye.Add(forward.Scale(backdropDistance)))
		tr.SetRotation(matrix.Vec3{float32(-pitch * 180 / math.Pi), 0, 0})
		tr.SetScale(matrix.Vec3{sw, sh, 1})
		m := tr.WorldMatrix()
		world := make([]matrix.Vec3, len(verts))
		for i, v := range verts {
			world[i] = m.TransformPoint(v.Position)
		}
		// Front face (counter-clockwise) must point back at the eye.
		a, c, d := world[indices[0]], world[indices[1]], world[indices[2]]
		n := c.Subtract(a).Cross(d.Subtract(a))
		if n.Dot(eye.Subtract(a)) <= 0 {
			t.Fatal("backdrop faces away from the camera")
		}
		// Project corners: the quad must extend past every screen edge.
		tanY := float32(math.Tan(float64(fov) * math.Pi / 360))
		var minX, maxX, minY, maxY float32 = 9, -9, 9, -9
		for i, p := range world {
			rel := p.Subtract(eye)
			z := rel.Dot(forward)
			if math.Abs(float64(z-backdropDistance)) > 1e-3 {
				t.Fatal("not square to the camera", z)
			}
			x, y := rel.Dot(right)/(z*tanY*aspect), rel.Dot(up)/(z*tanY)
			minX, maxX, minY, maxY = min(minX, x), max(maxX, x), min(minY, y), max(maxY, y)
			// Image top is up and its left edge is on screen right (mirrored).
			if uv := verts[i].UV0; (y > 0) != (uv[1] < .5) || (x > 0) != (uv[0] < .5) {
				t.Fatal("image flipped wrongly", i, x, y, uv)
			}
		}
		if minX > -1 || maxX < 1 || minY > -1 || maxY < 1 {
			t.Fatal("does not cover the view", view, minX, maxX, minY, maxY)
		}
	}
}

func TestMenuPanelOpacity(t *testing.T) {
	g, m := setupGame(t, &fakeStick{})
	m.draw(g)
	if g.settingsPanel.opacity != menuOpacity {
		t.Fatal("main menu", g.settingsPanel.opacity)
	}
	m.row = controllerRow
	press(g, m, hid.KeyboardKeyEnter)
	if g.controllerPanel.opacity != menuOpacity {
		t.Fatal("controller setup", g.controllerPanel.opacity)
	}
	g.drawSettings(1280, 720)
	if g.settingsPanel.opacity != flightOpacity {
		t.Fatal("in-flight settings", g.settingsPanel.opacity)
	}
}

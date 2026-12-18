package main

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	"example.com/rcsim/internal/sim"
	"kaijuengine.com/engine"
	"kaijuengine.com/engine/assets"
	"kaijuengine.com/engine/ui"
	"kaijuengine.com/platform/hid"
	"kaijuengine.com/platform/windowing"
)

func TestMainMenu(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, fields["osage"].archive+".zip"), []byte("broken"), 0600); err != nil {
		t.Fatal(err)
	}
	host := engine.NewHost("main menu", nil, assets.NewMockDB(nil))
	host.Window = windowing.NewHeadless(1280, 720)
	g := game{host: host}
	g.ui.Host = host
	g.initSettingsPanel(nil)
	g.settingsPanel.panel.Base().Show()
	m, err := newFlightMenu(root, "trainer", "", sim.GrassGear(), preset(1, 90), &g)
	if err != nil {
		t.Fatal(err)
	}
	g.start = m
	press := func(key hid.KeyboardKey) {
		var kb hid.Keyboard
		kb.SetKeyDown(key)
		m.update(&g, &kb)
		g.settingsPanel.panel.Base().Clean()
	}
	press(hid.KeyboardKeyLeft)
	press(hid.KeyboardKeyDown)
	press(hid.KeyboardKeyRight)
	if m.value(0) != "meadow" || m.value(1) != "osage" || len(m.options[1]) != 4 {
		t.Fatal(m.options, m.index)
	}
	press(hid.KeyboardKeyEnter)
	if m.message == "" || g.start == nil {
		t.Fatal("expected recoverable field error")
	}
	press(hid.KeyboardKeyRight)
	press(hid.KeyboardKeyDown)
	for _, mode := range []string{"Runway", "Airborne", "Circuit"} {
		if err := m.prepare(&g); err != nil {
			t.Fatal(err)
		}
		if g.flight.Aircraft() != m.models["meadow"] || g.flight.Weather != m.weather || g.circuit != (mode == "Circuit") || g.runwayStart != (mode == "Runway") || (g.flight.Now.Position.Z < -1) != (mode == "Airborne") {
			t.Fatal(mode)
		}
		press(hid.KeyboardKeyRight)
	}
}
func TestFleet(t *testing.T) {
	for _, id := range fleet {
		g := game{}
		m, err := newFlightMenu(t.TempDir(), id, "", sim.GrassGear(), sim.Weather{}, &g)
		if err != nil {
			t.Fatal(err)
		}
		if len(m.options[2]) != 3 || m.controller().id != keyboardInfo.id || len(m.options[1]) != 3 || len(launchRows) != len(rows) {
			t.Fatal(m.options)
		}
		if err := m.prepare(&g); err != nil {
			t.Fatal(err)
		}
		if g.radio != nil || g.craft != id || g.flight.Aircraft() != m.models[id] || len(trainerSkin(g.flight.Aircraft()).verts) == 0 {
			t.Fatal(id)
		}
	}
}

func TestStartupPanelInViewport(t *testing.T) {
	host := engine.NewHost("startup", nil, assets.NewMockDB(nil))
	host.Window = windowing.NewHeadless(1920, 1080)
	g := game{host: host}
	g.ui.Host = host
	g.initSettingsPanel(nil)
	p := &g.settingsPanel
	p.panel.Base().Show()
	m, err := newFlightMenu(t.TempDir(), "pt60", "", sim.GrassGear(), sim.Weather{}, &g)
	if err != nil {
		t.Fatal(err)
	}
	g.start = m
	for _, size := range [][2]int{{1920, 1080}, {1280, 720}, {1366, 768}, {800, 600}, {3440, 1440}, {360, 640}, {1920, 1080}} {
		host.Window = windowing.NewHeadless(size[0], size[1])
		for range 2 {
			m.update(&g, &hid.Keyboard{})
			root := p.panel.Base()
			root.Clean()
			center := root.Entity().Transform.WorldPosition()
			bounds := root.Layout().PixelSize()
			w, h := float32(size[0]), float32(size[1])
			left, top := (w-bounds[0])/2+center[0], (h-bounds[1])/2-center[1]
			if left < .05*w || top < 0 || left+bounds[0] > w || top+bounds[1] > h {
				t.Fatal(size, left, top, bounds)
			}
			labels := []*ui.Label{p.title, p.paused, p.keys, p.resume}
			labels = append(labels, p.names...)
			labels = append(labels, p.values...)
			for i, l := range labels {
				pos := l.Base().Entity().Transform.WorldPosition().Subtract(center)
				box := l.Base().Layout().PixelSize()
				for axis := 0; axis < 2; axis++ {
					if 2*math.Abs(float64(pos[axis]))+float64(box[axis]) > float64(bounds[axis])+1 {
						t.Fatal(size, i, pos, box, bounds)
					}
				}
			}
		}
	}
}

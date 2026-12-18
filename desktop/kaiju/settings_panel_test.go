package main

import (
	"kaijuengine.com/engine"
	"kaijuengine.com/engine/assets"
	"kaijuengine.com/engine/ui"
	"kaijuengine.com/platform/windowing"
	"math"
	"testing"
)

func TestSettingsViewport(t *testing.T) {
	for _, size := range [][2]float32{{1280, 720}, {1920, 1080}, {1366, 768}, {800, 600}, {640, 360}, {360, 640}, {2560, 1080}, {3840, 2160}} {
		width, height := size[0], size[1]
		x, y, w, h, s := menuBounds(width, height, len(rows), 1)
		if x < 0 || y < 0 || x+w > width || y+h > height || s <= 0 {
			t.Errorf("%v clipped at %v", size, []float32{x, y, w, h})
		}
		if math.Abs(float64(2*x+w-width)) > .01 || math.Abs(float64(2*y+h-height)) > .01 {
			t.Errorf("not centered at %v", size)
		}
		if last := float32(firstRow+len(rows)*rowHeight+32+24) * s; last > h {
			t.Errorf("footer clipped at %v", size)
		}
		if width >= 800 && height >= 600 && 18*s < 15 {
			t.Errorf("small text at %v", size)
		}
	}
}

func TestSettingsValues(t *testing.T) {
	var g game
	for i := range forecasts {
		g.flight.Weather = preset(i, 270)
		values := g.settingsValues()
		if len(values) != len(rows) || values[1] != "270 deg" {
			t.Fatal(values)
		}
		for j, value := range values {
			if value == "" || len(value) > 16 {
				t.Fatalf("unexpected %s value %q", rows[j], value)
			}
		}
	}
}

func TestSettingsKaijuLayout(t *testing.T) {
	host := engine.NewHost("settings test", nil, assets.NewMockDB(nil))
	host.Window = windowing.NewHeadless(1280, 720)
	var g game
	g.ui.Host = host
	g.initSettingsPanel(nil)
	p := &g.settingsPanel
	for _, size := range [][2]int{{1280, 720}, {1920, 1080}, {640, 360}, {1280, 720}} {
		host.Window = windowing.NewHeadless(size[0], size[1])
		p.panel.Base().Show()
		g.drawSettings(float32(size[0]), float32(size[1]))
		p.panel.Base().Clean()
		root := p.panel.Base()
		center := root.Entity().Transform.WorldPosition()
		if math.Abs(float64(center[0])) > .5 || math.Abs(float64(center[1])) > .5 {
			t.Fatal("menu off center", size, center)
		}
		bounds := root.Layout().PixelSize()
		labels := []*ui.Label{p.title, p.paused, p.keys, p.resume}
		labels = append(labels, p.names...)
		labels = append(labels, p.values...)
		for i, l := range labels {
			pos := l.Base().Entity().Transform.WorldPosition()
			box := l.Base().Layout().PixelSize()
			for axis := 0; axis < 2; axis++ {
				if box[axis] <= 0 || 2*math.Abs(float64(pos[axis]))+float64(box[axis]) > float64(bounds[axis])+1 {
					t.Fatalf("window %v label %d outside panel %v at %v size %v", size, i, bounds, pos, box)
				}
			}
		}
		p.panel.Base().Hide()
	}
}

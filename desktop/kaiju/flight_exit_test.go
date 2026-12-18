package main

import (
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/engine/cameras"
	"kaijuengine.com/engine/ui"
	"kaijuengine.com/registry/shader_data_registry"
	"kaijuengine.com/rendering"
)

// Escape in flight removes the airfield and aircraft and brings the menu
// back, ready to start another flight.
func TestEscapeReturnsToMenu(t *testing.T) {
	g, m := setupGame(t, &fakeStick{})
	g.home = m
	if err := m.prepare(g); err != nil {
		t.Fatal(err)
	}
	g.start, g.demo, g.checkControls, g.rear = nil, true, true, true
	g.settingsPanel.panel.Base().Hide()
	var drawn []rendering.DrawInstance
	for range 3 {
		d := shader_data_registry.Create("basic")
		drawn = append(drawn, d)
		sceneDraws = append(sceneDraws, d)
	}
	m.preview = &showroom{noBackdrop: true, planes: map[string]*displayPlane{}, photos: map[string]*ui.Panel{m.value(1): nil}}
	m.preview.planes["trainer"] = &displayPlane{root: engine.NewEntity(g.host.WorkGroup())}
	g.camera = cameras.NewDefaultCamera(1280, 720)
	g.endFlight()
	for i, d := range drawn {
		if !d.IsDestroyed() {
			t.Fatal("scene instance survived", i)
		}
	}
	if g.start != m || len(sceneDraws) != 0 || g.demo || g.checkControls || g.rear || g.plane != nil {
		t.Fatal("not back in the menu", g.start == m, len(sceneDraws), g.demo, g.checkControls, g.rear)
	}
	if !g.settingsPanel.panel.Base().Entity().IsActive() {
		t.Fatal("menu panel hidden")
	}
	// The menu works again: Enter prepares the next flight.
	if err := m.prepare(g); err != nil {
		t.Fatal(err)
	}
}

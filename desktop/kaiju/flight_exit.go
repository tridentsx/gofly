package main

import (
	"example.com/rcsim/internal/input"
	"kaijuengine.com/engine"
	"kaijuengine.com/matrix"
	"kaijuengine.com/platform/audio"
	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/lighting"
)

// sceneDraws records every instance the scene builders register, so leaving
// a flight can remove the airfield and aircraft without touching the menu.
var sceneDraws []rendering.DrawInstance

func addDrawing(h *engine.Host, d rendering.Drawing) {
	sceneDraws = append(sceneDraws, d.ShaderData)
	h.Drawings.AddDrawing(d)
}

// menuScene is the scene state a flight changes and the menu needs back.
type menuScene struct {
	saved        bool
	lighting     lighting.Profile
	sunShadows   bool
	lightingView *rendering.RenderView
}

// menuSun is the light direction Launch gives the showroom.
func menuSun() matrix.Vec3 { return matrix.NewVec3(.15, -1, -.32).Normal() }

func (g *game) saveMenuScene() {
	s := &g.menuScene
	if s.saved || g.sunlight == nil {
		return
	}
	s.saved = true
	s.sunShadows = g.sunlight.CastsShadows()
	if view, ok := g.host.RenderViews.Default(); ok {
		s.lightingView, s.lighting = view, view.Lighting()
	}
}

// endFlight tears down everything beginFlight built and returns to the menu.
func (g *game) endFlight() {
	for _, d := range sceneDraws {
		if d != nil {
			d.Destroy()
		}
	}
	sceneDraws = nil
	if a := g.sound.mixer; a != nil {
		if g.sound.voice != audio.InvalidVoiceHandle {
			a.Stop(g.sound.voice)
		}
		if g.sound.clip != nil {
			a.UnloadClip(g.sound.clip)
		}
	}
	g.sound = engineSound{muted: g.sound.muted}
	g.effects = effects{}
	g.water, g.hdGrass, g.sock, g.moving = lakeSurface{}, grassPatch{}, windsock{}, movingParts{}
	g.plane, g.shadow, g.silhouette = nil, nil, nil
	g.wheels, g.struts = [3]*engine.Entity{}, [3]*engine.Entity{}
	g.tracking, g.rear, g.lastStatus, g.hudElapsed, g.lastVFOV = tracking{}, false, "", 0, 0
	g.menu.open = false
	if g.hud != nil {
		g.hud.Base().Hide()
		g.marks.hide()
	}
	if g.taaView != nil {
		g.taaView.SetTemporalAA(false)
		g.taaView, g.taaActive = nil, false
	}
	if s := g.menuScene; s.saved {
		if s.lightingView != nil {
			s.lightingView.SetLighting(s.lighting)
		}
		g.sunlight.SetDirection(menuSun())
		g.sunlight.SetCastsShadows(s.sunShadows)
	}
	g.gate = input.Gate{}
	// The menu has no demo or control-check start; its flights are normal.
	g.demo, g.checkControls = false, false
	// Keep the F1 weather for the next flight from the menu.
	if g.home != nil {
		g.home.weather = g.flight.Weather
	}
	g.start = g.home
	g.start.lastWidth = 0 // redraw the showroom and backdrop
	g.beginMenu()
}

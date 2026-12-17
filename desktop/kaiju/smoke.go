package main

import (
	"math"

	"kaijuengine.com/engine"
	"kaijuengine.com/engine/assets"
	"kaijuengine.com/matrix"
	"kaijuengine.com/registry/shader_data_registry"
	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/textures"
	"kaijuengine.com/vfx"
)

const (
	trailCount = 256
	dustCount  = 24
	sparkCount = 18
)

type puff struct {
	origin, velocity matrix.Vec3
	age, life        float64
}
type effects struct {
	wind                          matrix.Vec3
	enabled, crashed, initialized bool
	previous                      matrix.Vec3
	time, carry                   float64
	cursor                        int
	particles                     [trailCount + dustCount + sparkCount]puff
	sprites                       []sprite
}
type sprite struct {
	entity *engine.Entity
	data   *shader_data_registry.ShaderDataUnlit
}

func smokeMask(key string) ([]byte, int, int, error) {
	mask, err := vfx.DecodeTextureMask("builtin/vfx/" + key)
	if err != nil {
		return nil, 0, 0, err
	}
	rgba := make([]byte, len(mask.Pix)*4)
	for i, v := range mask.Pix {
		rgba[4*i], rgba[4*i+1], rgba[4*i+2], rgba[4*i+3] = 255, 255, 255, v
	}
	return rgba, mask.Rect.Dx(), mask.Rect.Dy(), nil
}

func (e *effects) init(h *engine.Host) error {
	mat, err := h.MaterialCache().Material(assets.MaterialDefinitionUnlitTransparent)
	if err != nil {
		return err
	}
	var tex [2]*rendering.Texture
	for i, key := range []string{"smoke_dense", "spark"} {
		data, w, height, err := smokeMask(key)
		if err != nil {
			return err
		}
		tex[i], err = h.TextureCache().InsertRawLinearTextureWithPriority("gofly-"+key, data, w, height, textures.TextureFilterLinear, rendering.TextureUploadPriorityNormal)
		if err != nil {
			return err
		}
	}
	quad := rendering.NewMeshQuad(h.MeshCache())
	e.sprites = make([]sprite, len(e.particles))
	for i := range e.sprites {
		entity := engine.NewEntity(h.WorkGroup())
		data := shader_data_registry.Create("unlit_transparent").(*shader_data_registry.ShaderDataUnlit)
		data.UVs = matrix.Vec4{0, 0, 1, 1}
		t := tex[0]
		if i >= trailCount+dustCount {
			t = tex[1]
		}
		h.Drawings.AddDrawing(rendering.Drawing{Mesh: quad, Transform: &entity.Transform, ShaderData: data, ViewCuller: &h.Cameras.Primary, Material: mat.CreateInstance([]*rendering.Texture{t})})
		data.Deactivate()
		e.sprites[i] = sprite{entity, data}
	}
	return nil
}

func (e *effects) clear() {
	clear(e.particles[:])
	e.cursor, e.carry, e.initialized, e.crashed = 0, 0, false, false
}

// Emit on simulation time, interpolating between display frames. A crash
// freezes the flight clock, so only its short aftermath uses wall time.
func (e *effects) step(now, dt float64, source matrix.Vec3, crash bool) {
	if now < e.time || now-e.time > .25 || (!crash && e.crashed) {
		e.clear()
	}
	elapsed := now - e.time
	if !e.initialized {
		elapsed = 0
		e.previous = source
		e.initialized = true
	}
	if e.crashed {
		elapsed = max(0., dt)
	}
	for i := range e.particles {
		p := &e.particles[i]
		if p.life > 0 {
			if i < trailCount+dustCount {
				p.origin = p.origin.Add(e.wind.Scale(float32(elapsed)))
			}
			p.age += elapsed
			if p.age >= p.life {
				p.life = 0
			}
		}
	}
	if crash && !e.crashed {
		for i := range dustCount + sparkCount {
			angle := float64(i) * 2.39996
			speed, rise, life := .55, .7+.12*float64(i%6), 3.2
			if i >= dustCount {
				speed, rise, life = 2.8, 1.8+.49*float64(i%7), .78
			}
			e.particles[trailCount+i] = puff{origin: source, velocity: matrix.Vec3{float32(speed * math.Cos(angle)), float32(rise), float32(speed * math.Sin(angle))}, life: life}
		}
	}
	if e.enabled && !crash && elapsed > 0 {
		const interval = 1. / 60
		e.carry += elapsed
		for e.carry >= interval {
			e.carry -= interval
			pos := source.Add(e.previous.Subtract(source).Scale(float32(e.carry / elapsed))).Add(e.wind.Scale(float32(e.carry)))
			e.particles[e.cursor] = puff{origin: pos, age: e.carry, life: 4, velocity: matrix.Vec3{0, .18, 0}}
			e.cursor = (e.cursor + 1) % trailCount
		}
	} else if !e.enabled {
		e.carry = 0
	}
	e.time, e.previous, e.crashed = now, source, crash
}

func (e *effects) draw(eye matrix.Vec3) {
	for i, s := range e.sprites {
		p := e.particles[i]
		if p.life == 0 {
			s.data.Deactivate()
			continue
		}
		age := float32(p.age)
		opacity := float32(1 - p.age/p.life)
		pos := p.origin.Add(p.velocity.Scale(age))
		size := .54 + .59*age
		color := matrix.NewColor(.96, .97, 1, .63*opacity*opacity)
		if i >= trailCount+dustCount {
			pos[1] -= 4.905 * age * age
			size = .14
			color = matrix.NewColor(1, .51, .08, opacity)
		} else if i >= trailCount {
			size = .75 + 1.1*age
			color = matrix.NewColor(.29, .26, .21, .59*opacity)
		}
		if pos[1] < 0 || pos.Subtract(eye).Length() < .2 {
			s.data.Deactivate()
			continue
		}
		s.data.Activate()
		s.data.Color = color
		s.entity.Transform.SetPosition(pos)
		s.entity.Transform.SetScale(matrix.Vec3{size, size, 1})
		s.entity.Transform.SetRotation(matrix.QuaternionLookAt(pos, eye).ToEuler())
	}
}

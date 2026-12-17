package main

import (
	"math"

	"example.com/rcsim/internal/sim"
	"kaijuengine.com/engine"
	"kaijuengine.com/engine/assets"
	"kaijuengine.com/matrix"
	"kaijuengine.com/registry/shader_data_registry"
	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/textures"
)

// Samples stay in world space after the pontoon leaves the water. Each
// side can start and stop independently during a banked or bouncing arrival.
const (
	wakeHz      = 60
	wakeSeconds = 4
	wakeCount   = wakeHz * wakeSeconds
	sprayCount  = 12
	wakeBands   = 8
)

type wakePoint struct {
	pos, out                    matrix.Vec3
	strength, impact, speed, uv float32
}
type wakeRow struct {
	born   float64
	points [2]wakePoint
}
type floatWake struct {
	history     [wakeCount]wakeRow
	last        wakeRow
	ready       bool
	next, count int
	verts       []rendering.Vertex
	data        *shader_data_registry.ShaderDataUnlit
	lastEye     matrix.Vec3
}

func wakeSource(t float64, s sim.State, ground sim.Ground) wakeRow {
	row := wakeRow{born: t}
	for i, side := range []float64{-1, 1} {
		c := ground.Wheels[i+1]
		if c.Compression <= 0 {
			continue
		}
		r := sim.Vec{X: -.23, Y: side * sim.FloatTrack, Z: sim.FloatKeel}
		v := s.Velocity.Add(s.Attitude.Rotate(s.Omega.Cross(r)))
		speed := math.Hypot(v.X, v.Y)
		impact := smooth((c.VerticalSpeed - .12) / 1.6)
		strength := min(1., smooth((speed-.18)/6)*min(1., math.Sqrt(c.Compression/.006))+impact)
		if strength == 0 {
			continue
		}
		out := world(s.Attitude.Rotate(sim.Vec{Y: side}))
		if speed > .1 {
			out = matrix.Vec3{float32(side * v.X / speed), 0, float32(side * v.Y / speed)}
		}
		p := world(s.Position.Add(s.Attitude.Rotate(r)))
		p[1] = 0
		row.points[i] = wakePoint{p, out, float32(strength), float32(impact), float32(speed), 0}
	}
	return row
}

func (w *floatWake) advance(row wakeRow) {
	t := row.born
	if !w.ready || t < w.last.born || t-w.last.born > .25 {
		w.next, w.count, w.ready = 0, 0, true
		w.last = row
	}
	for i, p := range row.points {
		prev := w.last.points[i]
		if p.strength > 0 && prev.strength > 0 {
			row.points[i].uv = prev.uv + p.pos.Subtract(prev.pos).Length()/.68
		}
	}
	// Uniform spacing in simulation time keeps the trail stable at low FPS.
	first := t
	if w.count > 0 {
		first = w.history[(w.next+wakeCount-1)%wakeCount].born + 1./wakeHz
	}
	for at := first; at <= t+1e-9; at += 1. / wakeHz {
		sample := row
		sample.born = at
		k := float32(min(1., max(0., (at-w.last.born)/max(1e-9, t-w.last.born))))
		for i, p := range row.points {
			prev := w.last.points[i]
			if p.strength == 0 || prev.strength == 0 {
				continue
			}
			sample.points[i].pos = prev.pos.Add(p.pos.Subtract(prev.pos).Scale(k))
			sample.points[i].uv = prev.uv + k*(p.uv-prev.uv)
		}
		w.history[w.next] = sample
		w.next = (w.next + 1) % wakeCount
		w.count = min(wakeCount, w.count+1)
	}
	w.last = row
}

// Tileable, broken patches of bubbles. Vertex opacity supplies the fading
// outer edge and lets the darker troughs show through the foam.
func foamMask() []byte {
	const n = 256
	p := make([]byte, 4*n*n)
	for y := range n {
		for x := range n {
			i := 4 * (y*n + x)
			grain := float64(patchHash(x, y)) / 4294967296
			foam := smooth(.55 + 1.6*turfClumps(x*4, y*4) + .6*(grain-.5))
			alpha := .11 + .89*foam
			// Reserve a tiny patch for a soft, feathered spray particle.
			// Foamy strips sample the full texture and see a small bubble.
			if x < 32 && y < 32 {
				u, v := (float64(x)-15.5)/15, (float64(y)-15.5)/15
				alpha = (1 - smooth(math.Sqrt(u*u+v*v))) * (.68 + .32*grain)
			}
			p[i], p[i+1], p[i+2], p[i+3] = 255, 255, 255, byte(255*alpha)
		}
	}
	return p
}

func (w *floatWake) init(h *engine.Host) error {
	mat, err := h.MaterialCache().Material(assets.MaterialDefinitionUnlitTransparent)
	if err != nil {
		return err
	}
	tex, err := h.TextureCache().InsertRawLinearTextureWithPriority("lake-foam", foamMask(), 256, 256, textures.TextureFilterLinear, rendering.TextureUploadPriorityNormal)
	if err != nil {
		return err
	}
	// One dynamic draw for both floats, including the airborne droplets.
	const quads = 2 * (wakeBands*wakeCount + sprayCount*wakeHz)
	w.verts = make([]rendering.Vertex, quads*4)
	idx := make([]uint32, 0, quads*6)
	for i := range quads {
		k := uint32(i * 4)
		idx = append(idx, k, k+1, k+2, k, k+2, k+3)
	}
	// Kaiju caches the initial bounds before the first water contact.
	// Seed the inactive mesh with the lake extent so it survives culling.
	w.verts[0].Position = matrix.Vec3{300, 1, 270}
	w.verts[1].Position = matrix.Vec3{0, 0, -270}
	mesh := h.MeshCache().DynamicMesh("float-wake", w.verts, idx)
	w.data = shader_data_registry.Create("unlit_transparent").(*shader_data_registry.ShaderDataUnlit)
	w.data.UVs = matrix.Vec4{0, 0, 1, 1}
	w.data.Color = matrix.ColorWhite()
	w.data.Deactivate()
	h.Drawings.AddDrawing(rendering.Drawing{Mesh: mesh, Transform: &engine.NewEntity(h.WorkGroup()).Transform, ShaderData: w.data, Material: mat.CreateInstance([]*rendering.Texture{tex})})
	return nil
}

type wakeEdge [wakeBands + 1]rendering.Vertex

func section(p wakePoint, age float32) wakeEdge {
	fade := 1 - age/wakeSeconds
	power := p.strength * fade * fade
	spread := age * min(1.32, .19*p.speed)
	spread *= 1 + .041*float32(math.Sin(2.85*float64(p.uv)+float64(age)*5))
	width := (.073 + .064*p.strength + .10*age) * (1 + .16*float32(math.Sin(11*float64(p.uv))))
	height := (.074 + .052*p.impact) * power
	white := matrix.NewColor(.88, .98, 1, 1)
	blue := matrix.NewColor(.12, .44, .54, 1)
	trough := matrix.NewColor(.012, .075, .12, 1)
	var edge wakeEdge
	set := func(i int, offset, h, alpha float32, c matrix.Color) {
		v := p.pos.Add(p.out.Scale(offset))
		v[1] = .012 + h
		c[3] = alpha * power
		edge[i] = rendering.Vertex{Position: v, Color: c, Normal: matrix.Vec3Up(), UV0: matrix.Vec2{float32(i) * .23, p.uv}}
	}
	// Churn behind the keel, a trailing ripple, then a breaking outer crest.
	set(0, -width, 0, 0, white)
	set(1, 0, height*.38, 1, white)
	set(2, width, .002, .15, white)
	set(3, width+.5*spread, height*.54, .33, blue)
	set(4, width+.65*spread, 0, .74, trough)
	set(5, width+.86*spread, height*.68, .55, blue)
	set(6, width+spread, height, .84, white)
	set(7, 1.55*width+spread, height*.35, .68, blue)
	set(8, 2.2*width+spread, 0, 0, blue)
	return edge
}

// Spray leaves the outer chine and falls back under gravity. Stable seeds
// keep individual drops on the same trajectory across successive frames.
func spray(dst []rendering.Vertex, p wakePoint, age float32, eye, wind matrix.Vec3, seed int) int {
	if age > .72 || p.strength < .13 {
		return 0
	}
	n := 0
	for j := range sprayCount {
		r := func(k int) float32 { return float32(patchHash(seed, j*5+k)) / 4294967296 }
		up := (.55 + 1.35*r(0) + 1.45*p.impact) * p.strength
		y := .023 + age*(up-.5*sim.Gravity*age)
		if y < .008 {
			continue
		}
		pos := p.pos.Add(p.out.Scale(.046 + age*(.3+1.65*r(1))*p.strength))
		forward := matrix.Vec3{p.out[2], 0, -p.out[0]}
		if seed%2 == 0 {
			forward = forward.Scale(-1)
		}
		pos = pos.Add(forward.Scale(age * p.speed * (.28*r(2) - .19))).Add(wind.Scale(.24 * age * age))
		pos[1] = y
		view := eye.Subtract(pos).Normal()
		size := (.004 + .015*r(3)) * p.strength
		right := matrix.Vec3Up().Cross(view).Normal().Scale(size)
		top := view.Cross(right).Scale(.85 + .82*r(4))
		c := matrix.NewColor(.87, .97, 1, .8*p.strength*(1-age))
		for k, uv := range [...]matrix.Vec2{{0, 0}, {1, 0}, {1, 1}, {0, 1}} {
			v := pos.Add(right.Scale(2*uv[0] - 1)).Add(top.Scale(2*uv[1] - 1))
			dst[n+k] = rendering.Vertex{Position: v, Color: c, UV0: uv.Scale(.109375).Add(matrix.Vec2{.0078125, .0078125}), Normal: view}
		}
		n += 4
	}
	return n
}

func (w *floatWake) build(t float64, eye, wind matrix.Vec3) int {
	n := 0
	for side := range 2 {
		var last wakeEdge
		connected := false
		for j := range w.count {
			row := w.history[(w.next+wakeCount-w.count+j)%wakeCount]
			age := float32(max(0., t-row.born))
			p := row.points[side]
			if p.strength == 0 || age >= wakeSeconds {
				connected = false
				continue
			}
			edge := section(p, age)
			if !connected {
				for k := range edge {
					edge[k].Color[3] = 0
				}
			} else {
				for i := range wakeBands {
					a, b := i, i+1
					if side == 0 {
						a, b = b, a
					}
					w.verts[n], w.verts[n+1], w.verts[n+2], w.verts[n+3] = last[a], last[b], edge[b], edge[a]
					n += 4
				}
			}
			last, connected = edge, true
			n += spray(w.verts[n:], p, age, eye, wind, 2*int(math.Round(row.born*wakeHz))+side)
		}
	}
	return n
}

func (g *game) moveWater(t float64, s sim.State, wind sim.Vec, eye matrix.Vec3) {
	if d := g.water.ocean; d != nil {
		speed := float32(min(7., math.Hypot(wind.X, wind.Y)))
		d.WaveParams[0] = .016 + .003*speed
		d.WaveParams[1] = 1.2 + .18*speed
	}
	w := &g.water.wake
	if w.data == nil {
		return
	}
	if w.ready && t == w.last.born && eye == w.lastEye {
		return
	}
	w.lastEye = eye
	w.advance(wakeSource(t, s, g.flight.Ground()))
	n := w.build(t, eye, world(wind))
	if n == 0 {
		w.data.Deactivate()
		return
	}
	clear(w.verts[n:])
	w.data.Activate()
	g.host.MeshCache().UpdateMeshVertices("float-wake", w.verts)
}

package main

import (
	"example.com/rcsim/internal/aircraft"
	"example.com/rcsim/internal/sim"
	"math"
	"sort"
)

type vec = sim.Vec
type pixel struct{ x, y float64 }
type camera struct {
	eye, target, fwd, right, down vec
	focal, fov                    float64
}

func unit(v vec) vec       { return v.Scale(1 / v.Length()) }
func dot(a, b vec) float64 { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }
func (c *camera) track(pos vec, dt float64, assist bool) {
	c.eye = vec{Z: -1.65}
	pos.Z += min(1.25, .15-.32*pos.Z)
	k := 1 - math.Exp(-dt/.065)
	if c.focal == 0 {
		k = 1
	}
	c.target = c.target.Add(pos.Add(c.target.Scale(-1)).Scale(k))
	delta := c.target.Add(c.eye.Scale(-1))
	c.fwd = unit(delta)
	c.right = unit(vec{X: -c.fwd.Y, Y: c.fwd.X})
	c.down = c.fwd.Cross(c.right)
	angle := 45.
	if assist {
		angle = min(48., max(7., 2*math.Atan(6.5/delta.Length())*180/math.Pi))
	}
	c.fov += k * (angle - c.fov)
	c.focal = 640 / math.Tan(c.fov*math.Pi/360)
}
func (c camera) project(v vec) pixel {
	d := v.Add(c.eye.Scale(-1))
	scale := c.focal / max(.1, dot(c.fwd, d))
	return pixel{640 + scale*dot(c.right, d), 360 + scale*dot(c.down, d)}
}
func (s screen) quad(a, b, c, d pixel, color int) { s.tri(a, b, c, color); s.tri(a, c, d, color) }
func mix(a, b int, k float64) int {
	color := 0
	for _, shift := range []int{0, 8, 16} {
		color |= int(float64(a>>shift&255)*(1-k)+float64(b>>shift&255)*k) << shift
	}
	return color
}

func (s screen) field(c camera) {
	horizon := 360 - c.focal*c.fwd.Z/c.down.Z
	h := int(min(720., max(0., horizon)))
	for y := 0; y < h; y += 4 {
		s.box(0, y, 1280, 4, mix(0x5296d3, 0xfff2cf, min(1., max(0., 1-(horizon-float64(y))/650))))
	}
	s.box(0, h, 1280, 720-h, 0x7fa257)
	yaw := math.Atan2(c.fwd.Y, c.fwd.X)
	for j, col := range []int{0x94b2ad, 0x688e85, 0x477564} {
		top := func(x float64) pixel {
			a := yaw + math.Atan((x-640)/c.focal)
			level := float64(3-j) * .011
			return pixel{x, horizon - c.focal*level*(.9+.27*math.Sin(17*a+float64(j))+.11*math.Sin(57*a)+.07*math.Cos(101*a))}
		}
		for x := 0.; x < 1280; x += 8 {
			s.quad(top(x), top(x+8), pixel{x + 8, horizon + 1}, pixel{x, horizon + 1}, col)
		}
	}
	// A distant windbreak gives scale and parallax as the pilot pans.
	for i := -80; i < 80; i++ {
		a := float64(i) * .04
		base := vec{X: 175 * math.Cos(a), Y: 175 * math.Sin(a)}
		if dot(base, c.fwd) < 75 {
			continue
		}
		p := c.project(base)
		height := (2.7 + 1.6*math.Cos(91*a) + .7*math.Sin(301*a)) * c.focal / 175
		if p.x < -100 || p.x > 1380 {
			continue
		}
		for k := 0; k < 3; k++ {
			y := p.y - float64(k)*height*.19
			w := height * (.39 - .06*float64(k))
			s.tri(pixel{p.x - w, y}, pixel{p.x + w, y}, pixel{p.x, y - height*.62}, []int{0x315c50, 0x396956, 0x42765d}[k])
		}
	}
	ground := func(x, y, w, d float64, col int) {
		a, b := vec{X: x, Y: y}, vec{X: x + w, Y: y}
		if dot(a, c.fwd) < .2 && dot(b, c.fwd) < .2 {
			return
		}
		s.quad(c.project(a), c.project(b), c.project(b.Add(vec{Y: d})), c.project(a.Add(vec{Y: d})), col)
	}
	for i := -60; i < 60; i += 3 {
		x := float64(i)
		ground(x, 17, 3, 10, 0x53625f)
		ground(x, 17.2, 3, .11, 0xefe9cd)
		ground(x, 26.7, 3, .11, 0xefe9cd)
		if i%6 == 0 {
			ground(x, 21.9, 3, .2, 0xfff9e4)
			ground(x, 10, 3, 7, 0x86ab5d)
		}
	}
	for i := 0; i < 8; i++ {
		for _, x := range []float64{-59, 56} {
			ground(x, 18.2+float64(i), 3, .45, 0xffffff)
		}
	}
	for i := -55; i <= 55; i += 10 {
		base := vec{X: float64(i), Y: 27.6}
		if dot(c.fwd, base) < 2 {
			continue
		}
		p := c.project(base)
		height := p.y - c.project(base.Add(vec{Z: -.32})).y
		s.tri(pixel{p.x - height*.33, p.y}, pixel{p.x + height*.33, p.y}, pixel{p.x, p.y - height}, 0xf58631)
		s.box(int(p.x-height*.18), int(p.y-height*.5), int(height*.36), max(1, int(height*.1)), 0xffefd6)
	}
	if h > 60 && h < 650 {
		s.box(16, h, 72, 2, 0xffffff)
		s.box(1192, h, 72, 2, 0xffffff)
	}
}

type face struct {
	p     [4]vec
	color int
	depth float64
}

func (s screen) plane(c camera, state sim.State, m aircraft.Model) {
	var faces []face
	world := func(x, y, z float64) vec { return state.Position.Add(state.Attitude.Rotate(vec{X: x, Y: y, Z: z})) }
	panel := func(a, b, d, e vec, col int) {
		center := a.Add(b).Add(d).Add(e).Scale(.25)
		faces = append(faces, face{[4]vec{a, b, d, e}, col, dot(center, c.fwd)})
	}
	for _, r := range sim.WheelCenters(state) {
		panel(world(r.X-.009, 0, .04), world(r.X+.009, 0, .04), world(r.X+.009, r.Y, r.Z), world(r.X-.009, r.Y, r.Z), 0x172537)
		rim := func(j int) vec {
			a := float64(j) * math.Pi / 6
			return world(r.X+sim.WheelRadius*math.Cos(a), r.Y, r.Z+sim.WheelRadius*math.Sin(a))
		}
		for j := 0; j < 6; j++ {
			panel(rim(j), rim(j+1), rim(11-j), rim(12-j), 0x131e29)
		}
	}
	// Tapered fuselage rings, front to rear.
	type ring struct{ x, w, top, bottom float64 }
	rings := []ring{{.32, .048, -.035, .05}, {.14, .075, -.09, .075}, {-.12, .07, -.08, .07}, {-.76, .015, -.005, .025}}
	for i, r := range rings[1:] {
		p := rings[i]
		for _, side := range []float64{-1, 1} {
			y, z := side*p.w, side*r.w
			col := 0xf9f4df
			if i == 0 {
				col = 0xe85025
			}
			panel(world(p.x, y, p.top), world(r.x, z, r.top), world(r.x, z, .012), world(p.x, y, .012), col)
			panel(world(p.x, y, .012), world(r.x, z, .012), world(r.x, z, r.bottom), world(p.x, y, p.bottom), 0x123756)
		}
		panel(world(p.x, -p.w, p.top), world(p.x, p.w, p.top), world(r.x, r.w, r.top), world(r.x, -r.w, r.top), 0xf58b27)
		panel(world(p.x, -p.w, p.bottom), world(p.x, p.w, p.bottom), world(r.x, r.w, r.bottom), world(r.x, -r.w, r.bottom), 0x224568)
	}
	for _, sign := range []float64{-1, 1} {
		panel(world(.14, sign*.075, -.085), world(.045, sign*.055, -.155), world(-.11, sign*.055, -.155), world(-.12, sign*.07, -.08), 0x214862)
		for j, b := range []float64{.48, .55, .62, .75} {
			a := []float64{0, .48, .55, .62}[j]
			a *= m.Wing.Span / 1.5
			b *= m.Wing.Span / 1.5
			slope := math.Tan(m.Wing.Dihedral)
			z1, z2 := -.15-slope*a, -.15-slope*b
			le := m.Wing.Origin[0] - m.CG[0] + m.Wing.Chord/4
			col := []int{0xff832f, 0xfff4cf, 0xe95520, 0xfff4cf}[j]
			if dot(state.Attitude.Rotate(vec{Z: 1}), c.eye.Add(state.Position.Scale(-1))) > 0 {
				col = []int{0x163459, 0xeff7ff, 0x215380, 0xff6025}[j]
			}
			panel(world(le, sign*a, z1), world(le, sign*b, z2), world(le-m.Wing.Chord, sign*b, z2), world(le-m.Wing.Chord, sign*a, z1), col)
			panel(world(le, sign*a, z1), world(le, sign*b, z2), world(le, sign*b, z2+.019), world(le, sign*a, z1+.019), 0xf57c27)
		}
		panel(world(-.63, 0, 0), world(-.66, .25*sign, 0), world(-.78, .25*sign, 0), world(-.76, 0, 0), 0xff6b21)
	}
	panel(world(-.53, 0, 0), world(-.69, 0, -.24), world(-.78, 0, -.24), world(-.77, 0, 0), 0xe94a1a)
	panel(world(-.64, 0, -.16), world(-.69, 0, -.24), world(-.78, 0, -.24), world(-.78, 0, -.16), 0xfff2cd)
	radius := m.Motor.Installation.Diameter / 2
	if radius == 0 {
		radius = .17
	}
	panel(world(.33, 0, -radius), world(.33, 0, radius), world(.348, 0, radius), world(.348, 0, -radius), 0x253749)
	sort.SliceStable(faces, func(i, j int) bool { return faces[i].depth > faces[j].depth })
	for _, shadow := range []bool{true, false} {
		for _, face := range faces {
			var p [4]pixel
			col := face.color
			for i, v := range face.p {
				if shadow {
					v = shadowPoint(v)
					col = 0x364742
				}
				p[i] = c.project(v)
			}
			s.quad(p[0], p[1], p[2], p[3], col)
		}
	}
}

func shadowPoint(v vec) vec { return v.Add(vec{X: .32, Y: .15, Z: 1}.Scale(-v.Z)) }

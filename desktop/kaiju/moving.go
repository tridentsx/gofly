package main

import (
	"math"

	"example.com/rcsim/internal/sim"
	"kaijuengine.com/engine"
	"kaijuengine.com/matrix"
	"kaijuengine.com/registry/shader_data_registry"
)

type movingParts struct {
	hinges          [4]*engine.Entity
	axes            [4]matrix.Vec3
	shadowHinges    [4]*engine.Entity
	rotor           *engine.Entity
	blades, disc    *shader_data_registry.ShaderDataUnlit
	angle, lastTime float64
}

func surfaceRotations(u sim.Controls, downRatio float64, axes [4]matrix.Vec3) (result [4]matrix.Vec3) {
	angles := u.SurfaceAngles(downRatio)
	// Local +Z runs aft. Positive rotation about +X lowers the trailing edge.
	angles[sim.Right] *= -1
	angles[sim.Stabilizer] *= -1
	for i, angle := range angles {
		result[i] = matrix.QuaternionAxisAngle(axes[i], float32(angle)).ToEuler()
	}
	return
}

func (g *game) animate() {
	l := &g.flight
	a, b, k := l.Prev.Servo, l.Now.Servo, l.Remainder
	u := sim.Controls{Roll: a.Roll + k*(b.Roll-a.Roll), Pitch: a.Pitch + k*(b.Pitch-a.Pitch), Yaw: a.Yaw + k*(b.Yaw-a.Yaw), Throttle: a.Throttle + k*(b.Throttle-a.Throttle)}
	if g.checkControls {
		u, g.checkName = controlSweep(g.checkTime, l.Aircraft())
	}
	if g.previewRadio() {
		u = g.previewSurfaces()
	}
	g.displayedServo = u
	parts := &g.moving
	for i, r := range surfaceRotations(u, l.Aircraft().AileronDown, parts.axes) {
		parts.hinges[i].Transform.SetRotation(r)
		parts.shadowHinges[i].Transform.SetRotation(r)
	}
	now := l.Prev.Seconds() + k*(l.Now.Seconds()-l.Prev.Seconds())
	dt := now - parts.lastTime
	parts.lastTime = now
	if dt < 0 {
		parts.angle = 0
	}
	g.rpm = sim.MotorRPM(l.Aircraft().Motor, u.Throttle)
	if g.checkControls || l.Now.Crashed || g.previewRadio() {
		g.rpm = 0
	}
	// Crossfade to a swept disc before the blades alias.
	if dt > 0 {
		parts.angle = math.Mod(parts.angle+dt*6*g.rpm, 360)
	}
	parts.rotor.Transform.SetRotation(matrix.Vec3{0, 0, float32(parts.angle)})
	blur := float32(min(1., max(0., (g.rpm-200)/1000)))
	parts.blades.Color = matrix.NewColor(1, 1, 1, 1-blur)
	parts.disc.Color = matrix.NewColor(1, 1, 1, blur)
}

// Both sides are visible from the pilot station. Vertex alpha feathers
// the outer rim and the painted tip band without a texture dependency.
func propeller(radius float32) (blades, disc skin) {
	dark := matrix.NewColor(.03, .05, .08, 1)
	gold := matrix.NewColor(1, .76, .11, 1)
	for _, side := range []float32{-1, 1} {
		out := matrix.Vec3{0, 0, side}
		for _, dir := range []float32{-1, 1} {
			edges := []float32{.1, .36, .83, .95, 1}
			widths := []float32{.048, .084, .06, .045, .012}
			point := func(i int, x float32) matrix.Vec3 {
				return matrix.Vec3{radius * dir * (x*widths[i] + .04*edges[i]), radius * dir * edges[i], 0}
			}
			for i := 1; i < len(edges); i++ {
				c := dark
				if i == 3 {
					c = gold
				}
				blades.panel(point(i-1, -1), point(i-1, 1), point(i, 1), point(i, -1), out, c)
			}
		}
		rings := []float32{.11, .34, .79, .84, .93, .97, 1}
		opacity := []float32{.36, .18, .065, .075, .075, .03, 0}
		for j := 1; j < len(rings); j++ {
			paint := dark
			if j == 4 {
				paint = gold
			}
			for i := 0; i < 96; i++ {
				point := func(n int, r float32) matrix.Vec3 {
					t := float64(n) * 2 * math.Pi / 96
					return matrix.Vec3{r * radius * float32(math.Cos(t)), r * radius * float32(math.Sin(t)), 0}
				}
				a, b := rings[j-1], rings[j]
				disc.panel(point(i, a), point(i, b), point(i+1, b), point(i+1, a), out, paint)
				for k := len(disc.verts) - 4; k < len(disc.verts); k++ {
					v := &disc.verts[k]
					alpha := opacity[j-1]
					if v.Position.Length() > radius*(a+b)/2 {
						alpha = opacity[j]
					}
					v.Color[3] = alpha
				}
			}
		}
	}
	return
}

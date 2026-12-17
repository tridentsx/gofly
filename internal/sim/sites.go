package sim

import (
	"example.com/rcsim/internal/field"
	"math"
)

// RidgeLift returns upward air speed. Only flow into the eastern face is
// deflected. Lift weakens above the ridge and fades out at the valley ends.
func RidgeLift(p, wind Vec) float64 {
	if wind.Y >= 0 {
		return 0
	}
	d := (p.Y - 53) / 65
	span := p.X / 230
	return min(6, -wind.Y*.61) * math.Exp(-d*d-span*span-math.Abs(p.Z)/105)
}

const FloatKeel = .32
const FloatTrack = .205

// Four independent patches approximate the forward and aft portions of
// two pontoons. Buoyancy is displaced volume times water weight. Planing
// lift builds with speed and falls to zero as the keel leaves the water.
func waterContact(f Flight) Ground {
	var out Ground
	q := f.Attitude
	inv := Quaternion{q.W, -q.X, -q.Y, -q.Z}
	forward := q.Rotate(Vec{X: 1})
	forward.Z = 0
	if l := forward.Length(); l > 1e-8 {
		forward = forward.Scale(1 / l)
	}
	side := Vec{X: -forward.Y, Y: forward.X}
	for i, y := range []float64{-FloatTrack, FloatTrack} {
		for _, x := range []float64{-.215, .215} {
			r := Vec{x, y, FloatKeel}
			d := f.Position.Z + q.Rotate(r).Z
			if d <= 0 {
				continue
			}
			v := f.Velocity.Add(q.Rotate(f.Omega.Cross(r)))
			u, w := v.dot(forward), v.dot(side)
			wet := min(1, d/.025)
			lift := 1000*Gravity*.019*d + .095*u*u*wet
			n := min(120, max(0, lift+12*v.Z*wet))
			if d > .105 || v.Z > 3.5 {
				out.Crashed = true
			}
			c := &out.Wheels[i+1]
			c.Normal += n
			c.Compression = max(c.Compression, d)
			c.VerticalSpeed = max(c.VerticalSpeed, v.Z)
			// Water rudders on the aft sections steer at taxi speed.
			if x < 0 {
				w += .32 * f.Servo.Yaw * u
			}
			drag := .095*math.Tanh(u*.9) + .012*u/(1+.03*u*u)
			force := forward.Scale(-n * drag).Add(side.Scale(-.8 * n * math.Tanh(w/.85)))
			force.Z = -n
			load := ForceAt(r, inv.Rotate(force))
			out.Loads.Force = out.Loads.Force.Add(load.Force)
			out.Loads.Moment = out.Loads.Moment.Add(load.Moment)
		}
	}
	return out
}

func (g Gear) siteCrash(s State) bool {
	x, z, alt := s.Position.Y, -s.Position.X, -s.Position.Z
	if field.SiteObstacle(g.Site, x, z, alt) {
		return true
	}
	if g.Site == field.Lake {
		// A wingtip strike catches a banked landing even when both
		// keels are clear. Use the trainer span as the contact envelope.
		if alt < .85 && alt <= .75*math.Abs(s.Attitude.Rotate(Vec{Y: 1}).Z) {
			return true
		}
		if alt < .15 {
			return true
		}
		if alt > 1 && math.Hypot(x, z) < 120 && x > 10 {
			return false
		}
		for _, y := range []float64{-FloatTrack, FloatTrack} {
			for _, a := range []float64{-.42, .42} {
				p := s.Position.Add(s.Attitude.Rotate(Vec{a, y, FloatKeel}))
				if h := field.SiteHeight(g.Site, p.Y, -p.X); h >= 0 && -p.Z <= h {
					return true
				}
			}
		}
		return false
	}
	for _, r := range g.WheelPoints() {
		p := s.Position.Add(s.Attitude.Rotate(r))
		if h := field.SiteHeight(g.Site, p.Y, -p.X); h != 0 && -p.Z <= h {
			return true
		}
	}
	return false
}

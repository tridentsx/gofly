package sim

import (
	"errors"
	"example.com/rcsim/internal/field"
	"math"
)

// Gear combines tyre and strut compliance at each main wheel. The lighter
// steering unit is at index zero for both tricycle and tailwheel layouts.
type Gear struct {
	Site               string
	Ridge              bool
	Tailwheel          bool
	Stiffness, Damping float64 // N/m and N s/m
	Rolling, Lateral   float64 // friction coefficients
}

func GrassGear() Gear { return Gear{Stiffness: 1800, Damping: 27, Rolling: .045, Lateral: .65} }

func (g Gear) ForAircraft(source string) Gear {
	g.Tailwheel = source == "cub-rc-v1"
	return g
}
func (g Gear) Validate() error {
	if !(g.Stiffness >= 500 && g.Stiffness <= 10000 && g.Damping >= 0 && g.Damping <= 150 && g.Rolling >= 0 && g.Rolling <= 1 && g.Lateral >= 0 && g.Lateral <= 1) {
		return errors.New("expected gear stiffness 500..10000 N/m, damping 0..150 N s/m and friction 0..1")
	}
	return nil
}

const WheelRadius = .042

// WheelPoints returns undeformed contact patches in body metres from CG.
func WheelPoints() [3]Vec { return [3]Vec{{.28, 0, .23}, {-.07, -.19, .23}, {-.07, .19, .23}} }

func (g Gear) WheelPoints() [3]Vec {
	if g.Tailwheel {
		return [3]Vec{{-.705, 0, .07}, {.065, -.17, .235}, {.065, .17, .235}}
	}
	return WheelPoints()
}
func (g Gear) Radius(i int) float64 {
	if !g.Tailwheel {
		return WheelRadius
	}
	if i == 0 {
		return .018
	}
	return .052
}
func (g Gear) Steering(yaw float64) float64 {
	if g.Tailwheel {
		return -.85 * yaw
	}
	return .7 * yaw
}

// RunwayState places all unloaded tyres on the ground.
func (g Gear) RunwayState() State {
	if g.Site == field.Lake {
		return State{Position: Vec{Z: -FloatKeel}, Attitude: Quaternion{W: 1}}
	}
	p := g.WheelPoints()
	pitch := math.Atan((p[1].Z - p[0].Z) / (p[1].X - p[0].X))
	q := Quaternion{W: math.Cos(pitch / 2), Y: math.Sin(pitch / 2)}
	return State{Position: Vec{Z: -q.Rotate(p[1]).Z}, Attitude: q}
}

type Contact struct {
	Compression, Normal, VerticalSpeed float64
}
type Ground struct {
	Wheels  [3]Contact
	Loads   Loads
	Crashed bool
}

func (g Ground) Supported() bool {
	for _, w := range g.Wheels {
		if w.Normal > 0 {
			return true
		}
	}
	return false
}

// The runway and mown apron use normal tyre contact. Surrounding
// hills, trees, buildings and the edge of the map end the flight.
func (g Gear) hitScenery(s State) bool {
	if field.IsSite(g.Site) {
		return g.siteCrash(s)
	}
	if !g.Ridge {
		return false
	}
	x, z, alt := s.Position.Y, -s.Position.X, -s.Position.Z
	if field.Obstacle(x, z, alt) {
		return true
	}
	if alt > field.Height(x, z)+2 {
		return false
	}
	for _, p := range g.WheelPoints() {
		pos := s.Position.Add(s.Attitude.Rotate(p))
		if h := field.Height(pos.Y, -pos.X); h > 0 && -pos.Z <= h {
			return true
		}
	}
	return false
}

// Contact evaluates the flat z=0 flight area. Each patch uses ground-relative
// velocity, including angular motion at the wheel.
func (g Gear) Contact(f Flight) Ground {
	if g.Site == field.Lake {
		return waterContact(f)
	}
	if g.Site == field.Alpine && field.SiteHeight(g.Site, f.Position.Y, -f.Position.X) != 0 {
		return Ground{}
	}
	var out Ground
	q := f.Attitude
	inv := Quaternion{q.W, -q.X, -q.Y, -q.Z}
	for i, r := range g.WheelPoints() {
		depth := f.Position.Z + q.Rotate(r).Z
		if depth <= 0 {
			continue
		}
		v := f.Velocity.Add(q.Rotate(f.Omega.Cross(r)))
		scale, steer := 1., 0.
		if i == 0 {
			scale = .5
			if g.Tailwheel {
				scale = .23
			}
			steer = g.Steering(f.Servo.Yaw)
		}
		n := scale * min(120., max(0., g.Stiffness*depth+g.Damping*v.Z))
		out.Wheels[i] = Contact{depth, n, v.Z}
		if depth > .055 || v.Z > 3.5 {
			out.Crashed = true
		}
		dir := q.Rotate(Vec{X: math.Cos(steer), Y: math.Sin(steer)})
		dir.Z = 0
		if length := dir.Length(); length > 1e-9 {
			dir = dir.Scale(1 / length)
		}
		side := Vec{X: -dir.Y, Y: dir.X}
		// Smooth the friction reversal at rest, keeping both terms dissipative.
		force := dir.Scale(-n * g.Rolling * math.Tanh(v.dot(dir)/.12)).
			Add(side.Scale(-n * g.Lateral * math.Tanh(v.dot(side)/.45)))
		force.Z = -n
		l := ForceAt(r, inv.Rotate(force))
		out.Loads.Force = out.Loads.Force.Add(l.Force)
		out.Loads.Moment = out.Loads.Moment.Add(l.Moment)
	}
	if f.Position.Z > -.8 {
		for _, p := range [...]Vec{{.35, 0, .17}, {-.75, 0, .03}, {0, -.75, -.2}, {0, .75, -.2}, {0, 0, -.16}} {
			if f.Position.Z+q.Rotate(p).Z >= 0 {
				out.Crashed = true
			}
		}
	}
	return out
}

// WithGear enables ground contact without changing airborne lab fixtures.
func (t Trainer) WithGear(g Gear) Trainer { t.gear = g; return t }

// WheelCenters returns local visual axle positions, shortening the strut
// on compression. The tyre contact calculation uses the unloaded geometry.
func WheelCenters(s State) [3]Vec {
	return GrassGear().WheelCenters(s)
}
func (g Gear) WheelCenters(s State) [3]Vec {
	centers := g.WheelPoints()
	for i, p := range centers {
		depth := max(0., s.Position.Z+s.Attitude.Rotate(p).Z)
		centers[i].Z -= g.Radius(i) + min(depth, .055)
	}
	return centers
}

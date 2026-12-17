package sim

import (
	"errors"
	"example.com/rcsim/internal/field"
	"math"

	"example.com/rcsim/internal/aero"
	"example.com/rcsim/internal/aircraft"
)

const (
	Left = iota
	Right
	Stabilizer
	Fin
	Fuselage
	Propeller
	Parts
)

type section struct {
	part                  int
	offset, span          Vec
	area, incidence, gain float64
	polar                 aero.Polar
}

type Trainer struct {
	gear     Gear
	model    aircraft.Model
	body     Model
	sections []section
	wash     bool
}
type Controls struct{ Roll, Pitch, Yaw, Throttle float64 }
type Flight struct {
	Crashed bool
	State
	Servo Controls // actual angles in radians and motor fraction
}
type Report struct {
	Components                                  [Parts]Loads
	Total                                       Loads
	Airspeed, Groundspeed, Alpha, Beta, NormalG float64
	Outside                                     [Parts]bool
}

func vec(v aircraft.Triple) Vec { return Vec{v[0], v[1], v[2]} }
func (v Vec) dot(u Vec) float64 { return v.X*u.X + v.Y*u.Y + v.Z*u.Z }
func (v Vec) Length() float64   { return math.Sqrt(v.dot(v)) }

func NewTrainer(m aircraft.Model, n int, wash bool) (Trainer, error) {
	if n != 6 && n != 12 {
		return Trainer{}, errors.New("use 6 or 12 strips per half-wing")
	}
	t := Trainer{model: m, body: Model{m.Mass, vec(m.Inertia)}, wash: wash}
	cg := vec(m.CG)
	add := func(part int, s aircraft.Surface, span, offset Vec, area, sign float64, p aero.Polar) {
		t.sections = append(t.sections, section{part, vec(s.Origin).Add(offset).Add(cg.Scale(-1)), span, area, s.Incidence, sign * math.Sqrt(1-s.Hinge), p})
	}
	w := m.Wing
	width := w.Span / float64(2*n)
	for side, sign := range []float64{-1, 1} {
		span := Vec{Y: math.Cos(w.Dihedral), Z: -sign * math.Sin(w.Dihedral)}
		for j := 0; j < n; j++ {
			strip := w
			strip.Incidence -= m.Washout * (float64(j) + .5) / float64(n)
			add(side, strip, span, span.Scale(sign*(float64(j)+.5)*width), width*w.Chord, -sign, wing)
		}
	}
	add(Stabilizer, m.Tail, Vec{Y: 1}, Vec{}, m.Tail.Chord*m.Tail.Span, -1, tail)
	add(Fin, m.Fin, Vec{Z: 1}, Vec{}, m.Fin.Chord*m.Fin.Span, -1, tail)
	return t, nil
}

func (r *Report) add(part int, l Loads) {
	c := &r.Components[part]
	c.Force = c.Force.Add(l.Force)
	c.Moment = c.Moment.Add(l.Moment)
	r.Total.Force = r.Total.Force.Add(l.Force)
	r.Total.Moment = r.Total.Moment.Add(l.Moment)
}

// SurfaceAngles returns servo angles in radians, indexed by the four
// aerodynamic surfaces. Each wing uses its own local sign convention.
func (u Controls) SurfaceAngles(downRatio float64) [4]float64 {
	deflection := [4]float64{u.Roll, u.Roll, u.Pitch, u.Yaw}
	// A right roll raises the right aileron and lowers the left.
	if u.Roll > 0 {
		deflection[Left] *= downRatio
	} else {
		deflection[Right] *= downRatio
	}
	return deflection
}

func (t Trainer) Evaluate(f Flight, wind Vec) (Report, error) {
	if t.gear.Site == field.Alpine {
		wind.Z -= RidgeLift(f.Position, wind)
	}
	s := f.State
	s.Velocity = s.Velocity.Add(wind.Scale(-1))
	v := bodyVelocity(s)
	r := Report{Airspeed: v.Length(), Groundspeed: f.Velocity.Length(), Alpha: math.Atan2(v.Z, v.X), Beta: math.Atan2(v.Y, math.Hypot(v.X, v.Z))}
	m := t.model
	motor := m.Motor
	axis := vec(motor.Axis)
	fraction := propFraction(motor, f.Servo.Throttle, v.dot(axis))
	r.add(Propeller, ForceAt(vec(motor.Origin).Add(vec(m.CG).Scale(-1)), axis.Scale(motor.Static*fraction)))
	r.add(Fuselage, ForceAt(vec(m.CG).Scale(-1), v.Scale(-.5*1.2*m.DragArea*r.Airspeed)))
	if t.gear.Site == field.Lake {
		// Provisional combined drag area of both floats and their braces.
		// Apply below the CG so trim includes the extra pitching moment.
		r.add(Fuselage, ForceAt(Vec{Z: .24}, v.Scale(-.5*1.2*.004*r.Airspeed)))
	}
	deflection := f.Servo.SurfaceAngles(m.AileronDown)
	for _, a := range t.sections {
		local := v.Add(s.Omega.Cross(a.offset))
		if t.wash && a.part >= Stabilizer {
			local.X += motor.Wash * math.Sqrt(max(0., fraction))
		}
		projected := local.Add(a.span.Scale(-local.dot(a.span)))
		speed := projected.Length()
		if speed < 1e-9 {
			continue
		}
		along := projected.Scale(1 / speed)
		lift := a.span.Cross(along)
		// For the fin, span points down and positive section lift points right.
		alpha := math.Atan2(lift.X, along.X) + a.incidence + a.gain*deflection[a.part]
		cl, cd, outside, err := a.polar.Lookup(alpha)
		if err != nil {
			return Report{}, err
		}
		r.Outside[a.part] = r.Outside[a.part] || outside
		loads, err := aero.Evaluate(aero.Conditions{Density: 1.2, Speed: speed, Area: a.area, CL: cl, CD: cd})
		if err != nil {
			return Report{}, err
		}
		r.add(a.part, ForceAt(a.offset, lift.Scale(loads.Lift).Add(along.Scale(-loads.Drag))))
	}
	r.NormalG = -r.Total.Force.Z / (m.Mass * Gravity)
	if !r.Total.Force.finite() || !r.Total.Moment.finite() || !finite(r.Groundspeed) {
		return Report{}, errors.New("nonfinite trainer load")
	}
	return r, nil
}

func (t Trainer) actuate(start, cmd Controls, h float64) Controls {
	m := t.model
	k := -math.Expm1(-h / m.ServoTau)
	move := func(x, u, limit float64) float64 { return x + k*(min(1., max(-1., u))*limit-x) }
	return Controls{move(start.Roll, cmd.Roll, m.Wing.Limit), move(start.Pitch, cmd.Pitch, m.Tail.Limit), move(start.Yaw, cmd.Yaw, m.Fin.Limit),
		start.Throttle - math.Expm1(-h/m.Motor.Tau)*(min(1., max(0., cmd.Throttle))-start.Throttle)}
}

// Step holds the command fixed across both force evaluations.
func (t Trainer) Step(f *Flight, cmd Controls, wind Vec, hz int) error {
	return t.step(f, cmd, wind, hz, 1000)
}

func (t Trainer) step(f *Flight, cmd Controls, wind Vec, hz, contactHz int) error {
	if hz != Hz && hz != 2*Hz {
		return errors.New("unsupported tick rate")
	}
	if !finite(cmd.Roll) || !finite(cmd.Pitch) || !finite(cmd.Yaw) || !finite(cmd.Throttle) {
		return errors.New("nonfinite command")
	}
	h := 1 / float64(hz)
	crash := f.Crashed
	start := f.Servo
	// The shaft accelerates about body +X. Apply the opposite angular
	// impulse to the airframe, independently of contact substepping.
	motor := t.model.Motor
	end := t.actuate(start, cmd, h)
	reaction := motor.Installation.Inertia * (MotorRPM(motor, start.Throttle) - MotorRPM(motor, end.Throttle)) * 2 * math.Pi / (60 * h)
	count := 1
	if t.gear.Stiffness > 0 && f.Position.Z > -.85 {
		count = contactHz / hz
	}
	err := integrateSteps(&f.State, t.body, hz, count, func(s State, elapsed float64) (Loads, error) {
		at := Flight{State: s, Servo: t.actuate(start, cmd, elapsed)}
		r, err := t.Evaluate(at, wind)
		r.Total.Moment = r.Total.Moment.Add(vec(motor.Axis).Scale(reaction))
		if t.gear.Stiffness > 0 && s.Position.Z > -.85 {
			ground := t.gear.Contact(at)
			crash = crash || ground.Crashed
			// At walking speeds the smoothed rolling resistance vanishes at
			// rest. Let the loaded wheels resist residual idle thrust up to
			// their unused rolling capacity, fading out as the model moves.
			if speed := s.Velocity.Length(); t.gear.Site != field.Lake && motor.Installation.IdleRPM > 0 && speed < .12 {
				normal := 0.
				for _, wheel := range ground.Wheels {
					normal += wheel.Normal
				}
				reserve := t.gear.Rolling * normal * (1 - math.Tanh(speed/.12))
				idle := motor.Static * propFraction(motor, 0, 0)
				ground.Loads.Force.X -= min(reserve, idle*(1-speed/.12))
			}
			r.Total.Force = r.Total.Force.Add(ground.Loads.Force)
			r.Total.Moment = r.Total.Moment.Add(ground.Loads.Moment)
		}
		return r.Total, err
	})
	if err == nil {
		f.Servo = end
		f.Crashed = crash || t.gear.hitScenery(f.State) || t.gear.Stiffness > 0 && f.Position.Z > -.85 && t.gear.Contact(*f).Crashed
	}
	return err
}
func (t Trainer) Aircraft() aircraft.Model { return t.model }

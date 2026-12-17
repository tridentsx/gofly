// Package sim advances a rigid body in a north-east-down world.
package sim

import (
	"errors"
	"math"
)

const (
	Hz      = 250
	dt      = 1.0 / Hz
	Gravity = 9.80665 // m/s²
)

type Vec struct{ X, Y, Z float64 }

func (v Vec) Add(u Vec) Vec       { return Vec{v.X + u.X, v.Y + u.Y, v.Z + u.Z} }
func (v Vec) Scale(k float64) Vec { return Vec{v.X * k, v.Y * k, v.Z * k} }
func (v Vec) Cross(u Vec) Vec {
	return Vec{v.Y*u.Z - v.Z*u.Y, v.Z*u.X - v.X*u.Z, v.X*u.Y - v.Y*u.X}
}
func finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }
func (v Vec) finite() bool  { return finite(v.X) && finite(v.Y) && finite(v.Z) }

// Quaternion is a scalar-first Hamilton rotation from body to world.
type Quaternion struct{ W, X, Y, Z float64 }

func (q Quaternion) Rotate(v Vec) Vec {
	u := Vec{q.X, q.Y, q.Z}
	t := u.Cross(v).Scale(2)
	return v.Add(t.Scale(q.W)).Add(u.Cross(t))
}

func (q Quaternion) norm() float64 {
	return math.Sqrt(q.W*q.W + q.X*q.X + q.Y*q.Y + q.Z*q.Z)
}

// rate returns half the Hamilton product q * (0, omega).
func (q Quaternion) rate(omega Vec) Quaternion {
	u := Vec{q.X, q.Y, q.Z}
	v := omega.Scale(q.W).Add(u.Cross(omega)).Scale(.5)
	return Quaternion{-.5 * (q.X*omega.X + q.Y*omega.Y + q.Z*omega.Z), v.X, v.Y, v.Z}
}

type Model struct {
	Mass    float64 // kg
	Inertia Vec     // principal moments in kg m²
}

type State struct {
	TickRate           int // Hz, zero selects the default rate
	Tick               uint64
	Position, Velocity Vec // world m and m/s
	Attitude           Quaternion
	Omega              Vec // body rad/s
}

func (s State) Seconds() float64 {
	rate := s.TickRate
	if rate == 0 {
		rate = Hz
	}
	return float64(s.Tick) / float64(rate)
}

// Loads are constant in body axes for one tick. Force excludes gravity.
type Loads struct {
	Force  Vec // N
	Moment Vec // N m about the centre of gravity
}

func ForceAt(offset, force Vec) Loads {
	return Loads{Force: force, Moment: offset.Cross(force)}
}

type derivative struct {
	velocity, acceleration, angularAcceleration Vec
	rotation                                    Quaternion
}

func evaluate(s State, m Model, l Loads) derivative {
	i, w := m.Inertia, s.Omega
	momentum := Vec{i.X * w.X, i.Y * w.Y, i.Z * w.Z}
	torque := l.Moment.Add(w.Cross(momentum).Scale(-1))
	a := s.Attitude.Rotate(l.Force).Scale(1 / m.Mass)
	a.Z += Gravity
	return derivative{s.Velocity, a, Vec{torque.X / i.X, torque.Y / i.Y, torque.Z / i.Z}, s.Attitude.rate(w)}
}

func advance(s State, d derivative, h float64) (State, error) {
	s.Position = s.Position.Add(d.velocity.Scale(h))
	s.Velocity = s.Velocity.Add(d.acceleration.Scale(h))
	s.Omega = s.Omega.Add(d.angularAcceleration.Scale(h))
	q, r := s.Attitude, d.rotation
	q = Quaternion{q.W + h*r.W, q.X + h*r.X, q.Y + h*r.Y, q.Z + h*r.Z}
	n := q.norm()
	if n == 0 || !finite(n) || !s.Position.finite() || !s.Velocity.finite() || !s.Omega.finite() {
		return State{}, errors.New("invalid rigid-body state")
	}
	s.Attitude = Quaternion{q.W / n, q.X / n, q.Y / n, q.Z / n}
	return s, nil
}

// Step accepts one fixed midpoint step, leaving s unchanged on failure.
func Step(s *State, m Model, l Loads) error {
	return midpoint(s, m, func(State) (Loads, error) { return l, nil })
}

func midpoint(s *State, m Model, loads func(State) (Loads, error)) error {
	return integrateSteps(s, m, Hz, 1, func(at State, _ float64) (Loads, error) { return loads(at) })
}

func integrateSteps(s *State, m Model, hz, count int, loads func(State, float64) (Loads, error)) error {
	if s.TickRate != 0 && s.TickRate != hz {
		return errors.New("tick rate cannot change in flight")
	}
	h := 1 / float64(hz*count)
	i := m.Inertia
	if !finite(m.Mass) || m.Mass <= 0 || !i.finite() || i.X <= 0 || i.Y <= 0 || i.Z <= 0 {
		return errors.New("mass and principal moments must be finite and positive")
	}
	if !(math.Abs(s.Attitude.norm()-1) <= 1e-9) {
		return errors.New("expected a unit attitude quaternion")
	}
	next := *s
	for sub := 0; sub < count; sub++ {
		elapsed := float64(sub) * h
		l, err := loads(next, elapsed)
		if err != nil {
			return err
		}
		mid, err := advance(next, evaluate(next, m, l), h/2)
		if err != nil {
			return err
		}
		l, err = loads(mid, elapsed+h/2)
		if err != nil {
			return err
		}
		next, err = advance(next, evaluate(mid, m, l), h)
		if err != nil {
			return err
		}
	}
	next.TickRate = hz
	next.Tick++
	*s = next
	return nil
}

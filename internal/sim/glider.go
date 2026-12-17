package sim

import (
	"errors"
	"math"

	"example.com/rcsim/internal/aero"
)

const (
	rad           = math.Pi / 180
	Chord         = .2
	elevatorLimit = 20 * rad
)

var wing = aero.SyntheticWing()
var tail = tailPolar()

func tailPolar() aero.Polar {
	p, err := aero.NewPolar([]aero.Knot{
		{Alpha: -22 * rad, CL: -.8, CD: .25},
		{Alpha: -12 * rad, CL: -.9, CD: .09},
		{Alpha: 0, CL: 0, CD: .02},
		{Alpha: 12 * rad, CL: .9, CD: .09},
		{Alpha: 22 * rad, CL: .8, CD: .25},
	})
	if err != nil {
		panic(err)
	}
	return p
}

// Glider uses fixed airframe stations measured forward from the wing centre.
type Glider struct{ CG float64 }

var gliderBody = Model{Mass: 1.5, Inertia: Vec{.12, .18, .24}}

func Pitch(s State) float64 { return 2 * math.Atan2(s.Attitude.Y, s.Attitude.W) }
func Alpha(s State) float64 {
	v := bodyVelocity(s)
	return math.Atan2(v.Z, v.X)
}
func bodyVelocity(s State) Vec {
	q := s.Attitude
	return (Quaternion{q.W, -q.X, -q.Y, -q.Z}).Rotate(s.Velocity)
}

// Loads uses whole-surface polars including drag. Positive elevator means pull.
func (g Glider) Loads(s State, elevator float64) (Loads, error) {
	if !finite(elevator) || math.Abs(elevator) > elevatorLimit {
		return Loads{}, errors.New("elevator outside ±20 degrees")
	}
	velocity := bodyVelocity(s)
	var sum Loads
	for _, part := range [...]struct {
		station, area, incidence float64
		polar                    *aero.Polar
	}{
		{0, .30, 2 * rad, &wing},
		{-.70, .06, -.5 * elevator, &tail},
		{0, .012, 0, nil},
	} {
		r := Vec{X: part.station - g.CG}
		v := velocity.Add(s.Omega.Cross(r))
		speed := math.Hypot(v.X, v.Z)
		if speed < 1e-9 {
			continue
		}
		cl, cd := 0., 1.
		if part.polar != nil {
			var outside bool
			var err error
			cl, cd, outside, err = part.polar.Lookup(math.Atan2(v.Z, v.X) + part.incidence)
			if err != nil {
				return Loads{}, err
			}
			if outside {
				return Loads{}, errors.New("glider outside synthetic polar range")
			}
		}
		f, err := aero.Evaluate(aero.Conditions{Density: 1.2, Speed: speed, Area: part.area, CL: cl, CD: cd})
		if err != nil {
			return Loads{}, err
		}
		along := v.Scale(1 / speed)
		force := Vec{X: along.Z*f.Lift - along.X*f.Drag, Z: -along.X*f.Lift - along.Z*f.Drag}
		l := ForceAt(r, force)
		sum.Force = sum.Force.Add(l.Force)
		sum.Moment = sum.Moment.Add(l.Moment)
	}
	return sum, nil
}

func (g Glider) Step(s *State, elevator float64) error {
	if s.Position.Y != 0 || s.Velocity.Y != 0 || s.Omega.X != 0 || s.Omega.Z != 0 || s.Attitude.X != 0 || s.Attitude.Z != 0 {
		return errors.New("glider requires longitudinal motion")
	}
	return midpoint(s, gliderBody, func(at State) (Loads, error) { return g.Loads(at, elevator) })
}

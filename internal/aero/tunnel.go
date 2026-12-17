// Package aero computes aerodynamic loads in SI units.
package aero

import (
	"fmt"
	"math"
)

type Conditions struct {
	Density, Speed, Area float64 // kg/m³, m/s, m²
	CL, CD               float64 // dimensionless lift and drag coefficients
}

type Loads struct {
	Pressure   float64 // dynamic pressure in Pa
	Lift, Drag float64 // N
}

func finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }

// Evaluate computes scalar loads at fixed coefficients.
func Evaluate(c Conditions) (Loads, error) {
	switch {
	case !finite(c.Density) || c.Density < 0:
		return Loads{}, fmt.Errorf("density must be finite and nonnegative")
	case !finite(c.Speed) || c.Speed < 0:
		return Loads{}, fmt.Errorf("speed must be finite and nonnegative")
	case !finite(c.Area) || c.Area <= 0:
		return Loads{}, fmt.Errorf("area must be finite and positive")
	case !finite(c.CL):
		return Loads{}, fmt.Errorf("lift coefficient must be finite")
	case !finite(c.CD) || c.CD < 0:
		return Loads{}, fmt.Errorf("drag coefficient must be finite and nonnegative")
	}
	q := 0.5 * c.Density * c.Speed * c.Speed
	scale := q * c.Area
	loads := Loads{Pressure: q, Lift: scale * c.CL, Drag: scale * c.CD}
	if !finite(q) || !finite(loads.Lift) || !finite(loads.Drag) {
		return Loads{}, fmt.Errorf("aerodynamic calculation overflowed")
	}
	return loads, nil
}

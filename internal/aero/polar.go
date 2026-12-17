package aero

import (
	"errors"
	"slices"
	"sort"
)

// Knot stores angle of attack in radians and dimensionless coefficients.
type Knot struct{ Alpha, CL, CD float64 }
type Polar struct{ knots []Knot }

func NewPolar(knots []Knot) (Polar, error) {
	if len(knots) < 2 {
		return Polar{}, errors.New("polar needs at least two knots")
	}
	for i, k := range knots {
		if !finite(k.Alpha) || !finite(k.CL) || !finite(k.CD) || k.CD < 0 {
			return Polar{}, errors.New("invalid polar value")
		}
		if i > 0 && k.Alpha <= knots[i-1].Alpha {
			return Polar{}, errors.New("polar angles must increase strictly")
		}
	}
	return Polar{slices.Clone(knots)}, nil
}

// Lookup clamps outside the table and reports when it used an endpoint.
func (p Polar) Lookup(alpha float64) (cl, cd float64, clamped bool, err error) {
	if !finite(alpha) || len(p.knots) < 2 {
		return 0, 0, false, errors.New("invalid angle or empty polar")
	}
	ks := p.knots
	i := sort.Search(len(ks), func(i int) bool { return ks[i].Alpha >= alpha })
	if i == len(ks) {
		k := ks[i-1]
		return k.CL, k.CD, true, nil
	}
	b := ks[i]
	if i == 0 || alpha == b.Alpha {
		return b.CL, b.CD, alpha < b.Alpha, nil
	}
	a := ks[i-1]
	t := (alpha - a.Alpha) / (b.Alpha - a.Alpha)
	return (1-t)*a.CL + t*b.CL, (1-t)*a.CD + t*b.CD, false, nil
}

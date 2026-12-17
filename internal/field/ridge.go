// Package field shares the Ridge airfield geometry between simulation and rendering.
// Coordinates are east and south in metres, heights are positive upward.
package field

import (
	_ "embed"
	"encoding/binary"
	"math"
)

const (
	Size = 193
	Step = 10
	Half = (Size - 1) * Step / 2
)

//go:embed ridge.u16
var grid []byte

func Sample(x, z int) float64 {
	return float64(binary.LittleEndian.Uint16(grid[2*(z*Size+x):])) / 512
}

// Height interpolates the same diagonal used by Kaiju Box3D height fields.
func Height(x, z float64) float64 {
	if math.Abs(x)+math.Abs(z) < 185 {
		return 0
	}
	u := min(float64(Size-1), max(0., (x+Half)/Step))
	v := min(float64(Size-1), max(0., (z+Half)/Step))
	i, j := min(int(u), Size-2), min(int(v), Size-2)
	a, b := u-float64(i), v-float64(j)
	r, d := Sample(i+1, j), Sample(i, j+1)
	if a+b <= 1 {
		return (1-a-b)*Sample(i, j) + a*r + b*d
	}
	return (a+b-1)*Sample(i+1, j+1) + (1-b)*r + (1-a)*d
}

type Pine struct{ X, Z, Base, H float64 }

var Pines = forest()

func forest() []Pine {
	seed := uint32(72)
	rand := func() float64 { seed = 1664525*seed + 1013904223; return float64(seed) / 4294967296 }
	var trees []Pine
	for i := range 56 {
		a := float64(i) * 2 * math.Pi / 56
		r := 225 + rand()*190
		for range 15 {
			x, z := math.Cos(a)*r+52*(rand()-.5), math.Sin(a)*r+52*(rand()-.5)
			if math.Hypot(x, z) < 205 {
				continue
			}
			trees = append(trees, Pine{x, z, Height(x, z), 6 + rand()*15})
		}
	}
	return trees
}

// Obstacle uses a pitched roof and tapered tree envelopes.
func Obstacle(x, z, alt float64) bool {
	if math.Abs(x) > Half || math.Abs(z) > Half {
		return true
	}
	if clubObstacle(x, z, alt) {
		return true
	}
	if alt > Height(x, z)+22 || math.Hypot(x, z) < 195 || math.Hypot(x, z) > 470 {
		return false
	}
	for _, p := range Pines {
		if math.Abs(x-p.X) > 5 || math.Abs(z-p.Z) > 5 {
			continue
		}
		if alt < p.Base+p.H && math.Hypot(x-p.X, z-p.Z) < max(.22, .23*(p.Base+p.H-alt)) {
			return true
		}
	}
	return false
}

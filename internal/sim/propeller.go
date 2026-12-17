package sim

import (
	"math"

	"example.com/rcsim/internal/aircraft"
)

// MotorRPM estimates loaded speed from the spool state. The PT-60
// throttle curve interpolates squared RPM (static thrust proxy).
func MotorRPM(m aircraft.Motor, spool float64) float64 {
	s := min(1., max(0., spool))
	p := m.Installation
	if p.RatedRPM == 0 {
		return 10800 * math.Sqrt(s)
	}
	return math.Sqrt(p.IdleRPM*p.IdleRPM + s*(p.RatedRPM*p.RatedRPM-p.IdleRPM*p.IdleRPM))
}

// propFraction is signed thrust relative to rated static thrust.
// The synthetic trainer retains its original linear cutoff model.
func propFraction(m aircraft.Motor, spool, speed float64) float64 {
	p := m.Installation
	if p.RatedRPM == 0 {
		return min(1., max(0., spool)) * min(1., max(0., 1-speed/m.Cutoff))
	}
	n := MotorRPM(m, spool) / p.RatedRPM
	advance := max(0., speed) / (p.Pitch * p.RatedRPM / 60)
	// Approximate the unloaded advance limit with the original cutoff.
	const referencePitchSpeed = .2032 * 10800 / 60 // PT-60 8-inch pitch at assumed rated RPM
	limit := m.Cutoff / referencePitchSpeed
	ratio := advance / limit
	if ratio < n {
		return n * (n - ratio)
	}
	// Bound windmilling drag to the estimated disc drag at this airspeed.
	area := math.Pi * p.Diameter * p.Diameter / 4
	return -min(.08, .5*1.2*area*.09*speed*speed/m.Static) * (1 - n/ratio)
}

package input

import (
	"errors"
	"math"
)

// Mix couples one channel into another after rates and expo.
type Mix int

const (
	MixOff Mix = iota
	MixAileronRudder
	MixRudderAileron
	MixThrottleElevator
	MixCount
)

var MixNames = [MixCount]string{"Off", "Aileron > Rudder", "Rudder > Aileron", "Throttle > Elevator"}

// Tuning is the transmitter-style shaping applied to calibrated commands.
// Trim, Rate and Expo are indexed roll, pitch, yaw. Rate is a fraction of full
// throw, Expo softens the stick center, and Amount is the signed mix gain.
type Tuning struct {
	Trim   [3]float64
	Rate   [3]float64
	Expo   [3]float64
	Mix    Mix
	Amount float64
}

const (
	MaxTrim = .25
	MinRate = .2
	MaxExpo = .9
)

func DefaultTuning() Tuning { return Tuning{Rate: [3]float64{1, 1, 1}} }

func (t Tuning) Validate() error {
	for i := range 3 {
		if !(math.Abs(t.Trim[i]) <= MaxTrim && t.Rate[i] >= MinRate && t.Rate[i] <= 1 && t.Expo[i] >= 0 && t.Expo[i] <= MaxExpo) {
			return errors.New("invalid trim, rate or expo")
		}
	}
	if t.Mix < MixOff || t.Mix >= MixCount || !(math.Abs(t.Amount) <= 1) {
		return errors.New("invalid mix")
	}
	return nil
}

// Expo blends linear and cubic response: full travel still reaches full throw.
func expo(x, e float64) float64 { return (1-e)*x + e*x*x*x }
func clamp(x float64) float64   { return max(-1, min(1, x)) }

// Apply shapes a command. Trim is added last, like a transmitter's trim tabs,
// so it stays in effect when the sticks are centered.
func (t Tuning) Apply(u Command) Command {
	v := [3]float64{u.Roll, u.Pitch, u.Yaw}
	for i := range v {
		v[i] = expo(clamp(v[i]), t.Expo[i]) * t.Rate[i]
	}
	switch t.Mix {
	case MixAileronRudder:
		v[2] += t.Amount * v[0]
	case MixRudderAileron:
		v[0] += t.Amount * v[2]
	case MixThrottleElevator:
		v[1] += t.Amount * u.Throttle
	}
	for i := range v {
		v[i] = clamp(v[i] + t.Trim[i])
	}
	return Command{v[0], v[1], v[2], max(0, min(1, u.Throttle))}
}

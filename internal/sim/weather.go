package sim

import "math"

// Weather uses the meteorological direction wind comes FROM, clockwise
// from north. Speed and peak perturbation amplitudes are in m/s. Veer is
// the peak swing of the direction in degrees, over tens of seconds.
type Weather struct {
	Speed, From, Gust, Turbulence, Veer float64
	Seed                                uint64
}

// WindAt is a repeatable, spatially uniform practice wind. The long
// fluctuations are along the mean direction. Faster fluctuations act
// independently in all three axes. Tick zero is the start of each flight.
func (w Weather) WindAt(tick uint64) Vec {
	if w.Speed == 0 && w.Gust == 0 && w.Turbulence == 0 {
		return Vec{}
	}
	angle := w.From * math.Pi / 180
	speed := w.Speed
	var noise Vec
	if w.Gust != 0 || w.Turbulence != 0 || w.Veer != 0 {
		t := float64(tick) / Hz
		phase := float64(w.Seed%65536) * 2 * math.Pi / 65536
		wave := func(a, b, offset float64) float64 {
			return .65*math.Sin(a*t+phase+offset) + .35*math.Sin(b*t-2*phase+offset)
		}
		angle += w.Veer * math.Pi / 180 * wave(.083, .197, 1.3)
		speed = max(0., speed+w.Gust*wave(.79, 1.73, 0))
		noise = Vec{wave(4.7, 9.8, .6), wave(6.3, 12.7, 2.9), wave(5.2, 15.1, 4.1)}.Scale(w.Turbulence)
	}
	return Vec{X: -speed * math.Cos(angle), Y: -speed * math.Sin(angle)}.Add(noise)
}

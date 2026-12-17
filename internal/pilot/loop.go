// Package pilot runs the fixed-tick flyby independently of the renderer.
package pilot

import (
	"example.com/rcsim/internal/aircraft"
	"example.com/rcsim/internal/field"
	"example.com/rcsim/internal/input"
	"example.com/rcsim/internal/replay"
	"example.com/rcsim/internal/sim"
	"math"
)

type Source interface {
	Command(tick uint64) input.Command
}
type Script struct{ Trim sim.Controls }

func (s Script) Command(tick uint64) input.Command {
	u := sim.Maneuver(s.Trim, (float64(tick)+.5)/sim.Hz)
	return input.Command(u)
}

type Live struct {
	Value input.Command
	Trim  float64
}

func (h Live) Command(uint64) input.Command { u := h.Value; u.Pitch += h.Trim; return u }

type Loop struct {
	Weather   sim.Weather
	trainer   sim.Trainer
	gear      sim.Gear
	history   *replay.Buffer
	HalfSpeed bool
	blend     int
	previous  sim.Controls
	Level     sim.Level
	Prev, Now sim.Flight
	Remainder float64
	Lag       bool
}

func (l *Loop) Reset() {
	l.Now = l.Level.Flight
	l.Now.Velocity = l.Now.Velocity.Add(l.Weather.WindAt(0))
	l.Now.Position = sim.Vec{X: -26, Y: 22, Z: -3.4}
	if l.gear.Site == field.Alpine {
		l.Now.Position = sim.Vec{X: -24, Y: 55, Z: -9}
		// Crab into the wind to track along the crest at release.
		w := l.Weather.WindAt(0)
		u := l.Level.Flight.Velocity.X
		yaw := math.Asin(max(-.85, min(.85, -w.Y/u)))
		s, c := math.Sincos(yaw * .5)
		q := l.Now.Attitude
		l.Now.Attitude = sim.Quaternion{W: c * q.W, X: -s * q.Y, Y: c * q.Y, Z: s * q.W}
		l.Now.Velocity.X = w.X + u*math.Cos(yaw)
		l.Now.Velocity.Y = w.Y + u*math.Sin(yaw)
		l.Now.Servo.Throttle = 0
		l.Now.Velocity.Z -= sim.RidgeLift(l.Now.Position, w)
	}
	l.restart()
}
func (l *Loop) Runway() {
	if l.gear.Site == field.Alpine {
		l.Reset()
		return
	}
	l.Now = sim.Flight{State: l.gear.RunwayState()}
	l.Now.Position.X, l.Now.Position.Y = -45, 22
	l.restart()
}
func (l *Loop) Approach() {
	l.Now = l.Level.Flight
	l.Now.Position = sim.Vec{X: -90, Y: 22, Z: -4}
	if l.gear.Site == field.Alpine {
		l.Now.Position.Y = -20
	}
	l.Now.Velocity.Z = .85
	l.Now.Velocity = l.Now.Velocity.Add(l.Weather.WindAt(0))
	angle := (sim.Alpha(l.Level.Flight.State) - math.Atan2(.85, 12)) / 2
	l.Now.Attitude = sim.Quaternion{W: math.Cos(angle), Y: math.Sin(angle)}
	l.Now.Servo.Throttle = .2
	l.restart()
}
func (l *Loop) restart() {
	l.blend = 0
	l.Pause()
	l.history.Reset(l.Now)
}
func (l *Loop) Ground() sim.Ground      { return l.gear.Contact(l.Now) }
func (l *Loop) Range() (uint64, uint64) { return l.history.Range() }
func (l *Loop) Seek(tick uint64) error {
	f, last, err := l.history.Seek(tick, l.trainer)
	if err != nil {
		return err
	}
	if _, end := l.Range(); end > 0 {
		l.Weather = l.history.WeatherAt(tick)
	}
	l.Now = f

	l.previous = last
	l.blend = sim.Hz / 5
	l.Pause()
	return nil
}
func (l *Loop) Back(seconds uint64) error {
	first, _ := l.Range()
	return l.Seek(l.Now.Tick - min(l.Now.Tick-first, seconds*sim.Hz))
}
func (l *Loop) blendCommand(cmd sim.Controls) sim.Controls {
	if l.blend == 0 {
		return cmd
	}
	k := float64(l.blend) / float64(sim.Hz/5)
	p := l.previous
	return sim.Controls{Roll: k*p.Roll + (1-k)*cmd.Roll, Pitch: k*p.Pitch + (1-k)*cmd.Pitch, Yaw: k*p.Yaw + (1-k)*cmd.Yaw, Throttle: k*p.Throttle + (1-k)*cmd.Throttle}
}
func (l *Loop) Pause() { l.Prev = l.Now; l.Remainder = 0; l.Lag = false }
func (l *Loop) Frame(seconds float64, source Source) error {
	if l.Now.Crashed {
		return nil
	}
	if l.HalfSpeed {
		seconds *= .5
	}
	l.Remainder += seconds * sim.Hz
	count := int(l.Remainder + 1e-9)
	l.Lag = count > 16
	if l.Lag {
		l.Remainder = 16
		count = 16
	}
	for range count {
		l.Prev = l.Now
		u := sim.Controls(source.Command(l.Now.Tick))
		if _, live := source.(Live); live {
			u = l.blendCommand(u)
		}
		if err := l.trainer.Step(&l.Now, u, l.Weather.WindAt(l.Now.Tick), sim.Hz); err != nil {
			return err
		}
		l.history.RecordWeather(l.Now, u, l.Weather)
		if l.blend > 0 {
			l.blend--
		}
		if l.Now.Crashed {
			l.Pause()
			break
		}
		l.Remainder = max(0, l.Remainder-1)
	}
	return nil
}
func (l *Loop) Snapshot() sim.State {
	a, b, k := l.Prev.State, l.Now.State, l.Remainder
	a.Position = a.Position.Scale(1 - k).Add(b.Position.Scale(k))
	p, q := a.Attitude, b.Attitude
	if p.W*q.W+p.X*q.X+p.Y*q.Y+p.Z*q.Z < 0 {
		q = sim.Quaternion{W: -q.W, X: -q.X, Y: -q.Y, Z: -q.Z}
	}
	w, x, y, z := (1-k)*p.W+k*q.W, (1-k)*p.X+k*q.X, (1-k)*p.Y+k*q.Y, (1-k)*p.Z+k*q.Z
	n := math.Sqrt(w*w + x*x + y*y + z*z)
	a.Attitude = sim.Quaternion{W: w / n, X: x / n, Y: y / n, Z: z / n}
	return a
}
func New() (Loop, error) { return NewWithGear(sim.GrassGear()) }
func NewWithGear(gear sim.Gear) (Loop, error) {
	return NewProfile(gear, false)
}
func NewProfile(gear sim.Gear, pt60 bool) (Loop, error) {
	if pt60 {
		return NewAircraft(gear, "pt60")
	}
	return NewAircraft(gear, "trainer")
}
func NewAircraft(gear sim.Gear, id string) (Loop, error) {
	if err := gear.Validate(); err != nil {
		return Loop{}, err
	}
	m, hash, err := aircraft.Profile(id)
	if err != nil {
		return Loop{}, err
	}
	a, err := sim.NewTrainer(m, 6, true)
	if err != nil {
		return Loop{}, err
	}
	gear = gear.ForAircraft(m.Source)
	a = a.WithGear(gear)
	var l sim.Level
	if gear.Site == field.Alpine {
		speed := 12.
		if id == "meadow" {
			speed = 10
		}
		l, err = a.GlideTrim(speed)
	} else {
		l, err = a.LevelTrim(12)
	}
	if err != nil {
		return Loop{}, err
	}

	run := Loop{trainer: a, gear: gear, Level: l, history: replay.New(hash, gear, l.Flight)}
	run.Reset()
	return run, nil
}
func (l *Loop) Aircraft() aircraft.Model { return l.trainer.Aircraft() }

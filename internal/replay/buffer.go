// Package replay keeps applied tick commands and one-second flight checkpoints.
package replay

import (
	"errors"

	"example.com/rcsim/internal/sim"
)

const Window = 30 * sim.Hz

type Header struct {
	Format, Rate int
	AircraftHash [32]byte
	Gear         sim.Gear
	WindSeed     uint64 // zero denotes the calm field
}
type checkpoint struct {
	flight sim.Flight
	last   sim.Controls
}

type Buffer struct {
	Header     Header
	first, end uint64
	// Retain the partial second before first so the earliest tick is seekable.
	commands    [Window + sim.Hz]sim.Controls
	weather     [Window + sim.Hz]sim.Weather
	checkpoints [32]checkpoint
}

func New(hash [32]byte, gear sim.Gear, initial sim.Flight) *Buffer {
	b := &Buffer{Header: Header{Format: 1, Rate: sim.Hz, AircraftHash: hash, Gear: gear}}
	b.Reset(initial)
	return b
}
func (b *Buffer) Reset(initial sim.Flight) {
	b.first, b.end = 0, 0
	b.Header.WindSeed = 0
	b.weather[0] = sim.Weather{}
	b.checkpoints[0] = checkpoint{flight: initial}
}
func (b *Buffer) Range() (uint64, uint64) { return b.first, b.end }
func (b *Buffer) Record(after sim.Flight, cmd sim.Controls) {
	b.RecordWeather(after, cmd, sim.Weather{})
}

// WeatherAt returns the conditions used to arrive at a retained tick.
func (b *Buffer) WeatherAt(tick uint64) sim.Weather {
	if tick == 0 {
		return b.weather[0]
	}
	return b.weather[(tick-1)%uint64(len(b.weather))]
}
func (b *Buffer) RecordWeather(after sim.Flight, cmd sim.Controls, w sim.Weather) {
	if after.Tick == 1 {
		b.Header.WindSeed = w.Seed
	}
	b.weather[(after.Tick-1)%uint64(len(b.weather))] = w
	// Recording from a restored tick replaces the abandoned future.
	b.end = after.Tick
	b.commands[(b.end-1)%uint64(len(b.commands))] = cmd
	if b.end%sim.Hz == 0 {
		b.checkpoints[b.end/sim.Hz%uint64(len(b.checkpoints))] = checkpoint{after, cmd}
	}
	if b.end > b.first+Window {
		b.first = b.end - Window
	}
}
func (b *Buffer) Seek(tick uint64, t sim.Trainer) (sim.Flight, sim.Controls, error) {
	if tick < b.first || tick > b.end {
		return sim.Flight{}, sim.Controls{}, errors.New("tick outside retained history")
	}
	cp := b.checkpoints[tick/sim.Hz%uint64(len(b.checkpoints))]
	for cp.flight.Tick < tick {
		cp.last = b.commands[cp.flight.Tick%uint64(len(b.commands))]
		if err := t.Step(&cp.flight, cp.last, b.WeatherAt(cp.flight.Tick+1).WindAt(cp.flight.Tick), sim.Hz); err != nil {
			return sim.Flight{}, sim.Controls{}, err
		}
	}
	return cp.flight, cp.last, nil
}

package replay

import (
	"example.com/rcsim/internal/aircraft"
	"example.com/rcsim/internal/sim"
	"testing"
)

func TestWindowWrap(t *testing.T) {
	m, err := aircraft.Default()
	if err != nil {
		t.Fatal(err)
	}
	a, err := sim.NewTrainer(m, 6, true)
	if err != nil {
		t.Fatal(err)
	}
	l, err := a.LevelTrim(12)
	if err != nil {
		t.Fatal(err)
	}
	f := l.Flight
	b := New(aircraft.FixtureHash(), sim.GrassGear(), f)
	if b.Header.Rate != 250 || b.Header.Format != 1 || b.Header.AircraftHash == [32]byte{} || b.Header.WindSeed != 0 {
		t.Fatal(b.Header)
	}
	var earliest sim.Flight
	for i := 1; i <= Window*2+249; i++ {
		if err := a.Step(&f, l.Command, sim.Vec{}, sim.Hz); err != nil {
			t.Fatal(err)
		}
		b.Record(f, l.Command)
		if i == Window+249 {
			earliest = f
		}
	}
	got, _, err := b.Seek(earliest.Tick, a)
	if err != nil || got != earliest {
		t.Fatal("partial second lost", err)
	}
}

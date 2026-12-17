package main

import (
	"example.com/rcsim/internal/field"
	"example.com/rcsim/internal/pilot"
	"example.com/rcsim/internal/sim"
	"kaijuengine.com/matrix"
	"kaijuengine.com/rendering"
	"math"
	"testing"
)

func TestLakeWakeCircuit(t *testing.T) {
	gear := sim.GrassGear()
	gear.Site = field.Lake
	l, err := pilot.NewAircraft(gear, "cub")
	if err != nil {
		t.Fatal(err)
	}
	l.Runway()
	w := floatWake{verts: make([]rendering.Vertex, 8*(wakeBands*wakeCount+sprayCount*wakeHz))}
	var departure, arrival bool
	for i := range 60 * 60 {
		if err := l.Frame(1./60, pilot.Circuit{Loop: &l}); err != nil || l.Now.Crashed {
			t.Fatal(err, i)
		}
		time := l.Now.Seconds()
		row := wakeSource(time, l.Now.State, l.Ground())
		w.advance(row)
		if row.points[0].strength > .55 && row.points[1].strength > .55 && (i < 300 && !departure || i > 1800 && !arrival) {
			n := w.build(time, matrix.Vec3{0, 1.65, 0}, matrix.Vec3{})
			if n == 0 {
				t.Fatal("no foam", time)
			}
			if i < 300 {
				departure = true
			} else {
				arrival = true
			}
			t.Log(time, l.Now.Velocity, row.points[0], n)
			for _, v := range w.verts[:n] {
				if math.IsNaN(float64(v.Position.Length())) {
					t.Fatal("invalid wake")
				}
			}
		}
		if i == 900 && w.build(time, matrix.Vec3{}, matrix.Vec3{}) != 0 {
			t.Fatal("wake stayed after liftoff")
		}
	}
	if !departure || !arrival {
		t.Fatal(departure, arrival)
	}
}

func TestFloatWakeSingleContact(t *testing.T) {
	var w floatWake
	g := sim.Ground{}
	g.Wheels[1] = sim.Contact{Compression: .02, VerticalSpeed: 1}
	s := sim.State{Velocity: sim.Vec{X: 8}, Attitude: sim.Quaternion{W: 1}}
	p := wakeSource(0, s, g)
	if p.points[0].strength == 0 || p.points[1].strength != 0 {
		t.Fatal(p)
	}
	w.advance(p)
	w.advance(p)
	if w.count != 1 {
		t.Fatal("emitted while paused")
	}
	w.advance(wakeRow{born: .1})
	w.advance(wakeRow{born: .01})
	if w.count != 1 {
		t.Fatal("rewind retained foam")
	}
	if wakeSource(0, sim.State{}, sim.Ground{}).points[0].strength != 0 {
		t.Fatal("parked wake")
	}
}

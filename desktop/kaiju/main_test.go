package main

import (
	"example.com/rcsim/internal/input"
	"math"
	"strings"
	"testing"
	"time"

	"example.com/rcsim/internal/pilot"
	"example.com/rcsim/internal/sim"
	"kaijuengine.com/engine/assets"
	"kaijuengine.com/matrix"
)

func TestContent(t *testing.T) {
	g := game{content: "../../bin/kaiju/game_content"}
	db, err := g.ContentDatabase()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, name := range []string{assets.MaterialDefinitionBasic, assets.TextureSquare, "basic.vert.spv", "basic.frag.spv", "OpenSans-Regular.bin"} {
		b, err := db.Read(name)
		if err != nil || len(b) == 0 {
			t.Fatalf("asset %q: %v", name, err)
		}
	}
}

func TestRenderAxes(t *testing.T) {
	l, err := pilot.New()
	if err != nil {
		t.Fatal(err)
	}
	check := func(q sim.Quaternion) {
		m := matrix.Mat4Identity()
		m.Rotate(attitude(q))
		for _, v := range []sim.Vec{{X: 1}, {Y: 1}, {Z: 1}} {
			got, want := m.TransformPoint(world(v)), world(q.Rotate(v))
			if got.Subtract(want).Length() > 1e-5 {
				t.Fatalf("tick %d q %v axis %v got %v want %v", l.Now.Tick, q, v, got, want)
			}
		}
	}
	a := math.Sqrt(.5)
	for _, q := range []sim.Quaternion{{W: a, X: a}, {W: a, Y: a}, {W: a, Z: a}, {W: .5, X: .5, Y: .5, Z: .5}} {
		check(q)
	}
	for range 1250 {
		if err := l.Frame(.004, pilot.Script{Trim: l.Level.Command}); err != nil {
			t.Fatal(err)
		}
		check(l.Now.Attitude)
	}
}

func TestProjection(t *testing.T) {
	for _, aspect := range []float64{16. / 9, 4. / 3, 1} {
		v := verticalFOV(45, aspect)
		if math.Abs(360/math.Pi*math.Atan(aspect*math.Tan(float64(v)*math.Pi/360))-45) > 1e-5 {
			t.Fatal(v)
		}
	}
}

func TestRadio(t *testing.T) {
	r := receiver{}
	now := time.UnixMilli(5000)
	s := input.Sample{Connected: true, UnixMillis: 5000, Command: input.Command{Roll: .7}}
	r.publish(s)
	r.poll(now)
	if u, ok := r.poll(now); !ok || u != s.Command {
		t.Fatal(u, ok)
	}
	r.publish(input.Sample{})
	r.publish(s)
	if _, ok := r.poll(now); ok {
		t.Fatal("missed disconnect")
	}
	if _, ok := r.poll(now.Add(201 * time.Millisecond)); ok {
		t.Fatal("accepted stale input")
	}
	r.read(strings.NewReader("{}"))
	if _, ok := r.poll(now); ok {
		t.Fatal("pipe closure")
	}
}

func TestTemporalPilotView(t *testing.T) {
	var g game
	if g.useTemporalAA(45) {
		t.Fatal("temporal AA should be opt-in")
	}
	g.taa = true
	if !g.useTemporalAA(45) || g.useTemporalAA(44) {
		t.Fatal("unstable projection")
	}
	for _, flag := range []*bool{&g.aa, &g.assist, &g.closeUp, &g.rear} {
		*flag = true
		if g.useTemporalAA(45) {
			t.Fatal("incompatible view")
		}
		*flag = false
	}
}

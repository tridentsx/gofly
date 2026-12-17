package main

import (
	"math"
	"strings"
	"testing"

	"example.com/rcsim/internal/pilot"
	"example.com/rcsim/internal/sim"
	"kaijuengine.com/engine"
	"kaijuengine.com/matrix"
	"kaijuengine.com/registry/shader_data_registry"
)

func TestParkedControls(t *testing.T) {
	for _, pt := range []bool{false, true} {
		l, err := pilot.NewProfile(sim.GrassGear(), pt)
		if err != nil {
			t.Fatal(err)
		}
		l.Runway()
		g := game{flight: l, checkControls: true}
		m := l.Aircraft()
		model := trainerSkin(m)
		p := &g.moving
		p.axes = [4]matrix.Vec3{model.ailerons[0].axis, model.ailerons[1].axis, {1, 0, 0}, {0, 1, 0}}
		for i := range p.axes {
			p.hinges[i] = engine.NewEntity(nil)
			p.shadowHinges[i] = engine.NewEntity(nil)
		}
		p.rotor = engine.NewEntity(nil)
		p.blades = &shader_data_registry.ShaderDataUnlit{}
		p.disc = &shader_data_registry.ShaderDataUnlit{}
		for group, name := range []string{"AILERONS", "ELEVATOR", "RUDDER"} {
			for _, sign := range []float32{1, -1} {
				g.checkTime = float64(group)*5 + 1.25
				if sign < 0 {
					g.checkTime += 2.5
				}
				g.animate()
				if g.checkName != name || g.flight.Now != l.Now || g.displayedServo.Throttle != 0 {
					t.Fatal(name, g.checkName)
				}
				for i, h := range p.hinges {
					v := h.Transform.WorldMatrix().TransformPoint(matrix.Vec3{0, 0, 1})
					if h.Transform.Rotation() != p.shadowHinges[i].Transform.Rotation() {
						t.Fatal("shadow mismatch")
					}
					active := group == 0 && i < 2 || i == group+1 && group > 0
					if !active {
						if v != (matrix.Vec3{0, 0, 1}) {
							t.Fatal("other control moved", name, i)
						}
						continue
					}
					delta := v[1]
					if i == sim.Left {
						delta = -delta
					}
					if i == sim.Fin {
						delta = v[0]
					}
					if delta*sign < .15 {
						t.Fatal("incorrect travel", name, i, v)
					}
				}
				if pt && group == 0 && sign > 0 {
					text := surfaceReadout(g.displayedServo, m.AileronDown)
					if !strings.Contains(text, "L AIL 12.0 DN") || !strings.Contains(text, "R AIL 17.0 UP") {
						t.Fatal(text)
					}
				}
			}
		}
	}
}

func TestInspectionView(t *testing.T) {
	s := sim.State{Attitude: sim.Quaternion{W: 1}}
	for _, tail := range []bool{false, true} {
		eye, aim, up, fov := inspectionView(s, tail, 16./9)
		if eye[2] <= aim[2] || up[1] != 1 || math.IsNaN(fov) || fov < 20 || fov > 65 {
			t.Fatal(eye, aim, up, fov)
		}
	}
}

func TestRadioPreview(t *testing.T) {
	l, err := pilot.NewProfile(sim.GrassGear(), true)
	if err != nil {
		t.Fatal(err)
	}
	g := game{flight: l, radio: &receiver{}, rear: true, signal: true}
	g.gate.Paused = true
	g.sticks.Roll, g.sticks.Pitch, g.sticks.Yaw, g.sticks.Throttle = 1, 1, -1, 1
	g.flight.Level.Command.Pitch = .1
	m := l.Aircraft()
	if !g.previewRadio() || g.previewSurfaces() != (sim.Controls{Roll: m.Wing.Limit, Pitch: m.Tail.Limit, Yaw: -m.Fin.Limit}) {
		t.Fatal("incorrect preview", g.previewSurfaces())
	}
	for _, flag := range []*bool{&g.signal, &g.rear, &g.gate.Paused, &g.flight.Now.Crashed, &g.menu.open} {
		*flag = !*flag
		if g.previewRadio() {
			t.Fatal("preview still active")
		}
		*flag = !*flag
	}
}

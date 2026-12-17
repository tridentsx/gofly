package main

import (
	"math"
	"testing"

	"example.com/rcsim/internal/aircraft"
	"example.com/rcsim/internal/sim"
	"kaijuengine.com/matrix"
	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/textures"
)

func TestHinges(t *testing.T) {
	m, err := aircraft.PT60()
	if err != nil {
		t.Fatal(err)
	}
	model := trainerSkin(m)
	axes := [4]matrix.Vec3{model.ailerons[0].axis, model.ailerons[1].axis, {1, 0, 0}, {0, 1, 0}}
	for _, f := range model.ailerons {
		if len(f.indices) == 0 {
			t.Fatal("missing aileron")
		}
	}
	for _, sign := range []float64{1, -1} {
		u := sim.Controls{Roll: sign * m.Wing.Limit, Pitch: sign * m.Tail.Limit, Yaw: sign * m.Fin.Limit}
		rotations := surfaceRotations(u, m.AileronDown, axes)
		var edge [4]matrix.Vec3
		for i, r := range rotations {
			mat := matrix.Mat4Identity()
			mat.Rotate(r)
			edge[i] = mat.TransformPoint(matrix.Vec3{0, 0, 1})
			if mat.TransformPoint(axes[i]).Subtract(axes[i]).Length() > 1e-5 {
				t.Fatalf("hinge %d moved", i)
			}
		}
		up, down := edge[sim.Right][1], edge[sim.Left][1]
		if sign < 0 {
			up, down = down, up
		}
		if !(up > 0 && down < 0 && math.Abs(float64(-down/up)-5./7) < .005) {
			t.Fatal("aileron differential", edge)
		}
		if float64(edge[sim.Stabilizer][1])*sign <= 0 || float64(edge[sim.Fin][0])*sign <= 0 {
			t.Fatal("tail direction", edge)
		}
	}
}

func TestPropeller(t *testing.T) {
	blades, disc := propeller(.1524)
	for _, mesh := range []skin{blades, disc} {
		var maxRadius float32
		for _, v := range mesh.verts {
			maxRadius = max(maxRadius, v.Position.Length())
			if v.Color[3] < 0 || v.Color[3] > 1 {
				t.Fatal("invalid opacity")
			}
		}
		if math.Abs(float64(maxRadius)-.1524) > .0003 {
			t.Fatal(maxRadius)
		}
	}
}

func TestRunway(t *testing.T) {
	p := runwayPixels()
	at := func(x, y float64) byte { return p[4*(int(y*texelsPerMetre)*runwayWidth+int(x*texelsPerMetre))] }
	if at(5, 3) != 255 || at(5, 6) > 50 || at(.2, 60) != 255 || at(1.5, 117) != 255 {
		t.Fatal("runway markings misplaced")
	}
	if edge := at(5.07, 3); edge <= 50 || edge >= 255 {
		t.Fatal("no partial coverage", edge)
	}
	tex, err := rendering.NewTextureFromMemory("gofly-runway", p, runwayWidth, runwayLength, textures.TextureFilterLinear)
	if err != nil || tex.Width != runwayWidth || tex.Height != runwayLength {
		t.Fatal("invalid runway texture", err)
	}
}

func TestShapedTailSurfaces(t *testing.T) {
	for _, id := range []string{"cub", "cessna"} {
		t.Run(id, func(t *testing.T) { testShapedSurfaces(t, id) })
	}
}
func testShapedSurfaces(t *testing.T, id string) {
	m, _, err := aircraft.Profile(id)
	if err != nil {
		t.Fatal(err)
	}
	model := trainerSkin(m)
	surfaces := [4]hingedSkin{model.ailerons[0], model.ailerons[1], model.tailControls[0], model.tailControls[1]}
	var axes [4]matrix.Vec3
	for i, f := range surfaces {
		if len(f.verts) == 0 || math.Abs(float64(f.axis.Length())-1) > .001 {
			t.Fatal(i)
		}
		axes[i] = f.axis
	}
	for _, sign := range []float64{-1, 1} {
		rotations := surfaceRotations(sim.Controls{Roll: sign * m.Wing.Limit, Pitch: sign * m.Tail.Limit, Yaw: sign * m.Fin.Limit}, m.AileronDown, axes)
		for i, f := range surfaces {
			mat := matrix.Mat4Identity()
			mat.Rotate(rotations[i])
			var edge matrix.Vec3
			for _, v := range f.verts {
				if v.Position[2] > edge[2] {
					edge = v.Position
				}
			}
			delta := mat.TransformPoint(edge).Subtract(edge)
			travel := delta[1]
			if i == sim.Left {
				travel = -travel
			}
			if i == sim.Fin {
				travel = delta[0]
			}
			if float64(travel)*sign < .005 {
				t.Fatal(i, sign, delta)
			}
		}
	}
}

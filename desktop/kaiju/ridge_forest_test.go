package main

import (
	"example.com/rcsim/internal/field"
	"kaijuengine.com/matrix"
	"kaijuengine.com/rendering"
	"testing"
)

func TestPineBudget(t *testing.T) {
	var s skin
	for i, p := range field.Pines {
		before := len(s.verts)
		addPine(&s, nil, p, i)
		top := float32(p.Base + p.H)
		maxY := float32(0)
		for _, v := range s.verts[before:] {
			maxY = max(maxY, v.Position[1])
		}
		if maxY < top-.001 || maxY > top+.001 {
			t.Fatal(i, maxY, top)
		}
	}
	for i := 0; i < len(s.indices); i += 3 {
		a, b, c := s.verts[s.indices[i]], s.verts[s.indices[i+1]], s.verts[s.indices[i+2]]
		if b.Position.Subtract(a.Position).Cross(c.Position.Subtract(a.Position)).Dot(a.Normal) <= 0 {
			t.Fatal("bad winding", i)
		}
	}
	t.Log(len(field.Pines), "trees", len(s.verts), "vertices", len(s.indices)/3, "triangles")
	if len(s.verts) > len(field.Pines)*72 {
		t.Fatal("exceeds original forest vertex count")
	}
}

func TestPineInstances(t *testing.T) {
	var batches pineBatches
	var trunks skin
	for i, p := range field.Pines {
		addPine(&trunks, &batches, p, i)
		group := batches.crowns[treeVariant(p, i)]
		m := group[len(group)-1]
		base := m.TransformPoint(matrix.Vec3{})
		top := m.TransformPoint(matrix.Vec3Up())
		if base[0] != float32(p.X) || base[2] != float32(p.Z) || matrix.Abs(top[1]-float32(p.Base+p.H)) > .001 {
			t.Fatal(i, base, top)
		}
	}
	if len(trunks.indices) != 0 {
		t.Fatal("unexpected solid geometry among masked trees")
	}
	trunk := pineTrunk()
	if _, err := rendering.NewStaticInstances(rendering.NewMesh("trunk", trunk.verts, trunk.indices), batches.trunks); err != nil {
		t.Fatal(err)
	}
	t.Log(len(batches.trunks), "instanced trunks")
	pixels := pineAtlas()
	total := 0
	for k, models := range batches.crowns {
		for tier, d := range pineTiers {
			s := pineCrown(pixels, k, tier)
			if len(s.indices) != 12*d.rows {
				t.Fatal(k, tier)
			}
			for _, v := range s.verts {
				p := v.Position
				if p[1] < 0 || p[1] > 1 || matrix.Abs(p[0]) > 1 || matrix.Abs(p[2]) > 1 {
					t.Fatal(p)
				}
			}
			if _, err := rendering.NewStaticInstanceLOD(rendering.NewMesh("pine", s.verts, s.indices), models, pineBounds, d.minPixels, d.maxPixels); err != nil {
				t.Fatal(err)
			}
		}
		t.Log(k, len(models), "trees")
		total += len(models)
	}
	if total != len(field.Pines) || pineTiers[0].maxPixels != pineTiers[1].minPixels {
		t.Fatal(total, pineTiers)
	}
}

func TestPineCoverage(t *testing.T) {
	pixels := pineAtlas()
	for _, d := range pineTiers {
		var area float32
		for k := range pineVariants {
			widths := pineSpans(pixels, k, d.rows)
			for i := range d.rows {
				area += (widths[i] + widths[i+1]) * .5
			}
			for y := range pineH {
				row := (pineH - 1 - y) * d.rows / pineH
				for x := range pineW {
					offset := ((k/4*pineH+y)*atlasWidth + k%4*pineW + x) * 4
					if pixels[offset+3] != 0 && matrix.Abs(float32(x)-127.5) > 128*min(widths[row], widths[row+1]) {
						t.Fatal("clipped pine", k, x, y)
					}
				}
			}
		}
		fraction := area / float32(d.rows*pineVariants)
		if fraction >= 1 || fraction <= 0 {
			t.Fatal(fraction)
		}
		t.Logf("%d rows, %.1f%% of rectangular texture area", d.rows, 100*fraction)
	}
}

func TestPineTrunkBelowCrown(t *testing.T) {
	pixels := pineAtlas()
	for k := range pineVariants {
		foot := pineFoot(k)
		for y := 12; y < foot-5; y++ {
			i := ((k/4*pineH+y)*atlasWidth + k%4*pineW + 128) * 4
			if pixels[i+3] != 255 || (pixels[i] == 86 && pixels[i+1] == 68 && pixels[i+2] == 45) {
				t.Fatalf("exposed leader in pine %d at row %d", k, y)
			}
		}
	}
}

func TestCrownDoesNotTwist(t *testing.T) {
	pixels := pineAtlas()
	for k := range pineVariants {
		for tier, d := range pineTiers {
			s := pineCrown(pixels, k, tier)
			{
				for _, edge := range []int{0, 2} {
					start := edge
					axis := s.verts[start+3*(d.rows/2)].Position
					for row := 0; row <= d.rows; row++ {
						v := s.verts[start+3*row].Position
						if matrix.Abs(axis[0]*v[2]-axis[2]*v[0]) > 1e-5 {
							t.Fatalf("tree %d tier %d twists at row %d", k, tier, row)
						}
					}
				}
			}
		}
		shades := map[byte]bool{}
		for y := pineFoot(k) + 12; y < 508; y++ {
			i := 4 * ((k/4*pineH+y)*atlasWidth + k%4*pineW + 128)
			if pixels[i+3] != 255 {
				t.Fatalf("broken stem %d at row %d", k, y)
			}
			// Drooping boughs can cross the upper part of the exposed stem.
			if pixels[i] <= pixels[i+1] {
				continue
			}
			if pixels[i+1] <= pixels[i+2] {
				t.Fatalf("missing bark %d row %d", k, y)
			}
			shades[pixels[i]] = true
		}
		if len(shades) < 5 {
			t.Fatalf("flat bark %d", k)
		}
	}
}

func TestCrownPilotProjection(t *testing.T) {
	var batches pineBatches
	for i, p := range field.Pines {
		addPine(&skin{}, &batches, p, i)
	}
	pixels := pineAtlas()
	for k, models := range batches.crowns {
		for tier, d := range pineTiers {
			s := pineCrown(pixels, k, tier)
			for row := 0; row <= d.rows; row++ {
				i := row*3 + 1
				if s.verts[i].Normal != (matrix.Vec3{0, .6, 1}).Normal() {
					t.Fatal("lighting seam", k, tier)
				}
				for _, m := range models {
					a := m.TransformPoint(s.verts[i].Position)
					for _, edge := range []int{i - 1, i + 1} {
						b := m.TransformPoint(s.verts[edge].Position)
						view := a.Add(b)
						view[1] = 0
						if matrix.Abs(b.Subtract(a).Normal().Dot(view.Normal())) > .6 {
							t.Fatalf("edge-on card on tree %d tier %d at %v", k, tier, a)
						}
					}
				}
			}
		}
	}
}

package main

import (
	"example.com/rcsim/internal/field"
	"math"
	"testing"
)

func TestTurfPattern(t *testing.T) {
	tile := make([]byte, 128*128*3)
	for i := range tile {
		tile[i] = byte(patchHash(i, 19))
	}
	var variation float64
	for y := 0; y < 1024; y += 19 {
		for x := 0; x < 768; x += 17 {
			v := turfDetail(tile, x, y)
			if v != turfDetail(tile, x+1024, y) || v != turfDetail(tile, x, y+1024) {
				t.Fatal("tile seam", x, y)
			}
			variation += math.Abs(v - turfDetail(tile, x+256, y))
		}
	}
	if variation < 100 {
		t.Fatal("source repeats every 256 pixels", variation)
	}
}
func TestHDGroundCoverage(t *testing.T) {
	land, _ := ridgeGeometry(true)
	var area float64
	for i := 0; i < len(land.indices); i += 3 {
		a, b, c := land.verts[land.indices[i]].Position, land.verts[land.indices[i+1]].Position, land.verts[land.indices[i+2]].Position
		dy := b.Subtract(a).Cross(c.Subtract(a))[1]
		if dy <= 0 {
			t.Fatal("bad ground triangle", i)
		}
		area += float64(dy) / 2
		if dy > 1 && a[0] >= apronLeft && a[0] < apronRight && a[2] >= -apronEnd && a[2] < apronEnd && i%6 == 0 {
			t.Fatal("overlapping coarse ground", a)
		}
	}
	if area != 4*field.Half*field.Half {
		t.Fatal("incorrect ground coverage", area)
	}
	for _, v := range land.verts[field.Size*field.Size:] {
		x, z := v.Position[0], v.Position[2]
		if v.Position[1] != -.025 || field.Height(float64(x), float64(z)) != 0 {
			t.Fatal("apron height", v.Position)
		}
		if int(x)%field.Step == 0 && int(z)%field.Step == 0 && (x == apronLeft || x == apronRight || z == apronEnd || z == -apronEnd) {
			coarse := land.verts[(int(z)+field.Half)/field.Step*field.Size+(int(x)+field.Half)/field.Step]
			if v.UV0 != coarse.UV0 || v.Color != coarse.Color {
				t.Fatal("edge seam", v.Position)
			}
		}
	}
}

// Compare the original row order with the new order using the terrain's
// northward cross section. Count nearer surfaces passing a depth test.
func TestPilotFirstRidges(t *testing.T) {
	land, _ := ridgeGeometry(true)
	const n = field.Size
	var original []uint32
	for j := 0; j < n-1; j++ {
		k := uint32(j*n + n/2)
		original = append(original, k, k+n, k+1, k+n+1, k+1, k+n)
	}
	sample := func(indices []uint32) ([1000]float64, int) {
		var depth [1000]float64
		writes := 0
		for i := 0; i < len(indices); i += 6 {
			a, b := land.verts[indices[i]].Position, land.verts[indices[i+1]].Position
			if a[0] != 0 || b[2] >= -150 {
				continue
			}
			lo, hi := float64(a[1]-1.65)/float64(-a[2]), float64(b[1]-1.65)/float64(-b[2])
			for j := range depth {
				slope := float64(j) / 5000
				if slope >= hi && slope < lo && (depth[j] == 0 || depth[j] > float64(-a[2])) {
					depth[j] = float64(-a[2])
					writes++
				}
			}
		}
		return depth, writes
	}
	before, old := sample(original)
	after, now := sample(land.indices)
	if before != after || now >= old {
		t.Fatal("north ridge depth changed or no reduction", old, now)
	}
	t.Logf("north ridge depth writes %d -> %d", old, now)
}

// Reconstruct the two original grids independently of the range layout.
func TestRidgeRangeLayout(t *testing.T) {
	land, _ := ridgeGeometry(true)
	const n = field.Size
	expected := make(map[[6]uint32]bool)
	cell := func(k, w uint32) { expected[[6]uint32{k, k + w, k + 1, k + w + 1, k + 1, k + w}] = true }
	for j := 0; j < n-1; j++ {
		for i := 0; i < n-1; i++ {
			x, z := i*field.Step-field.Half, j*field.Step-field.Half
			if x < apronLeft || x >= apronRight || z < -apronEnd || z >= apronEnd {
				cell(uint32(j*n+i), n)
			}
		}
	}
	const cols = apronRight - apronLeft + 1
	for j := 0; j < 2*apronEnd; j++ {
		for i := 0; i < cols-1; i++ {
			cell(uint32(n*n+j*cols+i), cols)
		}
	}
	for i := 0; i < len(land.indices); i += 6 {
		key := [6]uint32(land.indices[i : i+6])
		if !expected[key] {
			t.Fatal("unexpected or duplicate ground cell", key)
		}
		delete(expected, key)
	}
	if len(expected) != 0 {
		t.Fatal("missing ground cells", len(expected))
	}
	// Kaiju's 128-triangle leaves should be compact, even across the
	// fine/coarse boundary where a few partial blocks remain.
	compact, total := 0, 0
	for start := 0; start < len(land.indices); start += 384 {
		loX, loZ, hiX, hiZ := float32(field.Half), float32(field.Half), float32(-field.Half), float32(-field.Half)
		for _, idx := range land.indices[start:min(start+384, len(land.indices))] {
			v := land.verts[idx].Position
			loX, loZ = min(loX, v[0]), min(loZ, v[2])
			hiX, hiZ = max(hiX, v[0]), max(hiZ, v[2])
		}
		span := float32(8 * field.Step)
		if land.indices[start] >= n*n {
			span = 8
		}
		if hiX-loX <= span && hiZ-loZ <= span {
			compact++
		}
		total++
	}
	t.Logf("%d/%d compact leaves", compact, total)
	if compact*100 < 99*total {
		t.Fatal("poor spatial locality")
	}
}

func TestThatch(t *testing.T) {
	for x := 0; x < 1024; x += 13 {
		for y := 0; y < 1024; y += 17 {
			n := turfClumps(x, y)
			if n != turfClumps(x+1024, y) || n != turfClumps(x, y+1024) {
				t.Fatal("thatch seam", x, y)
			}
		}
	}
}

func TestRidgeStone(t *testing.T) {
	for _, hd := range []bool{false, true} {
		land, _ := ridgeGeometry(hd)
		peaks := 0
		for _, v := range land.verts[:field.Size*field.Size] {
			x, h, z := float64(v.Position[0]), float64(v.Position[1])+.025, float64(v.Position[2])
			if hd && h <= 20 && v.Color != groundTint(x, z) {
				t.Fatal("lowland changed", v.Position)
			}
			if h >= 92 {
				peaks++
				c := v.Color
				if c[0] <= c[1] || c[2] < .24 || c[3] != 1 {
					t.Fatal("summit tint", v.Position, c)
				}
			}
		}
		if peaks == 0 {
			t.Fatal("missing ridge")
		}
	}
}

func TestRidgeRelief(t *testing.T) {
	for _, bend := range []int{-1, 0, 1} {
		at := func(i, j int) float32 { return float32(65 + 2*i - j - bend*(i*i+j*j)) }
		r := ridgeRelief(at, 0, 0)
		if bend == 0 && r != 0 || bend != 0 && r*float64(bend) <= 0 {
			t.Fatal(bend, r)
		}
	}
}

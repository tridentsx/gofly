package main

import (
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"example.com/rcsim/internal/field"
	"example.com/rcsim/internal/sim"
	"kaijuengine.com/matrix"
	"kaijuengine.com/rendering"
)

func TestHDLighting(t *testing.T) {
	seen := map[matrix.Vec3]bool{}
	for _, sun := range sunTimes {
		p, err := hdLighting(sun, "", false, false)
		if err != nil || !p.Atmosphere.Enabled || !p.Reflections.Enabled || p.Cascades() < 1 || p.Sun()[1] >= 0 || seen[p.Sun()] {
			t.Fatal(sun, err, p.Sun())
		}
		seen[p.Sun()] = true
		// Reflect the incident beam across a level runway. Even at either
		// threshold the reflection should point away from the pilot.
		reflected := p.Sun()
		reflected[1] = -reflected[1]
		for _, z := range []float32{-60, 0, 60} {
			toPilot := matrix.Vec3{-22, 1.65, -z}.Normal()
			if reflected.Dot(toPilot) > .5 {
				t.Fatalf("%s reflection near pilot at %v", sun, z)
			}
		}
		if reflected[0] <= 0 {
			t.Fatalf("%s backlights runway", sun)
		}
		if p.Atmosphere.FogDensity != 0 || p.Atmosphere.Haze >= 1 || p.Contact != 0 || p.Skylight.ScreenStrength != 0 || p.Post.Exposure >= 1 {
			t.Fatal("clear air profile", sun)
		}
		photo, err := hdLighting(sun, "", false, true)
		if err != nil || photo.Sun() != p.Sun() || photo.Contact <= 0 || photo.Skylight.ScreenStrength <= 0 || photo.Skylight.Resolution <= p.Skylight.Resolution || photo.Post.AutoExposure || photo.Post.Bloom <= 0 {
			t.Fatal("photo lighting", sun, err)
		}
		mist, err := hdLighting(sun, "", true, false)
		if err != nil || mist.Atmosphere.FogStart < 120 || mist.Atmosphere.FogDensity <= 0 || mist.Sun() != p.Sun() {
			t.Fatal("mist profile", sun, err)
		}
	}
	if _, err := hdLighting("bad", "", false, false); err == nil {
		t.Fatal("unknown preset")
	}
	if _, err := bakeSky(filepath.Join(t.TempDir(), "missing.hdr")); err == nil {
		t.Fatal("missing sky")
	}
}
func TestLocalRidgePhotos(t *testing.T) {
	path := "../../bin/ridge-sky.hdr"
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Skip("optional photo inputs not prepared")
	}
	env, err := bakeSky(path)
	if err != nil || len(env) == 0 {
		t.Fatal("HDR", err)
	}
	if _, err := hdLighting("noon", env, false, false); err != nil {
		t.Fatal(err)
	}
	for name, size := range map[string]int{"grass": 128, "road": 768} {
		buf, err := os.ReadFile("../../bin/ridge-" + name + ".rgb")
		if err != nil || len(buf) != size*size*3 {
			t.Fatal(name, err)
		}
		if detail(buf, size, 0, 0) != detail(buf, size, 2*size-1, 2*size-1) {
			t.Fatal("edge seam")
		}
		if name == "grass" {
			turfMaps(buf)
		} else {
			asphaltMaps(buf)
		}
	}
}
func TestHDMaterials(t *testing.T) {
	for _, m := range []surfaceMaps{turfMaps(nil), asphaltMaps(nil)} {
		if len(m.color) != 4*m.w*m.h || len(m.normal) != len(m.color) || len(m.orm) != len(m.color) {
			t.Fatal("incomplete maps")
		}
		var variation bool
		for i := 0; i < len(m.normal); i += 4 {
			n := matrix.Vec3{}
			for j := range 3 {
				n[j] = (float32(m.normal[i+j]) - 128) / 127
			}
			if math.Abs(float64(n.Length())-1) > .02 || n[2] < 0 || m.orm[i+2] != 0 || m.color[i+3] != 255 {
				t.Fatal(i, n)
			}
			if m.w == runwayWidth && m.orm[i+1] < 230 {
				t.Fatal("glossy asphalt", i)
			}
			if n[0] > .02 {
				variation = true
			}
		}
		if !variation {
			t.Fatal("flat normal map")
		}
	}
}
func TestHDGrass(t *testing.T) {
	s := grassBlades()
	p := grassPatch{verts: s.verts, rest: slices.Clone(s.verts)}
	p.bend(sim.Vec{Y: 4}, 1)
	for i, v := range p.verts {
		if v.Position[0] >= 17 {
			t.Fatal("grass in runway")
		}
		if (i%3 == 2) != (p.rest[i].Position != v.Position) {
			t.Fatal("incorrect root or tip motion", i)
		}
	}
	p.bend(sim.Vec{}, 0)
	if !slices.Equal(p.verts, p.rest) {
		t.Fatal("wind drift")
	}
}
func TestHDSunSelection(t *testing.T) {
	g := game{}
	m, err := newFlightMenu(t.TempDir(), "pt60", "ridge-hd", sim.GrassGear(), sim.Weather{}, &g)
	if err != nil {
		t.Fatal(err)
	}
	m.row = 3
	m.change(-1)
	if err = m.prepare(&g); err != nil || g.sunTime != "evening" || g.field.name != "ridge-hd" {
		t.Fatal(err, g.sunTime, g.field.name)
	}
}

func TestSolidHDField(t *testing.T) {
	land, props := ridgeGeometry(true)
	var forest skin

	for i, p := range field.Pines {
		addPine(&forest, nil, p, i)
	}
	v, i := runwayGeometry()
	for name, s := range map[string]skin{"land": land, "clubhouse": props, "forest": forest, "bark": pineTrunk(), "strip": {v, i}, "shoulders": shoulders(), "grass": grassBlades()} {
		for _, idx := range s.indices {
			if a := s.verts[idx].Color[3]; a != 1 {
				t.Fatalf("%s vertex %d needs blending, alpha %v", name, idx, a)
			}
		}
	}
}

func TestStaticRidgeMeshes(t *testing.T) {
	land, _ := ridgeGeometry(true)
	var forest skin

	for i, p := range field.Pines {
		addPine(&forest, nil, p, i)
	}
	for key, s := range map[string]skin{"hd-land": land, "hd-solid-pines": forest} {
		mesh := rendering.NewMesh(key, s.verts, s.indices)
		for _, ranges := range []bool{false, true} {
			if _, err := staticFieldBatch(mesh, ranges); err != nil {
				t.Fatal(key, ranges, err)
			}
		}
		t.Log(key, len(s.indices)/3, "triangles")
	}
}

func TestPitsPlacement(t *testing.T) {
	var s skin
	ridgePits(&s)
	if len(s.indices) == 0 {
		t.Fatal("missing pit area")
	}
	for _, v := range s.verts {
		p := v.Position
		if p[0] >= -12 || p[1] > 2.1 || (p[2] >= 32 && p[2] <= 40) {
			t.Fatal("pit furniture in open area", p)
		}
	}
}

func TestPitModels(t *testing.T) {
	var props skin
	ridgePits(&props)
	sign, m := frequencySign()
	if len(m.color) != m.w*m.h*4 || len(sign.indices) != 6 {
		t.Fatal("missing board")
	}
	for i := 0; i < len(m.color); i += 4 {
		if m.color[i+3] != 255 || m.orm[i+2] != 0 || m.normal[i+2] != 255 {
			t.Fatal("invalid board material")
		}
	}
	for _, s := range []skin{props, sign} {
		for i := 0; i < len(s.indices); i += 3 {
			a, b, c := s.verts[s.indices[i]], s.verts[s.indices[i+1]], s.verts[s.indices[i+2]]
			if !(b.Position.Subtract(a.Position).Cross(c.Position.Subtract(a.Position)).Dot(a.Normal) > 0) {
				t.Fatalf("degenerate or reversed pit triangle %d", i/3)
			}
		}
	}
	if sign.verts[0].Normal[0] <= 0 {
		t.Fatal("sign faces away from pilot")
	}
}

func TestClubFinish(t *testing.T) {
	var whole, trim skin
	var finish clubFinish
	ridgeClub(&whole, nil)
	ridgeClub(&trim, &finish)
	finish.projectSiding()
	if len(finish.panes.indices) == 0 || len(finish.siding.indices) == 0 ||
		len(trim.indices)+len(finish.siding.indices)+len(finish.panes.indices) != len(whole.indices) {
		t.Fatal("clubhouse material split lost or duplicated faces")
	}
	s := finish.siding
	for i := 0; i < len(s.indices); i += 3 {
		a, b, c := s.verts[s.indices[i]].UV0, s.verts[s.indices[i+1]].UV0, s.verts[s.indices[i+2]].UV0
		if (b[0]-a[0])*(c[1]-a[1]) == (b[1]-a[1])*(c[0]-a[0]) {
			t.Fatalf("degenerate siding UVs on triangle %d", i/3)
		}
	}
	m := sidingMaps()
	for x := 0; x < m.w; x += 64 {
		face := 4 * (x + 25*m.w)
		joint := 4 * x
		if m.color[face] <= m.color[joint] || m.orm[face+1] >= m.orm[joint+1] || m.normal[face+1] == m.normal[joint+1] {
			t.Fatal("missing board relief or joint weathering", x)
		}
	}
}

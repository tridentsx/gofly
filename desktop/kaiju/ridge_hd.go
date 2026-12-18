package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"

	"example.com/rcsim/internal/field"
	"example.com/rcsim/internal/sim"
	"kaijuengine.com/engine"
	"kaijuengine.com/engine/assets"
	"kaijuengine.com/matrix"
	"kaijuengine.com/registry/shader_data_registry"
	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/lighting"
	"kaijuengine.com/rendering/textures"
)

var sunTimes = []string{"noon", "morning", "evening"}

func isRidge(id string) bool { return id == "ridge-hd" }

// valleyHaze is aerial perspective: a low layer of blue-grey air that fades
// the distant ridges. Kaiju's fog volumes thin quadratically from the
// centre, so a huge sphere centred 2 km underground acts as a layer about
// 300 m deep. Sight lines across the valley cross up to a kilometre of it,
// while the sky overhead crosses almost none and stays clear.
func valleyHaze() lighting.FogVolume {
	return lighting.FogVolume{Center: matrix.Vec3{0, -2000, 0}, Radius: 2300,
		Color: matrix.Vec3{.95, 1.25, 1.8}, Density: .0011}
}

func hdLighting(sun, environment string, mist, photo bool) (lighting.Profile, error) {
	p := lighting.Default().Default
	p.OverrideSun = true
	// Kaiju integrates height fog out to 4096 m on sky pixels. Even
	// modest density can turn the entire horizon white at pilot height.
	p.Atmosphere.FogDensity = 0
	p.Atmosphere.Haze = .32
	if mist {
		p.Atmosphere.FogStart = 140
		p.Atmosphere.FogFalloff = .03
		p.Atmosphere.FogDensity = .00045
	}
	p.Post.Exposure = .82
	p.Post.Contrast = 1.06
	// Keep the two directional shadow maps. Use the smaller outdoor sky
	// probe grid and skip the two screen-space occlusion passes.
	p.Skylight = lighting.SkyPreset("performance")
	p.Contact = 0
	if photo {
		// Resolve small gaps under wheels, benches and the clubhouse eaves.
		// Keep exposure fixed as the camera pans from grass into bright sky.
		p.Skylight = lighting.SkyPreset("balanced")
		p.Skylight.ScreenRadius = .65
		p.Skylight.ScreenStrength = .58
		p.Contact = .32
		p.Post.AutoExposure = false
		p.Post.Bloom = .045
		p.Post.Threshold = 1.5
		p.Post.Saturation = .93
		p.Post.Exposure = .61
		p.Post.Contrast = 1.07
	}
	// The haze colour is radiance, so match it to the exposure in use.
	haze := valleyHaze()
	haze.Color = haze.Color.Scale(.61 / p.Post.Exposure)
	p.Atmosphere.Volumes[0] = haze
	p.Reflections.Map = environment
	p.Reflections.Intensity = .48
	// The pilot looks east (+X) across the strip. Keep the incoming beam
	// travelling eastward so a flat runway reflects it away from the stand.
	switch sun {
	case "noon":
		p.Azimuth, p.Elevation = -24, 66
	case "morning":
		p.Azimuth, p.Elevation = -62, 28
		p.Atmosphere.Haze = .45
	case "evening":
		p.Azimuth, p.Elevation = -122, 16
		p.Atmosphere.Haze = .65
	default:
		return p, fmt.Errorf("unknown sun preset %q", sun)
	}
	return p, p.Validate()
}

func hdFile(name string) string {
	return filepath.Join(resourceDir, "ridge-"+name)
}

// skyHDR is the 1K Radiance version of the Rural Asphalt Road HDRI (CC0),
// written by tools/ridge_assets.py. It lights and reflects the HD fields.
//
//go:embed surface/sky.hdr
var skyHDR []byte

// bakeSky loads -sky-map when given, otherwise the embedded 1K sky.
func bakeSky(path string) (string, error) {
	if path == "" {
		return lighting.BakeHDR(bytes.NewReader(skyHDR))
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	return lighting.BakeHDR(f)
}
func (g *game) prepareHD() (*rendering.Material, error) {
	h := g.host
	mat, err := h.MaterialCache().Material(assets.MaterialDefinitionPBR)
	if err != nil {
		return nil, err
	}
	if len(mat.Textures) != 4 {
		return nil, fmt.Errorf("unexpected Kaiju PBR material")
	}
	view, ok := h.RenderViews.Default()
	if !ok {
		return nil, fmt.Errorf("no main render view")
	}
	if g.stats {
		g.timings.view = view
		g.timings.temporalRequested = g.taa
		fmt.Printf("Kaiju field ranges requested: %t\n", g.fieldRanges)
	}
	env, err := "", error(nil)
	if g.skyMap == "off" {
		fmt.Println("Using procedural sky lighting: -sky-map off")
	} else if env, err = bakeSky(g.skyMap); err != nil {
		fmt.Fprintln(os.Stderr, "Using procedural sky lighting:", err)
		env = ""
	}
	p, err := hdLighting(g.sunTime, env, g.mist, g.photoLighting)
	if err != nil {
		return nil, err
	}
	if err = view.SetLighting(p); err != nil {
		return nil, err
	}
	if g.taa {
		g.taaView = view
		if g.aa {
			fmt.Println("Temporal AA disabled while -aa is enabled")
		} else if g.assist {
			fmt.Println("Temporal AA available in fixed pilot view (Z)")
		}
	}
	g.sunlight.SetDirection(p.Sun())
	g.sunlight.SetCastsShadows(true)
	fmt.Printf("%s | %s | HDR lighting %t | mist %t | photo lighting %t\n", g.field.name, g.sunTime, env != "", g.mist, g.photoLighting)
	return mat.CreateInstance(mat.Textures), nil
}

func drawPBR(h *engine.Host, e *engine.Entity, mesh *rendering.Mesh, mat *rendering.Material, tint matrix.Color, rough float32) {
	data := shader_data_registry.Create("pbr").(*shader_data_registry.ShaderDataPBR)
	data.VertColors = tint
	data.MeRoEmAo = matrix.Vec4{0, rough, 0, 1}
	addDrawing(h, rendering.Drawing{Mesh: mesh, Transform: &e.Transform, ShaderData: data, ViewCuller: &h.Cameras.Primary, Material: mat})
}

// Consume the generated maps once. Ambient occlusion, metallic and
// transmission masks are constant on these opaque, nonmetallic surfaces.
func (m surfaceMaps) uploadLayers(packed bool) [][]byte {
	if !packed {
		return [][]byte{m.color, m.normal, m.orm}
	}
	for i := 3; i < len(m.color); i += 4 {
		m.color[i] = m.orm[i-2]
	}
	return [][]byte{m.color, m.normal}
}

func surfaceMaterial(h *engine.Host, packed bool, base *rendering.Material, key string, maps surfaceMaps) *rendering.Material {
	tex := slices.Clone(base.Textures)
	for i, pixels := range maps.uploadLayers(packed) {
		t, err := h.TextureCache().InsertRawLinearTextureWithPriority(fmt.Sprintf("ridge-hd-%s-%d", key, i), pixels, maps.w, maps.h, textures.TextureFilterLinear, rendering.TextureUploadPriorityNormal)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Using default material:", err)
			return base
		}
		tex[i] = t
	}
	return base.CreateInstance(tex)
}

// Build before upload while Kaiju can still read the index and vertex data.
// A single identity placement keeps the existing world-space coordinates.
func staticFieldBatch(mesh *rendering.Mesh, ranges bool) (*rendering.StaticInstances, error) {
	batch, err := rendering.NewStaticInstances(mesh, []matrix.Mat4{matrix.Mat4Identity()})
	if err != nil {
		return nil, err
	}
	if ranges && !batch.EnableRangeCulling() {
		return nil, fmt.Errorf("range tree unavailable")
	}
	return batch, nil
}

func (g *game) drawStaticField(key string, s skin, mat *rendering.Material) {
	h := g.host
	mesh := h.MeshCache().Mesh(key, s.verts, s.indices)
	batch, err := staticFieldBatch(mesh, g.fieldRanges)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s using whole mesh: %v\n", key, err)
		drawPBR(h, engine.NewEntity(h.WorkGroup()), mesh, mat, matrix.ColorWhite(), 1)
		return
	}
	data := shader_data_registry.Create("pbr").(*shader_data_registry.ShaderDataPBR)
	data.VertColors = matrix.ColorWhite()
	data.MeRoEmAo = matrix.Vec4{0, 1, 0, 1}
	addDrawing(h, rendering.Drawing{Mesh: mesh, Static: batch, ShaderData: data, ViewCuller: &h.Cameras.Primary, Material: mat})
}

// These IDs match fieldSurface in landscape.glsl. Tag only meshes rendered
// by the custom opaque pipeline. The stock materials retain ordinary alpha.
const (
	ridgeSurface = 2 + iota
	winterSurface
	shoreSurface
	_ // 5 was Summit Pass; the IDs below are fixed in landscape.glsl
	packedSnow
	dockTimber
)

func tagSurface(s skin, id float32) {
	for i := range s.verts {
		s.verts[i].Color[3] = id
	}
}

func (g *game) groundMaterial(base *rendering.Material) (*rendering.Material, bool) {
	solid, err := g.host.MaterialCache().Material("pbr_opaque.material")
	if err != nil || len(solid.Textures) != 4 {
		fmt.Fprintln(os.Stderr, "Opaque field material unavailable, using legacy PBR", err)
		return base, false
	}
	return solid.CreateInstance(solid.Textures), g.packedGround
}

func (g *game) drawRidgeHD(base *rendering.Material) {
	h := g.host
	base, packed := g.groundMaterial(base)
	var finish clubFinish
	land, props := ridgeParts(&finish)
	if g.photoLighting {
		for i := range land.verts {
			v := &land.verts[i]
			// Reduce the warm cast of sunlit turf. Keep rock faces cool
			// and vary their reflectance across exposed and sheltered slopes.
			rock := float32(smooth((float64(v.Position[1]) - 18) / 38))
			v.Color[0] *= .51 - .12*rock
			v.Color[1] *= .68 - .20*rock
			v.Color[2] *= 1.04 - .36*rock
		}
	}
	grass := surfaceMaterial(h, packed, base, "turf", turfMaps(readTile("grass", 128)))
	roadTile := readTile("road", 768)
	road := surfaceMaterial(h, packed, base, "asphalt", asphaltMaps(roadTile))
	add := func(key string, s skin, m *rendering.Material, pos matrix.Vec3) {
		e := engine.NewEntity(h.WorkGroup())
		e.Transform.SetPosition(pos)
		drawPBR(h, e, h.MeshCache().Mesh(key, s.verts, s.indices), m, matrix.ColorWhite(), 1)
	}
	// Put the strip and shoulders ahead of the continuous apron beneath them.
	v, i := runwayGeometry()
	add("hd-runway", skin{v, i}, road, matrix.Vec3{22, 0, 0})
	var taxi skin
	taxiway(&taxi, matrix.ColorWhite())
	add("hd-taxiway", taxi, surfaceMaterial(h, packed, base, "taxiway", taxiMaps(roadTile)), matrix.Vec3{})
	add("hd-shoulders", shoulders(), grass, matrix.Vec3{})
	if packed {
		tagSurface(land, ridgeSurface)
	}
	g.drawStaticField("hd-land", land, grass)
	var foliage pineBatches
	forest := skin{}
	for i, p := range field.Pines {
		addPine(&forest, &foliage, p, i)
	}
	undergrowth(&foliage, field.Pines, "ridge-hd")
	if err := drawPineCards(h, &foliage, base, false); err != nil {
		fmt.Fprintln(os.Stderr, "Using solid pine crowns:", err)
		forest = skin{}
		for i, p := range field.Pines {
			addPine(&forest, nil, p, i)
		}
	}
	add("hd-club-and-pits", props, base, matrix.Vec3{})
	finish.projectSiding()
	add("hd-cladding", finish.siding, surfaceMaterial(h, packed, base, "cladding", sidingMaps()), matrix.Vec3{})
	// Opaque tinted backing with a smooth dielectric surface for sky reflections.
	panes := h.MeshCache().Mesh("hd-panes", finish.panes.verts, finish.panes.indices)
	drawPBR(h, engine.NewEntity(h.WorkGroup()), panes, base, matrix.NewColor(.31, .34, .36, 1), .14)
	add("hd-workshop-cub", parkedCub(), base, matrix.Vec3{})
	club, clubMaps := clubSign()
	add("hd-club-sign", club, surfaceMaterial(h, packed, base, "club-sign", clubMaps), matrix.Vec3{field.ClubFront, 0, field.ClubZ})
	sign, signMaps := frequencySign()
	add("hd-frequency", sign, surfaceMaterial(h, packed, base, "frequency", signMaps), boardCentre)
	if len(forest.indices) != 0 {
		g.drawStaticField("hd-solid-pines", forest, base)
	}
	s := grassBlades()
	g.hdGrass = grassPatch{verts: s.verts, rest: slices.Clone(s.verts), frame: -1}
	mesh := h.MeshCache().DynamicMesh("hd-blades", s.verts, s.indices)
	drawPBR(h, engine.NewEntity(h.WorkGroup()), mesh, base, matrix.ColorWhite(), .9)
}

type grassPatch struct {
	verts, rest []rendering.Vertex
	frame       int
	moving      bool
}

func (g *game) moveGrass(wind sim.Vec, t float64) {
	patch := &g.hdGrass
	if len(patch.verts) == 0 || int(t*30) == patch.frame {
		return
	}
	moving := wind.X != 0 || wind.Y != 0
	if !moving && !patch.moving {
		return
	}
	patch.moving = moving
	patch.frame = int(t * 30)
	patch.bend(wind, t)
	g.host.MeshCache().UpdateMeshVertices("hd-blades", patch.verts)
}
func (p *grassPatch) bend(wind sim.Vec, t float64) {
	speed := math.Hypot(wind.X, wind.Y)
	for i := 2; i < len(p.verts); i += 3 {
		v := p.rest[i].Position
		sway := float64(v[1]) * (.42 + .17*math.Sin(4*t+float64(v[0]*.9+v[2]*.6))) / max(4., speed)
		v[0] += float32(wind.Y * sway)
		v[2] -= float32(wind.X * sway)
		p.verts[i].Position = v
	}
}

func drawPineCards(h *engine.Host, foliage *pineBatches, bark *rendering.Material, snow bool) error {
	pixels := pineAtlas()
	if snow {
		snowNeedles(pixels)
	}
	mat, err := pineMaterial(h, pixels)
	if err != nil {
		return err
	}
	var draws []rendering.Drawing
	if len(foliage.trunks) > 0 {
		trunk := pineTrunk()
		mesh := h.MeshCache().Mesh("hd-trunk", trunk.verts, trunk.indices)
		batch, err := rendering.NewStaticInstances(mesh, foliage.trunks)
		if err != nil {
			return err
		}
		data := shader_data_registry.Create("pbr").(*shader_data_registry.ShaderDataPBR)
		data.VertColors = matrix.ColorWhite()
		data.MeRoEmAo = matrix.Vec4{0, 1, 0, 1}
		draws = append(draws, rendering.Drawing{Mesh: mesh, Static: batch, ShaderData: data, ViewCuller: &h.Cameras.Primary, Material: bark})
	}
	for k, models := range foliage.crowns {
		if len(models) == 0 {
			continue
		}
		for tier, d := range pineTiers {
			card := pineCrown(pixels, k, tier)
			mesh := h.MeshCache().Mesh(fmt.Sprintf("hd-needles-%d-%d", k, tier), card.verts, card.indices)
			batch, err := rendering.NewStaticInstanceLOD(mesh, models, pineBounds, d.minPixels, d.maxPixels)
			if err != nil {
				return err
			}
			data := shader_data_registry.Create("pbr").(*shader_data_registry.ShaderDataPBR)
			data.VertColors = matrix.ColorWhite()
			data.MeRoEmAo = matrix.Vec4{0, 1, 0, 1}
			data.Flags |= shader_data_registry.ShaderDataPBRFlagTransmission
			draws = append(draws, rendering.Drawing{Mesh: mesh, Static: batch, ShaderData: data, ViewCuller: &h.Cameras.Primary, Material: mat})
		}
	}
	for _, d := range draws {
		addDrawing(h, d)
	}
	return nil
}

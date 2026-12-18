// The Kaiju adapter owns the window and scene. Physics stays in the core module.
package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"reflect"
	"slices"
	"time"

	"example.com/rcsim/internal/aircraft"
	"example.com/rcsim/internal/field"
	"example.com/rcsim/internal/input"
	"example.com/rcsim/internal/photo"
	"example.com/rcsim/internal/pilot"
	"example.com/rcsim/internal/sim"
	"kaijuengine.com/engine"
	"kaijuengine.com/engine/assets"
	"kaijuengine.com/engine/cameras"
	"kaijuengine.com/engine/ui"
	_ "kaijuengine.com/engine/ui/markup/css/properties"
	_ "kaijuengine.com/engine_entity_data/content_id"
	"kaijuengine.com/matrix"
	"kaijuengine.com/platform/hid"
	"kaijuengine.com/registry/shader_data_registry"
	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/textures"
)

type game struct {
	splash                             *startupScreen
	showSplash                         bool
	explicitWeather, showMenuRequested bool
	randomWind                         bool // roll new wind for every flight
	marks                              hudMarks
	menuSounds                         menuSounds
	skyMap                             string
	fullscreen                         bool
	windowed                           [2]int
	uiScale                            float32
	water                              lakeSurface
	sunTime                            string
	mist, photoLighting                bool
	sunlight                           *rendering.Light
	hdGrass                            grassPatch
	wheelLayout                        sim.Gear
	settingsPanel                      settingsPanel
	hud                                *ui.Panel
	menu                               settings
	sock                               windsock
	effects                            effects
	sound                              engineSound
	rpm                                float64
	rear, checkControls                bool
	checkTime                          float64
	checkName                          string
	displayedServo                     sim.Controls
	aa, clouds, taa, taaActive         bool
	packedGround                       bool
	taaView                            *rendering.RenderView
	moving                             movingParts
	field                              panorama
	hd                                 bool
	craft                              string
	start, home                        *flightMenu // home is where Escape returns
	menuScene                          menuScene
	shot                               frameShot
	runwayStart                        bool
	radio                              *receiver
	config, usb                        string
	controller                         controllerInfo
	tuning                             input.Tuning
	keys                               keyMap
	controllerPanel                    settingsPanel
	sticks                             input.Command
	signal                             bool
	host                               *engine.Host
	flight                             pilot.Loop
	demo, assist, circuit              bool
	wheels, struts                     [3]*engine.Entity
	throttle                           float64
	gate                               input.Gate
	content                            string
	camera                             *cameras.StandardCamera
	tracking
	lastVFOV                  float32
	hudElapsed                float64
	lastStatus                string
	stats, fieldRanges        bool
	timings                   timing
	fps                       int64
	plane, shadow, silhouette *engine.Entity
	ui                        ui.Manager
	label                     *ui.Label
}

func main() {
	craft := flag.String("aircraft", "trainer", "trainer, pt60, cessna, cub, swift or meadow")
	showMenu := flag.Bool("menu", false, "choose aircraft and field before flying")
	pt60 := flag.Bool("pt60", false, "experimental Great Planes PT-60 trainer profile")
	gear := sim.GrassGear()
	flag.Float64Var(&gear.Damping, "damping", gear.Damping, "main tyre and strut damping in N s/m")
	flag.Float64Var(&gear.Stiffness, "stiffness", gear.Stiffness, "main tyre and strut stiffness in N/m")
	var g game
	var weather weatherOptions
	weather.flags()
	flag.BoolVar(&g.effects.enabled, "smoke", false, "start with the smoke trail enabled (X toggles)")
	flag.BoolVar(&g.showSplash, "splash", true, "show the skippable startup screen before the main menu")
	flag.BoolVar(&g.sound.muted, "mute", false, "mute startup and engine sound (M toggles engine)")
	flag.BoolVar(&g.checkControls, "check-controls", false, "parked full-travel control demonstration")
	flag.BoolVar(&g.rear, "rear", false, "aircraft-relative view with control angles")
	flag.BoolVar(&g.taa, "taa", false, "request native temporal AA for HD field fixed pilot view (use -fixed-fov without -aa)")
	flag.BoolVar(&g.packedGround, "packed-ground", true, "use detailed opaque terrain and packed roughness")
	flag.BoolVar(&g.clouds, "clouds", false, "add broken cloud cover to HD fields")
	flag.BoolVar(&g.aa, "aa", false, "experimental scene edge smoothing")
	fixed := flag.Bool("fixed-fov", false, "start with fixed 45 degree horizontal view")
	pipeline := flag.Bool("gpu-profile", false, "enable stats and Vulkan pipeline counters (adds profiling overhead)")
	flag.BoolVar(&g.fieldRanges, "field-ranges", true, "enable Kaiju static range culling on HD fields")
	flag.BoolVar(&g.stats, "stats", false, "report update intervals and Vulkan GPU timings every five seconds")
	flag.Int64Var(&g.fps, "fps", 0, "optional update rate cap (0 for engine default)")
	flag.BoolVar(&g.photoLighting, "photo-lighting", false, "higher quality skylight, contact shadows and highlight bloom on HD fields")
	flag.BoolVar(&g.mist, "mist", false, "add distance mist to HD fields")
	flag.StringVar(&g.sunTime, "sun", "noon", "HD fields: morning, noon or evening")
	flag.StringVar(&g.skyMap, "sky-map", "", "HD fields: Radiance .hdr sky map file, or off for procedural sky lighting (default built-in 1K sky)")
	pano := flag.String("pano", "", "direct flight with a stitched full-sphere 2:1 JPEG")
	flag.StringVar(&g.shot.path, "shot", "", "save the flight frame at -shot-at seconds to this PNG and quit")
	flag.Float64Var(&g.shot.at, "shot-at", 6, "simulated seconds into the flight for -shot")
	flag.Func("shot-view", "camera for -shot as east,up,south,east,up,south: eye then target in metres", g.shot.setView)
	field := flag.String("field", "", "ridge-hd (default), winter, lake, osage, oaxaca, cabo, primavera or photo-<id>")
	root := flag.String("assets", os.Getenv("GOFLY_RC_ASSETS"), "parent of airfields/ and legacy ZIPs")
	flag.BoolVar(&g.hd, "hd", false, "open at 1920x1080")
	flag.BoolVar(&g.fullscreen, "fullscreen", false, "start full screen at the monitor's resolution (F11 toggles)")
	flag.BoolVar(&g.circuit, "circuit", false, "take off, circle the pilot on Pine Ridge, and land")
	flag.BoolVar(&g.demo, "demo", false, "scripted five-second flyby")
	flag.StringVar(&g.content, "content", defaultContent(), "Kaiju runtime content directory")
	usb := flag.Int("usb", -1, "fly with joystick INDEX from -list-usb (or pick Controller in the menu)")
	monitor := flag.Bool("monitor", false, "check calibrated joystick commands in the terminal")
	list := flag.Bool("list-usb", false, "list joysticks (Windows WinMM, Linux /dev/input/js*)")
	calibrate := flag.Bool("calibrate", false, "calibrate -usb device in the terminal and exit")
	engine.LoadLaunchParams()
	g.config = configDir()
	g.tuning = input.DefaultTuning()
	g.keys = defaultKeys()
	if *pipeline {
		g.stats = true
		g.timings.profile = true
		if err := os.Setenv("KAIJU_GPU_STATS", "1"); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	}
	conditions, weatherErr := weather.weather()
	g.randomWind = weather.random()
	if weatherErr != nil {
		fmt.Fprintln(os.Stderr, weatherErr)
		os.Exit(2)
	}
	if g.checkControls {
		if g.demo || g.circuit || *usb != -1 || *monitor || *list || *calibrate {
			fmt.Fprintln(os.Stderr, "run -check-controls separately from flight or transmitter modes")
			os.Exit(2)
		}
		g.rear = true
	}
	if g.fps < 0 || g.fps > 1000 {
		fmt.Fprintln(os.Stderr, "use -fps 0..1000")
		os.Exit(2)
	}
	if *list || *monitor || *calibrate || *usb != -1 {
		if (*monitor && (*list || *calibrate)) || g.demo || g.circuit || (*list && (*calibrate || *usb != -1)) || (!*list && *usb < 0) {
			fmt.Fprintln(os.Stderr, "use -list-usb alone, or -usb INDEX with optional -calibrate or -monitor")
			os.Exit(2)
		}
		if err := g.nativeRadio(*usb, *list, *calibrate, *monitor); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if *list || *calibrate || *monitor {
			return
		}
	}
	g.assist = !*fixed
	if *pt60 {
		*craft = "pt60"
	}
	if *pano != "" && (*field != "" || *showMenu) {
		fmt.Fprintln(os.Stderr, "use -pano without -menu or -field")
		os.Exit(2)
	}
	direct := *pano != "" || g.checkControls || g.demo || g.circuit || *usb != -1 || *pt60 || *field != ""
	g.showMenuRequested = *showMenu
	explicitCraft := *pt60
	flag.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "weather", "wind", "wind-from", "gust", "turbulence", "veer":
			g.explicitWeather = true
		case "aircraft":
			explicitCraft = true
		}
		if f.Name == "aircraft" || f.Name == "menu" {
			direct = true
		}
	})
	if !explicitCraft && *field == "lake" {
		*craft = "cub"
	}
	if g.circuit && g.demo {
		fmt.Fprintln(os.Stderr, "choose one flight mode")
		os.Exit(2)
	}
	menu, err := newFlightMenu(*root, *craft, *field, gear, conditions, &g)
	if err == nil {
		g.home = menu
		if *showMenu || !direct {
			g.start = menu
		} else {
			err = menu.prepare(&g)
			if err == nil && *pano != "" {
				var data []byte
				data, err = photo.Open(*pano)
				if err == nil {
					sc := &sphere{Field: photo.Field{Center: 50, Height: 1.65}}
					sc.pixels, err = photo.Decode(data)
					g.field = panorama{name: "panorama", sphere: sc}
				}
			}
		}
	}
	if err == nil {
		enableDisplayScaling()
		err = runKaiju(&g)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func (*game) WindowTitle() string { return "GoFly" }
func (g *game) WindowGeometry() (int, int, int, int) {
	if g.hd {
		return initialGeometry(1920, 1080)
	}
	return initialGeometry(0, 0)
}
func (*game) PluginRegistry() []reflect.Type { return nil }
func (g *game) ContentDatabase() (assets.Database, error) {
	db, err := assets.NewFileDatabase(g.content)
	if err != nil {
		return nil, err
	}
	if g.aa || g.clouds {
		if err := loadSceneShader(db, g.aa, g.clouds); err != nil {
			fmt.Fprintln(os.Stderr, "Custom sky and AA disabled, using stock renderer:", err)
			g.aa, g.clouds = false, false
		}
	}
	if err := loadFragment(db, "lake", "ocean.shader"); err != nil {
		fmt.Fprintln(os.Stderr, "Using stock ocean lighting:", err)
	}
	if g.packedGround {
		if err := loadFragment(db, "ground", "pbr_opaque.shader"); err != nil {
			fmt.Fprintln(os.Stderr, "Using stock ground shader:", err)
			g.packedGround = false
		}
	}
	return db, nil
}

func (g *game) Launch(h *engine.Host) {
	g.host = h
	setWindowIcon(h.Window)
	if g.stats {
		gpu := h.Window.GpuInstance.PrimaryDevice()
		gpu.SetGPUTimingEnabled(true)
		g.timings.gpu = gpu
		g.timings.flight = g.flightReport
		fmt.Fprintf(os.Stderr, "Vulkan GPU: %s | %dx%d | update cap %d (0 = off)\n", gpu.PhysicalDevice.Properties.DeviceName, h.Window.Width(), h.Window.Height(), g.fps)
	}
	if g.fps > 0 {
		h.SetFrameRateLimit(g.fps)
	}
	if g.fullscreen {
		g.toggleFullscreen()
	}
	light := rendering.NewLight(h.Window.GpuInstance.PrimaryDevice(), h.AssetDatabase(), h.MaterialCache(), rendering.LightTypeDirectional)
	light.SetDirection(menuSun())
	sun := engine.NewEntity(h.WorkGroup())
	g.sunlight = &h.Lighting().Lights.Add(&sun.Transform, light).Light
	g.ui.Init(h)
	g.camera = h.Cameras.Primary.Camera.(*cameras.StandardCamera)
	h.SetSwapChainClearColor(matrix.NewColor(.4, .72, .96, 1))
	g.camera.SetNearPlane(.05)
	g.camera.SetFarPlane(1800)
	h.Updater.AddUpdate(g.update)
	if g.start != nil {
		white, err := h.TextureCache().Texture(assets.TextureSquare, textures.TextureFilterLinear)
		if err != nil {
			panic(err)
		}
		g.initSettingsPanel(white)
		if !g.showSplash || !g.beginSplash() {
			g.beginMenu()
		}
		return
	}
	g.beginFlight()
}
func (g *game) beginMenu() {
	g.settingsPanel.panel.Base().Show()
	g.host.SetSwapChainClearColor(matrix.NewColor(.105, .18, .25, 1))
	if g.start.preview == nil {
		g.start.preview = newShowroom()
	}
	g.start.draw(g)
}
func (g *game) beginFlight() {
	h := g.host
	g.throttle = g.flight.Now.Servo.Throttle
	h.SetSwapChainClearColor(matrix.NewColor(.4, .72, .96, 1))
	g.saveMenuScene()
	sceneDraws = nil // showroom previews stay with the menu
	g.scene(g.flight.Aircraft(), nil)
	if g.plane == nil {
		return
	}
	if !g.checkControls {
		if err := g.sound.init(h.Audio()); err != nil {
			fmt.Fprintln(os.Stderr, "Engine sound unavailable:", err)
		}
		if err := g.effects.init(h); err != nil {
			fmt.Fprintln(os.Stderr, "Smoke unavailable:", err)
		}
	}
	g.draw(0)
}

func (g *game) scene(m aircraft.Model, preview *displayPlane) {
	h := g.host
	material, err := h.MaterialCache().Material(assets.MaterialDefinitionBasic)
	if err != nil {
		panic(err)
	}
	white, err := h.TextureCache().Texture(assets.TextureSquare, textures.TextureFilterLinear)
	if err != nil {
		panic(err)
	}
	var hd *rendering.Material
	if preview == nil && isHDField(g.field.name) {
		hd, err = g.prepareHD()
		if err != nil {
			fmt.Fprintln(os.Stderr, "3D field requires Kaiju PBR lighting", err)
			h.Close()
			return
		}
	}
	mesh := rendering.NewMeshCube(h.MeshCache())
	makePart := func(mesh *rendering.Mesh, parent *engine.Entity, pos, size matrix.Vec3, c matrix.Color) *engine.Entity {
		e := engine.NewEntity(h.WorkGroup())
		if parent != nil {
			e.SetParent(parent)
		}
		e.Transform.SetLocalPosition(pos)
		e.Transform.SetScale(size)
		if hd != nil {
			if parent != nil && (parent == g.silhouette || slices.Contains(g.moving.shadowHinges[:], parent)) {
				return e
			}
			drawPBR(h, e, mesh, hd, c, .82)
			return e
		}
		data := shader_data_registry.Create("basic").(*shader_data_registry.ShaderDataStandard)
		data.Color = c
		if preview != nil {
			preview.parts = append(preview.parts, data)
		}
		addDrawing(h, rendering.Drawing{
			Mesh: mesh, Transform: &e.Transform, ShaderData: data, ViewCuller: &h.Cameras.Primary,
			Material: material.CreateInstance([]*rendering.Texture{white}),
		})
		return e
	}
	box := func(parent *engine.Entity, pos, size matrix.Vec3, c matrix.Color) *engine.Entity {
		return makePart(mesh, parent, pos, size, c)
	}
	v := matrix.NewVec3[float32, float32, float32]
	ivory := matrix.NewColor(1, .95, .78, 1)
	orange := matrix.NewColor(1, .19, .02, 1)
	navy := matrix.NewColor(.025, .09, .22, 1)
	if preview == nil {
		if hd != nil {
			if field.IsSite(g.field.name) {
				g.drawSite(hd)
			} else {
				g.drawRidgeHD(hd)
			}
		} else {
			if err := g.field.draw(h); err != nil {
				panic(err)
			}
			g.field.faces = [6][]byte{}
		}
		if hd == nil && (g.field.sphere == nil || g.field.sphere.Overlay) {
			if err := drawRunway(h, material); err != nil {
				panic(err)
			}
		}
		mastTop := g.mast()
		box(nil, mastTop.Subtract(v(0, 1.5, 0)), v(.055, 3, .055), navy)
		box(nil, mastTop, v(.16, .16, .16), orange)
		for i := range g.sock {
			band := sockBand(i)
			g.sock[i] = makePart(h.MeshCache().Mesh(fmt.Sprintf("windsock-%d", i), band.verts, band.indices), nil, mastTop, v(1, 1, 1), matrix.ColorWhite())
		}
	}
	g.plane = engine.NewEntity(h.WorkGroup())
	body := func(x, y, z, w, h, d float32, c matrix.Color) { box(g.plane, v(x, y, z), v(w, h, d), c) }
	modelSkin := trainerSkin(m)
	makePart(h.MeshCache().Mesh("trainer-"+m.Source, modelSkin.verts, modelSkin.indices), g.plane, v(0, 0, 0), v(1, 1, 1), matrix.ColorWhite())
	orange = airframeColor(m.Source)
	parts := &g.moving
	// Keep each control and its shadow on matching local pivots.
	pivot := func(parent *engine.Entity, pos matrix.Vec3) *engine.Entity {
		e := engine.NewEntity(h.WorkGroup())
		e.SetParent(parent)
		e.Transform.SetLocalPosition(pos)
		return e
	}
	g.shadow = engine.NewEntity(h.WorkGroup())
	g.silhouette = pivot(g.shadow, v(0, 0, 0))
	shade := matrix.NewColor(.06, .09, .08, 1)
	attach := func(i int, pos, axis matrix.Vec3) {
		parts.axes[i] = axis
		parts.hinges[i] = pivot(g.plane, pos)
		parts.shadowHinges[i] = pivot(g.silhouette, pos)
	}
	surfaces := modelSkin.ailerons[:]
	customTail := len(modelSkin.tailControls[0].verts) > 0
	if customTail {
		surfaces = append(surfaces, modelSkin.tailControls[:]...)
	}
	for i, f := range surfaces {
		attach(i, f.pivot, f.axis)
		mesh := h.MeshCache().Mesh(fmt.Sprintf("control-%s-%d", m.Source, i), f.verts, f.indices)
		makePart(mesh, parts.hinges[i], v(0, 0, 0), v(1, 1, 1), matrix.ColorWhite())
		makePart(mesh, parts.shadowHinges[i], v(0, 0, 0), v(1, 1, 1), shade)
	}
	if !customTail {
		tail := float32(m.CG[0] - m.Tail.Origin[0] - m.Tail.Chord/4)
		span, chord := float32(m.Tail.Span), float32(m.Tail.Chord)
		fixed := chord * float32(m.Tail.Hinge)
		elevator := chord - fixed
		attach(sim.Stabilizer, v(0, 0, tail+fixed), v(1, 0, 0))
		body(0, 0, tail+fixed/2, span, .014, fixed, orange)
		box(parts.hinges[sim.Stabilizer], v(0, 0, elevator/2), v(span, .012, elevator), matrix.NewColor(1, .84, .065, 1))
		box(g.silhouette, v(0, 0, tail+fixed/2), v(span, .014, fixed), shade)
		box(parts.shadowHinges[sim.Stabilizer], v(0, 0, elevator/2), v(span, .012, elevator), shade)
		fin := float32(m.CG[0] - m.Fin.Origin[0] - m.Fin.Chord/4)
		height := float32(m.Fin.Span)
		fixedFin := float32(m.Fin.Chord * m.Fin.Hinge)
		rudder := float32(m.Fin.Chord) - fixedFin
		attach(sim.Fin, v(0, 0, fin+fixedFin), v(0, 1, 0))
		body(0, height*.5, fin+fixedFin/2, .017, height, fixedFin, orange)
		body(0, height*.8, fin+fixedFin/2, .019, .028, fixedFin, ivory)
		body(0, height*.95, fin+fixedFin/2, .019, height*.1, fixedFin, navy)
		box(parts.hinges[sim.Fin], v(0, height*.54, rudder/2), v(.014, height*.92, rudder), matrix.NewColor(1, .84, .065, 1))
		box(g.silhouette, v(0, height*.5, fin+fixedFin/2), v(.017, height, fixedFin), shade)
		box(parts.shadowHinges[sim.Fin], v(0, height*.54, rudder/2), v(.014, height*.92, rudder), shade)
	}
	diameter := m.Motor.Installation.Diameter
	if diameter == 0 {
		diameter = .34
	}
	hub := v(0, 0, -.35)
	if m.Source == "cessna172-rc-v1" {
		hub = v(0, 0, -.31)
	}
	parts.rotor = pivot(g.plane, hub)
	blades, disc := propeller(float32(diameter / 2))
	transparent, err := h.MaterialCache().Material(assets.MaterialDefinitionUnlitTransparent)
	if err != nil {
		panic(err)
	}
	drawProp := func(key string, model *skin) *shader_data_registry.ShaderDataUnlit {
		data := shader_data_registry.Create("unlit_transparent").(*shader_data_registry.ShaderDataUnlit)
		data.UVs = matrix.Vec4{0, 0, 1, 1}
		addDrawing(h, rendering.Drawing{Mesh: h.MeshCache().Mesh(key+m.Source, model.verts, model.indices), Transform: &parts.rotor.Transform, ShaderData: data, ViewCuller: &h.Cameras.Primary, Material: transparent.CreateInstance([]*rendering.Texture{white})})
		return data
	}
	parts.blades = drawProp("blades-", &blades)
	parts.disc = drawProp("disc-", &disc)
	tyre := rendering.NewMeshSphere(h.MeshCache(), .5, 16, 12)
	g.wheelLayout = sim.GrassGear().ForAircraft(m.Source)
	if g.field.name == field.Lake {
		floats := pontoons()
		makePart(h.MeshCache().Mesh("floats", floats.verts, floats.indices), g.plane, v(0, 0, 0), v(1, 1, 1), matrix.ColorWhite())
	} else {
		if !g.wheelLayout.Tailwheel {
			body(0, -.075, .07, .39, .015, .018, navy)
		}
		for i := range g.wheels {
			g.struts[i] = box(g.plane, v(0, 0, 0), v(1, 1, 1), navy)
			diam := float32(2 * g.wheelLayout.Radius(i))
			g.wheels[i] = makePart(tyre, g.plane, v(0, 0, 0), v(.38*diam, diam, diam), matrix.NewColor(.025, .03, .035, 1))
			makePart(tyre, g.wheels[i], v(0, 0, 0), v(1.12, .55, .55), ivory)
			makePart(tyre, g.wheels[i], v(0, 0, 0), v(1.17, .22, .22), navy)
		}
	}
	// Rotate the silhouette in aircraft space before flattening it onto
	// the ground. Keep a small nonzero thickness for invertible transforms.
	shadowVerts := append([]rendering.Vertex(nil), modelSkin.verts...)
	for i := range shadowVerts {
		shadowVerts[i].Color = matrix.ColorWhite()
	}
	makePart(h.MeshCache().Mesh("shadow-"+m.Source, shadowVerts, modelSkin.indices), g.silhouette, v(0, 0, 0), v(1, 1, 1), shade)
	g.shadow.Transform.SetScale(v(1, .001, 1))
	if preview != nil {
		g.positionGear(sim.State{Position: sim.Vec{Z: -1}, Attitude: sim.Quaternion{W: 1}})
		g.shadow.Transform.SetPosition(v(0, -5000, 0))
		parts.blades.Color = matrix.ColorWhite()
		parts.disc.Deactivate()
		preview.parts = append(preview.parts, parts.blades)
		preview.root = g.plane
		return
	}
	if g.hud != nil {
		g.hud.Base().Show()
		return
	}
	panel := g.ui.Add().ToPanel()
	panel.Init(white, ui.ElementTypePanel)
	panel.SetColor(matrix.NewColor(.025, .065, .1, .92))
	panel.Base().Layout().SetOffset(16, 16)
	panel.Base().Layout().SetPadding(12, 8, 12, 8)
	g.label = g.ui.Add().ToLabel()
	g.label.Init("GOFLY")
	g.label.SetFontSize(18)
	g.label.SetColor(matrix.ColorWhite())
	panel.AddChild(g.label.Base())
	g.hud = panel
	if err := g.initMarks(white); err != nil {
		fmt.Fprintln(os.Stderr, "HUD markers:", err)
	}
	g.applyUIScale(max(1, g.uiScale))
	if g.settingsPanel.panel == nil {
		g.initSettingsPanel(white)
	}
}

// North, east, down map to -Z, +X, -Y in the right-handed Kaiju scene.
func world(p sim.Vec) matrix.Vec3 { return matrix.NewVec3(float32(p.Y), float32(-p.Z), float32(-p.X)) }
func attitude(q sim.Quaternion) matrix.Vec3 {
	return matrix.NewQuaternion(float32(q.W), float32(q.Y), float32(-q.Z), float32(-q.X)).ToEuler()
}

// Kaiju keys temporal history by projection. Changing zoom would reset
// the jitter sequence every frame. Leave moving zoom and inspection alone.
func (g *game) useTemporalAA(hfov float64) bool {
	return g.taa && !g.aa && !g.assist && !g.closeUp && !g.rear && math.Abs(hfov-45) < 1e-5
}

func verticalFOV(horizontal, aspect float64) float32 {
	return float32(360 / math.Pi * math.Atan(math.Tan(horizontal*math.Pi/360)/aspect))
}

func (g *game) draw(dt float64) {
	s := g.flight.Snapshot()
	wind := g.flight.Weather.WindAt(g.flight.Now.Tick)
	g.sock.moveFrom(g.mast(), wind, g.flight.Now.Seconds())
	g.moveGrass(wind, g.flight.Now.Seconds())
	g.plane.Transform.SetPosition(world(s.Position))
	rotation := attitude(s.Attitude)
	g.plane.Transform.SetRotation(rotation)
	g.silhouette.Transform.SetRotation(rotation)
	g.animate()
	if g.field.name != field.Lake {
		g.positionGear(s)
		g.wheels[0].Transform.SetRotation(matrix.NewVec3(0, float32(-g.wheelLayout.Steering(g.displayedServo.Yaw)*180/math.Pi), 0))
	}
	p := s.Position
	shadow := p.Add(sim.Vec{X: .32, Y: .15, Z: 1}.Scale(-p.Z))
	shadow.Z = -.02
	g.shadow.Transform.SetPosition(world(shadow))
	eye := sim.Vec{Z: -1.65}
	if g.field.sphere != nil {
		eye.Z = -g.field.sphere.Height
	}
	g.follow(p, eye, dt, g.assist)
	zoom := "FIXED"
	if g.assist {
		zoom = "ASSIST"
	}
	if g.closeUp {
		zoom = "DETAIL"
	}
	w := g.host.Window
	aspect := float64(max(1, w.Width())) / float64(max(1, w.Height()))
	aim, hfov := g.circuitView(eye, aspect)
	cameraEye, cameraTarget, up := world(eye), world(aim), matrix.Vec3{0, 1, 0}
	if g.rear && g.field.name == field.Lake && !g.checkControls {
		// Look over the starboard quarter with room behind both floats.
		heading := s.Attitude.Rotate(sim.Vec{X: 1})
		yaw := math.Atan2(heading.Y, heading.X)
		fwd := matrix.Vec3{float32(math.Sin(yaw)), 0, -float32(math.Cos(yaw))}
		right := fwd.Cross(matrix.Vec3Up())
		cameraEye = world(s.Position).Add(right.Scale(2)).Subtract(fwd.Scale(4.6))
		cameraEye[1] += 1.6
		cameraTarget = world(s.Position).Subtract(fwd.Scale(1.1))
		cameraTarget[1] -= .12
		hfov = 62
	} else if g.rear {
		cameraEye, cameraTarget, up, hfov = inspectionView(s, g.checkControls && g.checkName != "AILERONS", aspect)
	}
	if v := verticalFOV(hfov, aspect); v != g.lastVFOV {
		g.camera.SetFOV(v)
		g.lastVFOV = v
	}
	if g.shot.view != nil {
		cameraEye, cameraTarget, up = g.shot.view[0], g.shot.view[1], matrix.Vec3Up()
	}
	g.camera.SetPositionAndLookAtWithUp(cameraEye, cameraTarget, up)
	if g.taaView != nil {
		active := g.useTemporalAA(hfov)
		if active != g.taaActive {
			g.taaView.SetTemporalAA(active)
			g.taaActive = active
			if g.stats {
				fmt.Fprintf(os.Stderr, "TAA camera | enabled %t | assist %t | detail %t | rear %t | horizontal FOV %.2f deg\n", active, g.assist, g.closeUp, g.rear, hfov)
			}
		}
	}
	if !g.checkControls {
		source := s.Position.Add(s.Attitude.Rotate(sim.Vec{X: -.32, Y: .045, Z: .035}))
		if g.flight.Now.Crashed {
			source = s.Position
			source.Z = min(-.12, source.Z)
		}
		now := g.flight.Prev.Seconds() + g.flight.Remainder*(g.flight.Now.Seconds()-g.flight.Prev.Seconds())
		if g.field.name == field.Lake {
			g.moveWater(now, s, wind, cameraEye)
		}
		g.effects.wind = world(wind)
		g.effects.step(now, dt, world(source), g.flight.Now.Crashed)
		g.effects.draw(cameraEye)
		// The listener remains at the pilot stand even during a rear-view inspection.
		g.sound.update(world(s.Position), world(s.Velocity), world(eye), world(g.target.Add(eye.Scale(-1))).Normal(), matrix.Vec3Up(), g.rpm, g.gate.Paused || g.flight.Now.Crashed)
	}
	g.hud.Base().SetVisibility(!g.menu.open)
	g.settingsPanel.panel.Base().SetVisibility(g.menu.open)
	if g.menu.open || g.previewRadio() || g.checkControls {
		g.marks.hide()
	} else {
		g.marks.update(float64(w.Width()), float64(w.Height()), cameraEye, cameraTarget, up, hfov, world(s.Position), wind)
	}
	if g.menu.open {
		g.drawSettings(float32(w.Width()), float32(w.Height()))
		return
	}
	status := "KEYBOARD"
	if g.circuit {
		status = "CIRCUIT"
	}
	if g.demo {
		status = "DEMO"
	}
	if g.manualRadio() {
		status = "USB"
	}
	if g.flight.Lag {
		status = "LAG"
	}
	if g.gate.Paused {
		status = "PAUSED / SPACE"
		if !g.demo && !g.circuit && g.throttle > .05 {
			status = "LOWER POWER / Q"
		}
	}
	if g.manualRadio() && !g.signal {
		status = "USB / NO INPUT"
	} else if g.manualRadio() && g.gate.Paused && g.throttle > .05 {
		status = "LOWER THROTTLE"
	}
	if g.flight.Now.Crashed {
		status = "CRASH / B OR R"
	}
	if g.flight.HalfSpeed {
		status += " 0.5x"
	}
	if g.checkControls {
		status = "CHECK / " + g.checkName
		if g.gate.Paused {
			status += " / PAUSED"
		}
	}
	if !g.checkControls {
		if g.effects.enabled && !g.flight.Now.Crashed {
			status += " / SMOKE"
		}
		if g.sound.muted {
			status += " / MUTE"
		}
	}
	// Refresh numbers at 10 Hz, but show mode and safety transitions immediately.
	g.hudElapsed += dt
	if g.hudElapsed < .1 && g.lastStatus == status && dt > 0 {
		return
	}
	g.hudElapsed = 0
	g.lastStatus = status
	if g.previewRadio() {
		u := g.sticks
		g.label.SetText(fmt.Sprintf("USB CHECK   %s\nROLL %+.0f%%   PITCH %+.0f%%   YAW %+.0f%%   POWER %.0f%%", status, 100*u.Roll, 100*u.Pitch, 100*u.Yaw, 100*u.Throttle))
		return
	}
	if g.rear {
		g.label.SetText(status + "    " + surfaceReadout(g.displayedServo, g.flight.Aircraft().AileronDown))
		return
	}
	if g.aa {
		status += " / AA"
	} else if g.taaActive {
		status += " / TAA"
	}
	status += fmt.Sprintf(" %.1fs", g.flight.Now.Seconds())
	if g.craft != "trainer" {
		status = craftNames[g.craft] + " / " + status
	}
	if g.field.name != "" {
		status += " / " + g.field.name
	}
	airspeed := s.Velocity.Add(wind.Scale(-1)).Length()
	g.label.SetText(fmt.Sprintf("GOFLY   %s     AIR %.1f   GND %.1f m/s    %.1f m    %.0f%%   %.0f RPM\n%s HFOV %.1f deg     F1 Settings", status, airspeed, s.Velocity.Length(), -s.Position.Z, g.throttle*100, g.rpm, zoom, hfov))
}

func (g *game) update(dt float64) {
	g.shot.poll(g)
	if g.stats {
		g.timings.record(time.Now(), os.Stderr)
	}
	w := g.host.Window
	kb := &w.Keyboard
	g.displayInput(kb)
	if g.splash != nil {
		g.updateSplash(len(kb.KeyPresses()) > 0 || w.Mouse.Pressed(0))
		return
	}
	if g.start != nil || g.menu.open {
		g.menuClick(kb)
	}
	if g.start != nil {
		g.start.update(g, kb)
		if g.start != nil {
			g.start.preview.spin(dt)
		}
		return
	}
	if !g.checkControls && g.settingsInput(kb) {
		g.flight.Pause()
		g.draw(0)
		return
	}
	if kb.KeyDown(hid.KeyboardKeyEscape) {
		if g.home == nil {
			g.host.Close()
		} else {
			g.endFlight()
		}
		return
	}
	if g.checkControls {
		if kb.KeyDown(hid.KeyboardKeySpace) {
			g.gate.Paused = !g.gate.Paused
		}
		if kb.KeyDown(hid.KeyboardKeyR) {
			g.checkTime = 0
		}
		if w.IsFocused() && !g.gate.Paused {
			g.checkTime += dt
		}
		g.draw(dt)
		return
	}
	if kb.KeyDown(hid.KeyboardKeyX) {
		g.effects.enabled = !g.effects.enabled
	}
	if kb.KeyDown(hid.KeyboardKeyM) {
		g.sound.muted = !g.sound.muted
	}
	if kb.KeyDown(hid.KeyboardKeyC) {
		g.rear = !g.rear
		g.lastStatus = ""
	}
	if kb.KeyDown(hid.KeyboardKeyV) {
		g.rear = false
		g.closeUp = !g.closeUp
	}
	if kb.KeyDown(hid.KeyboardKeyZ) {
		g.rear = false
		g.closeUp = false
		g.assist = !g.assist
	}
	if kb.KeyDown(hid.KeyboardKeyH) {
		g.flight.HalfSpeed = !g.flight.HalfSpeed
	}
	if kb.KeyDown(hid.KeyboardKeyB) || kb.KeyDown(hid.KeyboardKeyN) {
		seconds := uint64(5)
		if kb.KeyDown(hid.KeyboardKeyN) {
			seconds = 1
		}
		if err := g.flight.Back(seconds); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
		g.effects.clear()
		g.hfov = 0
		if g.taaActive {
			g.taaView.ResetTemporalHistory()
		}
		g.gate.Paused = true
	}
	if kb.KeyDown(hid.KeyboardKeyT) && (g.circuit || g.demo) {
		g.circuit = false
		g.demo = false
		g.throttle = 0
		g.gate.Paused = true
	}
	if kb.KeyDown(hid.KeyboardKeyP) || kb.KeyDown(hid.KeyboardKeyG) {
		g.circuit = false
		g.demo = false
		g.throttle = 0
		g.effects.clear()
		g.hfov = 0
		if g.taaActive {
			g.taaView.ResetTemporalHistory()
		}
		g.gate.Paused = true
		if kb.KeyDown(hid.KeyboardKeyG) {
			g.flight.Runway()
		} else {
			g.flight.Approach()
		}
	}
	if kb.KeyDown(hid.KeyboardKeyR) {
		if g.circuit || g.checkControls || g.runwayStart {
			g.flight.Runway()
		} else {
			g.flight.Reset()
		}
		g.effects.clear()
		g.hfov = 0
		if g.taaActive {
			g.taaView.ResetTemporalHistory()
		}
		g.gate.Paused = true
	}
	space := kb.KeyDown(hid.KeyboardKeySpace)
	resume := space && g.gate.Paused
	if space {
		g.gate.Paused = true
	}
	ready := w.IsFocused() && !g.flight.Now.Crashed
	var src pilot.Source
	check := 0.
	if g.circuit {
		src = g.circuitSource()
		g.throttle = src.Command(g.flight.Now.Tick).Throttle
	} else if g.demo {
		script := pilot.Script{Trim: g.flight.Level.Command}
		src = script
		g.throttle = script.Command(g.flight.Now.Tick).Throttle
	} else if g.radio != nil {
		var u input.Command
		u, g.signal = g.radio.poll(time.Now())
		ready = ready && g.signal
		u = g.tuning.Apply(u)
		g.sticks = u
		g.throttle = u.Throttle
		check = g.throttle
		src = pilot.Live{Value: u, Trim: g.flight.Level.Command.Pitch}
	} else {
		if ready {
			g.throttle = min(1., max(0., g.throttle+g.keys.throttleStep(kb)*min(.05, dt)*.6))
		}
		check = g.throttle
		src = pilot.Live{Trim: g.flight.Level.Command.Pitch, Value: g.tuning.Apply(g.keys.command(kb, g.throttle))}
	}
	if g.gate.Allow(ready, resume, check) {
		if resume {
			dt = 0
		}
		if err := g.flight.Frame(dt, src); err != nil {
			fmt.Fprintln(os.Stderr, err)
			g.host.Close()
			return
		}
	} else {
		g.flight.Pause()
	}
	g.draw(dt)
}

func (g *game) positionGear(s sim.State) {
	if g.field.name == field.Lake {
		return
	}
	for i, center := range g.wheelLayout.WheelCenters(s) {
		// Both offsets are in aircraft axes. Kaiju SetPosition would
		// instead preserve the offset along world axes as the plane banks.
		axle := world(center)
		g.wheels[i].Transform.SetLocalPosition(axle)
		if g.wheelLayout.Tailwheel {
			mount := matrix.Vec3{axle[0] * .25, -.045, axle[2]}
			if i == 0 {
				mount[1] = 0
			}
			delta := axle.Subtract(mount)
			strut := &g.struts[i].Transform
			strut.SetLocalPosition(mount.Add(axle).Scale(.5))
			strut.SetRotation(matrix.Vec3{0, 0, float32(math.Atan2(float64(delta[0]), float64(-delta[1])) * 180 / math.Pi)})
			strut.SetScale(matrix.Vec3{.012, delta.Length(), .012})
			continue
		}
		const mountY = -.05
		g.struts[i].Transform.SetLocalPosition(matrix.Vec3{axle[0], (mountY + axle[1]) / 2, axle[2]})
		g.struts[i].Transform.SetScale(matrix.Vec3{.012, mountY - axle[1], .012})
	}
}

// Pine Ridge HD has a complete 3D backdrop around the pilot.
func (g *game) ridgeTour() bool { return g.field.name == "ridge-hd" }

func (g *game) circuitSource() pilot.Source {
	if g.ridgeTour() {
		return pilot.ScenicCircuit{Loop: &g.flight}
	}
	return pilot.Circuit{Loop: &g.flight}
}

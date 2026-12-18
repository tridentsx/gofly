package main

import (
	"example.com/rcsim/internal/aircraft"
	"example.com/rcsim/internal/field"
	"example.com/rcsim/internal/photo"
	"example.com/rcsim/internal/pilot"
	"example.com/rcsim/internal/sim"
	"fmt"
	"kaijuengine.com/platform/hid"
	"math"
	"os"
	"path/filepath"
	"slices"
)

var craftNames = map[string]string{"trainer": "Trainer", "pt60": "PT-60 EXP", "swift": "Swift Sport", "meadow": "Meadow 186", "cessna": "Cessna 172SP", "cub": "Piper J-3 Cub"}
var fleet = []string{"trainer", "pt60", "cessna", "cub", "swift", "meadow"}
var airfields = []string{"ridge-hd", "osage", "oaxaca", "cabo", "primavera", field.Winter, field.Lake}

// defaultField opens the menu when no -field is given. It needs no downloads.
const defaultField = "ridge-hd"

var fieldNames = []string{"Pine Ridge HD", "Osage HD", "Oaxaca HD", "Cabo HD", "Primavera HD", "Frost Valley", "Cedar Lake"}
var launchRows = []string{"Aircraft", "Airfield", "Start", "Controller", "", "Wingspan", "Mass", "Dihedral", "Static thrust"}

const (
	controllerRow = 3
	sunRow        = 4
)

func isHDField(id string) bool { return id == "ridge-hd" || field.IsSite(id) }

type flightMenu struct {
	photos                map[string]photo.Field
	startModes            []string
	sun                   int
	preview               *showroom
	root                  string
	gear                  sim.Gear
	weather               sim.Weather
	options               [3][]string
	index                 [3]int
	row                   int
	message               string
	lastWidth, lastHeight int
	lastSelection         [3]int
	models                map[string]aircraft.Model
	controllers           []controllerInfo
	ctl                   int
	dev                   *device
	devID                 string
	screen                *controllerScreen
}

func newFlightMenu(root, craft, field string, gear sim.Gear, weather sim.Weather, g *game) (*flightMenu, error) {
	m := &flightMenu{root: root, gear: gear, weather: weather}
	if g.sunTime != "" {
		m.sun = slices.Index(sunTimes, g.sunTime)
		if m.sun < 0 {
			return nil, fmt.Errorf("use -sun noon, morning or evening")
		}
	}
	m.options[0] = fleet
	m.index[0] = slices.Index(fleet, craft)
	if m.index[0] < 0 {
		return nil, fmt.Errorf("unknown aircraft %q", craft)
	}
	m.models = make(map[string]aircraft.Model)
	for _, id := range fleet {
		model, _, err := aircraft.Profile(id)
		if err != nil {
			return nil, err
		}
		m.models[id] = model
	}
	if field == "" {
		field = defaultField
	}
	m.options[1] = nil
	for _, id := range airfields {
		if isRidge(id) || isHDField(id) {
			m.options[1] = append(m.options[1], id)
			continue
		}
		info, err := os.Stat(filepath.Join(root, fields[id].archive+".zip"))
		if err == nil && info.Mode().IsRegular() {
			m.options[1] = append(m.options[1], id)
		}
	}
	m.photos = make(map[string]photo.Field)
	entries, err := os.ReadDir(filepath.Join(root, "airfields"))
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	for _, entry := range entries {
		id := entry.Name()
		if !photo.ValidID(id) {
			continue
		}
		f, err := photo.Manifest(filepath.Join(root, "airfields", id))
		if err != nil {
			if id == field {
				return nil, err
			}
			fmt.Fprintln(os.Stderr, id, err)
			continue
		}
		m.photos[id] = f
		m.options[1] = append(m.options[1], id)
	}
	m.index[1] = slices.Index(m.options[1], field)
	if m.index[1] < 0 {
		return nil, fmt.Errorf("unknown or unavailable field %q in %q", field, root)
	}
	m.options[2] = []string{"Runway", "Airborne", "Circuit"}
	switch {
	case g.checkControls:
		m.options[2] = []string{"Control check"}
	case g.demo:
		m.options[2] = []string{"Demo"}
	case g.circuit:
		m.index[2] = 2
	}
	m.startModes = m.options[2]
	want := lastController(g.config)
	if g.usb != "" {
		want = g.usb
	}
	m.refreshControllers(g, want)
	if c := m.controller(); c.id != want && g.usb != "" {
		return nil, fmt.Errorf("joystick %q not found", g.usb)
	} else if c.kind == usbController && !loadSetup(g.config, c).calibrated && g.usb == "" {
		m.ctl = 0 // a remembered device that lost its profile falls back to the keyboard
	}
	return m, nil
}
func (m *flightMenu) value(i int) string { return m.options[i][m.index[i]] }
func (m *flightMenu) change(delta int) {
	if m.row == sunRow {
		m.sun = (m.sun + delta + len(sunTimes)) % len(sunTimes)
		return
	}
	if m.row == controllerRow {
		return // needs the game to relist devices, see update
	}
	n := len(m.options[m.row])
	m.index[m.row] = (m.index[m.row] + delta + n) % n
	m.message = ""
}
func (m *flightMenu) prepare(g *game) error {
	if err := m.useController(g); err != nil {
		return err
	}
	gear := m.gear
	gear.Ridge = isRidge(m.value(1))
	if field.IsSite(m.value(1)) {
		gear.Site = m.value(1)
	}
	if gear.Site == field.Winter {
		gear.Rolling = .032
		gear.Lateral = .33
	}
	flight, err := pilot.NewAircraft(gear, m.value(0))
	if err != nil {
		return err
	}
	var scene panorama
	if id := m.value(1); isRidge(id) || isHDField(id) {
		scene.name = id
	} else if f, ok := m.photos[id]; ok {
		pixels, err := photo.Load(filepath.Join(m.root, "airfields", id), f)
		if err != nil {
			return err
		}
		scene = panorama{name: id, sphere: &sphere{Field: f, pixels: pixels}}
	} else if id != "" {
		scene, err = loadField(m.root, id)
		if err != nil {
			return err
		}
	}
	flight.Weather = m.weather
	if g.randomWind {
		flight.Weather = randomWeather(newSeed())
	}
	g.sunTime = sunTimes[m.sun]
	g.circuit = m.value(2) == "Circuit"
	g.runwayStart = (g.start != nil || gear.Site == field.Lake) && m.value(2) == "Runway"
	if g.circuit || g.checkControls || g.runwayStart {
		flight.Runway()
	} else {
		flight.Reset()
	}
	// Live sticks start paused until throttle is low and Space is pressed.
	// A circuit flies itself until T hands over, so sticks don't hold it.
	if g.runwayStart || g.manualRadio() {
		g.gate.Paused = true
	}
	g.flight, g.field, g.craft = flight, scene, m.value(0)
	return nil
}
func (m *flightMenu) draw(g *game) {
	w := g.host.Window
	width, height := float32(w.Width()), float32(w.Height())
	if width < 1 || height < 1 {
		return
	}
	refresh := m.lastWidth != w.Width() || m.lastHeight != w.Height() || m.lastSelection != m.index
	m.lastWidth, m.lastHeight, m.lastSelection = w.Width(), w.Height(), m.index
	a := m.models[m.value(0)]
	label := m.photos[m.value(1)].Name
	if i := slices.Index(airfields, m.value(1)); i >= 0 {
		label = fieldNames[i]
	}
	values := []string{craftNames[m.value(0)], label, m.value(2), short(m.controller().name, 18), "", fmt.Sprintf("%.2f m", a.Wing.Span), fmt.Sprintf("%.2f kg", a.Mass), fmt.Sprintf("%.1f deg", a.Wing.Dihedral*180/math.Pi), fmt.Sprintf("%.1f N", a.Motor.Static)}
	if m.value(1) == field.Lake {
		values[0] += " / floats"
		if values[2] == "Runway" {
			values[2] = "Water"
		}
	}
	names := launchRows
	if isHDField(m.value(1)) {
		names = slices.Clone(launchRows)
		names[sunRow] = "Sun"
		values[sunRow] = sunTimes[m.sun]
	}
	footer := "Enter    Start flight          Esc    Quit"
	if m.row == controllerRow {
		footer = "Enter    Controller setup      Esc    Quit"
	}
	if m.message != "" {
		footer = m.message
	}
	layout := previewBounds(width, height)
	g.settingsPanel.setOpacity(menuOpacity)
	g.settingsPanel.draw(layout.menuWidth, layout.menuHeight, names, values, m.row, "GOFLY   /   Main menu", "FLIGHT", "Up / Down    Select       Left / Right    Change", footer)
	if m.preview != nil && refresh {
		m.preview.show(g, m, layout)
	}
}
func (m *flightMenu) update(g *game, kb *hid.Keyboard) {
	if m.screen != nil {
		m.updateSetup(g, kb)
		return
	}
	count := 4
	if isHDField(m.value(1)) {
		count = 5
	}
	switch {
	case kb.KeyDown(hid.KeyboardKeyEscape):
		g.host.Close()
		return
	case kb.KeyDown(hid.KeyboardKeyUp):
		m.row = (m.row + count - 1) % count
	case kb.KeyDown(hid.KeyboardKeyDown):
		m.row = (m.row + 1) % count
	case kb.KeyDown(hid.KeyboardKeyLeft) && m.row == controllerRow:
		m.selectController(g, -1)
		m.message = ""
	case kb.KeyDown(hid.KeyboardKeyRight) && m.row == controllerRow:
		m.selectController(g, 1)
		m.message = ""
	case kb.KeyDown(hid.KeyboardKeyLeft):
		m.change(-1)
	case kb.KeyDown(hid.KeyboardKeyRight):
		m.change(1)
	case (kb.KeyDown(hid.KeyboardKeyEnter) || kb.KeyDown(hid.KeyboardKeyReturn)) && m.row == controllerRow:
		m.message = ""
		m.openSetup(g)
		m.drawSetup(g)
		return
	case kb.KeyDown(hid.KeyboardKeyEnter) || kb.KeyDown(hid.KeyboardKeyReturn):
		if err := m.prepare(g); err != nil {
			fmt.Fprintln(os.Stderr, err)
			m.message = "Load failed. Change selection or retry."
			if e, ok := err.(menuError); ok {
				m.message = string(e)
			}
		} else {
			if m.preview != nil {
				m.preview.leave()
			}
			g.start = nil
			g.settingsPanel.panel.Base().Hide()
			g.beginFlight()
			return
		}
	}
	m.draw(g)
}

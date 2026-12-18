package main

import (
	"fmt"
	"math"
	"os"
	"slices"
	"strings"
	"time"

	"example.com/rcsim/internal/input"
	"kaijuengine.com/platform/hid"
)

var controllerRows = []string{"Controller", "Calibration", "Roll trim", "Pitch trim", "Yaw trim", "Roll rate", "Pitch rate", "Yaw rate", "Expo", "Mix", "Mix amount", "Roll", "Pitch", "Yaw", "Throttle"}

const (
	rowDevice    = 0
	rowCalibrate = 1
	rowTrim      = 2 // roll, pitch, yaw
	rowRate      = 5 // roll, pitch, yaw
	rowExpo      = 8
	rowMix       = 9
	rowMixAmount = 10
	rowLive      = 11 // first read-only test row
)

// menuError text is shown in the menu footer instead of a generic failure.
type menuError string

func (e menuError) Error() string { return string(e) }

// Circuit and demo fly themselves until T hands control to the selected radio.
func (g *game) manualRadio() bool { return g.radio != nil && !g.circuit && !g.demo }

type controllerScreen struct {
	row      int
	setup    controllerSetup
	cal      *calibrator
	message  string
	raw      axes
	live     input.Command
	signal   bool
	throttle float64
	last     time.Time

	// Keyboard only: the key assignment page.
	keys      keyMap
	keysPage  bool
	keyRow    int
	capturing bool
}

func (m *flightMenu) controller() controllerInfo { return m.controllers[m.ctl] }

// refreshControllers relists devices and keeps the current choice when present.
func (m *flightMenu) refreshControllers(g *game, want string) {
	if want == "" && len(m.controllers) > 0 {
		want = m.controller().id
	}
	m.controllers = []controllerInfo{keyboardInfo}
	m.controllers = append(m.controllers, listDevices()...)
	m.ctl = max(0, slices.IndexFunc(m.controllers, func(c controllerInfo) bool { return c.id == want }))
}

func (m *flightMenu) selectController(g *game, delta int) {
	m.refreshControllers(g, "")
	n := len(m.controllers)
	m.ctl = (m.ctl + delta + n) % n
	if m.dev != nil && m.devID != m.controller().id {
		m.dev.close()
		m.dev, m.devID = nil, ""
	}
}

func (m *flightMenu) openDevice() (*device, error) {
	c := m.controller()
	if m.dev != nil && m.devID == c.id {
		return m.dev, nil
	}
	if m.dev != nil {
		m.dev.close()
		m.dev = nil
	}
	d, err := c.open()
	if err != nil {
		return nil, err
	}
	m.dev, m.devID = d, c.id
	return d, nil
}

// useController applies the menu selection before a flight starts.
func (m *flightMenu) useController(g *game) error {
	c := m.controller()
	s := loadSetup(g.config, c)
	switch c.kind {
	case keyboardController:
		g.radio = nil
	case usbController:
		if !s.calibrated {
			return menuError(fmt.Sprintf("Calibrate %s first (Enter on Controller)", short(c.name, 14)))
		}
		d, err := m.openDevice()
		if err != nil {
			return menuError("Controller disconnected. Reconnect or change it.")
		}
		if g.radio == nil || g.controller.id != c.id {
			g.radio = connect(d, s.profile)
		}
	}
	g.controller, g.tuning, g.keys = c, s.tuning, loadKeys(g.config)
	if err := rememberController(g.config, c); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	return nil
}

func short(s string, n int) string {
	if r := []rune(strings.TrimSpace(s)); len(r) > n {
		return string(r[:n-1]) + "."
	}
	return strings.TrimSpace(s)
}

func (m *flightMenu) openSetup(g *game) {
	m.refreshControllers(g, "")
	m.screen = &controllerScreen{setup: loadSetup(g.config, m.controller()), keys: loadKeys(g.config), last: time.Now()}
	if m.preview != nil {
		m.preview.hide()
	}
	g.settingsPanel.panel.Base().Hide()
	g.controllerPanel.panel.Base().Show()
}
func (m *flightMenu) closeSetup(g *game) {
	m.screen = nil
	g.controllerPanel.panel.Base().Hide()
	g.settingsPanel.panel.Base().Show()
	m.lastWidth = 0 // redraw the aircraft preview
}

func (s *controllerScreen) adjust(delta int) {
	t := &s.setup.tuning
	step := func(v, by, lo, hi float64) float64 {
		return max(lo, min(hi, math.Round((v+float64(delta)*by)*100)/100))
	}
	switch r := s.row; {
	case r >= rowTrim && r < rowRate:
		t.Trim[r-rowTrim] = step(t.Trim[r-rowTrim], .01, -input.MaxTrim, input.MaxTrim)
	case r >= rowRate && r < rowExpo:
		t.Rate[r-rowRate] = step(t.Rate[r-rowRate], .05, input.MinRate, 1)
	case r == rowExpo:
		e := step(t.Expo[0], .05, 0, input.MaxExpo)
		t.Expo = [3]float64{e, e, e}
	case r == rowMix:
		t.Mix = (t.Mix + input.Mix(delta) + input.MixCount) % input.MixCount
		if t.Mix != input.MixOff && t.Amount == 0 {
			t.Amount = .25
		}
	case r == rowMixAmount:
		t.Amount = step(t.Amount, .05, -1, 1)
	}
}

// reset restores the selected row's default, or the whole tuning on the device row.
func (s *controllerScreen) reset() {
	t, d := &s.setup.tuning, input.DefaultTuning()
	switch r := s.row; {
	case r >= rowTrim && r < rowRate:
		t.Trim[r-rowTrim] = 0
	case r >= rowRate && r < rowExpo:
		t.Rate[r-rowRate] = 1
	case r == rowExpo:
		t.Expo = d.Expo
	case r == rowMix || r == rowMixAmount:
		t.Mix, t.Amount = d.Mix, d.Amount
	default:
		*t = d
	}
}

func (m *flightMenu) updateSetup(g *game, kb *hid.Keyboard) {
	s := m.screen
	c := m.controller()
	now := time.Now()
	dt := min(.05, now.Sub(s.last).Seconds())
	s.last = now
	enter := kb.KeyDown(hid.KeyboardKeyEnter) || kb.KeyDown(hid.KeyboardKeyReturn)
	s.sample(g, m, kb, dt)
	if s.keysPage {
		m.updateKeys(g, kb, enter)
		return
	}
	if s.cal != nil {
		switch {
		case kb.KeyDown(hid.KeyboardKeyEscape):
			s.cal, s.message = nil, "Calibration cancelled"
		case enter && !s.signal:
			s.message = "No input. Check the connection."
		case enter:
			done, err := s.cal.capture(s.raw)
			switch {
			case err != nil:
				s.message = err.Error()
				if done {
					s.cal = nil
				}
			case done:
				if err = saveProfile(g.config, c, s.cal.profile); err != nil {
					s.message = "Save failed: " + err.Error()
				} else {
					s.setup.profile, s.setup.calibrated, s.message = s.cal.profile, true, "Calibration saved"
				}
				s.cal = nil
			default:
				s.message = ""
			}
		}
		m.drawSetup(g)
		return
	}
	before := s.setup.tuning
	switch {
	case kb.KeyDown(hid.KeyboardKeyEscape):
		m.closeSetup(g)
		m.draw(g)
		return
	case kb.KeyDown(hid.KeyboardKeyUp):
		s.row = (s.row + rowLive - 1) % rowLive
	case kb.KeyDown(hid.KeyboardKeyDown):
		s.row = (s.row + 1) % rowLive
	case kb.KeyDown(hid.KeyboardKeyLeft) || kb.KeyDown(hid.KeyboardKeyRight):
		delta := 1
		if kb.KeyDown(hid.KeyboardKeyLeft) {
			delta = -1
		}
		if s.row == rowDevice {
			m.selectController(g, delta)
			*s = controllerScreen{row: rowDevice, setup: loadSetup(g.config, m.controller()), keys: loadKeys(g.config), last: now}
			return
		}
		s.adjust(delta)
	case kb.KeyDown(hid.KeyboardKeyBackspace) || kb.KeyDown(hid.KeyboardKeyDelete):
		s.reset()
	case enter && (s.row == rowDevice || s.row == rowCalibrate):
		if c.kind == keyboardController {
			s.keysPage, s.keyRow, s.message = true, 0, ""
		} else if s.signal {
			s.cal, s.message = &calibrator{}, "Keep other sticks still"
		} else {
			s.message = "No input. Check the connection."
		}
	}
	if s.setup.tuning != before {
		s.message = ""
		if err := saveTuning(g.config, c, s.setup.tuning); err != nil {
			s.message = "Save failed: " + err.Error()
		}
	}
	m.drawSetup(g)
}

// sample reads the selected controller so the test rows show what the
// aircraft will receive, after calibration, rates, expo, mix and trim.
func (s *controllerScreen) sample(g *game, m *flightMenu, kb *hid.Keyboard, dt float64) {
	c := m.controller()
	s.signal = false
	var u input.Command
	switch c.kind {
	case keyboardController:
		s.throttle = min(1., max(0., s.throttle+s.keys.throttleStep(kb)*dt*.6))
		u, s.signal = s.keys.command(kb, s.throttle), true
	case usbController:
		d, err := m.openDevice()
		if err == nil {
			s.raw, err = d.read()
		}
		if err != nil {
			s.raw = axes{}
			return
		}
		s.signal = true
		if !s.setup.calibrated || s.cal != nil {
			return
		}
		if u, err = s.setup.profile.Read(s.raw[:]); err != nil {
			s.signal = false
			return
		}
	}
	s.live = s.setup.tuning.Apply(u)
}

// meter draws a short text gauge; signed gauges are centered.
func meter(v float64, signed bool) string {
	const n = 6
	if !signed {
		k := int(math.Round(v * 2 * n))
		return fmt.Sprintf("%3.0f%%   %s%s", 100*v, strings.Repeat("#", k), strings.Repeat("-", 2*n-k))
	}
	k := int(math.Round(math.Abs(v) * n))
	left, right := strings.Repeat("-", n), strings.Repeat("-", n)
	if v < 0 {
		left = strings.Repeat("-", n-k) + strings.Repeat("#", k)
	} else {
		right = strings.Repeat("#", k) + strings.Repeat("-", n-k)
	}
	return fmt.Sprintf("%+4.0f%%   %s|%s", 100*v, left, right)
}

func (s *controllerScreen) values(c controllerInfo) []string {
	t := s.setup.tuning
	pct := func(v float64) string { return fmt.Sprintf("%.0f%%", 100*v) }
	signed := func(v float64) string { return fmt.Sprintf("%+.0f%%", 100*v) }
	cal := "Enter to edit" // the keyboard's Keys row
	switch {
	case c.kind != usbController:
	case s.cal != nil:
		cal = s.cal.prompt()
	case s.setup.calibrated:
		cal = "Done / Enter redo"
	default:
		cal = "Needed / Enter"
	}
	v := []string{"< " + short(c.name, 16) + " >", cal,
		signed(t.Trim[0]), signed(t.Trim[1]), signed(t.Trim[2]),
		pct(t.Rate[0]), pct(t.Rate[1]), pct(t.Rate[2]), pct(t.Expo[0]),
		input.MixNames[t.Mix], signed(t.Amount)}
	if t.Mix == input.MixOff {
		v[rowMixAmount] = "-"
	}
	switch {
	case s.cal != nil:
		// Raw axes help to spot which stick moves which channel.
		for i := 0; i < 4; i++ {
			v = append(v, fmt.Sprintf("A%d %+6d  A%d %+6d", 2*i, s.raw[2*i], 2*i+1, s.raw[2*i+1]))
		}
	case !s.signal && c.kind == usbController && !s.setup.calibrated:
		v = append(v, "Calibrate first", "", "", "")
	case !s.signal:
		v = append(v, "No input", "", "", "")
	default:
		u := s.live
		v = append(v, meter(u.Roll, true), meter(u.Pitch, true), meter(u.Yaw, true), meter(u.Throttle, false))
	}
	return v
}

func (m *flightMenu) drawSetup(g *game) {
	w := g.host.Window
	width, height := float32(w.Width()), float32(w.Height())
	s := m.screen
	keys := "Up / Down    Select       Left / Right    Adjust"
	footer := "Enter    Calibrate     Bksp    Reset     Esc    Back"
	if s.keysPage {
		m.drawKeys(g)
		return
	}
	names := controllerRows
	if m.controller().kind == keyboardController {
		names = slices.Clone(controllerRows)
		names[rowCalibrate] = "Keys"
		footer = "Enter    Keys     Bksp    Reset     Esc    Back"
	}
	if s.cal != nil {
		keys = "Hold the position, then press Enter"
		footer = "Esc    Cancel calibration"
	}
	if s.message != "" {
		footer = s.message
	}
	row := s.row
	if s.cal != nil {
		row = rowCalibrate
	}
	g.controllerPanel.setOpacity(menuOpacity)
	g.controllerPanel.draw(width, height, names, s.values(m.controller()), row, "GOFLY   /   Controller", "SETUP", keys, footer)
}

// keyDefaultsRow follows the eight key rows on the key page.
const keyDefaultsRow = keyActions

func (m *flightMenu) updateKeys(g *game, kb *hid.Keyboard, enter bool) {
	s := m.screen
	before := s.keys
	switch {
	case s.capturing && kb.KeyDown(hid.KeyboardKeyEscape):
		s.capturing, s.message = false, "Unchanged"
	case s.capturing:
		if k, ok := pressedKey(kb); ok {
			if err := s.keys.assign(s.keyRow, k); err != nil {
				s.message = err.Error() + ". Try another key"
			} else {
				s.capturing, s.message = false, keyActionNames[s.keyRow]+" is now "+keyName(k)
			}
		}
	case kb.KeyDown(hid.KeyboardKeyEscape):
		s.keysPage, s.row, s.message = false, rowCalibrate, ""
		m.drawSetup(g)
		return
	case kb.KeyDown(hid.KeyboardKeyUp):
		s.keyRow = (s.keyRow + keyActions) % (keyActions + 1)
	case kb.KeyDown(hid.KeyboardKeyDown):
		s.keyRow = (s.keyRow + 1) % (keyActions + 1)
	case enter && s.keyRow == keyDefaultsRow:
		s.keys, s.message = defaultKeys(), "Default keys restored"
	case enter:
		s.capturing, s.message = true, ""
	case kb.KeyDown(hid.KeyboardKeyBackspace) || kb.KeyDown(hid.KeyboardKeyDelete):
		if s.keyRow < keyActions {
			s.keys.assign(s.keyRow, defaultKeys()[s.keyRow]) // defaults are never reserved
		}
	}
	if s.keys != before {
		if err := saveKeys(g.config, s.keys); err != nil {
			s.message = "Save failed: " + err.Error()
		}
	}
	m.drawKeys(g)
}

func (s *controllerScreen) keyValues() (names, values []string) {
	for i, action := range keyActionNames {
		v := keyName(s.keys[i])
		if s.capturing && i == s.keyRow {
			v = "Press a key..."
		} else if s.keys[i] != defaultKeys()[i] {
			v += "   (was " + keyName(defaultKeys()[i]) + ")"
		}
		names, values = append(names, action), append(values, v)
	}
	u := s.live
	names = append(names, "Defaults", "", "Roll", "Pitch", "Yaw", "Throttle", "")
	values = append(values, "Enter to restore", "", meter(u.Roll, true), meter(u.Pitch, true), meter(u.Yaw, true), meter(u.Throttle, false), "")
	return names, values
}

func (m *flightMenu) drawKeys(g *game) {
	w := g.host.Window
	s := m.screen
	keys, footer := "Up / Down    Select       Hold keys to test", "Enter    Change     Bksp    Default     Esc    Back"
	if s.capturing {
		keys, footer = "Press the new key for "+strings.ToLower(keyActionNames[s.keyRow]), "Esc    Cancel"
	}
	if s.message != "" {
		footer = s.message
	}
	names, values := s.keyValues()
	g.controllerPanel.setOpacity(menuOpacity)
	g.controllerPanel.draw(float32(w.Width()), float32(w.Height()), names, values, s.keyRow, "GOFLY   /   Keys", "SETUP", keys, footer)
}

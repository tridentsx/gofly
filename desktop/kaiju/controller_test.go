package main

import (
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/rcsim/internal/input"
	"example.com/rcsim/internal/sim"
	"kaijuengine.com/engine"
	"kaijuengine.com/engine/assets"
	"kaijuengine.com/platform/hid"
	"kaijuengine.com/platform/windowing"
)

// fakeStick is a USB controller whose axes the test moves directly.
type fakeStick struct{ raw axes }

func (f *fakeStick) info() controllerInfo {
	return controllerInfo{kind: usbController, name: "Test transmitter", id: "test:1", dir: "test", slot: 7,
		open: func() (*device, error) {
			return &device{read: func() (axes, error) { return f.raw, nil }, close: func() {}}, nil
		}}
}

func setupGame(t *testing.T, stick *fakeStick) (*game, *flightMenu) {
	t.Helper()
	previous := listDevices
	listDevices = func() []controllerInfo { return []controllerInfo{stick.info()} }
	t.Cleanup(func() { listDevices = previous })
	host := engine.NewHost("controller", nil, assets.NewMockDB(nil))
	host.Window = windowing.NewHeadless(1280, 720)
	g := &game{host: host, config: t.TempDir(), tuning: input.DefaultTuning()}
	g.ui.Host = host
	g.initSettingsPanel(nil)
	g.settingsPanel.panel.Base().Show()
	m, err := newFlightMenu(t.TempDir(), "trainer", "", sim.GrassGear(), sim.Weather{}, g)
	if err != nil {
		t.Fatal(err)
	}
	g.start = m
	return g, m
}

func press(g *game, m *flightMenu, keys ...hid.KeyboardKey) {
	for _, key := range keys {
		var kb hid.Keyboard
		kb.SetKeyDown(key)
		m.update(g, &kb)
		g.settingsPanel.panel.Base().Clean()
		g.controllerPanel.panel.Base().Clean()
	}
}

func TestControllerSetup(t *testing.T) {
	stick := &fakeStick{}
	g, m := setupGame(t, stick)
	if m.controller().kind != keyboardController {
		t.Fatal("keyboard should be the default")
	}
	press(g, m, hid.KeyboardKeyDown, hid.KeyboardKeyDown, hid.KeyboardKeyDown, hid.KeyboardKeyRight)
	if m.row != controllerRow || m.controller().id != "test:1" {
		t.Fatal(m.row, m.controller().name)
	}
	press(g, m, hid.KeyboardKeyEnter)
	if m.screen == nil || g.start == nil {
		t.Fatal("Enter on Controller must open setup, not start the flight")
	}
	// An uncalibrated stick cannot fly, and the menu says why.
	press(g, m, hid.KeyboardKeyEscape, hid.KeyboardKeyUp, hid.KeyboardKeyEnter)
	if g.start == nil || !strings.HasPrefix(m.message, "Calibrate Test transmit") {
		t.Fatal(m.message)
	}
	press(g, m, hid.KeyboardKeyDown, hid.KeyboardKeyEnter)

	// Calibrate through the menu: roll on axis 2, pitch 0, yaw 5, throttle 3.
	press(g, m, hid.KeyboardKeyDown, hid.KeyboardKeyEnter)
	if m.screen.cal == nil {
		t.Fatal("calibration did not start", m.screen.message)
	}
	for _, axis := range []int{2, 0, 5, 3} {
		for _, v := range []int{0, 30000, -30000} {
			stick.raw = axes{}
			stick.raw[axis] = v
			press(g, m, hid.KeyboardKeyEnter)
		}
	}
	s := m.screen
	if s.cal != nil || !s.setup.calibrated || s.message != "Calibration saved" {
		t.Fatal(s.message, s.cal)
	}
	if !loadSetup(g.config, m.controller()).calibrated {
		t.Fatal("profile not stored")
	}

	// Pitch trim +3%, roll rate 50%, aileron to rudder mix at 25%.
	press(g, m, hid.KeyboardKeyDown, hid.KeyboardKeyDown, hid.KeyboardKeyRight, hid.KeyboardKeyRight, hid.KeyboardKeyRight)
	press(g, m, hid.KeyboardKeyDown, hid.KeyboardKeyDown)
	for range 10 {
		press(g, m, hid.KeyboardKeyLeft)
	}
	press(g, m, hid.KeyboardKeyDown, hid.KeyboardKeyDown, hid.KeyboardKeyDown, hid.KeyboardKeyDown, hid.KeyboardKeyRight)
	want := input.DefaultTuning()
	want.Trim[1], want.Rate[0], want.Mix, want.Amount = .03, .5, input.MixAileronRudder, .25
	if s.setup.tuning != want {
		t.Fatalf("%+v", s.setup.tuning)
	}
	if loadSetup(g.config, m.controller()).tuning != want {
		t.Fatal("tuning not stored")
	}

	// Full right roll and low throttle on the live test rows.
	stick.raw = axes{}
	stick.raw[2], stick.raw[3] = 32767, -30000
	press(g, m, hid.KeyboardKeyF2) // any key: one frame samples the stick
	near := func(a, b float64) bool { return math.Abs(a-b) < 1e-6 }
	if !near(s.live.Roll, .5) || !near(s.live.Yaw, .125) || !near(s.live.Pitch, .03) || s.live.Throttle != 0 {
		t.Fatalf("%+v", s.live)
	}
	values := s.values(m.controller())
	if len(values) != len(controllerRows) || !strings.HasPrefix(values[rowLive], " +50%") {
		t.Fatal(values)
	}
	// Backspace resets just the selected row.
	press(g, m, hid.KeyboardKeyBackspace)
	if s.setup.tuning.Mix != input.MixOff || s.setup.tuning.Trim[1] != .03 {
		t.Fatalf("%+v", s.setup.tuning)
	}

	press(g, m, hid.KeyboardKeyEscape)
	if m.screen != nil || !g.settingsPanel.panel.Base().IsActive() {
		t.Fatal("did not return to the main menu")
	}
	if err := m.prepare(g); err != nil {
		t.Fatal(err)
	}
	if g.radio == nil || !g.gate.Paused || g.tuning.Trim[1] != .03 || lastController(g.config) != "test:1" {
		t.Fatal("controller not applied to the flight")
	}
	deadline := time.Now().Add(time.Second)
	for {
		if u, ok := g.radio.poll(time.Now()); ok {
			if u.Roll != 1 {
				t.Fatal(u)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("no samples from the controller")
		}
		time.Sleep(10 * time.Millisecond)
	}

	// The next session starts with the remembered, calibrated stick.
	if _, m2 := setupGameWithConfig(t, stick, g.config); m2.controller().id != "test:1" {
		t.Fatal("selection not remembered")
	}
}

func setupGameWithConfig(t *testing.T, stick *fakeStick, config string) (*game, *flightMenu) {
	g := &game{config: config}
	previous := listDevices
	listDevices = func() []controllerInfo { return []controllerInfo{stick.info()} }
	defer func() { listDevices = previous }()
	m, err := newFlightMenu(t.TempDir(), "trainer", "", sim.GrassGear(), sim.Weather{}, g)
	if err != nil {
		t.Fatal(err)
	}
	return g, m
}

func TestControllerPanelFits(t *testing.T) {
	g, m := setupGame(t, &fakeStick{})
	m.row = controllerRow
	press(g, m, hid.KeyboardKeyEnter)
	p := &g.controllerPanel
	for _, size := range [][2]int{{1280, 720}, {1920, 1080}, {800, 600}, {360, 640}} {
		g.host.Window = windowing.NewHeadless(size[0], size[1])
		press(g, m, hid.KeyboardKeyF2)
		bounds := p.panel.Base().Layout().PixelSize()
		if bounds[0] > float32(size[0]) || bounds[1] > float32(size[1]) {
			t.Fatal(size, bounds)
		}
	}
}

func TestMeter(t *testing.T) {
	for v, want := range map[float64]string{0: "  +0%   ------|------", .5: " +50%   ------|###---", -1: "-100%   ######|------"} {
		if got := meter(v, true); got != want {
			t.Fatalf("%v %q", v, got)
		}
	}
	if got := meter(.25, false); got != " 25%   ###---------" {
		t.Fatalf("%q", got)
	}
}

func TestCalibratorRetriesChannel(t *testing.T) {
	var c calibrator
	for _, v := range []int{0, 30000, -30000} {
		raw := axes{}
		raw[1] = v
		if _, err := c.capture(raw); err != nil {
			t.Fatal(err)
		}
	}
	// Moving the same axis for pitch is rejected and pitch starts again.
	for i, v := range []int{0, 30000, -30000} {
		raw := axes{}
		raw[1] = v
		_, err := c.capture(raw)
		if (i == 2) != (err != nil) {
			t.Fatal(i, err)
		}
	}
	if c.step != 3 || !strings.HasPrefix(c.prompt(), "4/12  Elevator center") {
		t.Fatal(c.step, c.prompt())
	}
}

func TestControllerRows(t *testing.T) {
	if controllerRows[rowCalibrate] != "Calibration" || controllerRows[rowTrim+1] != "Pitch trim" || controllerRows[rowRate+2] != "Yaw rate" ||
		controllerRows[rowExpo] != "Expo" || controllerRows[rowMix] != "Mix" || controllerRows[rowMixAmount] != "Mix amount" || controllerRows[rowLive+3] != "Throttle" || len(controllerRows) != rowLive+4 {
		t.Fatal("row constants out of step with labels")
	}
}

func TestHIDAxes(t *testing.T) {
	for _, c := range [][4]int64{{0, 0, 2047, -32768}, {2047, 0, 2047, 32767}, {1024, 0, 2047, 16}, {-5, -127, 127, -1291}, {9, 5, 5, 0}} {
		if got := scaleHID(c[0], c[1], c[2]); got != int(c[3]) {
			t.Fatal(c, got)
		}
	}
	got := sortAxes([]hidAxis{{page: 2, usage: 0xbb}, {page: 1, usage: 0x31}, {page: 1, usage: 0x30}, {page: 1, usage: 0x31}, {page: 1, usage: 0x35},
		{page: 1, usage: 0x32}, {page: 1, usage: 0x33}, {page: 1, usage: 0x34}, {page: 1, usage: 0x36}, {page: 1, usage: 0x37}})
	var usages []uint32
	for _, a := range got {
		usages = append(usages, a.usage)
	}
	if !slices.Equal(usages, []uint32{0x30, 0x31, 0x32, 0x33, 0x34, 0x35, 0x36, 0x37}) {
		t.Fatalf("%x", usages)
	}
}

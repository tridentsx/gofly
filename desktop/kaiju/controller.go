package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"example.com/rcsim/internal/input"
)

// Raw positions from a joystick in -32768..32767. WinMM fills the first six.
type axes [8]int

// listDevices is replaced in tests.
var listDevices = listControllers

type controllerKind int

const (
	keyboardController controllerKind = iota
	usbController
)

// device is an opened joystick. read reports an error while it is unplugged
// and recovers on its own once the same device returns.
type device struct {
	read  func() (axes, error)
	close func()
}

type controllerInfo struct {
	kind controllerKind
	name string
	id   string // stable identity, hashed into the saved profile name
	dir  string // config subfolder, kept per platform for existing profiles
	slot int    // platform index used by -usb
	open func() (*device, error)
}

var (
	keyboardInfo = controllerInfo{kind: keyboardController, name: "Keyboard", id: "keyboard", dir: "keyboard", slot: -1}
)

func (c controllerInfo) profilePath(config string) string {
	return filepath.Join(config, c.dir, fmt.Sprintf("%x.json", sha256.Sum256([]byte(c.id))))
}
func (c controllerInfo) tuningPath(config string) string {
	return strings.TrimSuffix(c.profilePath(config), ".json") + "-tuning.json"
}

// The profile maps axes; tuning holds trim, rates, expo and mixes.
// An empty config directory (tests) keeps everything in memory.
type controllerSetup struct {
	profile    input.Profile
	calibrated bool
	tuning     input.Tuning
}

func loadSetup(config string, c controllerInfo) controllerSetup {
	s := controllerSetup{tuning: input.DefaultTuning()}
	if config == "" {
		return s
	}
	if c.kind == usbController {
		data, err := os.ReadFile(c.profilePath(config))
		s.calibrated = err == nil && json.Unmarshal(data, &s.profile) == nil && s.profile.Validate(len(axes{})) == nil
	}
	var t input.Tuning
	if data, err := os.ReadFile(c.tuningPath(config)); err == nil && json.Unmarshal(data, &t) == nil && t.Validate() == nil {
		s.tuning = t
	}
	return s
}

func writeJSON(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}
func saveProfile(config string, c controllerInfo, p input.Profile) error {
	if err := p.Validate(len(axes{})); err != nil {
		return err
	}
	if config == "" {
		return nil
	}
	return writeJSON(c.profilePath(config), p)
}
func saveTuning(config string, c controllerInfo, t input.Tuning) error {
	if err := t.Validate(); err != nil {
		return err
	}
	if config == "" {
		return nil
	}
	return writeJSON(c.tuningPath(config), t)
}

// The last controller used to fly is remembered by identity.
func lastController(config string) string {
	if config == "" {
		return ""
	}
	data, _ := os.ReadFile(filepath.Join(config, "controller"))
	return strings.TrimSpace(string(data))
}
func rememberController(config string, c controllerInfo) error {
	if config == "" {
		return nil
	}
	if err := os.MkdirAll(config, 0700); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(config, "controller"), []byte(c.id+"\n"), 0600)
}

func configDir() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "gofly")
}

// calibrator walks the twelve stick positions that define a profile.
type calibrator struct {
	step    int
	snaps   [3]axes
	profile input.Profile
}

var calibrationSteps = [4][3]string{
	{"Roll center", "Roll right", "Roll left"},
	{"Elevator center", "Elevator pull", "Elevator push"},
	{"Rudder center", "Rudder right", "Rudder left"},
	{"Throttle low", "Throttle high", "Throttle low"},
}

func (c *calibrator) prompt() string {
	return fmt.Sprintf("%d/12  %s", c.step+1, calibrationSteps[c.step/3][c.step%3])
}

// capture records one position. A failed channel restarts at its center.
func (c *calibrator) capture(raw axes) (done bool, err error) {
	i := c.step / 3
	c.snaps[c.step%3] = raw
	if c.step%3 < 2 {
		c.step++
		return false, nil
	}
	ch, err := input.Discover(c.snaps[0][:], c.snaps[1][:], c.snaps[2][:], i == 3)
	if err == nil {
		for _, prev := range c.profile[:i] {
			if prev.Axis == ch.Axis {
				err = fmt.Errorf("axis %d already assigned", ch.Axis)
			}
		}
	}
	if err != nil {
		c.step -= 2
		return false, err
	}
	c.profile[i] = ch
	c.step++
	if c.step < 12 {
		return false, nil
	}
	return true, c.profile.Validate(len(axes{}))
}

// connect streams calibrated commands from an opened device into a receiver.
func connect(d *device, p input.Profile) *receiver {
	r := &receiver{}
	go func() {
		ticker := time.NewTicker(8 * time.Millisecond)
		defer ticker.Stop()
		for range ticker.C {
			now := time.Now()
			raw, err := d.read()
			if err != nil {
				r.publish(input.Sample{})
				continue
			}
			cmd, err := p.Read(raw[:])
			r.publish(input.Sample{Connected: err == nil, Command: cmd, UnixMillis: now.UnixMilli()})
		}
	}()
	return r
}

func findSlot(slot int) (controllerInfo, error) {
	for _, c := range listDevices() {
		if c.slot == slot {
			return c, nil
		}
	}
	return controllerInfo{}, fmt.Errorf("joystick %d not found, try -list-usb", slot)
}

// nativeRadio serves the terminal joystick flags. Flying with -usb INDEX only
// selects the device here; prepare opens it like a menu selection.
func (g *game) nativeRadio(slot int, list, calibrate, monitor bool) error {
	if list {
		found := listDevices()
		if len(found) == 0 {
			return errors.New(noControllers)
		}
		for _, c := range found {
			d, err := c.open()
			var raw axes
			if err == nil {
				raw, _ = d.read()
				d.close()
			}
			fmt.Printf("%d  %s  %v\n", c.slot, c.name, raw)
		}
		return nil
	}
	c, err := findSlot(slot)
	if err != nil {
		return err
	}
	fmt.Printf("Joystick %d  %s\n", slot, c.name)
	if calibrate {
		d, err := c.open()
		if err != nil {
			return err
		}
		defer d.close()
		p, err := calibrateRadio(os.Stdin, os.Stdout, d.read)
		if err != nil {
			return err
		}
		if err = saveProfile(g.config, c, p); err != nil {
			return err
		}
		fmt.Println("Saved", c.profilePath(g.config))
		return nil
	}
	s := loadSetup(g.config, c)
	if !s.calibrated {
		return fmt.Errorf("calibrate first: Controller in the main menu, or -usb %d -calibrate", slot)
	}
	if monitor {
		d, err := c.open()
		if err != nil {
			return err
		}
		defer d.close()
		fmt.Println("Move each stick to verify direction and throttle range. Ctrl+C to exit.")
		for {
			raw, err := d.read()
			if err != nil {
				return err
			}
			u, err := s.profile.Read(raw[:])
			if err != nil {
				return err
			}
			u = s.tuning.Apply(u)
			fmt.Printf("\rRoll %+.2f  Pitch %+.2f  Yaw %+.2f  Throttle %3.0f%%  ", u.Roll, u.Pitch, u.Yaw, 100*u.Throttle)
			time.Sleep(50 * time.Millisecond)
		}
	}
	g.usb = c.id
	return nil
}

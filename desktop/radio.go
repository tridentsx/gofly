package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"example.com/rcsim/internal/input"
)

type radio struct {
	stick
	profile           input.Profile
	calibrated        bool
	step              int
	neutral, positive []int
	message, path     string
}

func (r *radio) load(dir string) {
	r.path = filepath.Join(dir, fmt.Sprintf("%x.json", sha256.Sum256([]byte(r.id))))
	r.calibrated = false
	r.profile = input.Profile{}
	r.step = 0
	b, err := os.ReadFile(r.path)
	if err == nil && json.Unmarshal(b, &r.profile) == nil && r.profile.Validate(len(r.axes)) == nil {
		r.calibrated = true
		r.message = "PROFILE LOADED"
	} else {
		r.message = "CALIBRATE ALL FOUR CHANNELS"
	}
}
func (r *radio) save() error {
	if err := r.profile.Validate(len(r.axes)); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(r.path), 0700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(r.profile, "", "  ")
	if err != nil {
		return err
	}
	if err = os.WriteFile(r.path, b, 0600); err != nil {
		return err
	}
	r.calibrated = true
	r.message = "PROFILE SAVED"
	return nil
}

func (r *radio) capture() error {
	if r.calibrated {
		return nil
	}
	i := r.step / 3
	switch r.step % 3 {
	case 0:
		r.neutral = slices.Clone(r.axes)
	case 1:
		r.positive = slices.Clone(r.axes)
	case 2:
		ch, err := input.Discover(r.neutral, r.positive, r.axes, i == 3)
		if err == nil {
			for _, c := range r.profile[:i] {
				if c.Axis == ch.Axis {
					err = fmt.Errorf("axis %d already assigned", ch.Axis)
				}
			}
		}
		if err != nil {
			r.step -= 2
			return err
		}
		r.profile[i] = ch
		if i == 3 {
			return r.save()
		}
	}
	r.step++
	r.message = ""
	return nil
}

var channels = []string{"ROLL", "PITCH", "YAW", "THROTTLE"}

func (r *radio) monitor(s screen, u input.Command) {
	s.box(20, 86, 680, 542, 0x112d40)
	s.text(40, 108, 0x85e4cd, "USB  /  RAW INPUT")
	if r.j == nil {
		s.text(40, 150, 0xffffff, "Disconnected - waiting for device")
		return
	}
	s.text(40, 140, 0xffffff, fmt.Sprintf("%.38s", r.name))
	for i, v := range r.axes {
		if i >= 16 {
			break
		}
		x, y := 40+(i/8)*320, 176+i%8*23
		s.text(x, y, 0xffffff, fmt.Sprintf("%02d %6d", i, v))
		s.box(x+160, y+5, 132, 6, 0x456072)
		s.box(x+224+v*64/32768, y, 5, 16, 0xffb347)
	}
	pressed := ""
	for i, b := range r.buttons {
		if b {
			pressed += fmt.Sprintf(" %d", i)
		}
	}
	s.text(40, 370, 0x85e4cd, fmt.Sprintf("Buttons:%s   Hats: %v", pressed, r.hats))
	if r.calibrated {
		for i, v := range []float64{u.Roll, u.Pitch, u.Yaw, u.Throttle} {
			c := r.profile[i]
			s.text(40, 406+26*i, 0xffffff, fmt.Sprintf("%d %-8s A%02d %+.2f REV:%t DB:%.2f", i+1, channels[i], c.Axis, v, c.Reverse, c.Deadband))
		}
		s.text(40, 526, 0xffc372, "1-4 reverse   +/- deadband   C redo")
	} else {
		i := r.step / 3
		target := []string{"CENTER", []string{"RIGHT", "PULL", "RIGHT", "HIGH"}[i], []string{"LEFT", "PUSH", "LEFT", "LOW"}[i]}[r.step%3]
		s.text(40, 422, 0xffffff, fmt.Sprintf("%d/4  %s  >  %s", i+1, channels[i], target))
		s.text(40, 462, 0xffc372, "Hold position and press ENTER")
	}
	s.text(40, 580, 0x85e4cd, r.message)
}

// stream sends calibrated input only. A missing profile is a disconnected source.
func stream(index int) error {
	if index < 0 {
		return fmt.Errorf("select a device with -usb")
	}
	if err := os.Setenv("SDL_JOYSTICK_ALLOW_BACKGROUND_EVENTS", "1"); err != nil {
		return err
	}
	if err := joystickOnly(); err != nil {
		return err
	}
	defer quitJoystick()
	var r radio
	defer r.close()
	dir, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	output := json.NewEncoder(os.Stdout)
	timer := time.NewTicker(4 * time.Millisecond)
	defer timer.Stop()
	for range timer.C {
		sample := input.Sample{UnixMillis: time.Now().UnixMilli()}
		wasConnected := r.j != nil
		if r.poll(index) {
			if !wasConnected {
				r.load(filepath.Join(dir, "gofly", "profiles"))
				if !r.calibrated {
					fmt.Fprintln(os.Stderr, "No valid transmitter profile. Calibrate in the SDL window first.")
				}
			}
			if r.calibrated {
				sample.Command, err = r.profile.Read(r.axes)
				sample.Connected = err == nil
			}
		}
		if err := output.Encode(sample); err != nil {
			return err
		}
	}
	return nil
}

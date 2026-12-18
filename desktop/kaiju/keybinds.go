package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"example.com/rcsim/internal/input"
	"kaijuengine.com/platform/hid"
)

// Keyboard flight controls, in pairs of negative and positive direction.
const (
	keyRollLeft = iota
	keyRollRight
	keyPitchPush
	keyPitchPull
	keyYawLeft
	keyYawRight
	keyThrottleDown
	keyThrottleUp
	keyActions
)

var keyActionNames = [keyActions]string{"Roll left", "Roll right", "Pitch push", "Pitch pull", "Yaw left", "Yaw right", "Throttle down", "Throttle up"}

type keyMap [keyActions]hid.KeyboardKey

func defaultKeys() keyMap {
	return keyMap{hid.KeyboardKeyA, hid.KeyboardKeyD, hid.KeyboardKeyW, hid.KeyboardKeyS,
		hid.KeyboardKeyJ, hid.KeyboardKeyL, hid.KeyboardKeyQ, hid.KeyboardKeyE}
}

// reservedKeys run simulator functions in flight or drive the menus, so they
// cannot also fly the aircraft.
var reservedKeys = map[hid.KeyboardKey]string{
	hid.KeyboardKeyEscape: "Quit", hid.KeyboardKeySpace: "Pause", hid.KeyboardKeyF1: "Settings",
	hid.KeyboardKeyEnter: "Menu select", hid.KeyboardKeyReturn: "Menu select",
	hid.KeyboardKeyR: "Reset", hid.KeyboardKeyB: "Rewind", hid.KeyboardKeyN: "Rewind", hid.KeyboardKeyH: "Half speed",
	hid.KeyboardKeyZ: "Zoom", hid.KeyboardKeyC: "Rear view", hid.KeyboardKeyV: "Close-up", hid.KeyboardKeyX: "Smoke",
	hid.KeyboardKeyM: "Mute", hid.KeyboardKeyT: "Take over", hid.KeyboardKeyP: "Approach", hid.KeyboardKeyG: "Runway",
}

// command reads the bound keys. Throttle is integrated by the caller.
func (k keyMap) command(kb *hid.Keyboard, throttle float64) input.Command {
	axis := func(neg, pos int) float64 {
		var v float64
		if kb.KeyHeld(k[neg]) {
			v--
		}
		if kb.KeyHeld(k[pos]) {
			v++
		}
		return v
	}
	return input.Command{Roll: .4 * axis(keyRollLeft, keyRollRight), Pitch: .4 * axis(keyPitchPush, keyPitchPull),
		Yaw: .45 * axis(keyYawLeft, keyYawRight), Throttle: throttle}
}

// throttleStep is -1, 0 or +1 from the throttle keys.
func (k keyMap) throttleStep(kb *hid.Keyboard) float64 {
	var v float64
	if kb.KeyHeld(k[keyThrottleDown]) {
		v--
	}
	if kb.KeyHeld(k[keyThrottleUp]) {
		v++
	}
	return v
}

// assign binds key to an action. A key already used by another action moves
// there, so no key ever does two things.
func (k *keyMap) assign(action int, key hid.KeyboardKey) error {
	if use, ok := reservedKeys[key]; ok {
		return fmt.Errorf("%s is used for %s", keyName(key), use)
	}
	if _, named := keyNames[key]; !named {
		return fmt.Errorf("%s cannot be saved", keyName(key))
	}
	for i, other := range k {
		if other == key && i != action {
			k[i] = k[action]
		}
	}
	k[action] = key
	return nil
}

func (k keyMap) valid() bool {
	for i, key := range k {
		if key <= hid.KeyBoardKeyInvalid || key >= hid.KeyboardKeyMaximum {
			return false
		}
		if _, ok := reservedKeys[key]; ok {
			return false
		}
		for _, other := range k[:i] {
			if other == key {
				return false
			}
		}
	}
	return true
}

func keysPath(config string) string { return filepath.Join(config, "keyboard", "keys.json") }

// Keys are stored by name so the file stays readable and survives engine
// renumbering of its key enum.
func loadKeys(config string) keyMap {
	k := defaultKeys()
	if config == "" {
		return k
	}
	data, err := os.ReadFile(keysPath(config))
	var names map[string]string
	if err != nil || json.Unmarshal(data, &names) != nil {
		return k
	}
	loaded := k
	for i, action := range keyActionNames {
		if key, ok := hid.LookupKey(names[action]); ok {
			loaded[i] = key
		}
	}
	if !loaded.valid() {
		return k
	}
	return loaded
}
func saveKeys(config string, k keyMap) error {
	if !k.valid() || config == "" {
		return nil
	}
	names := map[string]string{}
	for i, action := range keyActionNames {
		names[action] = keyNames[k[i]] // Kaiju's own lower-case name
	}
	return writeJSON(keysPath(config), names)
}

// keyName is the longest name Kaiju knows for a key, so "Delete" wins over
// "Del". Names round-trip through hid.LookupKey.
var keyNames = func() map[hid.KeyboardKey]string {
	m := map[hid.KeyboardKey]string{}
	for _, name := range hid.KeyboardNames() {
		key, _ := hid.LookupKey(name)
		if len(name) > len(m[key]) {
			m[key] = name
		}
	}
	return m
}()

func keyName(k hid.KeyboardKey) string {
	if name, ok := keyNames[k]; ok {
		return strings.ToUpper(name[:1]) + name[1:]
	}
	return fmt.Sprintf("Key %d", int(k))
}

// pressedKey is the first key that went down this frame.
func pressedKey(kb *hid.Keyboard) (hid.KeyboardKey, bool) {
	for k := hid.KeyboardKey(0); k < hid.KeyboardKeyMaximum; k++ {
		if kb.KeyDown(k) {
			return k, true
		}
	}
	return hid.KeyBoardKeyInvalid, false
}

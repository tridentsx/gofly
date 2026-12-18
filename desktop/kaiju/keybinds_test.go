package main

import (
	"os"
	"strings"
	"testing"

	"kaijuengine.com/platform/hid"
)

func TestKeyAssignmentPage(t *testing.T) {
	g, m := setupGame(t, &fakeStick{})
	m.row = controllerRow
	press(g, m, hid.KeyboardKeyEnter) // open setup with the keyboard selected
	press(g, m, hid.KeyboardKeyDown, hid.KeyboardKeyEnter)
	s := m.screen
	if !s.keysPage || s.keyRow != 0 {
		t.Fatal("Keys row did not open the key page")
	}
	names, values := s.keyValues()
	if len(names) != len(controllerRows) || names[0] != "Roll left" || values[0] != "A" || values[keyThrottleUp] != "E" {
		t.Fatal(names, values)
	}

	// Roll left: a reserved key is refused and capture continues.
	press(g, m, hid.KeyboardKeyEnter, hid.KeyboardKeyR)
	if !s.capturing || !strings.Contains(s.message, "R is used for Reset") {
		t.Fatal(s.capturing, s.message)
	}
	press(g, m, hid.KeyboardKeyLeft)
	if s.capturing || s.keys[keyRollLeft] != hid.KeyboardKeyLeft {
		t.Fatal(s.keys, s.message)
	}
	// Roll right takes Left too: the two actions swap, never sharing a key.
	press(g, m, hid.KeyboardKeyDown, hid.KeyboardKeyEnter, hid.KeyboardKeyLeft)
	if s.keys[keyRollRight] != hid.KeyboardKeyLeft || s.keys[keyRollLeft] != hid.KeyboardKeyD {
		t.Fatal("no swap", s.keys)
	}
	if loadKeys(g.config) != s.keys {
		t.Fatal("not saved")
	}
	// Holding the new key moves the live roll bar.
	press(g, m, hid.KeyboardKeyLeft)
	if s.live.Roll != .4 {
		t.Fatal("live test", s.live)
	}
	// Escape while capturing leaves the key alone.
	press(g, m, hid.KeyboardKeyEnter, hid.KeyboardKeyEscape)
	if !s.keysPage || s.keys[keyRollRight] != hid.KeyboardKeyLeft {
		t.Fatal("cancel changed the key")
	}
	// Backspace restores one action's default key.
	press(g, m, hid.KeyboardKeyBackspace)
	if s.keys[keyRollRight] != hid.KeyboardKeyD || s.keys[keyRollLeft] != hid.KeyboardKeyLeft {
		t.Fatal(s.keys)
	}

	// The flight uses the saved keys.
	press(g, m, hid.KeyboardKeyEscape)
	if s.keysPage || s.row != rowCalibrate {
		t.Fatal("did not return to setup")
	}
	press(g, m, hid.KeyboardKeyEscape)
	if err := m.prepare(g); err != nil {
		t.Fatal(err)
	}
	var kb hid.Keyboard
	kb.SetKeyDown(hid.KeyboardKeyLeft)
	if g.keys[keyRollLeft] != hid.KeyboardKeyLeft || g.keys.command(&kb, 0).Roll != -.4 {
		t.Fatal("flight keys", g.keys)
	}

	// Defaults row restores everything.
	m.row = controllerRow
	press(g, m, hid.KeyboardKeyEnter, hid.KeyboardKeyDown, hid.KeyboardKeyEnter)
	for range keyActions {
		press(g, m, hid.KeyboardKeyDown)
	}
	press(g, m, hid.KeyboardKeyEnter)
	if m.screen.keys != defaultKeys() || loadKeys(g.config) != defaultKeys() {
		t.Fatal("defaults not restored")
	}
}

func TestKeyFile(t *testing.T) {
	dir := t.TempDir()
	k := defaultKeys()
	if err := k.assign(keyThrottleUp, hid.KeyboardKeyPageUp); err != nil {
		t.Fatal(err)
	}
	if err := saveKeys(dir, k); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(keysPath(dir))
	if !strings.Contains(string(data), `"Throttle up": "pageup"`) || loadKeys(dir) != k {
		t.Fatal(string(data))
	}
	// A hand-edited file that reuses or reserves a key falls back to defaults.
	for _, bad := range []string{`{"Roll left": "d"}`, `{"Yaw left": "space"}`} {
		if err := os.WriteFile(keysPath(dir), []byte(bad), 0600); err != nil {
			t.Fatal(err)
		}
		if loadKeys(dir) != defaultKeys() {
			t.Fatal("accepted", bad)
		}
	}
	if err := k.assign(keyRollLeft, hid.KeyboardKeyMaximum-1); err == nil && keyNames[hid.KeyboardKeyMaximum-1] == "" {
		t.Fatal("unnamed key accepted")
	}
	for key, name := range keyNames {
		if back, ok := hid.LookupKey(keyName(key)); !ok || back != key {
			t.Fatal("name does not round-trip", name)
		}
	}
}

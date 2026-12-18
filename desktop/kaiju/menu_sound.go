package main

import (
	_ "embed"
	"fmt"
	"os"

	"kaijuengine.com/engine/assets"
	"kaijuengine.com/platform/audio"
	"kaijuengine.com/platform/hid"
)

//go:embed startup/menu-move.wav
var menuMoveWAV []byte

//go:embed startup/menu-select.wav
var menuSelectWAV []byte

// menuSounds click when moving between rows and when changing or choosing a
// value, in the main menu, its controller and key pages, and F1 settings.
type menuSounds struct {
	move, choose *audio.AudioClip
	failed       bool
}

const menuSoundGain = .55

func (m *menuSounds) load(a *audio.Audio) bool {
	if m.move != nil || m.failed {
		return !m.failed
	}
	db := assets.NewMockDB(map[string][]byte{"gofly-menu-move.wav": menuMoveWAV, "gofly-menu-select.wav": menuSelectWAV})
	var err error
	if m.move, err = a.LoadSound(db, "gofly-menu-move.wav"); err == nil {
		m.choose, err = a.LoadSound(db, "gofly-menu-select.wav")
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "Menu sounds:", err)
		m.failed = true
	}
	return !m.failed
}

// menuKey picks the sound for this frame's menu key, if any.
func menuKey(kb *hid.Keyboard) (move, choose bool) {
	move = kb.KeyDown(hid.KeyboardKeyUp) || kb.KeyDown(hid.KeyboardKeyDown)
	choose = kb.KeyDown(hid.KeyboardKeyLeft) || kb.KeyDown(hid.KeyboardKeyRight) ||
		kb.KeyDown(hid.KeyboardKeyEnter) || kb.KeyDown(hid.KeyboardKeyReturn)
	return move, choose && !move
}

func (g *game) menuClick(kb *hid.Keyboard) {
	a := g.host.Audio()
	if g.sound.muted || a == nil {
		return
	}
	move, choose := menuKey(kb)
	if (!move && !choose) || !g.menuSounds.load(a) {
		return
	}
	clip := g.menuSounds.choose
	if move {
		clip = g.menuSounds.move
	}
	a.PlayWithGain(clip, menuSoundGain)
}

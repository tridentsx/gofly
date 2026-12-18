package main

import (
	"kaijuengine.com/platform/audio"
	"testing"
	"time"
)

func TestStartupAudio(t *testing.T) {
	a, err := audio.NewCapture(48000, 2)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	s := startupScreen{}
	if err := s.loadSound(a); err != nil {
		t.Fatal(err)
	}
	if s.duration != 4*time.Second {
		t.Fatal(s.duration)
	}
	v := a.PlayWithGain(s.clip, .78)
	peak := 0
	// 30 blocks of 4096 frames is about 2.6 s, inside the 4 s intro.
	for range 30 {
		samples, ok := a.PullMix(4096)
		if !ok {
			t.Fatal("missing mix")
		}
		for _, x := range samples {
			peak = max(peak, int(x), -int(x))
		}
	}
	if peak < 50 || !a.IsValidVoiceHandle(v) {
		t.Fatal("silent or short intro", peak)
	}
	a.UnloadClip(s.clip)
	if a.IsValidVoiceHandle(v) {
		t.Fatal("sound continued after skip")
	}
}

func TestMenuSoundsAudible(t *testing.T) {
	a, err := audio.NewCapture(48000, 2)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	var m menuSounds
	if !m.load(a) {
		t.Fatal("menu sounds did not load")
	}
	for _, clip := range []*audio.AudioClip{m.move, m.choose} {
		if l := clip.Length(); l <= 0 || l > .5 {
			t.Fatal("menu click length", l)
		}
		a.PlayWithGain(clip, menuSoundGain)
		peak := 0
		for range 2 {
			samples, ok := a.PullMix(4096)
			if !ok {
				t.Fatal("missing mix")
			}
			for _, x := range samples {
				peak = max(peak, int(x), -int(x))
			}
		}
		if peak < 50 {
			t.Fatal("silent menu click", peak)
		}
	}
}

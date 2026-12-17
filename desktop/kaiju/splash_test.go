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
	if s.duration != 15*time.Second {
		t.Fatal(s.duration)
	}
	v := a.PlayWithGain(s.clip, .78)
	peak := 0
	for range 120 {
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

package main

import (
	"testing"

	"kaijuengine.com/matrix"
	"kaijuengine.com/platform/audio"
)

func TestGlowMixer(t *testing.T) {
	a, err := audio.NewCapture(48000, 2)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	var e engineSound
	if err = e.init(a); err != nil {
		t.Fatal(err)
	}
	play := func(rpm float64, paused bool) {
		e.update(matrix.Vec3{0, 0, -15}, matrix.Vec3{}, matrix.Vec3{}, matrix.Vec3{0, 0, -1}, matrix.Vec3Up(), rpm, paused)
	}
	for _, rpm := range []float64{1800, 10800} {
		play(rpm, false)
		for range 12 {
			data, ok := a.PullMix(4096)
			peak := 0
			for _, s := range data {
				peak = max(peak, int(s), -int(s))
			}
			if !ok || peak < 50 || peak >= 32767 {
				t.Fatalf("rpm %.0f peak %d", rpm, peak)
			}
		}
	}
	if pitchRatio(8000, -15) <= pitchRatio(8000, 15) {
		t.Fatal("flyby pitch reversed")
	}
	play(6000, true)
	if e.voice != audio.InvalidVoiceHandle {
		t.Fatal("voice during pause")
	}
	play(6000, false)
	if !a.IsValidVoiceHandle(e.voice) {
		t.Fatal("no resume")
	}
	e.muted = true
	play(6000, false)
	if e.voice != audio.InvalidVoiceHandle {
		t.Fatal("voice after mute")
	}
}

func TestTrail(t *testing.T) {
	for _, key := range []string{"smoke_dense", "spark"} {
		data, w, h, err := smokeMask(key)
		if err != nil || len(data) != 4*w*h || w == 0 {
			t.Fatal(key, err)
		}
	}
	for _, rate := range []int{30, 60, 300} {
		e := effects{enabled: true}
		for i := 0; i <= rate; i++ {
			e.step(float64(i)/float64(rate), 1./float64(rate), matrix.Vec3{float32(i) * 12 / float32(rate), 1, 0}, false)
		}
		if e.cursor < 59 || e.cursor > 60 {
			t.Fatal(rate, e.cursor)
		}
		for i := 0; i < e.cursor; i++ {
			x := e.particles[i].origin[0]
			if d := x - float32(i+1)*.2; d < -.001 || d > .001 {
				t.Fatal("uneven spacing", rate, i, x)
			}
		}
		prev := e.particles
		e.step(1, 1, matrix.Vec3{}, false)
		if prev != e.particles {
			t.Fatal("smoke moved in pause")
		}
		e.enabled = false
		e.step(1.1, .1, matrix.Vec3{}, false)
		if e.particles[0].life == 0 {
			t.Fatal("abrupt cutoff")
		}
		for i := 12; i <= 60; i++ {
			e.step(float64(i)/10, .1, matrix.Vec3{}, false)
		}
		for _, p := range e.particles {
			if p.life > 0 {
				t.Fatal("smoke persisted")
			}
		}
		e.step(6, 0, matrix.Vec3{}, true)
		if e.particles[trailCount].life == 0 || e.particles[trailCount+dustCount].life == 0 {
			t.Fatal("missing impact")
		}
		e.step(6, 4, matrix.Vec3{}, true)
		for _, p := range e.particles {
			if p.life > 0 {
				t.Fatal("impact retriggered")
			}
		}
		e.step(0, 0, matrix.Vec3{}, false)
		if e.crashed || e.cursor != 0 {
			t.Fatal("rewind retained effects")
		}
	}
}

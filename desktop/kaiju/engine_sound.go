package main

import (
	"encoding/binary"
	"fmt"
	"math"

	"kaijuengine.com/engine/assets"
	"kaijuengine.com/matrix"
	"kaijuengine.com/platform/audio"
)

type engineSound struct {
	mixer *audio.Audio
	clip  *audio.AudioClip
	voice audio.VoiceHandle
	muted bool
}

// A one-second seamless mono loop at 6000 RPM. Model a combustion pulse,
// two blade passages per revolution and a rough exhaust envelope.
func glowLoop() []byte {
	const rate = 48000
	data := make([]byte, 44+rate*2)
	copy(data, "RIFF")
	put := binary.LittleEndian
	put.PutUint32(data[4:], uint32(len(data)-8))
	copy(data[8:], "WAVEfmt ")
	put.PutUint32(data[16:], 16)
	put.PutUint16(data[20:], 1)
	put.PutUint16(data[22:], 1)
	put.PutUint32(data[24:], rate)
	put.PutUint32(data[28:], rate*2)
	put.PutUint16(data[32:], 2)
	put.PutUint16(data[34:], 16)
	copy(data[36:], "data")
	put.PutUint32(data[40:], rate*2)
	seed := uint32(42)
	var noise float64
	for i := range rate {
		t := 2 * math.Pi * float64(i) / rate
		phase := 100*t + .085*math.Sin(9*t) + .045*math.Sin(17*t)
		exhaust := 0.
		for h := 1; h <= 28; h++ {
			n := float64(h)
			exhaust += math.Sin(n*phase) * math.Exp(-n*.075) / math.Sqrt(n)
		}
		seed = 1664525*seed + 1013904223
		noise = .76*noise + .24*(float64(seed)/2147483648-1)
		y := .48*exhaust + .28*math.Sin(2*phase+.45) + .11*math.Sin(4*phase) + .36*noise*(1+.65*math.Cos(phase))*math.Sin(t/2)
		put.PutUint16(data[44+2*i:], uint16(int16(24500*math.Tanh(y))))
	}
	return data
}

func (e *engineSound) init(a *audio.Audio) error {
	if a == nil {
		return fmt.Errorf("no audio device")
	}
	clip, err := a.LoadSound(assets.NewMockDB(map[string][]byte{"gofly-glow.wav": glowLoop()}), "gofly-glow.wav")
	if err != nil {
		return err
	}
	e.mixer, e.clip = a, clip
	return nil
}

func pitchRatio(rpm, radial float64) float32 {
	return float32((rpm / 6000) * 343 / (343 + min(100., max(-100., radial))))
}

func (e *engineSound) update(pos, velocity, eye, forward, up matrix.Vec3, rpm float64, stopped bool) {
	a := e.mixer
	if a == nil {
		return
	}
	if e.muted || stopped || rpm < 1 {
		if e.voice != audio.InvalidVoiceHandle {
			a.Stop(e.voice)
			e.voice = audio.InvalidVoiceHandle
		}
		return
	}
	delta := pos.Subtract(eye)
	distance := max(.01, float64(delta.Length()))
	radial := float64(delta.Dot(velocity)) / distance
	gain := float32((.15 + .64*min(1., rpm/10800)) / math.Sqrt(1+distance*distance/900))
	a.SetListener(eye, forward, up)
	if e.voice == audio.InvalidVoiceHandle || !a.IsValidVoiceHandle(e.voice) {
		e.voice = a.Play3D(e.clip, pos, 2, 450, gain, true)
		if e.voice == audio.InvalidVoiceHandle {
			return
		}
	}
	a.Move3D(e.voice, pos, 2, 450, gain)
	a.SetPitch(e.voice, pitchRatio(rpm, radial))
	a.Update3D()
}

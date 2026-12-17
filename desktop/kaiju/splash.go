package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"image/png"
	"os"
	"time"

	"kaijuengine.com/engine/assets"
	"kaijuengine.com/engine/ui"
	"kaijuengine.com/matrix"
	"kaijuengine.com/platform/audio"
	"kaijuengine.com/rendering/textures"
)

//go:embed startup/gofly.png
var splashImage []byte

//go:embed startup/gofly.wav
var splashWAV []byte

type startupScreen struct {
	panel         *ui.Panel
	hint          *ui.Label
	aspect        float32
	clip          *audio.AudioClip
	started       time.Time
	duration      time.Duration
	width, height int
}

func (s *startupScreen) loadSound(a *audio.Audio) error {
	const key = "gofly-startup.wav"
	clip, err := a.LoadSound(assets.NewMockDB(map[string][]byte{key: splashWAV}), key)
	if err != nil {
		return err
	}
	s.clip = clip
	s.duration = time.Duration(clip.Length() * float64(time.Second))
	return nil
}

func (g *game) beginSplash() bool {
	cfg, err := png.DecodeConfig(bytes.NewReader(splashImage))
	if err != nil {
		fmt.Fprintln(os.Stderr, "Splash image:", err)
		return false
	}
	h := g.host
	tex, err := h.TextureCache().InsertImageTexture("gofly-startup.png", splashImage, textures.TextureFilterLinear)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Splash texture:", err)
		return false
	}
	h.SetSwapChainClearColor(matrix.NewColor(.006, .014, .028, 1))
	s := &startupScreen{aspect: float32(cfg.Width) / float32(cfg.Height), duration: 3 * time.Second}
	s.panel = g.ui.Add().ToPanel()
	s.panel.Init(tex, ui.ElementTypePanel)
	s.panel.DontFitContent()
	s.panel.SetColor(matrix.ColorWhite())
	s.hint = g.ui.Add().ToLabel()
	s.hint.Init("Press any key to skip")
	s.hint.SetWrap(false)
	s.hint.SetColor(matrix.ColorWhite())
	s.panel.AddChild(s.hint.Base())
	s.hint.Base().Layout().SetPositioning(ui.PositioningAbsolute)
	s.resize(h.Window.Width(), h.Window.Height())
	if !g.sound.muted && h.Audio() != nil {
		if err := s.loadSound(h.Audio()); err != nil {
			fmt.Fprintln(os.Stderr, "Splash sound:", err)
		}
	}
	g.splash = s
	return true
}

func (s *startupScreen) resize(width, height int) {
	if width <= 0 || height <= 0 || (width == s.width && height == s.height) {
		return
	}
	s.width, s.height = width, height
	w := min(float32(width), float32(height)*s.aspect)
	h := w / s.aspect
	root := s.panel.Base().Layout()
	root.Scale(w, h)
	root.SetOffset((float32(width)-w)/2, (float32(height)-h)/2)
	scale := w / 1280
	s.hint.SetFontSize(17 * scale)
	s.hint.Base().Layout().ScaleWidth(200 * scale)
	s.hint.Base().Layout().SetOffset(w-193*scale, h-44*scale)
}

func (g *game) updateSplash(skip bool) {
	s, h := g.splash, g.host
	s.resize(h.Window.Width(), h.Window.Height())
	if !skip && s.started.IsZero() {
		s.started = time.Now()
		if s.clip != nil && h.Audio().PlayWithGain(s.clip, .78) == audio.InvalidVoiceHandle {
			s.duration = 3 * time.Second
		}
		return
	}
	if !skip && time.Since(s.started) < s.duration {
		return
	}
	if s.clip != nil {
		h.Audio().UnloadClip(s.clip)
	}
	s.panel.Base().Hide()
	g.splash = nil
	g.beginMenu()
}

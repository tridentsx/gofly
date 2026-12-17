package main

import (
	"flag"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"example.com/rcsim/internal/sim"
	"kaijuengine.com/platform/hid"
)

var forecasts = []string{"calm", "light", "moderate", "challenging"}
var strengths = []float64{0, 1.5, 3, 5}

func preset(i int, from float64) sim.Weather {
	speed := strengths[i]
	w := sim.Weather{Speed: speed, From: from, Gust: speed * .25, Turbulence: speed * .06}
	if speed > 0 {
		w.Seed = 42
	}
	return w
}

type weatherOptions struct {
	name                    string
	from                    float64
	speed, gust, turbulence *float64
}

func (o *weatherOptions) flags() {
	flag.StringVar(&o.name, "weather", "calm", "calm, light, moderate or challenging")
	flag.Float64Var(&o.from, "wind-from", 0, "wind source bearing clockwise from north (degrees)")
	for _, param := range []struct {
		name, help string
		value      **float64
		limit      float64
	}{
		{"wind", "steady wind speed in m/s", &o.speed, 10},
		{"gust", "gust amplitude in m/s", &o.gust, 4},
		{"turbulence", "turbulence amplitude in m/s", &o.turbulence, 1},
	} {
		flag.Func(param.name, param.help, func(s string) error {
			v, err := strconv.ParseFloat(s, 64)
			if err != nil || !(v >= 0 && v <= param.limit) {
				return fmt.Errorf("expected 0 to %g m/s", param.limit)
			}
			*param.value = &v
			return nil
		})
	}
}
func (o weatherOptions) weather() (sim.Weather, error) {
	i := slices.Index(forecasts, o.name)
	if i < 0 || !(o.from >= 0 && o.from <= 360) {
		return sim.Weather{}, fmt.Errorf("use -weather calm, light, moderate or challenging and -wind-from 0..360")
	}
	w := preset(i, math.Mod(o.from, 360))
	if o.speed != nil {
		w.Speed = *o.speed
	}
	if o.gust != nil {
		w.Gust = *o.gust
	}
	if o.turbulence != nil {
		w.Turbulence = *o.turbulence
	}
	updateSeed(&w)
	return w, nil
}

func updateSeed(w *sim.Weather) {
	if w.Speed+w.Gust+w.Turbulence == 0 {
		w.Seed = 0
	} else {
		w.Seed = 42
	}
}

type settings struct {
	open bool
	row  int
}

var rows = []string{"Weather", "Wind from", "Speed", "Gusts", "Turbulence", "Smoke trail", "Sound", "Auto zoom", "Frame cap"}
var caps = []int64{0, 60, 90, 120, 144, 165, 240}

func forecastIndex(w sim.Weather) int {
	for i := range forecasts {
		if w == preset(i, w.From) {
			return i
		}
	}
	return -1
}

func (g *game) adjust(delta int) {
	w := &g.flight.Weather
	add := func(v, step, limit float64) float64 {
		return max(0., min(limit, math.Round((v+float64(delta)*step)*1000)/1000))
	}
	switch g.menu.row {
	case 0:
		i := forecastIndex(*w)
		if i < 0 {
			i = 0
		}
		*w = preset((i+delta+len(forecasts))%len(forecasts), w.From)
	case 1:
		w.From = math.Mod(w.From+360+float64(delta)*15, 360)
	case 2:
		w.Speed = add(w.Speed, .5, 10)
	case 3:
		w.Gust = add(w.Gust, .25, 4)
	case 4:
		w.Turbulence = add(w.Turbulence, .05, 1)
	case 5:
		g.effects.enabled = !g.effects.enabled
	case 6:
		g.sound.muted = !g.sound.muted
	case 7:
		g.assist = !g.assist
		g.rear = false
		g.closeUp = false
	case 8:
		i := max(0, slices.Index(caps, g.fps))
		g.fps = caps[(i+delta+len(caps))%len(caps)]
		g.host.SetFrameRateLimit(g.fps)
	}
	updateSeed(w)
}

func (g *game) settingsValues() []string {
	w := g.flight.Weather
	name := "custom"
	if i := forecastIndex(w); i >= 0 {
		name = forecasts[i]
	}
	toggle := func(on bool) string {
		if on {
			return "On"
		}
		return "Off"
	}
	capLabel := "Uncapped"
	if g.fps != 0 {
		capLabel = fmt.Sprintf("%d / s", g.fps)
	}
	return []string{strings.ToUpper(name), fmt.Sprintf("%03.0f deg", w.From), fmt.Sprintf("%.1f m/s", w.Speed), fmt.Sprintf("%.2f m/s", w.Gust), fmt.Sprintf("%.2f m/s", w.Turbulence), toggle(g.effects.enabled), toggle(!g.sound.muted), toggle(g.assist), capLabel}
}

// Leave the usual low-throttle and focus gates latched on menu exit.
func (g *game) settingsInput(kb *hid.Keyboard) bool {
	if kb.KeyDown(hid.KeyboardKeyF1) || (g.menu.open && kb.KeyDown(hid.KeyboardKeyEscape)) {
		g.menu.open = !g.menu.open
		g.gate.Paused = true
		g.lastStatus = ""
		return true
	}
	if !g.menu.open {
		return false
	}
	if kb.KeyDown(hid.KeyboardKeyUp) {
		g.menu.row = (g.menu.row + len(rows) - 1) % len(rows)
	}
	if kb.KeyDown(hid.KeyboardKeyDown) {
		g.menu.row = (g.menu.row + 1) % len(rows)
	}
	if kb.KeyDown(hid.KeyboardKeyLeft) {
		g.adjust(-1)
	}
	if kb.KeyDown(hid.KeyboardKeyRight) {
		g.adjust(1)
	}
	return true
}

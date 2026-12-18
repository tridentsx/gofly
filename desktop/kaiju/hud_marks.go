package main

import (
	"fmt"
	"math"

	"example.com/rcsim/internal/sim"
	"kaijuengine.com/engine/ui"
	"kaijuengine.com/matrix"
	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/textures"
)

// UI elements cannot rotate, so each arrow is pre-rendered at 5 degree steps.
const (
	arrowSteps = 72
	arrowSize  = 64
	// Beyond this the model is only a few pixels wide in the fixed view.
	locatorRange = 100.
	locatorSize  = 56
	windWidth    = 228
)

type arrowShape int

const (
	windArrow arrowShape = iota
	locatorArrow
)

// inside reports whether (u, v) lies in the shape drawn pointing up, in a
// square from -1 to 1 with v up.
func (s arrowShape) inside(u, v float64) bool {
	if s == windArrow {
		head := v > .1 && v < .92 && math.Abs(u) < (.92-v)*.7
		shaft := v > -.88 && v <= .12 && math.Abs(u) < .16
		return head || shaft
	}
	return v > -.55 && v < .88 && math.Abs(u) < (.88-v)*.56
}

// arrowPixels renders the shape turned clockwise by angle degrees, with a
// dark outline and 4x4 supersampling.
func arrowPixels(s arrowShape, angle float64, fill [3]byte) []byte {
	px := make([]byte, arrowSize*arrowSize*4)
	sn, cs := math.Sincos(angle * math.Pi / 180)
	const n = 4
	for y := range arrowSize {
		for x := range arrowSize {
			var core, edge int
			for sy := range n {
				for sx := range n {
					// Screen point, then rotate back into the upright shape.
					X := (float64(x)+(float64(sx)+.5)/n)/arrowSize*2 - 1
					Y := 1 - (float64(y)+(float64(sy)+.5)/n)/arrowSize*2
					u, v := X*cs-Y*sn, X*sn+Y*cs
					if s.inside(u/.84, v/.84) {
						core++
					} else if s.inside(u, v) {
						edge++
					}
				}
			}
			i := (y*arrowSize + x) * 4
			total := float64(core + edge)
			if total == 0 {
				continue
			}
			f := float64(core) / total
			for c := range 3 {
				px[i+c] = byte(float64(fill[c])*f + 12*(1-f))
			}
			px[i+3] = byte(255 * total / (n * n))
		}
	}
	return px
}

func arrowTextures(cache *rendering.TextureCache, name string, s arrowShape, fill [3]byte) ([]*rendering.Texture, error) {
	set := make([]*rendering.Texture, arrowSteps)
	for i := range set {
		tex, err := cache.InsertRawTexture(fmt.Sprintf("gofly-%s-%d", name, i), arrowPixels(s, float64(i)*360/arrowSteps, fill), arrowSize, arrowSize, textures.TextureFilterLinear)
		if err != nil {
			return nil, err
		}
		set[i] = tex
	}
	return set, nil
}

// arrowStep picks the pre-rendered frame nearest a clockwise angle.
func arrowStep(angle float64) int {
	i := int(math.Round(angle/(360/arrowSteps))) % arrowSteps
	return (i + arrowSteps) % arrowSteps
}

// bearing is clockwise from north of a Kaiju world direction (+X east, -Z north).
func bearing(d matrix.Vec3) float64 {
	return math.Mod(360+math.Atan2(float64(d.X()), float64(-d.Z()))*180/math.Pi, 360)
}

// relativeWind is the screen angle of the downwind arrow, clockwise from up,
// so up means blowing away from the pilot along the view.
func relativeWind(wind sim.Vec, look matrix.Vec3) float64 {
	to := math.Atan2(wind.Y, wind.X) * 180 / math.Pi
	return math.Mod(720+to-bearing(look), 360)
}

// viewPoint locates p for a camera: right and up are normalised screen
// coordinates (-1 to 1 at the edges when ahead), and ahead is false when p
// is behind the camera.
type viewPoint struct {
	right, up float64
	ahead     bool
}

func project(eye, target, up matrix.Vec3, hfov, aspect float64, p matrix.Vec3) viewPoint {
	fwd := target.Subtract(eye).Normal()
	right := fwd.Cross(up).Normal()
	camUp := right.Cross(fwd)
	d := p.Subtract(eye)
	x, y, z := float64(d.Dot(right)), float64(d.Dot(camUp)), float64(d.Dot(fwd))
	tx := math.Tan(hfov * math.Pi / 360)
	ty := tx / aspect
	if z <= .01 {
		// Behind: point the way to turn, by the angle round and the angle up,
		// pushed well past the edge.
		round := math.Atan2(x, z)
		climb := math.Atan2(y, math.Hypot(x, z))
		l := math.Hypot(round, climb)
		return viewPoint{round / l * 1e3, climb / l * 1e3, false}
	}
	return viewPoint{x / (z * tx), y / (z * ty), true}
}

func (p viewPoint) visible() bool { return p.ahead && math.Abs(p.right) < 1 && math.Abs(p.up) < 1 }

// edge clamps an off-screen point to a rectangle inset by margin pixels,
// below the HUD panels, and returns its screen position (y down) and the
// arrow angle, clockwise from up.
func (p viewPoint) edge(width, height, margin, clear float64) (x, y, angle float64) {
	hw, hh := width/2-margin, height/2-margin
	dx, dy := p.right*width/2, p.up*height/2
	s := max(math.Abs(dx)/hw, math.Abs(dy)/hh, 1)
	return width/2 + dx/s, max(clear, height/2-dy/s), math.Mod(360+math.Atan2(dx, dy)*180/math.Pi, 360)
}

// hudClear keeps the locator below the status and wind panels.
const hudClear = 124.

type hudMarks struct {
	wind          *ui.Panel
	windArrow     *ui.Image
	windText      *ui.Label
	locator       *ui.Image
	tag           *ui.Panel
	tagText       *ui.Label
	windSet, find []*rendering.Texture
	text, tagLast string
	scale         float64 // HUD scale, 1 at 96 DPI
}

// resize scales the wind panel, locator and distance tag.
func (m *hudMarks) resize(s float32) {
	m.scale = float64(s)
	if m.wind == nil {
		return
	}
	m.wind.Base().Layout().Scale(windWidth*s, 76*s)
	m.windArrow.Base().Layout().Scale(60*s, 60*s)
	m.windArrow.Base().Layout().SetOffset(8*s, 8*s)
	m.windText.SetFontSize(18 * s)
	m.windText.Base().Layout().SetOffset(76*s, 12*s)
	m.locator.Base().Layout().Scale(locatorSize*s, locatorSize*s)
	m.tag.Base().Layout().SetPadding(6*s, 2*s, 6*s, 2*s)
	m.tagText.SetFontSize(15 * s)
}

func (g *game) initMarks(white *rendering.Texture) error {
	m := &g.marks
	var err error
	if m.windSet, err = arrowTextures(g.host.TextureCache(), "wind-arrow", windArrow, [3]byte{246, 250, 252}); err != nil {
		return err
	}
	if m.find, err = arrowTextures(g.host.TextureCache(), "locator", locatorArrow, [3]byte{255, 140, 26}); err != nil {
		return err
	}
	m.wind = g.ui.Add().ToPanel()
	m.wind.Init(white, ui.ElementTypePanel)
	m.wind.DontFitContent()
	m.wind.SetColor(matrix.NewColor(.025, .065, .1, .92))
	m.wind.Base().Layout().Scale(windWidth, 76)
	m.windArrow = g.ui.Add().ToImage()
	m.windArrow.Init(m.windSet[0])
	m.windArrow.Base().ToPanel().DontFitContent()
	m.wind.AddChild(m.windArrow.Base())
	m.windArrow.Base().Layout().SetPositioning(ui.PositioningAbsolute)
	m.windArrow.Base().Layout().Scale(60, 60)
	m.windArrow.Base().Layout().SetOffset(8, 8)
	m.windText = g.ui.Add().ToLabel()
	m.windText.Init("WIND")
	m.windText.SetWrap(false)
	m.windText.SetFontSize(18)
	m.windText.SetColor(matrix.ColorWhite())
	m.wind.AddChild(m.windText.Base())
	m.windText.Base().Layout().SetPositioning(ui.PositioningAbsolute)
	m.windText.Base().Layout().SetOffset(76, 12)

	m.locator = g.ui.Add().ToImage()
	m.locator.Init(m.find[0])
	m.locator.Base().ToPanel().DontFitContent()
	m.locator.Base().Layout().Scale(locatorSize, locatorSize)
	m.tag = g.ui.Add().ToPanel()
	m.tag.Init(white, ui.ElementTypePanel)
	m.tag.SetColor(matrix.NewColor(.025, .065, .1, .8))
	m.tag.Base().Layout().SetPadding(6, 2, 6, 2)
	m.tagText = g.ui.Add().ToLabel()
	m.tagText.Init("")
	m.tagText.SetWrap(false)
	m.tagText.SetFontSize(15)
	m.tagText.SetColor(matrix.NewColor(1, .7, .35, 1))
	m.tag.AddChild(m.tagText.Base())
	m.hide()
	return nil
}

func (m *hudMarks) hide() {
	if m.wind == nil {
		return
	}
	m.wind.Base().Hide()
	m.locator.Base().Hide()
	m.tag.Base().Hide()
}

// update draws the wind panel and the aircraft locator for this frame.
func (m *hudMarks) update(width, height float64, eye, target, up matrix.Vec3, hfov float64, plane matrix.Vec3, wind sim.Vec) {
	if m.wind == nil || width < 1 || height < 1 {
		return
	}
	s := max(1, m.scale)
	m.wind.Base().Show()
	m.wind.Base().Layout().SetOffset(float32(width-(windWidth+16)*s), float32(16*s))
	speed := math.Hypot(wind.X, wind.Y)
	text := "WIND\nCALM"
	m.windArrow.Base().SetVisibility(speed > .05)
	if speed > .05 {
		from := math.Mod(360+math.Atan2(-wind.Y, -wind.X)*180/math.Pi, 360)
		text = fmt.Sprintf("WIND %.1f m/s\nFROM %03.0f deg", speed, from)
		m.windArrow.SetTexture(m.windSet[arrowStep(relativeWind(wind, target.Subtract(eye)))])
	}
	if text != m.text {
		m.windText.SetText(text)
		m.text = text
	}

	p := project(eye, target, up, hfov, width/height, plane)
	distance := float64(plane.Subtract(eye).Length())
	if p.visible() && distance < locatorRange {
		m.locator.Base().Hide()
		m.tag.Base().Hide()
		return
	}
	var x, y, angle float64
	if p.visible() {
		// Point down at the distant model from just above it.
		x, y, angle = width/2*(1+p.right), height/2*(1-p.up)-40*s, 180
	} else {
		x, y, angle = p.edge(width, height, 56*s, hudClear*s)
	}
	m.locator.SetTexture(m.find[arrowStep(angle)])
	m.locator.Base().Layout().SetOffset(float32(x-locatorSize*s/2), float32(y-locatorSize*s/2))
	m.locator.Base().Show()
	tag := fmt.Sprintf("%.0f m", distance)
	if tag != m.tagLast {
		m.tagText.SetText(tag)
		m.tagLast = tag
	}
	// Keep the distance off the model, and on the screen side of an edge arrow.
	ty := y - 58*s
	if !p.visible() && y < height/2 {
		ty = y + 32*s
	}
	m.tag.Base().Layout().SetOffset(float32(min(max(x-28*s, 8*s), width-80*s)), float32(ty))
	m.tag.Base().Show()
}

package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"

	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

const width, height = 1280, 720

// screen is an in-memory 1280x720 frame. Colors are 0xRRGGBB.
type screen struct{ img *image.RGBA }

func newScreen() screen { return screen{image.NewRGBA(image.Rect(0, 0, width, height))} }

func rgb(c int) color.RGBA { return color.RGBA{uint8(c >> 16), uint8(c >> 8), uint8(c), 255} }

func (s screen) box(x, y, w, h, c int) {
	col := rgb(c)
	r := image.Rect(x, y, x+w, y+h).Intersect(s.img.Rect)
	for py := r.Min.Y; py < r.Max.Y; py++ {
		for px := r.Min.X; px < r.Max.X; px++ {
			s.img.SetRGBA(px, py, col)
		}
	}
}

// tri fills pixels whose centers fall inside the triangle, either winding.
func (s screen) tri(a, b, d pixel, c int) {
	edge := func(p, q pixel, x, y float64) float64 { return (q.x-p.x)*(y-p.y) - (q.y-p.y)*(x-p.x) }
	area := edge(a, b, d.x, d.y)
	if area == 0 || math.IsNaN(area) || math.IsInf(area, 0) {
		return
	}
	minX := max(0, int(math.Floor(min(a.x, b.x, d.x))))
	maxX := min(width-1, int(math.Ceil(max(a.x, b.x, d.x))))
	minY := max(0, int(math.Floor(min(a.y, b.y, d.y))))
	maxY := min(height-1, int(math.Ceil(max(a.y, b.y, d.y))))
	col := rgb(c)
	for y := minY; y <= maxY; y++ {
		cy := float64(y) + .5
		for x := minX; x <= maxX; x++ {
			cx := float64(x) + .5
			w0, w1, w2 := edge(b, d, cx, cy), edge(d, a, cx, cy), edge(a, b, cx, cy)
			if area > 0 && w0 >= 0 && w1 >= 0 && w2 >= 0 || area < 0 && w0 <= 0 && w1 <= 0 && w2 <= 0 {
				s.img.SetRGBA(x, y, col)
			}
		}
	}
}

// text draws the 7x13 bitmap font at double size, so y is the top of the line.
func (s screen) text(x, y, c int, str string) {
	const scale = 2
	face := basicfont.Face7x13
	col := rgb(c)
	dot := fixed.P(0, face.Ascent)
	for _, r := range str {
		dr, mask, mp, advance, ok := face.Glyph(dot, r)
		if !ok {
			dr, mask, mp, advance, _ = face.Glyph(dot, '?')
		}
		for gy := dr.Min.Y; gy < dr.Max.Y; gy++ {
			for gx := dr.Min.X; gx < dr.Max.X; gx++ {
				if _, _, _, alpha := mask.At(mp.X+gx-dr.Min.X, mp.Y+gy-dr.Min.Y).RGBA(); alpha < 0x8000 {
					continue
				}
				s.box(x+gx*scale, y+gy*scale, scale, scale, int(col.R)<<16|int(col.G)<<8|int(col.B))
			}
		}
		dot.X += advance
	}
}

func (s screen) capture(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err = png.Encode(f, s.img); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

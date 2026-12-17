package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
	"kaijuengine.com/matrix"
)

type pitBuilder struct {
	*skin
	origin matrix.Vec3
}

func (b pitBuilder) box(x, y, z, w, h, d float32, c matrix.Color) {
	b.block(matrix.Vec3{x, y, z}, [3]matrix.Vec3{{w / 2, 0, 0}, {0, h / 2, 0}, {0, 0, d / 2}}, c)
}

// Construct an oriented timber between endpoints, including both end caps.
func (b pitBuilder) brace(a, end matrix.Vec3, width, depth float32, c matrix.Color) {
	axis := end.Subtract(a)
	side := axis.Cross(matrix.Vec3Up()).Normal()
	b.block(a.Add(end).Scale(.5), [3]matrix.Vec3{axis.Scale(.5), side.Scale(depth / 2), side.Cross(axis).Normal().Scale(width / 2)}, c)
}

func (b pitBuilder) block(centre matrix.Vec3, axes [3]matrix.Vec3, c matrix.Color) {
	centre = centre.Add(b.origin)
	for i, n := range axes {
		a, across := axes[(i+1)%3], axes[(i+2)%3]
		for _, sign := range []float32{-1, 1} {
			out := n.Scale(sign)
			p := centre.Add(out)
			b.skin.panel(p.Subtract(a).Subtract(across), p.Add(a).Subtract(across), p.Add(a).Add(across), p.Subtract(a).Add(across), out, c)
		}
	}
}
func ridgePits(s *skin) {
	box := pitBuilder{skin: s}.box
	wood := matrix.NewColor(.41, .295, .175, 1)
	for _, start := range []float32{13, 41} {
		for j := range 5 {
			box(-22, .47, start+float32(j)*2.5, .14, 1.04, .14, wood)
		}
		for _, y := range []float32{.35, .79} {
			box(-21.91, y, start+5, .065, .115, 10.14, matrix.NewColor(.56, .43, .26, 1))
		}
	}
	for _, z := range []float32{8, 17, 26} {
		pitBuilder{s, matrix.Vec3{-16, 0, z}}.mechanicsTable()
	}
	for _, z := range []float32{-5, 8} {
		pitBuilder{s, matrix.Vec3{-21, 0, z}}.picnicTable()
	}
	pitBuilder{s, boardCentre}.frequencyBoard()
}

// Dimensions from the 08bench plans, with local +X toward the aircraft nose.
func (b pitBuilder) mechanicsTable() {
	const inch = .0254
	const deck = 28 * inch
	wood := matrix.NewColor(.54, .36, .19, 1)
	pale := matrix.NewColor(.68, .5, .29, 1)
	foam := matrix.NewColor(.055, .065, .073, 1)
	// Five longitudinal boards, with the middle one extending under the tail.
	for i := -2; i <= 2; i++ {
		x, length := float32(-16*inch), float32(32*inch)
		if i == 0 {
			x, length = -35*inch, 70*inch
		}
		shade := pale
		if i%2 != 0 {
			shade = wood
		}
		b.box(x, deck, float32(i)*5.75*inch, length, 1.5*inch, 5.5*inch, shade)
	}
	b.box(-35*inch, deck-.067, 0, 60*inch, .094, .041, wood)
	for _, x := range []float32{-6 * inch, -30 * inch} {
		b.box(x, deck-.068, 0, .044, .098, 28.75*inch, wood)
	}
	b.box(-65*inch, .31, 0, .052, .68, 5.5*inch, wood)
	b.brace(matrix.Vec3{-65 * inch, .28, 0}, matrix.Vec3{-51 * inch, .60, 0}, .072, .038, pale)
	for _, sign := range []float32{-1, 1} {
		z := sign * 15.25 * inch
		b.box(-.15, .53, z, .09, 44.5*inch, .044, wood)
		b.box(-.15, .94, z, .112, .45, .085, foam)
		b.box(-.15, 1.145, z, .114, .024, .087, matrix.NewColor(.91, .53, .1, 1))
		b.box(-.15, .652, sign*.49, .14, .027, .285, pale)
		b.box(-51*inch, deck+.035, sign*.08, 38*inch, .094, .022, wood)
		b.brace(matrix.Vec3{-.15, .19, z}, matrix.Vec3{-.75, .60, sign * .30}, .067, .034, wood)
	}
	b.brace(matrix.Vec3{-.15, .07, -.37}, matrix.Vec3{-.15, .6, .31}, .078, .034, pale)
	b.brace(matrix.Vec3{-.76, .59, 0}, matrix.Vec3{-.15, .07, .37}, .078, .034, wood)
}

func (b pitBuilder) picnicTable() {
	timber := matrix.NewColor(.42, .255, .13, 1)
	plank := matrix.NewColor(.62, .41, .21, 1)
	for i := -2; i <= 2; i++ {
		b.box(0, .75, float32(i)*.154, 2.15, .047, .146, plank)
	}
	for _, side := range []float32{-1, 1} {
		x := side * .76
		b.box(x, .67, 0, .07, .113, .76, timber)
		b.box(x, .365, 0, .07, .112, 1.7, timber)
		for _, sign := range []float32{-1, 1} {
			b.brace(matrix.Vec3{x, -.04, sign * .69}, matrix.Vec3{x, .69, sign * .235}, .115, .054, timber)
			b.box(0, .444, side*.69+sign*.083, 2.15, .046, .156, plank)
		}
		b.brace(matrix.Vec3{x, .37, 0}, matrix.Vec3{side * .195, .706, 0}, .08, .048, timber)
	}
}

var boardCentre = matrix.Vec3{-14, 0, 1}

func (b pitBuilder) frequencyBoard() {
	wood := matrix.NewColor(.36, .22, .11, 1)
	for _, side := range []float32{-1, 1} {
		b.box(-.075, 1, side*.92, .115, 2.1, .11, wood)
	}
	b.box(0, 1.42, 0, .09, 1.12, 2.16, wood)
	b.box(0, 2.02, 0, .32, .07, 2.27, matrix.NewColor(.5, .11, .045, 1))
	b.box(.09, .865, 0, .17, .055, 2.15, wood)
}

// Numbered channel cards and removable-looking tags are baked into one
// opaque texture. The board is scenery and does not control radio input.
func frequencySign() (skin, surfaceMaps) {
	const w, h = 240, 120
	m := makeMaps(w, h)
	img := &image.RGBA{Pix: m.color, Stride: 4 * w, Rect: image.Rect(0, 0, w, h)}
	navy := image.NewUniform(color.RGBA{23, 52, 73, 255})
	paper := image.NewUniform(color.RGBA{244, 235, 206, 255})
	red := image.NewUniform(color.RGBA{211, 57, 30, 255})
	rect := func(x, y, w, h int, c image.Image) {
		draw.Draw(img, image.Rect(x, y, x+w, y+h), c, image.Point{}, draw.Src)
	}
	label := func(x, y int, str string, c image.Image) {
		d := font.Drawer{Dst: img, Src: c, Face: basicfont.Face7x13, Dot: fixed.P(x, y)}
		d.DrawString(str)
	}
	rect(0, 0, w, h, navy)
	label(32, 16, "FREQUENCY CONTROL - 72 MHz", paper)
	for i := range 20 {
		x, y := 6+i%10*23, 23+i/10*38
		rect(x, y, 21, 34, paper)
		label(x+4, y+14, fmt.Sprint(11+i), navy)
		rect(x+9, y+19, 4, 5, navy)
		if i == 2 || i == 8 || i == 14 {
			rect(x+5, y+18, 12, 15, red)
			rect(x+9, y+19, 4, 3, paper)
		}
	}
	rect(32, 103, 10, 12, red)
	label(50, 114, "IN USE    /    PIN BOARD", paper)
	return signFace(m, .05, .91, 1.93, 1.02)
}

func clubSign() (skin, surfaceMaps) {
	m := makeMaps(144, 18)
	img := &image.RGBA{Pix: m.color, Stride: 4 * m.w, Rect: image.Rect(0, 0, m.w, m.h)}
	draw.Draw(img, img.Bounds(), image.NewUniform(color.RGBA{24, 49, 72, 255}), image.Point{}, draw.Src)
	d := font.Drawer{Dst: img, Src: image.NewUniform(color.RGBA{255, 247, 221, 255}), Face: basicfont.Face7x13, Dot: fixed.P(6, 13)}
	d.DrawString("PINE RIDGE  RC CLUB")
	return signFace(m, .045, 3.02, 3.68, 2.64)
}

func signFace(m surfaceMaps, x, low, high, half float32) (skin, surfaceMaps) {
	for i := range m.w * m.h {
		copy(m.normal[4*i:], []byte{128, 128, 255, 255})
		copy(m.orm[4*i:], []byte{255, 245, 0, 255})
	}
	var s skin
	s.panel(matrix.Vec3{x, low, half}, matrix.Vec3{x, low, -half}, matrix.Vec3{x, high, -half}, matrix.Vec3{x, high, half}, matrix.Vec3{1, 0, 0}, matrix.ColorWhite())
	for i, uv := range []matrix.Vec2{{0, 1}, {1, 1}, {1, 0}, {0, 0}} {
		s.verts[i].UV0 = uv
	}
	return s, m
}

package main

import (
	"math"
	"math/rand/v2"
)

const (
	pineW        = 256
	pineH        = 512
	pineVariants = 8
	conifers     = 6
	atlasWidth   = pineW * 4
	atlasHeight  = pineH * 2
)

type pinePainter struct {
	pixels []byte
	ox, oy int
	random *rand.Rand
}

func (p pinePainter) dab(x, y, r float64, c [3]byte) {
	for j := max(2, int(y-r)); j <= min(pineH-3, int(y+r)); j++ {
		for i := max(2, int(x-r)); i <= min(pineW-3, int(x+r)); i++ {
			dx, dy := float64(i)-x, float64(j)-y
			if dx*dx+dy*dy > r*r {
				continue
			}
			k := 4 * ((p.oy+j)*atlasWidth + p.ox + i)
			p.pixels[k], p.pixels[k+1], p.pixels[k+2], p.pixels[k+3] = c[0], c[1], c[2], 255
		}
	}
}

// Build a bough from sprays of needles. Old branches sag at their roots
// and curve upward at the tips, with highlights on the upper shoots.
func (p pinePainter) bough(x, y, length, drop, light float64) {
	r := p.random.Float64
	steps := int(math.Abs(length)) + 10
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		bx := x + length*t
		by := y + drop*t + math.Abs(length)*.12*math.Sin(t*math.Pi)
		p.dab(bx, by, 1.4-t, [3]byte{64, 57, 41})
		if r() < .48 {
			continue
		}
		extent := (.55 + r()*.8) * (1 - .65*t) * math.Min(19, 4+math.Abs(length)*.22)
		side := 1.
		if length < 0 {
			side = -1
		}
		dx, dy := extent*side*(.1+r()), extent*(r()*.9-1.1)
		if r() < .32 {
			dy = extent * .63
		}
		tone := (.68 + r()*.6) * light
		if dy > 0 {
			tone *= .68
		}
		for j := 0; j <= int(extent); j++ {
			f := float64(j) / extent
			v := tone * (.83 + .33*f) * (.86 + r()*.25)
			c := [3]byte{channel(82 * v), channel(134 * v), channel(79 * v)}
			p.dab(bx+dx*f+4*r()-2, by+dy*f+4*r()-2, 1.3+2.1*(1-f), c)
		}
	}
}

func pineFoot(id int) int {
	if id >= conifers {
		return 354 + 25*(id-conifers)
	}
	return 380 + int(rand.New(rand.NewPCG(319, uint64(id)+1)).Float64()*76)
}

// Long fissures and shorter scales remain continuous down the exposed stem.
// Sample a separate noise field so bark never changes the branch layout.
func (p pinePainter) bark(foot, id int) {
	for y := foot + 1; y < pineH-2; y++ {
		t := float64(y-foot) / float64(pineH-foot)
		width := 3.4 + 1.6*t + 1.7*math.Pow(t, 8)
		for dx := -7; dx <= 7; dx++ {
			u := float64(dx) / width
			if math.Abs(u) > 1 {
				continue
			}
			x := float64(32*id + dx)
			grain := pasture(5*x, float64(y), 17)
			scale := pasture(3*x, float64(y), 6)
			light := 1 - .27*u*u + .32*grain + .19*scale
			i := 4 * ((p.oy+y)*atlasWidth + p.ox + 128 + dx)
			p.pixels[i], p.pixels[i+1], p.pixels[i+2], p.pixels[i+3] = channel(104*light+7*grain), channel(76*light), channel(51*light), 255
		}
	}
}

func pineAtlas() []byte {
	pixels := make([]byte, atlasWidth*atlasHeight*4)
	// A green bleed colour keeps the filtered silhouette free of black edges.
	for i := 0; i < len(pixels); i += 4 {
		pixels[i], pixels[i+1], pixels[i+2] = 79, 118, 67
	}
	for id := range pineVariants {
		p := pinePainter{pixels, (id % 4) * pineW, (id / 4) * pineH, rand.New(rand.NewPCG(319, uint64(id)+1))}
		r := p.random.Float64
		foot := pineFoot(id)
		// Hide the leader behind a dense, irregular core of shaded needles.
		// Keep the outer boughs open against the sky.
		core := rand.New(rand.NewPCG(857, uint64(id)+1)).Float64
		for y := 10; y <= foot; y++ {
			t := float64(y) / float64(foot)
			radius := 2 + math.Sqrt(t)*(13+9*core())
			if id >= conifers {
				radius = 3
			}
			x := 128 + .25*radius*pasture(float64(id*120), float64(y), 53)
			p.dab(x, float64(y), radius, [3]byte{43, 77, 46})
		}
		p.bark(foot, id)
		if id >= conifers {
			p.broadleaf(foot)
			continue
		}
		// Stagger the lower limbs so their tips do not form regular tiers.
		for y := foot; y >= 10; y -= 7 + int(r()*14) {
			t := float64(y) / float64(foot)
			width := 110 * math.Pow(t, .5+float64(id%4)*.15)
			for j := range 6 {
				a := 2 * math.Pi * (float64(j) + r()*.85) / 6
				length := width * math.Cos(a) * (.67 + .4*r())
				drop := (t-.44)*width*.33 + width*(r()-.5)*.3
				if id%3 == 0 {
					drop += width * .17
				}
				if j > 2 && r() < .15 {
					continue
				}
				p.bough(128, float64(y)+3+(.3+.7*t)*18*(r()-.5), length, drop, (1.15-.35*t)*(.78+.44*r()))
			}
		}
	}
	return pixels
}

// Scatter small sprays around ascending limbs, painting lit leaves over
// the shaded interior. The two views share the same atlas as the pines.
func (p pinePainter) broadleaf(foot int) {
	r := p.random.Float64
	var tips [34][2]float64
	for limb := range tips {
		t := float64(limb) / 34
		side := 1.
		if limb%2 == 0 {
			side = -1
		}
		x := 128 + side*(40+46*r())*math.Sin(math.Pi*(.25+.75*t))
		y := 42 + float64(foot-99)*(1-t) + 22*r()
		tips[limb] = [2]float64{x, y}
		root := min(float64(foot), y+40+36*r())
		for i := range 96 {
			f := float64(i) / 95
			p.dab(128+(x-128)*f*f, blend(root, y, f), 2.8-2.2*f, [3]byte{67, 66, 39})
		}
	}
	for limb, tip := range tips {
		x, y := tip[0], tip[1]
		t := float64(limb) / 34
		for spray := range 12 {
			cx, cy := x+46*(r()-.5), y+68*(r()-.5)
			if spray < 5 {
				cx = blend(128, x, r())
			}
			radius := 13 + 14*r()
			light := (.59 + .37*r() + .19*t)
			for leaf := range 120 {
				a := 2 * math.Pi * r()
				d := radius * math.Sqrt(r())
				dx, dy := d*math.Cos(a), 1.24*d*math.Sin(a)
				shade := light * (.82 + .48*r() - .28*dy/radius)
				if leaf < 30 {
					shade *= .65
				}
				if cx+dx < 6 || cx+dx > 249 || cy+dy < 7 {
					continue
				}
				p.dab(cx+dx, cy+dy, 1.3+3.2*r(), [3]byte{channel(103 * shade), channel(143 * shade), channel(61 * shade)})
			}
		}
	}
}

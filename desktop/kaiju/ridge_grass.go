package main

import (
	"math"

	"example.com/rcsim/internal/field"
	"kaijuengine.com/matrix"
	"kaijuengine.com/rendering"
)

// Mix signed grid coordinates into independent, reproducible patch values.
func patchHash(x, z int) uint32 {
	v := uint32(x)*0x9e3779b1 + uint32(z)*0x85ebca77 + 0x1b873593
	v = (v ^ (v >> 16)) * 0x7feb352d
	v = (v ^ (v >> 15)) * 0x846ca68b
	return v ^ (v >> 16)
}
func smooth(t float64) float64      { t = max(0., min(1., t)); return t * t * (3 - 2*t) }
func blend(a, b, w float64) float64 { return a + (b-a)*w }
func pasture(x, z, span float64) float64 {
	// Rotate the sampling grid away from the runway axes.
	u, v := (.8*x+.6*z)/span, (.8*z-.6*x)/span
	i, j := int(math.Floor(u)), int(math.Floor(v))
	a, b := smooth(u-float64(i)), smooth(v-float64(j))
	val := func(i, j int) float64 { return float64(patchHash(i, j))/2147483648 - 1 }
	return blend(blend(val(i, j), val(i+1, j), a), blend(val(i, j+1), val(i+1, j+1), a), b)
}

// Blend four translated, rotated samples of the photo. Wrap patch IDs
// across the 1024px texture boundary so mip filtering sees a seamless tile.
func turfDetail(tile []byte, x, y int) float64 {
	if len(tile) == 0 {
		return 1
	}
	const block = 64
	i, j := x/block, y/block
	a, b := smooth(float64(x%block)/block), smooth(float64(y%block)/block)
	sample := func(i, j int) float64 {
		seed := patchHash(i&15, j&15)
		u, v := x, y
		if seed&1 != 0 {
			u, v = v, u
		}
		if seed&2 != 0 {
			u = -u
		}
		if seed&4 != 0 {
			v = -v
		}
		u += int((seed >> 8) & 255)
		v += int((seed >> 16) & 255)
		// Remove uneven illumination from the source photograph.
		base := (detail(tile, 128, u+9, v) + detail(tile, 128, u-9, v) + detail(tile, 128, u, v+9) + detail(tile, 128, u, v-9)) * .25
		return detail(tile, 128, u, v) - base
	}
	grain := blend(blend(sample(i, j), sample(i+1, j), a), blend(sample(i, j+1), sample(i+1, j+1), a), b)
	return 1 + max(-.38, min(.38, .65*grain))
}

func groundUV(x, z float64) matrix.Vec2 {
	return matrix.Vec2{float32((.89*x + .45*z + 2.6*pasture(x, z, 34)) / 10.7), float32((.89*z - .45*x + 3*pasture(x+59, z, 39)) / 10.7)}
}

func groundTint(x, z float64) matrix.Color {
	broad := pasture(x, z, 83)
	local := pasture(x+41, z-7, 32)
	wet := .68*broad + .32*local
	managed := smooth((x+12)/6) * smooth((78-x)/9) * smooth((117-math.Abs(z))/11)
	grain := pasture(x, z, 6) * managed
	straw := smooth((.5*local - .35*broad + .15*grain + .12) / .8)
	tone := .072*wet + .018*grain + .008*managed*math.Sin(z*.78+.4*local)
	r := .25 + tone + .054*managed + .14*straw
	g := .45 + tone + .07*managed - .055*straw
	b := .103 + .036*managed + .04*wet - .028*straw
	// Dry, uneven verges alongside the runway and paved taxiway.
	verge := smooth((2.3+.72*grain-math.Abs(math.Abs(x-22)-5.6))/2.2) * smooth((62-math.Abs(z))/4)
	margin := smooth((x-field.ClubFront)/2) * smooth((17-x)/2) * smooth((2+.5*grain-math.Abs(math.Abs(z-field.TaxiZ)-2.6))/2)
	verge = max(verge, margin)
	soil := verge * (.39 + .22*grain)
	r += .036*grain + .04*verge
	g += .012*grain - .02*verge
	return matrix.NewColor(float32(blend(r, .46+.07*grain, soil)), float32(blend(g, .31+.05*grain, soil)), float32(blend(b, .16+.03*grain, soil)), 1)
}

// Edges align with the 10 m elevation grid. Replace its central cells
// with a fine mesh instead of drawing a second layer above the ground.
const (
	apronLeft  = -40
	apronRight = 80
	apronEnd   = 120
)

func hdApron(land *skin) {
	const cols = apronRight - apronLeft + 1
	const rows = 2*apronEnd + 1
	start := uint32(len(land.verts))
	for j := range rows {
		z := float64(j - apronEnd)
		for i := range cols {
			x := float64(i + apronLeft)
			c := groundTint(x, z)
			uv := groundUV(x, z)
			// At the perimeter interpolate exactly as the neighbouring coarse edge does.
			if i == 0 || i == cols-1 || j == 0 || j == rows-1 {
				dx, dz := 0., float64(field.Step)
				n := j
				if j == 0 || j == rows-1 {
					dx, dz = dz, 0
					n = i
				}
				t := float64(n%field.Step) / field.Step
				ax, az := x-t*dx, z-t*dz
				bx, bz := ax+dx, az+dz
				uv = matrix.Vec2Lerp(groundUV(ax, az), groundUV(bx, bz), float32(t))
				a, b := groundTint(ax, az), groundTint(bx, bz)
				for k := range c {
					c[k] = a[k] + float32(t)*(b[k]-a[k])
				}
			}
			land.verts = append(land.verts, rendering.Vertex{Position: matrix.Vec3{float32(x), -.025, float32(z)}, Normal: matrix.Vec3Up(), Color: c, UV0: uv})
			if i+1 < cols && j+1 < rows {
				k := start + uint32(j*cols+i)
				land.indices = append(land.indices, k, k+cols, k+1, k+cols+1, k+1, k+cols)
			}
		}
	}
}

// Compare the surface with its surroundings at two scales. Convex spurs
// expose dry stone while recessed gullies retain darker soil and vegetation.
func ridgeRelief(at func(int, int) float32, i, j int) float64 {
	h := at(i, j)
	curvature := func(d int) float64 {
		ring := at(i-d, j) + at(i+d, j) + at(i, j-d) + at(i, j+d) +
			at(i-d, j-d) + at(i+d, j-d) + at(i-d, j+d) + at(i+d, j+d)
		return float64(h - ring/8)
	}
	return math.Tanh(.34*curvature(1) + .085*curvature(3))
}

// Ridge elevations are relative to the runway. Break up the transition
// with broad sheltered pockets and smaller outcrops along steep faces.
func ridgeTint(low matrix.Color, x, z, h, up, relief float64, hd bool) matrix.Color {
	if h <= 20 {
		return low
	}
	shelf := pasture(x-117, z+82, 76)
	outcrop := pasture(x+9, z, 24)
	steep := smooth((.99 - up) / .13)
	exposed := h + 9*shelf + 5*outcrop + 11*steep + 9*relief
	dry := smooth((h-20)/18) * smooth((exposed-24)/26)
	rock := smooth((exposed - 46) / 31)
	// Tilt the strata slightly across the hillside. Keep stone brighter
	// than the dry ochre soil, with cooler grey in the highest bands.
	band := pasture(.54*x+.84*z, 3.5*h+.16*x-8*shelf, 19)
	// Break rock faces into tilted ledges and darker fracture lines.
	joint := pasture(x+.38*h, z-.21*h, 21)
	seam := 1 - smooth(math.Abs(joint+.24*band)/.22)
	value := max(-.13, .055*band+.048*outcrop+.025*shelf+.065*relief-.065*rock*seam)
	red := blend(.49, .46, rock) + value
	green := blend(.295, .405, rock) + value
	blue := blend(.145, .38, rock) + value
	// The HD turf albedo is yellow-green. Compensate for its lower blue
	// reflectance so exposed stone stays neutral under the same lighting.
	if hd {
		blue *= 1.56
	}
	return matrix.NewColor(float32(blend(float64(low[0]), red, dry)), float32(blend(float64(low[1]), green, dry)), float32(blend(float64(low[2]), blue, dry)), 1)
}

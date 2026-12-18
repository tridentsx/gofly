package field

import "math"

const (
	Winter  = "winter"
	Lake    = "lake"
	Spacing = 5
)

func IsSite(id string) bool { return id == Winter || id == Lake }

func ramp(x float64) float64 { x = min(1, max(0, x)); return x * x * (3 - 2*x) }

// SiteSample is the elevation at a mesh vertex in metres relative to launch.
// The lake bed is below the zero-height water plane.
func SiteSample(id string, x, z float64) float64 {
	r := math.Hypot(x, z)
	switch id {
	case Winter:
		crest := ridges(x, z, 440, 7)
		big := massif(x, z, 7)
		return ramp((r-135)/370)*(16+(75+90*big)*crest) + ramp((r-490)/350)*(35+135*big*crest)
	case Lake:
		shore := min(x-5-3*math.Sin(z*.034)*ramp((math.Abs(z)-80)/90), 235-math.Hypot(x-40, z)+19*math.Sin(z*.04))
		crest := ridges(x, z, 420, 19)
		big := massif(x, z, 19)
		return max(-3, min(.52, -.11*shore)) + ramp((-shore-10)/300)*(6+(42+60*big)*crest) + ramp((r-470)/430)*(30+125*big*crest)
	}
	return 0
}

// SiteHeight uses the same two triangles per cell as the renderer.
func SiteHeight(id string, x, z float64) float64 {
	i, j := math.Floor(x/Spacing)*Spacing, math.Floor(z/Spacing)*Spacing
	a, b := (x-i)/Spacing, (z-j)/Spacing
	r, d := SiteSample(id, i+Spacing, j), SiteSample(id, i, j+Spacing)
	if a+b <= 1 {
		return (1-a-b)*SiteSample(id, i, j) + a*r + b*d
	}
	return (a+b-1)*SiteSample(id, i+Spacing, j+Spacing) + (1-b)*r + (1-a)*d
}

var stands = map[string][]Pine{Winter: siteTrees(Winter), Lake: siteTrees(Lake)}

func Trees(id string) []Pine { return stands[id] }
func siteTrees(id string) []Pine {
	var trees []Pine
	for _, p := range Pines {
		x, z := p.X, p.Z
		switch id {
		case Winter:
			x, z = .77*z, -.77*x
		case Lake:
			if x > 0 && SiteHeight(id, x, z) < 1 {
				continue
			}
		}
		h := SiteHeight(id, x, z)
		if h > 155 || keepClear(id, x, z) {
			continue
		}
		trees = append(trees, Pine{x, z, h, p.H})
	}
	return trees
}

func SiteObstacle(id string, x, z, alt float64) bool {
	if math.Abs(x) > Half || math.Abs(z) > Half {
		return true
	}
	if id == Lake && x >= 2 && x <= 12 && math.Abs(z-11) < 1.2 && alt < .65 {
		return true
	}
	if amenityObstacle(id, x, z, alt) {
		return true
	}
	if math.Hypot(x, z) < 145 {
		return false
	}
	for _, p := range Trees(id) {
		if math.Abs(x-p.X) < 5 && math.Abs(z-p.Z) < 5 && alt < p.Base+p.H && math.Hypot(x-p.X, z-p.Z) < max(.22, .23*(p.Base+p.H-alt)) {
			return true
		}
	}
	return false
}

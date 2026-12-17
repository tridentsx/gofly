package field

import "math"

const (
	Winter  = "winter"
	Lake    = "lake"
	Alpine  = "alpine"
	Spacing = 5
)

func IsSite(id string) bool { return id == Winter || id == Lake || id == Alpine }

func ramp(x float64) float64 { x = min(1, max(0, x)); return x * x * (3 - 2*x) }

// SiteSample is the elevation at a mesh vertex in metres relative to launch.
// The lake bed is below the zero-height water plane.
func SiteSample(id string, x, z float64) float64 {
	r := math.Hypot(x, z)
	crags := .5 + .22*math.Sin(x*.021+math.Cos(z*.028)) + .18*math.Cos(z*.033+x*.012) + .1*math.Sin(x*.08-z*.06)
	switch id {
	case Winter:
		return ramp((r-135)/370)*(30+175*crags) + ramp((r-490)/350)*125
	case Lake:
		shore := min(x-5-3*math.Sin(z*.034)*ramp((math.Abs(z)-80)/90), 235-math.Hypot(x-40, z)+19*math.Sin(z*.04))
		return max(-3, min(.52, -.11*shore)) + ramp((-shore-10)/300)*(12+102*crags) + ramp((r-470)/430)*100
	case Alpine:
		// A flat grassy shelf gives way to the east-facing escarpment.
		drop := ramp((x - 5) / 235)
		// Long overlapping ridgelines, broken by smaller rock spurs.
		// Keep the opposite wall low enough to expose sky above the pass.
		u := .83*z + .56*x
		v := .83*x - .56*z
		ridge := 1 - math.Abs(math.Sin(.008*u+.6*math.Sin(v*.009)))
		spur := 1 - math.Abs(math.Sin(.022*u+.76*math.Cos(v*.031)))
		summit := 90 + 155*ridge + 41*spur + 32*crags
		return -drop*(178+12*crags) + ramp((-x-65)/380)*(76+60*crags) + ramp((r-330)/535)*summit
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

var stands = map[string][]Pine{Winter: siteTrees(Winter), Lake: siteTrees(Lake), Alpine: siteTrees(Alpine)}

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
		case Alpine:
			x, z = x*1.27, z*1.26
		}
		h := SiteHeight(id, x, z)
		if h > 155 {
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

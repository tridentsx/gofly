package main

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/binary"
	"io"
	"math"
	"sync"

	"kaijuengine.com/matrix"
	"kaijuengine.com/rendering"
)

// Comrade1280, Generic passenger car pack, CC BY 4.0. See
// docs/validation/credits.txt. tools/bake_cars.py writes 40-byte records:
// group (car*4 + part), RGB and three corners in metres, nose toward -Z.
//
//go:embed cars.mesh.gz
var carsMesh []byte

// Parts within a car's group byte.
const (
	carBody = iota
	carGlass
	carLights
	carWheels
)

type carTriangle struct {
	part   uint8
	colour matrix.Color
	corner [3]matrix.Vec3
}

var carModels = sync.OnceValue(func() [][]carTriangle {
	r, err := gzip.NewReader(bytes.NewReader(carsMesh))
	if err != nil {
		panic(err)
	}
	defer r.Close()
	var models [][]carTriangle
	var record [40]byte
	for {
		if _, err := io.ReadFull(r, record[:]); err == io.EOF {
			break
		} else if err != nil {
			panic(err)
		}
		car := int(record[0] / 4)
		for len(models) <= car {
			models = append(models, nil)
		}
		t := carTriangle{part: record[0] % 4, colour: matrix.NewColor(float32(record[1])/255, float32(record[2])/255, float32(record[3])/255, 1)}
		for j := range t.corner {
			at := func(k int) float32 { return math.Float32frombits(binary.LittleEndian.Uint32(record[4+12*j+4*k:])) }
			t.corner[j] = matrix.Vec3{at(0), at(1), at(2)}
		}
		models[car] = append(models[car], t)
	}
	return models
})

// carSkin returns a parked car standing on origin. In winter the roof,
// bonnet and boot carry a layer of settled snow.
func carSkin(model int, origin matrix.Vec3, snow bool) skin {
	var s skin
	tris := carModels()[model]
	top := float32(0)
	for _, t := range tris {
		for _, c := range t.corner {
			top = max(top, c.Y())
		}
	}
	powder := matrix.NewColor(.9, .93, .97, 1)
	for _, t := range tris {
		n := t.corner[1].Subtract(t.corner[0]).Cross(t.corner[2].Subtract(t.corner[0]))
		if n.Length() < 1e-12 {
			continue
		}
		n = n.Normal()
		c := t.colour
		if snow && t.part != carWheels && n.Y() > .72 {
			y := (t.corner[0].Y() + t.corner[1].Y() + t.corner[2].Y()) / 3
			// Settled on the roof; patchy lower down on the bonnet and boot.
			if y > .78*top || (y > .5*top && t.part == carBody) {
				c = powder
			}
		}
		for _, v := range t.corner {
			s.indices = append(s.indices, uint32(len(s.verts)))
			s.verts = append(s.verts, rendering.Vertex{Position: origin.Add(v), Normal: n, Color: c})
		}
	}
	return s
}

package main

import (
	"bytes"
	"embed"
	"example.com/rcsim/internal/field"
	"example.com/rcsim/internal/photo"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"math"
	"os"
	"path/filepath"

	"kaijuengine.com/engine"
	"kaijuengine.com/engine/ui"
	"kaijuengine.com/matrix"
	"kaijuengine.com/rendering/textures"
)

type displayPlane struct {
	root  *engine.Entity
	parts []interface {
		Activate()
		Deactivate()
	}
}

func (p *displayPlane) visible(on bool) {
	for _, part := range p.parts {
		if on {
			part.Activate()
		} else {
			part.Deactivate()
		}
	}
}

type showroom struct {
	planes  map[string]*displayPlane
	photos  map[string]*ui.Panel
	current *displayPlane
	photo   *ui.Panel
	angle   float64
}

func newShowroom() *showroom {
	return &showroom{planes: make(map[string]*displayPlane), photos: make(map[string]*ui.Panel), angle: 145}
}
func (s *showroom) hide() {
	if s.current != nil {
		s.current.visible(false)
	}
	if s.photo != nil {
		s.photo.Base().Hide()
	}
}
func (s *showroom) spin(dt float64) {
	if s == nil || s.current == nil {
		return
	}
	s.angle = math.Mod(s.angle+min(.1, dt)*22, 360)
	s.current.root.Transform.SetRotation(matrix.Vec3{0, float32(s.angle), 0})
}

type previewLayout struct{ menuWidth, menuHeight, width, height, x, y, photoWidth, photoY, diameter float32 }

func previewBounds(w, h float32) previewLayout {
	l := previewLayout{menuWidth: w, menuHeight: h, width: w, height: h}
	if w < 1 || h < 1 {
		return l
	}
	if w < h*.95 {
		l.menuHeight = h * .55
		l.x = w / 2
		l.photoWidth = min(w*.86, h*.48)
		l.photoY = h*.975 - l.photoWidth/3
		l.y = (l.menuHeight + l.photoY) / 2
		l.diameter = min(w*.78, (l.photoY-l.menuHeight)*1.28)
		return l
	}
	// Centre the two columns as a group, including on ultrawide displays.
	column := min(w*.44, h*.78, 860)
	l.menuWidth = w - column
	l.x = (w + column) / 2
	l.photoWidth = column * .86
	l.photoY = h*.90 - l.photoWidth/3
	l.y = l.photoY * .53
	l.diameter = min(column*.80, l.photoY*.97)
	return l
}
func (s *showroom) show(g *game, m *flightMenu, l previewLayout) {
	s.hide()
	s.current = nil
	s.photo = nil
	if l.diameter <= 0 {
		return
	}
	id := m.value(0)
	key := id
	if m.value(1) == field.Lake {
		key += "-floats"
	}
	p := s.planes[key]
	if p == nil {
		p = &displayPlane{}
		builder := game{host: g.host}
		builder.field.name = m.value(1)
		builder.scene(m.models[id], p)
		s.planes[key] = p
	}
	s.current = p
	p.visible(true)
	// Look down 24 degrees. Place the model along the camera's right/up axes.
	const distance = 7
	pixels := l.diameter / float32(max(1.55, m.models[id].Wing.Span))
	fov := 360 / math.Pi * math.Atan(float64(l.height)/(2*distance*float64(pixels)))
	g.camera.SetFOV(float32(fov))
	sn, cs := float32(math.Sin(.42)), float32(math.Cos(.42))
	g.camera.SetPositionAndLookAtWithUp(matrix.Vec3{0, distance * sn, distance * cs}, matrix.Vec3{}, matrix.Vec3Up())
	dy := (l.height/2 - l.y) / pixels
	p.root.Transform.SetPosition(matrix.Vec3{(l.x - l.width/2) / pixels, dy * cs, -dy * sn})
	s.spin(0)
	field := m.value(1)
	photo, ok := s.photos[field]
	if !ok {
		var err error
		photo, err = makePhoto(g, m.root, field)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Field preview:", err)
		}
		s.photos[field] = photo
	}
	if photo != nil {
		s.photo = photo
		photo.Base().Show()
		layout := photo.Base().Layout()
		layout.Scale(l.photoWidth, l.photoWidth/3)
		layout.SetOffset(l.x-l.photoWidth/2, l.photoY)
	}
}

func makePhoto(g *game, root, id string) (*ui.Panel, error) {
	data, err := fieldThumbnail(root, id)
	if err != nil {
		return nil, err
	}
	tex, err := g.host.TextureCache().InsertImageTexture("thumbnail-"+id+".jpg", data, textures.TextureFilterLinear)
	if err != nil {
		return nil, err
	}
	p := g.ui.Add().ToPanel()
	p.Init(tex, ui.ElementTypePanel)
	p.DontFitContent()
	p.SetColor(matrix.ColorWhite())
	p.SetBorderRadius(12, 12, 12, 12)
	return p, nil
}

//go:embed previews/*.jpg
var sitePhotos embed.FS

// Crop a horizon strip from a side face. The grass strip has no archive.
func fieldThumbnail(root, id string) ([]byte, error) {
	if photo.ValidID(id) {
		return photo.Thumbnail(filepath.Join(root, "airfields", id))
	}
	if isRidge(id) || field.IsSite(id) {
		return sitePhotos.ReadFile("previews/" + id + ".jpg")
	}
	const w, h = 768, 256
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	if id != "" {
		panorama, err := readFieldFaces(root, id, 1)
		if err != nil {
			return nil, err
		}
		src, err := jpeg.Decode(bytes.NewReader(panorama.faces[0]))
		if err != nil {
			return nil, err
		}
		b := src.Bounds()
		step := min(float64(b.Dx())/w, float64(b.Dy())/h)
		for y := range h {
			for x := range w {
				dst.Set(x, y, src.At(b.Dx()/2+int(float64(x-w/2)*step), b.Dy()/2+int(float64(y-h/2)*step)))
			}
		}
	} else {
		for y := range h {
			for x := range w {
				c := color.RGBA{100, 181, 244, 255}
				if y >= 116 {
					c = color.RGBA{76, 147, 52, 255}
					if y > 119 && absInt(x-w/2) < (y-119)*2 {
						c = color.RGBA{105, 168, 68, 255}
						if absInt(x-w/2) < 1+(y-119)/16 && (y-119)%34 < 18 {
							c = color.RGBA{239, 241, 217, 255}
						}
					}
				}
				dst.SetRGBA(x, y, c)
			}
		}
	}
	var buf bytes.Buffer
	err := jpeg.Encode(&buf, dst, &jpeg.Options{Quality: 90})
	return buf.Bytes(), err
}
func absInt(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

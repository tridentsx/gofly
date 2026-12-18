package main

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"

	"kaijuengine.com/engine"
	"kaijuengine.com/matrix"
	"kaijuengine.com/rendering"
)

// frameShot saves one of GoFly's own rendered frames, read back from the
// GPU by Kaiju, then closes the window. It never captures the desktop.
type frameShot struct {
	path      string
	at        float64
	requested bool
	view      *[2]matrix.Vec3 // optional fixed eye and target
}

func (s *frameShot) setView(v string) error {
	var p [6]float32
	if n, err := fmt.Sscanf(v, "%f,%f,%f,%f,%f,%f", &p[0], &p[1], &p[2], &p[3], &p[4], &p[5]); err != nil || n != 6 {
		return fmt.Errorf("want six comma-separated numbers")
	}
	s.view = &[2]matrix.Vec3{{p[0], p[1], p[2]}, {p[3], p[4], p[5]}}
	return nil
}

func (s *frameShot) poll(g *game) {
	if s.path == "" || s.requested || g.start != nil || g.splash != nil || g.flight.Now.Seconds() < s.at {
		return
	}
	s.requested = true
	h := g.host
	h.RunAfterRender(func(device *rendering.GPUDevice, _ engine.RenderFrame) {
		if err := s.save(device); err != nil {
			fmt.Fprintln(os.Stderr, "Frame capture failed:", err)
		} else {
			fmt.Println("Saved", s.path)
		}
		h.Close()
	})
}

func (s *frameShot) save(device *rendering.GPUDevice) error {
	pixels, err := device.ScreenshotRGBA()
	if err != nil {
		return err
	}
	size := device.LogicalDevice.SwapChain.Extent
	w, h := int(size.X()), int(size.Y())
	if len(pixels) != w*h*rendering.BytesInPixel {
		return fmt.Errorf("got %d bytes for %dx%d", len(pixels), w, h)
	}
	img := &image.RGBA{Pix: pixels, Stride: w * rendering.BytesInPixel, Rect: image.Rect(0, 0, w, h)}
	for i := 3; i < len(img.Pix); i += 4 {
		img.Pix[i] = 255 // the composite's alpha is not coverage
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return err
	}
	return os.WriteFile(s.path, buf.Bytes(), 0644)
}

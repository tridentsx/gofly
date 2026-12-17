// Package photo loads full-sphere, equirectangular JPEG airfields.
package photo

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	"io"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type Field struct {
	Name    string  `json:"name"`
	Author  string  `json:"author"`
	License string  `json:"license"`
	Center  float64 `json:"runway_center_percent"`
	Tilt    float64 `json:"horizon_degrees"`
	Height  float64 `json:"eye_height_m"`
	Overlay bool    `json:"runway_overlay"`
	SHA     string  `json:"sha256"`
}

var idPattern = regexp.MustCompile("^photo-[a-z0-9][a-z0-9-]{0,41}$")

func ValidID(id string) bool { return idPattern.MatchString(id) }

func (f Field) Validate() error {
	for _, s := range []string{f.Name, f.Author, f.License} {
		if strings.TrimSpace(s) == "" || len(s) > 100 || strings.ContainsAny(s, "\n\r\t") {
			return fmt.Errorf("provide name, author and license (1–100 bytes each)")
		}
	}
	if !(f.Center >= 0 && f.Center < 100 && f.Tilt >= -30 && f.Tilt <= 30 && f.Height >= .5 && f.Height <= 4) {
		return fmt.Errorf("center must be in [0,100), horizon ±30 degrees, height 0.5–4 m")
	}
	return nil
}

func read(path string, limit int64) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > limit {
		return nil, fmt.Errorf("expected regular file up to %d bytes: %s", limit, path)
	}
	return os.ReadFile(path)
}

func Manifest(dir string) (Field, error) {
	var f Field
	info, err := os.Lstat(dir)
	if err != nil {
		return f, err
	}
	if !info.IsDir() || !ValidID(filepath.Base(dir)) {
		return f, fmt.Errorf("expected photo-<lowercase-slug> directory: %s", dir)
	}
	b, err := read(filepath.Join(dir, "field.json"), 8192)
	if err != nil {
		return f, err
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if err = d.Decode(&f); err != nil {
		return f, err
	}
	if d.Decode(new(any)) != io.EOF {
		return f, fmt.Errorf("trailing JSON")
	}
	return f, f.Validate()
}

func Decode(b []byte) (image.Image, error) {
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(b))
	if err != nil || cfg.Width != 2*cfg.Height || cfg.Width < 1024 || cfg.Width > 20000 {
		return nil, fmt.Errorf("need a stitched 360° JPEG, 2:1 and 1024–20000 pixels wide (got %dx%d)", cfg.Width, cfg.Height)
	}
	return jpeg.Decode(bytes.NewReader(b))
}

func Open(path string) ([]byte, error) { return read(path, 90<<20) }
func Hash(data []byte) string          { return fmt.Sprintf("%x", sha256.Sum256(data)) }

func Load(dir string, f Field) (image.Image, error) {
	data, err := Open(filepath.Join(dir, "panorama.jpg"))
	if err != nil {
		return nil, err
	}
	if Hash(data) != f.SHA {
		return nil, fmt.Errorf("panorama SHA-256 mismatch in %s", dir)
	}
	return Decode(data)
}

// Preview samples a 120-degree strip centred on the runway, wrapping at north.
func (f Field) Preview(src image.Image) ([]byte, error) {
	dst := image.NewRGBA(image.Rect(0, 0, 768, 256))
	w := src.Bounds().Dx()
	for y := 0; y < 256; y++ {
		for x := 0; x < 768; x++ {
			u := f.Center/100 + float64(x-384)/2304
			v := .25 + f.Tilt/360 + float64(y-128)/2304
			dst.Set(x, y, src.At(int(math.Mod(u+1, 1)*float64(w)), int(v*float64(w))))
		}
	}
	var out bytes.Buffer
	err := jpeg.Encode(&out, dst, &jpeg.Options{Quality: 90})
	return out.Bytes(), err
}

func Thumbnail(dir string) ([]byte, error) {
	b, err := read(filepath.Join(dir, "preview.jpg"), 1<<20)
	if err != nil {
		return nil, err
	}
	c, err := jpeg.DecodeConfig(bytes.NewReader(b))
	if err != nil || c.Width != 768 || c.Height != 256 {
		return nil, fmt.Errorf("invalid field preview")
	}
	return b, nil
}

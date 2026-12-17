package photo

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"
)

func TestImportAndCalibration(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "photo-valley")
	src := image.NewRGBA(image.Rect(0, 0, 1024, 512))
	for y := 0; y < 512; y++ {
		for x := 0; x < 1024; x++ {
			src.SetRGBA(x, y, color.RGBA{uint8(x / 4), uint8(y / 2), 10, 255})
		}
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, src, nil); err != nil {
		t.Fatal(err)
	}
	data := append([]byte{255, 216, 255, 225, 0, 5, 'G', 'P', 'S'}, b.Bytes()[2:]...)
	path := filepath.Join(root, "DJI.JPG")
	if err := os.WriteFile(path, append(data, []byte("trailer")...), 0600); err != nil {
		t.Fatal(err)
	}
	f := Field{Name: "Valley", Author: "Pilot", License: "private", Height: 1.7, Center: 0}
	if err := Import(dir, path, f); err != nil {
		t.Fatal(err)
	}
	if err := Import(dir, path, f); err == nil {
		t.Fatal("overwrote existing field")
	}
	if err := Check(dir, false); err != nil {
		t.Fatal(err)
	}
	clean, err := Open(filepath.Join(dir, "panorama.jpg"))
	if err != nil || !bytes.Equal(clean, b.Bytes()) {
		t.Fatal("JPEG scans altered or metadata retained", err)
	}
	preview, err := Thumbnail(dir)
	if err != nil {
		t.Fatal(err)
	}
	im, err := jpeg.Decode(bytes.NewReader(preview))
	if err != nil {
		t.Fatal(err)
	}
	left, _, _, _ := im.At(320, 128).RGBA()
	right, _, _, _ := im.At(448, 128).RGBA()
	if left < 50000 || right > 15000 {
		t.Fatal("preview does not wrap")
	}
	meta := filepath.Join(dir, "field.json")
	raw, err := os.ReadFile(meta)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(meta, bytes.Replace(raw, []byte("percent\": 0"), []byte("percent\": 50"), 1), 0600); err != nil {
		t.Fatal(err)
	}
	if Check(dir, false) == nil {
		t.Fatal("missed stale preview")
	}
	if err := Check(dir, true); err != nil {
		t.Fatal(err)
	}
	if err := Check(dir, false); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "panorama.jpg"), []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	if Check(dir, false) == nil {
		t.Fatal("accepted changed image")
	}
}

func TestInvalidInput(t *testing.T) {
	for _, s := range []string{"lake", "photo-", "photo-../a", "photo-CAPS", "photo-a/b"} {
		if ValidID(s) {
			t.Fatal(s)
		}
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, image.NewGray(image.Rect(0, 0, 1024, 768)), nil); err != nil {
		t.Fatal(err)
	}
	if _, err := Decode(b.Bytes()); err == nil {
		t.Fatal("accepted non-spherical aspect ratio")
	}
	for _, data := range [][]byte{nil, {255, 216, 255}, {255, 216, 255, 225, 255, 255}, {255, 216, 255, 218, 0, 2, 255}} {
		if _, err := Clean(data); err == nil {
			t.Fatal("accepted malformed JPEG")
		}
	}
}

package main

import (
	"bytes"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestScreenPrimitives(t *testing.T) {
	s := newScreen()
	s.box(-10, -10, 30, 30, 0x123456)
	if got := s.img.RGBAAt(0, 0); got != rgb(0x123456) || s.img.RGBAAt(20, 20).A != 0 {
		t.Fatal("box", got)
	}
	// Both windings fill; pixel centers on the far side stay empty.
	for _, flip := range []bool{false, true} {
		s = newScreen()
		a, b, c := pixel{100, 100}, pixel{200, 100}, pixel{100, 200}
		if flip {
			b, c = c, b
		}
		s.tri(a, b, c, 0xff0000)
		if s.img.RGBAAt(120, 120) != rgb(0xff0000) || s.img.RGBAAt(190, 190).A != 0 {
			t.Fatal("triangle", flip)
		}
	}
	s = newScreen()
	s.text(10, 10, 0xffffff, "HOR")
	lit := 0
	for _, v := range s.img.Pix {
		if v != 0 {
			lit++
		}
	}
	if lit == 0 {
		t.Fatal("no text drawn")
	}
}

// The snapshot tool runs without cgo and draws sky, ground and HUD.
func TestSnapshot(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the command")
	}
	out := filepath.Join(t.TempDir(), "bank.png")
	cmd := exec.Command("go", "run", ".", "-demo", "-tick", "370", "-snapshot", out)
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	if msg, err := cmd.CombinedOutput(); err != nil {
		t.Fatal(err, string(msg))
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	b := img.Bounds()
	if b.Dx() != width || b.Dy() != height {
		t.Fatal(b)
	}
	colors := map[uint32]bool{}
	for y := 0; y < height; y += 16 {
		for x := 0; x < width; x += 16 {
			r, g, bl, _ := img.At(x, y).RGBA()
			colors[r>>8<<16|g>>8<<8|bl>>8] = true
		}
	}
	if len(colors) < 6 {
		t.Fatalf("flat image, %d colors", len(colors))
	}
}

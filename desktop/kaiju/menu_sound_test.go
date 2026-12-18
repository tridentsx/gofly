package main

import (
	"bytes"
	"testing"

	"kaijuengine.com/platform/hid"
)

func TestMenuKeySounds(t *testing.T) {
	for _, c := range []struct {
		key          hid.KeyboardKey
		move, choose bool
	}{
		{hid.KeyboardKeyUp, true, false},
		{hid.KeyboardKeyDown, true, false},
		{hid.KeyboardKeyLeft, false, true},
		{hid.KeyboardKeyRight, false, true},
		{hid.KeyboardKeyReturn, false, true},
		{hid.KeyboardKeyA, false, false},
	} {
		kb := hid.NewKeyboard()
		kb.SetKeyDown(c.key)
		if move, choose := menuKey(&kb); move != c.move || choose != c.choose {
			t.Fatal(c.key, move, choose)
		}
	}
	if len(menuMoveWAV) < 1000 || len(menuSelectWAV) < 1000 || len(splashWAV) > 1<<20 {
		t.Fatal("embedded menu sounds or the short intro are missing")
	}
}

// Release builds have no generated files beside the executable, so the
// photographic road and verge detail must come from the embedded copies.
func TestEmbeddedSurfaceTiles(t *testing.T) {
	saved := resourceDir
	resourceDir = t.TempDir()
	defer func() { resourceDir = saved }()
	road, grass := readTile("road", 768), readTile("grass", 128)
	if len(road) != 3*768*768 || len(grass) != 3*128*128 {
		t.Fatal("embedded tiles", len(road), len(grass))
	}
	if detail(road, 768, 10, 10) == 1 && detail(road, 768, 400, 300) == 1 {
		t.Fatal("road tile is blank")
	}
}

func TestEmbeddedSky(t *testing.T) {
	if !bytes.HasPrefix(skyHDR, []byte("#?")) || len(skyHDR) < 100_000 || len(skyHDR) > 4<<20 {
		t.Fatal("embedded sky is not a 1K Radiance HDR", len(skyHDR))
	}
}

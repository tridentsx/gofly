package main

import (
	"bytes"
	"encoding/binary"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestPackagedResources(t *testing.T) {
	root := t.TempDir()
	mac := filepath.Join(root, "GoFly.app", "Contents")
	if got := resourcesFor(filepath.Join(mac, "MacOS", "GoFly"), "darwin"); got != filepath.Join(mac, "Resources") {
		t.Fatal(got)
	}
	share := filepath.Join(root, "share", "gofly")
	content := filepath.Join(share, "game_content")
	if err := os.MkdirAll(content, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(content, "basic.material"), nil, 0644); err != nil {
		t.Fatal(err)
	}
	if got := resourcesFor(filepath.Join(root, "bin", "gofly"), "linux"); got != share {
		t.Fatal(got)
	}
	if got := resourcesFor(filepath.Join(root, "GoFly.exe"), "windows"); got != root {
		t.Fatal(got)
	}
}

func TestDesktopIcons(t *testing.T) {
	if _, err := png.Decode(bytes.NewReader(windowIcon)); err != nil {
		t.Fatal(err)
	}
	read := func(path string) []byte {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	// The supplied COFF objects contain just the resource section. Detect
	// stale objects if the ICO is replaced without regenerating them.
	ico := read("icons/windows/GoFly.ico")
	order := binary.LittleEndian
	if len(ico) < 6 || order.Uint16(ico[2:]) != 1 || order.Uint16(ico[4:]) == 0 {
		t.Fatal("invalid icon directory")
	}
	for arch, machine := range map[string]uint16{"amd64": 0x8664, "386": 0x14c, "arm64": 0xaa64} {
		obj := read("gofly_windows_" + arch + ".syso")
		if len(obj) < 28 || order.Uint16(obj) != machine || order.Uint16(obj[2:]) != 1 || string(obj[20:25]) != ".rsrc" {
			t.Fatal(arch, "invalid icon resource")
		}
		for i := range int(order.Uint16(ico[4:])) {
			entry := ico[6+16*i:]
			n, off := order.Uint32(entry[8:]), order.Uint32(entry[12:])
			if !bytes.Contains(obj, ico[off:off+n]) {
				t.Fatal(arch, "missing icon", i)
			}
		}
	}
}

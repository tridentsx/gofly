package photo

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Clean copies JPEG scan data verbatim. Remove APP and comment segments,
// including those between progressive scans, plus any trailer after EOI.
func Clean(b []byte) ([]byte, error) {
	bad := fmt.Errorf("invalid JPEG marker stream")
	if len(b) < 2 || b[0] != 255 || b[1] != 216 {
		return nil, bad
	}
	out := append([]byte{}, b[:2]...)
	for i := 2; i < len(b); {
		start := i
		if b[i] != 255 {
			return nil, bad
		}
		for i < len(b) && b[i] == 255 {
			i++
		}
		if i >= len(b) {
			return nil, bad
		}
		marker := b[i]
		i++
		if marker == 217 {
			return append(out, 255, 217), nil
		}
		if i+2 > len(b) {
			return nil, bad
		}
		n := int(binary.BigEndian.Uint16(b[i:]))
		if n < 2 || i+n > len(b) {
			return nil, bad
		}
		i += n
		if marker == 218 {
			for i < len(b) {
				if b[i] != 255 {
					i++
					continue
				}
				if i+1 >= len(b) {
					return nil, bad
				}
				next := b[i+1]
				if next == 0 || next >= 208 && next <= 215 {
					i += 2
					continue
				}
				break
			}
		}
		if marker != 254 && (marker < 224 || marker > 239) {
			out = append(out, b[start:i]...)
		}
	}
	return nil, bad
}

func Import(dir, path string, f Field) error {
	if !ValidID(filepath.Base(dir)) {
		return fmt.Errorf("use photo-<lowercase-slug>")
	}
	if err := f.Validate(); err != nil {
		return err
	}
	b, err := Open(path)
	if err != nil {
		return err
	}
	b, err = Clean(b)
	if err != nil {
		return err
	}
	im, err := Decode(b)
	if err != nil {
		return err
	}
	f.SHA = Hash(b)
	meta, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	preview, err := f.Preview(im)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(dir), 0755); err != nil {
		return err
	}
	if err = os.Mkdir(dir, 0755); err != nil {
		return err
	}
	for name, data := range map[string][]byte{"panorama.jpg": b, "field.json": append(meta, 10), "preview.jpg": preview} {
		if err = os.WriteFile(filepath.Join(dir, name), data, 0644); err != nil {
			return err
		}
	}
	return nil
}

func Check(dir string, refresh bool) error {
	f, err := Manifest(dir)
	if err != nil {
		return err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		switch e.Name() {
		case "field.json", "panorama.jpg", "preview.jpg":
		default:
			return fmt.Errorf("unexpected file %s", e.Name())
		}
		if !e.Type().IsRegular() {
			return fmt.Errorf("regular files only")
		}
	}
	b, err := Open(filepath.Join(dir, "panorama.jpg"))
	if err != nil {
		return err
	}
	clean, err := Clean(b)
	if err != nil || !bytes.Equal(clean, b) {
		return fmt.Errorf("unexpected JPEG metadata, use airfield import")
	}
	if Hash(b) != f.SHA {
		return fmt.Errorf("panorama checksum mismatch")
	}
	im, err := Decode(b)
	if err != nil {
		return err
	}
	preview, err := f.Preview(im)
	if err != nil {
		return err
	}
	if refresh {
		return os.WriteFile(filepath.Join(dir, "preview.jpg"), preview, 0644)
	}
	stored, err := Thumbnail(dir)
	if err != nil {
		return err
	}
	if !bytes.Equal(stored, preview) {
		return fmt.Errorf("stale preview, run airfield refresh")
	}
	return nil
}

package main

import (
	"archive/zip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kaijuengine.com/engine/assets"
	"kaijuengine.com/rendering/loaders"
)

// Optional smoke test against the exact local downloads. Never unpack archive paths.
func TestLocalAssets(t *testing.T) {
	root := os.Getenv("GOFLY_RC_ASSETS")
	if root == "" {
		t.Skip("set GOFLY_RC_ASSETS to the rc-assets directory")
	}
	manifest, err := os.ReadFile("../../docs/validation/assets.sha256")
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(strings.TrimSpace(string(manifest)), "\n") {
		digest, name, _ := strings.Cut(line, "  ")
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(root, name)
			file, err := os.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer file.Close()
			hash := sha256.New()
			if _, err := io.Copy(hash, file); err != nil {
				t.Fatal(err)
			}
			if fmt.Sprintf("%x", hash.Sum(nil)) != digest {
				t.Fatal("unexpected file content")
			}
			if filepath.Ext(name) != ".zip" {
				return
			}
			stat, err := file.Stat()
			if err != nil {
				t.Fatal(err)
			}
			archive, err := zip.NewReader(file, stat.Size())
			if err != nil {
				t.Fatal(err)
			}
			db, err := assets.NewFileDatabase(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			scene := false
			for _, entry := range archive.File {
				switch entry.Name {
				case "scene.gltf":
					scene = true
				case "scene.bin", "f.bin":
				default:
					continue
				}
				r, err := entry.Open()
				if err != nil {
					t.Fatal(err)
				}
				data, err := io.ReadAll(r)
				r.Close()
				if err != nil {
					t.Fatal(err)
				}
				db.Cache(entry.Name, data)
			}
			if scene {
				model, err := loaders.GLTF("scene.gltf", db)
				if err != nil {
					t.Fatal(err)
				}
				if !model.IsValid() {
					t.Fatal("no meshes")
				}
				t.Logf("%d loaded meshes", len(model.Meshes))
			}
		})
	}
}

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"kaijuengine.com/engine/assets"
	"kaijuengine.com/rendering"
)

func loadSceneShader(db assets.Database, aa, clouds bool) error {
	mode := "aa"
	if clouds {
		mode = "clouds"
		if aa {
			mode = "aa-clouds"
		}
	}
	return loadFragment(db, mode, "combine.shader")
}
func loadFragment(db assets.Database, mode, key string) error {
	shader, err := os.ReadFile(filepath.Join(resourceDir, "gofly-"+mode+".spv"))
	if err != nil {
		return err
	}
	return installFragment(db, key, shader)
}

// Kaiju verifies the SHA-256 of every stage against its reflected layout.
// Prepare the matching metadata before exposing either asset to the renderer.
func installFragment(db assets.Database, key string, fragment []byte) error {

	raw, err := db.Read(key)
	if err != nil {
		return err
	}
	var data rendering.ShaderData
	if err = json.Unmarshal(raw, &data); err != nil {
		return err
	}
	vertex, err := db.Read(data.VertexSpv)
	if err != nil {
		return err
	}
	original := data.Compile()
	if err = rendering.ReflectShader(&data, map[string][]byte{"Vertex": vertex, "Fragment": fragment}); err != nil {
		return err
	}
	if !original.RenderViewModeCompatible(data.Compile()) {
		return fmt.Errorf("%s pipeline layout mismatch", key)
	}
	metadata, err := json.Marshal(data)
	if err != nil {
		return err
	}
	db.Cache(data.FragmentSpv, fragment)
	db.Cache(key, metadata)
	return nil
}
